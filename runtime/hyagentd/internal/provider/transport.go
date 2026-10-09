package provider

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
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

// DialPolicy supplies the dependency-injection seams for outbound connections. It never relaxes a rule: the
// destination-zone rule for LOCAL_ONLY is always applied, and these fields only let a deployment supply its own
// resolver/dialer (and a test reproduce a public resolution or a rebinding deterministically).
type DialPolicy struct {
	// ResolveAddr resolves a hostname to the addresses that would be dialled. It defaults to the system
	// resolver. Every returned address must satisfy the binding's zone rule.
	ResolveAddr func(ctx context.Context, host string) ([]netip.Addr, error)
	// DialContext performs the actual connection. It is only reached after the destination address passed the
	// zone rule, so a forbidden destination is never dialled at all.
	DialContext func(ctx context.Context, network, address string) (net.Conn, error)
}

// egressGuard is the single place where a provider request may leave the process. It enforces the binding's
// closed host allowlist, the scheme policy and — for LOCAL_ONLY — the destination address zone for every
// adapter, including the official SDK, and refuses redirects so a response cannot move the request to a host
// the binding never authorised.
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
	if g.egress == EgressLocalOnly {
		// the same shared zone rule the binding was validated with; the actual address is additionally checked
		// at dial time, so a declaration and a connection can never disagree (R2-P0-1)
		if zone := DestinationZone(req.URL.Hostname()); !LocalZoneAllowed(zone) {
			return nil, fmt.Errorf("%w: provider %s declares LOCAL_ONLY but would call %q (%s)",
				ErrEgressDenied, g.providerID, req.URL.Hostname(), zone)
		}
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
	return NewBoundedClientWithTransport(binding, timeout, nil, DialPolicy{})
}

// NewBoundedClientWithTransport builds the bounded client on an explicit base transport. A deployment may need
// to supply TLS trust, a proxy or a custom dialer; supplying a base transport never relaxes the host allowlist,
// the scheme policy or the egress boundary, which are enforced before the base transport is reached.
//
// For LOCAL_ONLY the destination address zone cannot be enforced through an opaque transport or through a
// proxy, because those decide the real destination themselves. Such a configuration is refused rather than
// accepted as "probably local" (R2-P0-1).
func NewBoundedClientWithTransport(binding ProviderBinding, timeout time.Duration,
	base http.RoundTripper, policy DialPolicy) (*http.Client, error) {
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
		allowInsecure: binding.AllowInsecure, egress: binding.Egress}
	if binding.Egress == EgressLocalOnly {
		zoned, err := zonedLocalTransport(binding, base, policy)
		if err != nil {
			return nil, err
		}
		guard.base = zoned
	} else {
		guard.base = base
	}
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

// zonedLocalTransport builds the transport used for a LOCAL_ONLY binding: a real HTTP transport whose dialer
// resolves the destination and refuses any address that is not loopback/private *before* connecting, with
// proxies disabled because a proxy would choose the destination itself.
//
// The transport is built **fresh and known-safe** rather than inherited. Cloning a caller-supplied
// *http.Transport and replacing only DialContext is not sufficient: Go documents that when DialTLSContext is
// set, Dial/DialContext are not used for HTTPS requests, and the deprecated DialTLS can override the standard
// path as well (R3-P0-1). A custom TLSNextProto handler can likewise dispatch independently. Therefore:
//
//   - inherited dispatch hooks are never copied; a supplied transport that carries one is refused outright,
//     because silently ignoring it would misrepresent what the caller configured;
//   - the only inherited configuration that is copied is destination-neutral: TLS trust/handshake parameters
//     and connection limits, and a TLS configuration that disables server identity verification is refused;
//   - Proxy, DialTLSContext, DialTLS, TLSNextProto, Dial and the proxy callbacks are explicitly nil, so HTTP
//     and HTTPS both go through the guarded DialContext and there is no second dispatch path (R3-P0-1).
func zonedLocalTransport(binding ProviderBinding, base http.RoundTripper,
	policy DialPolicy) (*http.Transport, error) {
	source, ok := base.(*http.Transport)
	if base != nil && !ok {
		return nil, fmt.Errorf(
			"%w: provider %s declares LOCAL_ONLY, and the destination address zone cannot be established "+
				"through an opaque transport; supply an *http.Transport whose dialer can be guarded, or use a "+
				"weaker declared egress boundary", ErrEgressDenied, binding.ProviderID)
	}
	if source != nil {
		if err := refuseUnsafeLocalTransportHooks(binding, source); err != nil {
			return nil, err
		}
	}
	// start from the standard transport's sane limits, then drop every dispatch hook it carries
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.Dial = nil
	transport.DialTLS = nil
	transport.DialTLSContext = nil
	transport.TLSNextProto = nil
	transport.OnProxyConnectResponse = nil
	transport.GetProxyConnectHeader = nil
	transport.ProxyConnectHeader = nil

	if source != nil {
		// explicitly permitted, destination-neutral configuration only
		if source.TLSClientConfig != nil {
			transport.TLSClientConfig = source.TLSClientConfig.Clone()
		}
		if source.TLSHandshakeTimeout != 0 {
			transport.TLSHandshakeTimeout = source.TLSHandshakeTimeout
		}
		if source.ExpectContinueTimeout != 0 {
			transport.ExpectContinueTimeout = source.ExpectContinueTimeout
		}
		if source.ResponseHeaderTimeout != 0 {
			transport.ResponseHeaderTimeout = source.ResponseHeaderTimeout
		}
		if source.IdleConnTimeout != 0 {
			transport.IdleConnTimeout = source.IdleConnTimeout
		}
		if source.MaxIdleConns != 0 {
			transport.MaxIdleConns = source.MaxIdleConns
		}
		if source.MaxIdleConnsPerHost != 0 {
			transport.MaxIdleConnsPerHost = source.MaxIdleConnsPerHost
		}
		if source.MaxConnsPerHost != 0 {
			transport.MaxConnsPerHost = source.MaxConnsPerHost
		}
		if source.WriteBufferSize != 0 {
			transport.WriteBufferSize = source.WriteBufferSize
		}
		if source.ReadBufferSize != 0 {
			transport.ReadBufferSize = source.ReadBufferSize
		}
		transport.ForceAttemptHTTP2 = source.ForceAttemptHTTP2
		transport.DisableCompression = source.DisableCompression
		transport.DisableKeepAlives = source.DisableKeepAlives
	}
	dialer := policy.DialContext
	if dialer == nil {
		dialer = (&net.Dialer{Timeout: 10 * time.Second}).DialContext
	}
	resolver := policy.ResolveAddr
	if resolver == nil {
		resolver = resolveHostAddrs
	}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, fmt.Errorf("%w: provider %s cannot parse the dial address %q: %v", ErrEgressDenied,
				binding.ProviderID, address, err)
		}
		addrs, err := addressesForDial(ctx, host, resolver)
		if err != nil {
			return nil, fmt.Errorf("%w: provider %s cannot resolve the local destination %q: %v",
				ErrEgressDenied, binding.ProviderID, host, err)
		}
		for _, addr := range addrs {
			// a literal is already decided; a name must resolve inside the local zone on every address it
			// returns, so a rebinding to a public address is refused instead of dialled
			if zone := AddressZone(addr); !LocalZoneAllowed(zone) {
				return nil, fmt.Errorf(
					"%w: provider %s declares LOCAL_ONLY but the destination %q resolves to %s (%s); nothing was "+
						"sent", ErrEgressDenied, binding.ProviderID, host, addr, zone)
			}
		}
		if len(addrs) == 0 {
			return nil, fmt.Errorf("%w: provider %s resolved %q to no address", ErrEgressDenied,
				binding.ProviderID, host)
		}
		return dialer(ctx, network, net.JoinHostPort(addrs[0].String(), port))
	}
	return transport, nil
}

