package mcpinterop

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// DialPolicy is a privileged local configuration / test seam, exactly like the accepted #89 provider
// DialPolicy: it is NOT an untrusted provider-config field. A callback written by arbitrary code in the same
// process cannot be proven safe by this guard, and this package does not claim otherwise. Production leaves
// it empty and gets the zoned resolver/dialer below.
type DialPolicy struct {
	ResolveAddr func(ctx context.Context, host string) ([]netip.Addr, error)
	DialContext func(ctx context.Context, network, address string) (net.Conn, error)
}

// ErrExecutableNotFound: the stdio server executable does not resolve. Nothing was started, so this is a
// resolution failure (TOOL_NOT_FOUND), never a PASS and never an uncertain side effect.
var ErrExecutableNotFound = fmt.Errorf("mcpinterop: MCP stdio executable was not found")

// resolveStdioCommand resolves argv[0] *before* any process is started, so an unresolvable command is
// reported as NOT_FOUND instead of being launched optimistically.
func resolveStdioCommand(binding ServerBinding) (string, error) {
	if len(binding.Command) == 0 {
		return "", fmt.Errorf("%w: no command declared", ErrInvalidBinding)
	}
	resolved, err := exec.LookPath(binding.Command[0])
	if err != nil {
		return "", fmt.Errorf("%w: %s: %v", ErrExecutableNotFound, binding.Command[0], err)
	}
	if strings.TrimSpace(resolved) == "" {
		return "", fmt.Errorf("%w: %s resolved to an empty path", ErrExecutableNotFound, binding.Command[0])
	}
	return resolved, nil
}

// transportHooks observe what the guarded transport actually did. They exist so a test can assert an observed
// zero ("nothing was dialled, nothing was written") instead of assuming it.
type transportHooks struct {
	onDial    func(address string)
	onRequest func()
	// onRefusal records a boundary refusal the transport itself decided, so the refusal stays classifiable even
	// when the SDK client collapses the transport error into its own message.
	onRefusal func(kind, detail string)
}

// countingRoundTripper counts the HTTP requests actually written to the transport.
type countingRoundTripper struct {
	inner http.RoundTripper
	hooks transportHooks
}

func (c *countingRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	if c.hooks.onRequest != nil {
		c.hooks.onRequest()
	}
	return c.inner.RoundTrip(request)
}

