package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/packages/param"
)

// OpenAISDKAdapterID is the identity of the official OpenAI Go SDK adapter. Technology Selection V3 §11 puts
// official SDKs first for a concrete vendor adapter; the SDK is given the runtime's own bounded, allowlisted
// HTTP client so the SDK cannot reach a host the binding did not authorise, and its retries are disabled so
// retry authority stays with the Native Agent Loop.
const OpenAISDKAdapterID = "openai-official-sdk-v1"

// OpenAISDKAdapter implements the cloud and enterprise-gateway classes through the official OpenAI Go SDK.
type OpenAISDKAdapter struct {
	// MaxResponseBytes is accepted for symmetry with the compatible adapter; the SDK reads through the bounded
	// client below.
	MaxResponseBytes int64
	// MaxOutputTokens default when the caller states none.
	MaxOutputTokensDefault int
}

// ID implements Adapter.
func (a OpenAISDKAdapter) ID() string { return OpenAISDKAdapterID }

// Transport implements Adapter.
func (a OpenAISDKAdapter) Transport() TransportKind { return TransportOpenAISDK }

// Classes implements Adapter. A vendor SDK adapter serves the vendor cloud class and an enterprise gateway
// that speaks the same API; a plain local/private endpoint is served by the separately owned compatible
// adapter, which performs explicit capability negotiation (Technology Selection V3 §11).
func (a OpenAISDKAdapter) Classes() []Class { return []Class{ClassCloudAPI, ClassEnterpriseGateway} }

// Turn implements Adapter through the official SDK.
func (a OpenAISDKAdapter) Turn(ctx context.Context, binding ProviderBinding, credential Secret,
	input TurnInput, client *http.Client) (AdapterResponse, error) {
	maxTokens := input.MaxOutputTokens
	if maxTokens <= 0 {
		maxTokens = a.MaxOutputTokensDefault
	}
	if maxTokens <= 0 {
		maxTokens = 1024
	}
	model := fallback(input.Model, binding.Capabilities.Model)
	options := []option.RequestOption{
		option.WithBaseURL(binding.RequestBaseURL()),
		option.WithHTTPClient(client),
		// the loop owns retry classification; the SDK must not replay a request on its own
		option.WithMaxRetries(0),
		option.WithRequestTimeout(RequestTimeout(binding)),
	}
	if !credential.Empty() {
		options = append(options, option.WithAPIKey(credential.Reveal()))
	}
	sdkClient := openai.NewClient(options...)
	started := time.Now()
	facts := TransportFacts{ProviderID: binding.ProviderID, AdapterID: a.ID(),
		Host: hostOf(binding.RequestBaseURL()), Path: "/chat/completions", Method: http.MethodPost,
		Egress: binding.Egress}
	completion, err := sdkClient.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(input.SystemPrompt),
			openai.UserMessage(input.UserPrompt),
		},
		MaxTokens:   param.NewOpt(int64(maxTokens)),
		Temperature: param.NewOpt(0.0),
	})
	facts.LatencyMillis = time.Since(started).Milliseconds()
	if err != nil {
		return AdapterResponse{Model: model, Facts: facts}, mapSDKError(ctx, err, binding.ProviderID, credential)
	}
	if len(completion.Choices) == 0 {
		return AdapterResponse{Model: model, Facts: facts}, fmt.Errorf(
			"%w: the provider answer contains no choice", ErrProviderContractViolation)
	}
	choice := completion.Choices[0]
	return AdapterResponse{
		Text:         choice.Message.Content,
		SessionID:    completion.ID,
		Model:        fallback(completion.Model, model),
		FinishReason: choice.FinishReason,
		Facts:        facts,
	}, nil
}

// Probe implements Adapter through the same bounded, allowlisted client the SDK uses, so capability
// negotiation cannot bypass the egress boundary.
func (a OpenAISDKAdapter) Probe(ctx context.Context, binding ProviderBinding, credential Secret,
	client *http.Client) (ProbeObservation, error) {
	return (CompatAdapter{MaxResponseBytes: a.MaxResponseBytes}).Probe(ctx, binding, credential, client)
}

// mapSDKError converts an official-SDK error into the runtime's failure taxonomy.
func mapSDKError(ctx context.Context, err error, providerID string, credential Secret) error {
	var apiErr *openai.Error
	if errors.As(err, &apiErr) {
		if mapped := MapHTTPStatus(apiErr.StatusCode, providerID); mapped != nil {
			return fmt.Errorf("%v (%s)", mapped, Redact(apiErr.Error(), credential))
		}
		return fmt.Errorf("%w: provider %s answered HTTP %d", ErrProviderContractViolation, providerID,
			apiErr.StatusCode)
	}
	if errors.Is(err, ErrEgressDenied) || errors.Is(err, ErrCredentialBoundary) {
		return err
	}
	return ClassifyTransportError(ctx, err, providerID)
}
