package provider

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// httpResponse is one bounded provider answer.
type httpResponse struct {
	StatusCode int
	Body       []byte
}

// isError is a thin alias that keeps the adapter code readable.
func isError(err, target error) bool { return errors.Is(err, target) }

// hostOf extracts the host of a URL for transport facts. It never returns a credential or a query.
func hostOf(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return parsed.Host
}

// doBounded performs one bounded provider request: allowlisted host (enforced by the client's transport),
// bounded response body, and a failure taxonomy. It never records or returns a credential.
func doBounded(client *http.Client, request *http.Request, binding ProviderBinding,
	max int64) (TransportFacts, httpResponse, error) {
	facts := TransportFacts{ProviderID: binding.ProviderID, Host: request.URL.Host, Method: request.Method,
		Egress: binding.Egress}
	if client == nil {
		return facts, httpResponse{}, fmt.Errorf("%w: provider %s has no bounded client",
			ErrInvalidBinding, binding.ProviderID)
	}
	started := time.Now()
	response, err := client.Do(request)
	facts.LatencyMillis = time.Since(started).Milliseconds()
	if err != nil {
		facts.Availability = AvailabilityUnreachable
		mapped := ClassifyTransportError(request.Context(), err, binding.ProviderID)
		facts.Retryable = isError(mapped, ErrTransportRetryable)
		return facts, httpResponse{}, mapped
	}
	defer func() { _ = response.Body.Close() }()
	body, err := ReadBounded(response.Body, max)
	facts.Availability = AvailabilityReachable
	facts.StatusCode = response.StatusCode
	if err != nil {
		return facts, httpResponse{}, err
	}
	return facts, httpResponse{StatusCode: response.StatusCode, Body: body}, nil
}

// normalizeBaseURL is used by tests and callers that need the same normalization the adapters apply.
func normalizeBaseURL(raw string) string { return strings.TrimSuffix(strings.TrimSpace(raw), "/") }