// refuseUnsafeLocalTransportHooks fails closed on any caller-supplied transport configuration that could
// dispatch a connection without passing the zoned dialer, or that removes the identity verification of the
// local endpoint. Refusing is deliberate: copying such a transport while ignoring the configuration would
// silently misrepresent what the caller asked for (R3-P0-1).
func refuseUnsafeLocalTransportHooks(binding ProviderBinding, source *http.Transport) error {
	switch {
	case source.DialTLSContext != nil:
		return fmt.Errorf(
			"%w: provider %s declares LOCAL_ONLY and the supplied transport sets DialTLSContext, which Go uses "+
				"for HTTPS requests *instead of* DialContext; the destination address zone could not be "+
				"established, so the configuration is refused", ErrEgressDenied, binding.ProviderID)
	case source.DialTLS != nil:
		return fmt.Errorf(
			"%w: provider %s declares LOCAL_ONLY and the supplied transport sets the deprecated DialTLS, which "+
				"can override the standard dialing path; the configuration is refused", ErrEgressDenied,
			binding.ProviderID)
	case len(source.TLSNextProto) > 0:
		return fmt.Errorf(
			"%w: provider %s declares LOCAL_ONLY and the supplied transport registers custom TLSNextProto "+
				"protocol handlers, which can dispatch independently of the guarded dialer; the configuration is "+
				"refused", ErrEgressDenied, binding.ProviderID)
	case source.Proxy != nil:
		return fmt.Errorf(
			"%w: provider %s declares LOCAL_ONLY and the supplied transport configures a proxy, which decides "+
				"the real destination itself; the configuration is refused", ErrEgressDenied, binding.ProviderID)
	case source.TLSClientConfig != nil && source.TLSClientConfig.InsecureSkipVerify:
		return fmt.Errorf(
			"%w: provider %s declares LOCAL_ONLY and the supplied transport disables TLS server identity "+
				"verification; a local boundary must not lose endpoint authentication, so the configuration is "+
				"refused", ErrEgressDenied, binding.ProviderID)
	}
	return nil
}

// addressesForDial returns the addresses a host would be dialled as. A literal is never resolved, so a literal
// can never be redirected by DNS.
func addressesForDial(ctx context.Context, host string, resolver func(context.Context, string) ([]netip.Addr, error)) ([]netip.Addr, error) {
	if addr, ok := ParseAddressLiteral(host); ok {
		return []netip.Addr{addr}, nil
	}
	return resolver(ctx, host)
}

// resolveHostAddrs is the default resolver: the system resolver, with no caching that could hide a rebinding.
func resolveHostAddrs(ctx context.Context, host string) ([]netip.Addr, error) {
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	out := make([]netip.Addr, 0, len(addrs))
	for _, addr := range addrs {
		out = append(out, addr.Unmap())
	}
	return out, nil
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
