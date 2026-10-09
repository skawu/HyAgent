package provider

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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

// Probe implements Adapter as two distinct things, deliberately kept apart (R1-P1-5):
//
//  1. model availability/identity: a bounded GET /models shows whether the endpoint serves the declared model.
//     It proves *existence*, never a feature;
//  2. bounded semantic capability observations: separate chat requests whose required answer shape is asserted.
//     Only an observation that actually asserted the behaviour can attest the capability, and each attestation
//     names the observation and digests its exchange.
//
// No observation proposes an action that is ever executed: a probe has no execution path at all, and the
// synthetic tool identity used by the proposal observation is never declared to an agent loop.
func (a CompatAdapter) Probe(ctx context.Context, binding ProviderBinding, credential Secret,
	client *http.Client) (ProbeObservation, error) {
	availability, err := a.probeModelAvailability(ctx, binding, credential, client)
	if err != nil {
		return ProbeObservation{}, err
	}
	if availability.FailureClass != ProbeNone {
		// transport, credential or contract failure: the endpoint did not establish anything, so no capability
		// may be attested
		return availability, nil
	}
	var attestations []CapabilityAttestation
	var failures []string
	for _, probe := range semanticProbes() {
		attested, failure, err := a.probeBehaviour(ctx, binding, credential, client, probe)
		if err != nil {
			return ProbeObservation{}, err
		}
		if failure != "" {
			failures = append(failures, probe.name+": "+failure)
			continue
		}
		attestations = append(attestations, attested...)
	}
	observation := availability
	observation.Attestations = attestations
	observation.Verified = nil
	for _, attestation := range attestations {
		observation.Verified = append(observation.Verified, attestation.Capability)
	}
	observation.Verified = normalizeCapabilities(observation.Verified)
	if len(failures) > 0 {
		observation.FailureClass = ProbeContract
		observation.Detail = "bounded capability observation did not pass every required assertion: " +
			strings.Join(failures, "; ")
	} else {
		observation.FailureClass = ProbeNone
		observation.Detail = fmt.Sprintf(
			"bounded capability observation asserted %d capability(ies) with actual result assertions",
			len(attestations))
	}
	return observation, nil
}

// probeModelAvailability asks the endpoint which models it serves. This is identity/availability evidence only.
func (a CompatAdapter) probeModelAvailability(ctx context.Context, binding ProviderBinding, credential Secret,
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
			Detail: fmt.Sprintf("HTTP %d: the endpoint did not answer the model listing",
				response.StatusCode), Facts: facts}, nil
	}
	var models modelsResponse
	if err := json.Unmarshal(response.Body, &models); err != nil {
		return ProbeObservation{Availability: AvailabilityReachable, StatusCode: response.StatusCode,
			FailureClass: ProbeContract,
			Detail:       "the endpoint answered the model listing with an unrecognised body", Facts: facts}, nil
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
	// a model listing is availability/identity evidence: it attests no capability
	return ProbeObservation{Availability: AvailabilityReachable, StatusCode: response.StatusCode,
		FailureClass: ProbeNone, ModelMatched: fallback(matched, wanted),
		Detail: fmt.Sprintf("model listing matched %q (availability/identity only, no capability attested)",
			fallback(matched, wanted)), Facts: facts}, nil
}

// semanticProbe is one bounded observation that asserts an observable behaviour of the endpoint.
type semanticProbe struct {
	name    string
	attests []Capability
	prompt  string
	tools   []ToolContract
	assert  func(turn ModelTurn) string
}

