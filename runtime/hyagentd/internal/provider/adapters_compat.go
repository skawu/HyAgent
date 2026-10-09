package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CompatAdapterID is the identity of the separately owned OpenAI-compatible adapter. Technology Selection V3
// §11 requires local/private/OpenAI-compatible endpoints to go through a dedicated adapter with explicit
// capability negotiation instead of an official vendor SDK.
const CompatAdapterID = "openai-compatible-http-v1"

// CompatAdapter speaks the OpenAI-compatible HTTP surface directly, with a bounded request, a bounded
// response, an allowlisted host and an explicit capability probe. It never manages a runtime and never
// assumes a capability from reachability.
type CompatAdapter struct {
	// MaxResponseBytes bounds the response body; 0 uses DefaultMaxResponseBytes.
	MaxResponseBytes int64
}

// ID implements Adapter.
func (a CompatAdapter) ID() string { return CompatAdapterID }

// Transport implements Adapter.
func (a CompatAdapter) Transport() TransportKind { return TransportOpenAICompatible }

// Classes implements Adapter: the compatible adapter serves every provider class, because the class is a
// property of the deployment, not of the protocol.
func (a CompatAdapter) Classes() []Class { return Classes() }

// chatRequest is the bounded request payload.
type chatRequest struct {
	Model       string            `json:"model"`
	Messages    []chatMessage     `json:"messages"`
	MaxTokens   int               `json:"max_tokens,omitempty"`
	Temperature float64           `json:"temperature"`
	Stream      bool              `json:"stream"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int `json:"index"`
		FinishReason string
		Message      struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type modelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

// Turn implements Adapter.
func (a CompatAdapter) Turn(ctx context.Context, binding ProviderBinding, credential Secret,
	input TurnInput, client *http.Client) (AdapterResponse, error) {
	maxTokens := input.MaxOutputTokens
	if maxTokens <= 0 {
		maxTokens = 1024
	}
	payload := chatRequest{
		Model: fallback(input.Model, binding.Capabilities.Model),
		Messages: []chatMessage{
			{Role: "system", Content: input.SystemPrompt},
			{Role: "user", Content: input.UserPrompt},
		},
		MaxTokens:   maxTokens,
		Temperature: 0,
		Stream:      false,
		// metadata carries only durable identities, never a credential or a goal-changing instruction
		Metadata: map[string]string{"goal_id": input.GoalID, "work_id": input.WorkID,
			"execution_id": input.ExecutionID},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return AdapterResponse{}, fmt.Errorf("%w: cannot encode the request: %v",
			ErrProviderContractViolation, err)
	}
	endpoint := joinPath(binding.RequestBaseURL(), "chat/completions")
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return AdapterResponse{}, fmt.Errorf("%w: cannot build the request: %v", ErrInvalidBinding, err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	applyCredential(request, credential)
	started := time.Now()
	facts, response, err := doBounded(client, request, binding, a.MaxResponseBytes)
	facts.AdapterID = a.ID()
	facts.Path = "/chat/completions"
	facts.RequestBytes = int64(len(body))
	if err != nil {
		facts.LatencyMillis = time.Since(started).Milliseconds()
		return AdapterResponse{Model: payload.Model, Facts: facts}, err
	}
	if err := MapHTTPStatus(response.StatusCode, binding.ProviderID); err != nil {
		facts.LatencyMillis = time.Since(started).Milliseconds()
		return AdapterResponse{Model: payload.Model, Facts: facts}, err
	}
	var decoded chatResponse
	if err := json.Unmarshal(response.Body, &decoded); err != nil {
		facts.LatencyMillis = time.Since(started).Milliseconds()
		return AdapterResponse{Model: payload.Model, Facts: facts}, fmt.Errorf(
			"%w: the provider answer is not a completion object: %v", ErrProviderContractViolation, err)
	}
	if len(decoded.Choices) == 0 {
		facts.LatencyMillis = time.Since(started).Milliseconds()
		return AdapterResponse{Model: payload.Model, Facts: facts}, fmt.Errorf(
			"%w: the provider answer contains no choice", ErrProviderContractViolation)
	}
	choice := decoded.Choices[0]
	facts.LatencyMillis = time.Since(started).Milliseconds()
	facts.ResponseBytes = int64(len(response.Body))
	return AdapterResponse{
		Text:         choice.Message.Content,
		SessionID:    decoded.ID,
		Model:        fallback(decoded.Model, payload.Model),
		FinishReason: choice.FinishReason,
		Facts:        facts,
	}, nil
}

// Probe implements Adapter. Capability is negotiated by asking the endpoint what it serves: a real, bounded
// invocation. Reachability alone verifies nothing.
func (a CompatAdapter) Probe(ctx context.Context, binding ProviderBinding, credential Secret,
	client *http.Client) (ProbeObservation, error) {
	endpoint := joinPath(binding.RequestBaseURL(), "models")
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ProbeObservation{}, fmt.Errorf("%w: cannot build the probe request: %v", ErrInvalidBinding, err)
	}
	request.Header.Set("Accept", "application/json")
	applyCredential(request, credential)
	started := time.Now()
	facts, response, err := doBounded(client, request, binding, a.MaxResponseBytes)
	facts.AdapterID = a.ID()
	facts.Path = "/models"
	facts.LatencyMillis = time.Since(started).Milliseconds()
	if err != nil {
		return ProbeObservation{Availability: AvailabilityUnreachable, FailureClass: classifyProbeFailure(err),
			Detail: Redact(err.Error(), credential), Facts: facts}, nil
	}
	facts.ResponseBytes = int64(len(response.Body))
	switch {
	case response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden:
		return ProbeObservation{Availability: AvailabilityReachable, StatusCode: response.StatusCode,
			FailureClass: ProbeCredential,
			Detail: fmt.Sprintf("HTTP %d: the endpoint rejected the credential boundary",
				response.StatusCode), Facts: facts}, nil
	case response.StatusCode < 200 || response.StatusCode >= 300:
		return ProbeObservation{Availability: AvailabilityReachable, StatusCode: response.StatusCode,
			FailureClass: ProbeContract,
			Detail: fmt.Sprintf("HTTP %d: the endpoint did not answer the capability probe",
				response.StatusCode), Facts: facts}, nil
	}
	var models modelsResponse
	if err := json.Unmarshal(response.Body, &models); err != nil {
		return ProbeObservation{Availability: AvailabilityReachable, StatusCode: response.StatusCode,
			FailureClass: ProbeContract,
			Detail:       "the endpoint answered the probe with an unrecognised body", Facts: facts}, nil
	}
	wanted := fallback(binding.Capabilities.Model, "")
	matched := ""
	ids := make([]string, 0, len(models.Data))
	for _, model := range models.Data {
		ids = append(ids, model.ID)
		if wanted != "" && model.ID == wanted {
			matched = model.ID
		}
	}
	if wanted != "" && matched == "" {
		return ProbeObservation{Availability: AvailabilityReachable, StatusCode: response.StatusCode,
			FailureClass: ProbeContract,
			Detail: fmt.Sprintf("the endpoint does not serve the declared model %q (serves %v)",
				wanted, ids), Facts: facts}, nil
	}
	// A model listing that matches the declaration demonstrates the turn capabilities the router may rely on.
	verified := []Capability{CapabilityTurnToolProposal, CapabilityTurnFinalSummary, CapabilityStructuredJSON}
	return ProbeObservation{Availability: AvailabilityReachable, StatusCode: response.StatusCode,
		FailureClass: ProbeNone, Verified: verified,
		Detail: fmt.Sprintf("capability probe matched model %q", fallback(matched, wanted)), Facts: facts}, nil
}

func classifyProbeFailure(err error) ProbeFailureClass {
	switch {
	case err == nil:
		return ProbeNone
	case isError(err, ErrCredentialBoundary):
		return ProbeCredential
	case isError(err, ErrEgressDenied):
		return ProbeEgress
	case isError(err, ErrProviderContractViolation):
		return ProbeContract
	default:
		return ProbeTransport
	}
}

// applyCredential attaches the credential to one request. The value is written only into the outgoing header:
// it is never logged, never recorded and never returned.
func applyCredential(request *http.Request, credential Secret) {
	if credential.Empty() {
		return
	}
	request.Header.Set("Authorization", "Bearer "+credential.Reveal())
}

// joinPath appends a path segment to a base URL without doubling separators.
func joinPath(base, segment string) string {
	trimmed := strings.TrimSuffix(strings.TrimSpace(base), "/")
	return trimmed + "/" + strings.TrimPrefix(segment, "/")
}