// newGuardedHTTPClient builds the only HTTP client an MCP Streamable HTTP session may use.
//
// The rules are the accepted provider transport rules (R1/R2/R3), applied to the MCP endpoint:
//
//   - the transport is built fresh and known-safe: Proxy, Dial, DialTLS, DialTLSContext, TLSNextProto and the
//     proxy callbacks are explicitly nil, so HTTP and HTTPS both go through the single guarded DialContext;
//     an inherited dispatch path cannot be smuggled in through a base transport, because no base transport is
//     accepted at all;
//   - TLS server identity verification stays on (a declaration that disables it is refused);
//   - the request host and scheme are checked against the declaration before the credential is attached or
//     any body is written, and a redirect is refused rather than followed;
//   - for LOCAL_ONLY every resolved address is validated with the accepted zone vocabulary before connecting,
//     so a public resolution or a rebinding is refused with nothing sent.
func newGuardedHTTPClient(binding ServerBinding, credential provider.Secret,
	policy DialPolicy, hooks transportHooks) (*http.Client, error) {
	if binding.Transport != TransportStreamableHTTP {
		return nil, fmt.Errorf("%w: transport %s has no HTTP client", ErrInvalidBinding, binding.Transport)
	}
	parsed, err := url.Parse(binding.Endpoint)
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("%w: MCP endpoint %q is not a URL", ErrInvalidBinding, binding.Endpoint)
	}
	allowed, err := binding.allowedHosts()
	if err != nil {
		return nil, err
	}
	endpointHost := strings.ToLower(parsed.Hostname())
	plainHTTP := parsed.Scheme == "http"
	if !containsHost(allowed, endpointHost) {
		return nil, fmt.Errorf(
			"%w: MCP endpoint host %q is not in the declared host allowlist %v; the declaration and the "+
				"endpoint disagree", ErrEgressDenied, endpointHost, allowed)
	}
	// a plain-HTTP endpoint is loopback-checked under EVERY Egress class (R2-P0-2): the declared boundary does
	// not make an unencrypted credential safe to send to a private LAN or public address
	if err := requireHostAllowedByScheme(binding, plainHTTP, endpointHost); err != nil {
		return nil, err
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.Dial = nil
	transport.DialTLS = nil
	transport.DialTLSContext = nil
	transport.TLSNextProto = nil
	transport.OnProxyConnectResponse = nil
	transport.GetProxyConnectHeader = nil
	transport.ProxyConnectHeader = nil
	transport.MaxResponseHeaderBytes = int64(binding.maxEventBytes())
	transport.ResponseHeaderTimeout = binding.callTimeout()
	if binding.TLSClientConfig != nil {
		transport.TLSClientConfig = binding.TLSClientConfig.Clone()
	}
	if binding.Egress == provider.EgressLocalOnly {
		transport.TLSClientConfig = ensureTLSConfig(transport.TLSClientConfig)
	}

	resolver := policy.ResolveAddr
	if resolver == nil {
		resolver = resolveHostAddrs
	}
	dialer := policy.DialContext
	if dialer == nil {
		dialer = (&net.Dialer{Timeout: 10 * time.Second}).DialContext
	}
	deny := func(detail string) error {
		if hooks.onRefusal != nil {
			hooks.onRefusal("EGRESS", detail)
		}
		return fmt.Errorf("%w: %s", ErrEgressDenied, detail)
	}
	if requiresDialResolutionCheck(binding, plainHTTP) {
		// eager pre-flight: the zone is decided before any client is handed out, so a public resolution of a
		// local-looking name is refused without a single HTTP request being built. Plain HTTP requires genuine
		// loopback under every Egress class; LOCAL_ONLY additionally requires the local zone for HTTPS.
		preflight, err := addressesForDial(context.Background(), endpointHost, resolver)
		if err != nil {
			return nil, deny(fmt.Sprintf("MCP server %s cannot resolve %q: %v", binding.ServerID, endpointHost,
				err))
		}
		if len(preflight) == 0 {
			return nil, deny(fmt.Sprintf("MCP server %s resolved %q to no address", binding.ServerID,
				endpointHost))
		}
		for _, addr := range preflight {
			if err := checkDialZone(binding, plainHTTP, endpointHost, addr); err != nil {
				return nil, deny(err.Error())
			}
		}
	}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, deny(fmt.Sprintf("MCP server %s cannot parse the dial address %q: %v", binding.ServerID,
				address, err))
		}
		if !containsHost(allowed, strings.ToLower(host)) && binding.Egress == provider.EgressLocalOnly {
			return nil, deny(fmt.Sprintf("MCP server %s must not dial %q; the declared allowlist is %v",
				binding.ServerID, host, allowed))
		}
		addrs, err := addressesForDial(ctx, host, resolver)
		if err != nil {
			return nil, deny(fmt.Sprintf("MCP server %s cannot resolve %q: %v", binding.ServerID, host, err))
		}
		if len(addrs) == 0 {
			return nil, deny(fmt.Sprintf("MCP server %s resolved %q to no address", binding.ServerID, host))
		}
		if requiresDialResolutionCheck(binding, plainHTTP) {
			for _, addr := range addrs {
				if err := checkDialZone(binding, plainHTTP, host, addr); err != nil {
					return nil, deny(err.Error())
				}
			}
		}
		target := net.JoinHostPort(addrs[0].String(), port)
		if hooks.onDial != nil {
			hooks.onDial(target)
		}
		return dialer(ctx, network, target)
	}

	guard := &requestGuard{binding: binding, allowed: allowed, scheme: parsed.Scheme, plainHTTP: plainHTTP,
		inner: transport, deny: deny}
	if binding.Credential.Kind != provider.CredentialNone {
		if credential.Empty() {
			return nil, fmt.Errorf("%w: MCP server %s declares a %s credential but the reference resolved to "+
				"no value", ErrCredentialBoundary, binding.ServerID, binding.Credential.Kind)
		}
		guard.credential = credential
	}
	return &http.Client{
		Timeout:   binding.callTimeout(),
		Transport: &countingRoundTripper{inner: guard, hooks: hooks},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return fmt.Errorf("%w: MCP server %s returned a redirect, which is not followed", ErrEgressDenied,
				binding.ServerID)
		},
	}, nil
}

// requestGuard enforces the declared request boundary and attaches the credential only after it passes.
type requestGuard struct {
	binding    ServerBinding
	allowed    []string
	scheme     string
	plainHTTP  bool
	credential provider.Secret
	inner      http.RoundTripper
	deny       func(detail string) error
}

func (g *requestGuard) RoundTrip(request *http.Request) (*http.Response, error) {
	host := strings.ToLower(request.URL.Hostname())
	if !containsHost(g.allowed, host) {
		return nil, g.deny(fmt.Sprintf("MCP server %s must not send to host %q; the declared allowlist is %v",
			g.binding.ServerID, host, g.allowed))
	}
	if request.URL.Scheme != g.scheme && !(g.plainHTTP && request.URL.Scheme == "https") {
		return nil, g.deny(fmt.Sprintf("MCP server %s must not change the scheme (%s -> %s)", g.binding.ServerID,
			g.scheme, request.URL.Scheme))
	}
	// plain HTTP is loopback-checked at request time as well, under every Egress class (R2-P0-2)
	if err := requireHostAllowedByScheme(g.binding, g.plainHTTP, host); err != nil {
		return nil, g.deny(err.Error())
	}
	if !g.credential.Empty() {
		request.Header.Set("Authorization", "Bearer "+g.credential.Reveal())
	}
	return g.inner.RoundTrip(request)
}

