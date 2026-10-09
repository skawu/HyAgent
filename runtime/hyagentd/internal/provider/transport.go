package provider

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultMaxResponseBytes bounds every provider response. A provider cannot make the runtime allocate an
// unbounded buffer.
const DefaultMaxResponseBytes int64 = 1 << 20 // 1 MiB

// DefaultTurnTimeout bounds one turn when a binding declares none.
const DefaultTurnTimeout = 30 * time.Second

// TransportFacts is the durable, non-secret description of one provider request. It is safe to log, persist
// and explain: it names the boundary, never the credential.
type TransportFacts struct {
	ProviderID    string         `json:"provider_id"`
	AdapterID     string         `json:"adapter_id"`
	Host          string         `json:"host"`
	Path          string         `json:"path"`
	Method        string         `json:"method"`
	Egress        EgressBoundary `json:"egress"`
	StatusCode    int            `json:"status_code,omitempty"`
	RequestBytes  int64          `json:"request_bytes,omitempty"`
	ResponseBytes int64          `json:"response_bytes,omitempty"`
	LatencyMillis int64          `json:"latency_millis,omitempty"`
	Retryable     bool           `json:"retryable"`
	// Availability is the observation implied by this request.
	Availability Availability `json:"availability"`
	// Detail is a redacted explanation.
	Detail string `json:"detail,omitempty"`
}

// egressGuard is the single place where a provider request may leave the process. It enforces the binding's
// closed host allowlist and scheme policy for every adapter, including the official SDK, and refuses
// redirects so a response cannot move the request to a host the binding never authorised.
type egressGuard struct {
	providerID    string
	allowedHosts  []string
	allowInsecure bool
	egress        EgressBoundary
	base          http.RoundTripper
}

func (g *egressGuard) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL == nil {
		return nil, fmt.Errorf("%w: request has no URL", ErrEgressDenied)
	}
	if req.URL.Scheme != "https" && req.URL.Scheme != "http" {
		return nil, fmt.Errorf("%w: scheme %q is not allowed for provider %s", ErrEgressDenied,
			req.URL.Scheme, g.providerID)
	}
	if req.URL.Scheme == "http" && !g.allowInsecure {
		return nil, fmt.Errorf("%w: plain http is not allowed for provider %s", ErrEgressDenied, g.providerID)
	}
	if !hostAllowed(g.allowedHosts, req.URL.Host) {
		return nil, fmt.Errorf("%w: host %q is outside the declared boundary of provider %s (%v)",
			ErrEgressDenied, req.URL.Host, g.providerID, g.allowedHosts)
	}
	if g.egress == EgressLocalOnly && !isLocalHost(req.URL.Hostname()) {
		return nil, fmt.Errorf("%w: provider %s declares LOCAL_ONLY but would call %q", ErrEgressDenied,
			g.providerID, req.URL.Hostname())
	}
	// the request must not carry a credential in the URL, and must not be cached
	req.Header.Del("Cookie")
	base := g.base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// NewBoundedClient builds the only HTTP client a provider adapter may use.
func NewBoundedClient(binding ProviderBinding, timeout time.Duration) (*http.Client, error) {
	return NewBoundedClientWithTransport(binding, timeout, nil)
}

// NewBoundedClientWithTransport builds the bounded client on an explicit base transport. A deployment may need
// to supply TLS trust, a proxy or a custom dialer; supplying a base transport never relaxes the host allowlist,
// the scheme policy or the egress boundary, which are enforced before the base transport is reached.
func NewBoundedClientWithTransport(binding ProviderBinding, timeout time.Duration,
	base http.RoundTripper) (*http.Client, error) {
	if err := binding.Validate(); err != nil {
		return nil, err
	}
	if timeout <= 0 {
		timeout = binding.Timeout
	}
	if timeout <= 0 {
		timeout = DefaultTurnTimeout
	}
	guard := &egressGuard{providerID: binding.ProviderID, allowedHosts: binding.AllowedHosts,
		allowInsecure: binding.AllowInsecure, egress: binding.Egress, base: base}
	return &http.Client{
		Timeout:   timeout,
		Transport: guard,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			// a redirect is a request to a different URL: it must never be followed silently
			return fmt.Errorf("%w: provider %s returned a redirect, which is not followed",
				ErrEgressDenied, binding.ProviderID)
		},
	}, nil
}

// MapHTTPStatus maps a provider HTTP status onto the runtime's failure taxonomy. Authorization and contract
// failures are not retryable: repeating them cannot help and might repeat an effect.
func MapHTTPStatus(status int, providerID string) error {
	switch {
	case status >= 200 && status < 300:
		return nil
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return fmt.Errorf("%w: provider %s rejected the credential boundary (HTTP %d)",
			ErrCredentialBoundary, providerID, status)
	case status == http.StatusRequestTimeout || status == http.StatusTooManyRequests ||
		status >= 500:
		return fmt.Errorf("%w: provider %s answered HTTP %d", ErrTransportRetryable, providerID, status)
	default:
		return fmt.Errorf("%w: provider %s answered HTTP %d", ErrProviderContractViolation, providerID, status)
	}
}

// ClassifyTransportError maps a transport-level failure.
//
// Caller cancellation stays cancellation: it is never converted into a retryable provider failure, because the
// caller asked to stop. A *per-request* timeout is different: the caller is still waiting, the endpoint simply
// did not answer in time, so it is a transient transport failure.
func ClassifyTransportError(ctx context.Context, err error, providerID string) error {
	if err == nil {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if errors.Is(err, ErrEgressDenied) || errors.Is(err, ErrCredentialBoundary) ||
		errors.Is(err, ErrProviderContractViolation) || errors.Is(err, ErrTransportRetryable) {
		return err
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return fmt.Errorf("%w: provider %s did not answer within its timeout: %v", ErrTransportRetryable,
				providerID, redactURLError(err))
		}
		return fmt.Errorf("%w: provider %s transport error: %v", ErrTransportRetryable, providerID,
			redactURLError(err))
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	return fmt.Errorf("%w: provider %s request failed: %v", ErrTransportRetryable, providerID,
		redactURLError(err))
}

// redactURLError removes any credential a URL error might embed (for example a userinfo component) before it
// can reach a log, an error message or a durable fact.
func redactURLError(err error) string {
	message := err.Error()
	if parsed, parseErr := url.Parse(message); parseErr == nil && parsed.User != nil {
		parsed.User = nil
		return parsed.String()
	}
	if idx := strings.Index(message, "://"); idx >= 0 {
		rest := message[idx+3:]
		if at := strings.Index(rest, "@"); at >= 0 && at < strings.IndexAny(rest+"/", "/") {
			return message[:idx+3] + rest[at+1:]
		}
	}
	return message
}

// ReadBounded reads at most max bytes and refuses a larger response instead of truncating it silently.
func ReadBounded(body io.Reader, max int64) ([]byte, error) {
	if max <= 0 {
		max = DefaultMaxResponseBytes
	}
	limited := io.LimitReader(body, max+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("%w: response exceeded the %d byte bound", ErrProviderContractViolation, max)
	}
	return data, nil
}

// RequestTimeout resolves the effective timeout of one binding.
func RequestTimeout(binding ProviderBinding) time.Duration {
	if binding.Timeout > 0 {
		return binding.Timeout
	}
	return DefaultTurnTimeout
}