// semanticProbes returns the capability observations in deterministic order. Each one asks for a specific,
// checkable answer shape and asserts the parsed result: the capability is attested only when the assertion
// actually holds.
func semanticProbes() []semanticProbe {
	return []semanticProbe{
		{
			name:    "STRUCTURED_JSON_FINAL_TURN",
			attests: []Capability{CapabilityStructuredJSON, CapabilityTurnFinalSummary},
			prompt: "Return exactly one JSON object and nothing else, with this shape: " +
				`{"final": true, "summary": "capability probe"}. Do not propose any action.`,
			assert: func(turn ModelTurn) string {
				if !turn.Final {
					return "the endpoint did not answer a closing turn as required"
				}
				if len(turn.Proposals) != 0 {
					return "the endpoint also proposed actions in a closing turn"
				}
				if strings.TrimSpace(turn.Summary) == "" {
					return "the endpoint answered without the required summary field"
				}
				return ""
			},
		},
		{
			name:    "TOOL_PROPOSAL_SCHEMA",
			attests: []Capability{CapabilityTurnToolProposal},
			prompt: "Propose exactly one action using the tool " + ProbeSyntheticToolID +
				" and answer with exactly one JSON object of the required shape. The action is never executed: " +
				"this is a schema observation only.",
			tools: []ToolContract{{ToolID: ProbeSyntheticToolID, Capability: "READ_ONLY",
				MutationKind: "", Governed: false}},
			assert: func(turn ModelTurn) string {
				if turn.Final {
					return "the endpoint closed the turn instead of proposing an action"
				}
				if len(turn.Proposals) != 1 {
					return fmt.Sprintf("the endpoint proposed %d actions instead of exactly one",
						len(turn.Proposals))
				}
				if turn.Proposals[0].ToolID != ProbeSyntheticToolID {
					return fmt.Sprintf("the endpoint proposed tool %q instead of the required schema",
						turn.Proposals[0].ToolID)
				}
				return ""
			},
		},
	}
}

// probeBehaviour performs one bounded capability observation and returns one attestation per capability the
// assertion established, or a failure explanation when the required assertion did not hold.
func (a CompatAdapter) probeBehaviour(ctx context.Context, binding ProviderBinding, credential Secret,
	client *http.Client, probe semanticProbe) ([]CapabilityAttestation, string, error) {
	payload := chatRequest{
		Model:       fallback(binding.Capabilities.Model, ""),
		Messages:    []chatMessage{{Role: "system", Content: ProbeSystemPrompt}, {Role: "user", Content: probe.prompt}},
		MaxTokens:   ProbeMaxOutputTokens,
		Temperature: 0,
		Stream:      false,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, "", fmt.Errorf("%w: cannot encode the probe request: %v",
			ErrProviderContractViolation, err)
	}
	endpoint := joinPath(binding.RequestBaseURL(), "chat/completions")
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, "", fmt.Errorf("%w: cannot build the probe request: %v", ErrInvalidBinding, err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	applyCredential(request, credential)
	started := time.Now()
	facts, response, err := doBounded(client, request, binding, a.MaxResponseBytes)
	facts.AdapterID = a.ID()
	facts.Path = "/chat/completions"
	facts.LatencyMillis = time.Since(started).Milliseconds()
	if err != nil {
		return nil, "", err
	}
	facts.ResponseBytes = int64(len(response.Body))
	if err := MapHTTPStatus(response.StatusCode, binding.ProviderID); err != nil {
		return nil, err.Error(), nil
	}
	var decoded chatResponse
	if err := json.Unmarshal(response.Body, &decoded); err != nil || len(decoded.Choices) == 0 {
		return nil, probe.name + ": the endpoint answered with no completion object", nil
	}
	turn, err := ParseModelTurn(decoded.Choices[0].Message.Content, probe.tools)
	if err != nil {
		return nil, probe.name + ": " + err.Error(), nil
	}
	if failure := probe.assert(turn); failure != "" {
		return nil, probe.name + ": " + failure, nil
	}
	digest := exchangeDigest(ProbeSystemPrompt, probe.prompt, response.StatusCode, response.Body)
	observedAt := time.Now().UTC()
	// one asserted answer shape may establish several capabilities of that shape
	attestations := make([]CapabilityAttestation, 0, len(probe.attests))
	for _, capability := range probe.attests {
		attestations = append(attestations, CapabilityAttestation{Capability: capability,
			ObservedBy:     "bounded chat observation " + probe.name,
			ExchangeDigest: digest, ObservedAt: observedAt})
	}
	return attestations, "", nil
}

// exchangeDigest digests one observation exchange so the attestation can be audited without storing content.
func exchangeDigest(systemPrompt, userPrompt string, status int, responseBody []byte) string {
	hash := sha256.New()
	hash.Write([]byte(systemPrompt))
	hash.Write([]byte{0})
	hash.Write([]byte(userPrompt))
	hash.Write([]byte{0})
	hash.Write([]byte(fmt.Sprint(status)))
	hash.Write([]byte{0})
	hash.Write(responseBody)
	return hex.EncodeToString(hash.Sum(nil))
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