func ensureTLSConfig(config *tls.Config) *tls.Config {
	if config == nil {
		return &tls.Config{MinVersion: tls.VersionTLS12}
	}
	clone := config.Clone()
	if clone.MinVersion == 0 {
		clone.MinVersion = tls.VersionTLS12
	}
	return clone
}

// checkDialZone decides whether one resolved address may be connected to. Plain HTTP is loopback-only
// (R1-P0-3): a private LAN address is local but not loopback, and the credential must never travel in clear
// text over it. HTTPS keeps the accepted LOCAL_ONLY zone rule.
func checkDialZone(binding ServerBinding, plainHTTP bool, host string, addr netip.Addr) error {
	if plainHTTP {
		if !addr.IsLoopback() {
			return fmt.Errorf(
				"%w: MCP server %s uses plain HTTP but %q resolves to %s, which is not loopback; plain HTTP is "+
					"accepted only for a genuine loopback endpoint (use https for a private-network server)",
				ErrEgressDenied, binding.ServerID, host, addr)
		}
		return nil
	}
	if zone := provider.AddressZone(addr); !provider.LocalZoneAllowed(zone) {
		return fmt.Errorf(
			"%w: MCP server %s declares LOCAL_ONLY but %q resolves to %s (%s); nothing was sent",
			ErrEgressDenied, binding.ServerID, host, addr, zone)
	}
	return nil
}

// requiresDialResolutionCheck reports whether the resolved addresses must be validated before connecting.
// Plain HTTP always requires it (loopback-only, every Egress class, R2-P0-2); HTTPS requires it only for
// LOCAL_ONLY, whose zone promise is the accepted private/loopback rule.
func requiresDialResolutionCheck(binding ServerBinding, plainHTTP bool) bool {
	return plainHTTP || binding.Egress == provider.EgressLocalOnly
}

// requireHostAllowedByScheme validates the endpoint host against the scheme's own rule: plain HTTP must be a
// loopback literal or a localhost-style name under every Egress class, and HTTPS under LOCAL_ONLY must be a
// local-zone literal or a localhost-style name, whose resolution is re-checked at dial time.
func requireHostAllowedByScheme(binding ServerBinding, plainHTTP bool, host string) error {
	if plainHTTP || binding.Egress == provider.EgressLocalOnly {
		return requireLocalHost(host, plainHTTP)
	}
	return nil
}

// requireLocalHost checks the request host before anything is written. Plain HTTP requires a loopback literal
// or a localhost-style name whose resolution is then re-checked at dial time; HTTPS keeps the local zone rule.
func requireLocalHost(host string, plainHTTP bool) error {
	if plainHTTP {
		if isLoopbackLiteral(host) || isLocalhostName(host) {
			return nil
		}
		return fmt.Errorf(
			"%w: plain HTTP is refused for host %q; only a loopback literal or an exactly delimited localhost "+
				"name is accepted", ErrEgressDenied, host)
	}
	if loopbackHost(host) {
		return nil
	}
	if addr, ok := provider.ParseAddressLiteral(host); ok {
		if provider.LocalZoneAllowed(provider.AddressZone(addr)) {
			return nil
		}
		return fmt.Errorf("%w: MCP endpoint host %q is outside the local zone", ErrEgressDenied, host)
	}
	return fmt.Errorf(
		"%w: MCP endpoint host %q is not a local literal or an exactly delimited localhost name; a name-shape "+
			"cannot establish a local zone, so it is refused instead of resolved on trust", ErrEgressDenied, host)
}

func containsHost(allowed []string, host string) bool {
	for _, candidate := range allowed {
		if candidate == host {
			return true
		}
	}
	return false
}

// addressesForDial returns the addresses a host would be dialled as. A literal is never resolved, so a
// literal cannot be redirected by DNS.
func addressesForDial(ctx context.Context, host string,
	resolver func(context.Context, string) ([]netip.Addr, error)) ([]netip.Addr, error) {
	if addr, ok := provider.ParseAddressLiteral(host); ok {
		return []netip.Addr{addr}, nil
	}
	return resolver(ctx, host)
}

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

// readBoundedBody reads at most max bytes and reports whether the body was longer. A truncated payload is
// never silently treated as a complete result.
func readBoundedBody(body interface{ Read([]byte) (int, error) }, max int) ([]byte, bool, error) {
	data, err := provider.ReadBounded(body, int64(max))
	if err != nil {
		return nil, false, err
	}
	// ReadBounded returns at most max bytes; one extra read distinguishes "exactly max" from "longer".
	buffer := make([]byte, 1)
	read, readErr := body.Read(buffer)
	if read > 0 {
		return data, true, nil
	}
	if readErr != nil && readErr.Error() != "EOF" {
		return data, false, nil
	}
	return data, false, nil
}
