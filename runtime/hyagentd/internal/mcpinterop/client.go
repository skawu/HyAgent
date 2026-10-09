package mcpinterop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// protocolStatelessVersion is the 2026-07-28 revision, whose Streamable HTTP model is stateless: no
// initialize handshake and per-request _meta. The official SDK keeps the constant unexported, so the value is
// restated here from the accepted packet and the SDK's own documentation; a negotiated version is always
// reported as observed and never assumed.
const protocolStatelessVersion = "2026-07-28"

// clientName/clientVersion identify HyAgent truthfully to an MCP server.
const (
	clientName    = "hyagent-native-loop"
	clientVersion = "0.1.0"
)

// Client is one MCP session over the official modelcontextprotocol/go-sdk client. It is a consumer of the
// accepted governance runtimes: it never authorizes, never writes Acceptance and never closes a Work.
type Client struct {
	binding    ServerBinding
	admissions []ToolAdmission
	resolver   provider.CredentialResolver
	policy     DialPolicy

	mu         sync.Mutex
	sdkSession *mcp.ClientSession
	discovery  Discovery
	connected  bool
	closed     bool
	child      *exec.Cmd
	// requests counts the HTTP requests actually written to the transport, which is how "nothing was sent"
	// is observed rather than assumed. It stays 0 for stdio, where the child's own stream is the transport.
	requests int
	dials    []string
	// refusals records boundary refusals the transport decided itself, so the refusal stays classifiable even
	// when the SDK client reports it only as its own error text.
	refusals []string
}

// Refusals returns the boundary refusals this client observed, in order.
func (c *Client) Refusals() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string{}, c.refusals...)
}

// refusalError returns the classified boundary error for the first recorded refusal, if any.
func (c *Client) refusalError() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.refusals) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrEgressDenied, c.refusals[0])
}

// Connect opens the MCP session: it resolves the transport, connects through the official SDK, performs
// discovery and derives the truthful protocol/identity record. It never reports a session as usable before
// discovery completed.
func Connect(ctx context.Context, binding ServerBinding, admissions []ToolAdmission,
	resolver provider.CredentialResolver, policy DialPolicy) (*Client, error) {
	if err := binding.Validate(); err != nil {
		return nil, err
	}
	if err := binding.ValidateAdmissions(admissions); err != nil {
		return nil, err
	}
	// R1-P0-1: the ownership gate is enforced here, before any transport exists, so an ungrounded HyAgent
	// ownership claim can never start a stdio child process or open a socket. ServerBinding.Validate already
	// refuses the claim; this call keeps the boundary explicit at the connection entry point as well.
	if err := (Discovery{ServerID: binding.ServerID, Ownership: binding.Owners}).OwnershipStaysExternal(); err != nil {
		return nil, err
	}
	client := &Client{binding: binding, admissions: append([]ToolAdmission{}, admissions...), resolver: resolver,
		policy: policy}

	var transport mcp.Transport
	switch binding.Transport {
	case TransportStdio:
		resolved, err := resolveStdioCommand(binding)
		if err != nil {
			return nil, err
		}
		client.discovery.ResolvedExe = resolved
		command := exec.CommandContext(ctx, resolved, binding.Command[1:]...)
		// a bounded termination keeps a hung child from blocking a close forever
		transport = &mcp.CommandTransport{Command: command, TerminateDuration: 5 * time.Second}
		client.child = command
	case TransportStreamableHTTP:
		var credential provider.Secret
		if binding.Credential.Kind != provider.CredentialNone {
			if resolver == nil {
				return nil, fmt.Errorf("%w: MCP server %s declares a credential but no resolver is configured",
					ErrCredentialBoundary, binding.ServerID)
			}
			resolved, err := resolver.Resolve(ctx, binding.Credential)
			if err != nil {
				return nil, fmt.Errorf("%w: MCP server %s cannot resolve its credential reference: %v",
					ErrCredentialBoundary, binding.ServerID, Redact(err.Error()))
			}
			credential = resolved
		}
		guarded, err := newGuardedHTTPClient(binding, credential, policy, transportHooks{
			onDial: func(address string) {
				client.mu.Lock()
				client.dials = append(client.dials, address)
				client.mu.Unlock()
			},
			onRequest: func() {
				client.mu.Lock()
				client.requests++
				client.mu.Unlock()
			},
			onRefusal: func(kind, detail string) {
				client.mu.Lock()
				client.refusals = append(client.refusals, kind+": "+detail)
				client.mu.Unlock()
			},
		})
		if err != nil {
			return nil, err
		}
		transport = &mcp.StreamableClientTransport{Endpoint: binding.Endpoint, HTTPClient: guarded,
			MaxEventSize: binding.maxEventBytes()}
	}

	sdk := mcp.NewClient(&mcp.Implementation{Name: clientName, Version: clientVersion}, nil)
	session, err := sdk.Connect(ctx, transport, nil)
	if err != nil {
		client.stopChild()
		// a boundary refusal the transport decided itself takes precedence over the SDK's own error text
		if refusal := client.refusalError(); refusal != nil {
			return nil, fmt.Errorf("%w (underlying transport error: %s)", refusal,
				classifyConnectError(err))
		}
		return nil, fmt.Errorf("%w: MCP server %s did not connect over %s: %v", ErrTransport, binding.ServerID,
			binding.Transport, classifyConnectError(err))
	}
	client.mu.Lock()
	client.sdkSession = session
	client.connected = true
	client.mu.Unlock()

	if err := client.discover(ctx); err != nil {
		_ = client.Close()
		return nil, err
	}
	return client, nil
}

// discover records the negotiated version, the observed server identity, capabilities and the tool listing.
func (c *Client) discover(ctx context.Context) error {
	session, err := c.session()
	if err != nil {
		return err
	}
	callCtx, cancel := context.WithTimeout(ctx, c.binding.callTimeout())
	defer cancel()

	initialized := session.InitializeResult()
	if initialized == nil {
		return fmt.Errorf("%w: MCP server %s reported no negotiation result", ErrProtocol, c.binding.ServerID)
	}
	discovery := Discovery{
		ServerID:          c.binding.ServerID,
		DeclaredName:      c.binding.DeclaredServerName,
		DeclaredVersion:   c.binding.DeclaredServerVersion,
		Transport:         c.binding.Transport,
		NegotiatedVersion: initialized.ProtocolVersion,
		ExpectedProtocol:  c.binding.ExpectProtocol,
		ObservedAt:        time.Now().UTC(),
		Ownership:         append([]provider.OwnerFact{}, c.binding.Owners...),
		ResolvedExe:       c.discovery.ResolvedExe,
		CallCounts:        map[string]int{"server/discover": 0, "tools/list": 0, "tools/call": 0},
	}
	if initialized.ServerInfo != nil {
		discovery.ObservedName = initialized.ServerInfo.Name
		discovery.ObservedVersion = initialized.ServerInfo.Version
	}
	if discovery.NegotiatedVersion == protocolStatelessVersion {
		discovery.ProtocolModel = ProtocolStateless
		// in the stateless model the server/discover exchange has already happened during Connect
		discovery.CallCounts["server/discover"] = 1
	} else {
		discovery.ProtocolModel = ProtocolLegacy
	}
	if discovery.ExpectedProtocol != "" && discovery.ExpectedProtocol != discovery.ProtocolModel {
		discovery.ProtocolMismatch = true
	}
	if (discovery.DeclaredName != "" && discovery.DeclaredName != discovery.ObservedName) ||
		(discovery.DeclaredVersion != "" && discovery.DeclaredVersion != discovery.ObservedVersion) {
		discovery.IdentityMismatch = true
	}
	if capabilities := initialized.Capabilities; capabilities != nil {
		if capabilities.Tools != nil {
			discovery.Capabilities = append(discovery.Capabilities, "tools")
		}
		if capabilities.Resources != nil {
			discovery.Capabilities = append(discovery.Capabilities, "resources")
		}
		if capabilities.Prompts != nil {
			discovery.Capabilities = append(discovery.Capabilities, "prompts")
		}
		// roots/sampling/logging are deprecated as of 2026-07-28 and are NOT core dependencies; they are
		// recorded as reported, never required
		if capabilities.Logging != nil {
			discovery.Capabilities = append(discovery.Capabilities, "logging(deprecated)")
		}
	}
	if initialized.Instructions != "" {
		discovery.Capabilities = append(discovery.Capabilities, "instructions")
	}
	// explicit params (rather than nil) keep the request shape well formed on every transport
	listing, err := session.ListTools(callCtx, &mcp.ListToolsParams{})
	if err != nil {
		return fmt.Errorf("%w: MCP server %s tool listing failed: %v", ErrProtocol, c.binding.ServerID,
			Redact(err.Error()))
	}
	discovery.CallCounts["tools/list"] = 1
	for _, tool := range listing.Tools {
		observed := ObservedTool{Name: tool.Name, Title: tool.Title,
			Description: Redact(tool.Description)}
		if tool.Annotations != nil {
			readOnly := tool.Annotations.ReadOnlyHint
			observed.ReadOnlyHint = &readOnly
			if tool.Annotations.DestructiveHint != nil {
				destructive := *tool.Annotations.DestructiveHint
				observed.DestructiveHint = &destructive
			}
			observed.IdempotentHint = tool.Annotations.IdempotentHint
		}
		if tool.InputSchema != nil {
			raw, err := json.Marshal(tool.InputSchema)
			if err != nil {
				return fmt.Errorf("%w: MCP server %s declared an unencodable schema for %s", ErrProtocol,
					c.binding.ServerID, tool.Name)
			}
			if len(raw) > MaxSchemaBytes {
				raw = raw[:MaxSchemaBytes]
				observed.SchemaTruncated = true
			}
			observed.InputSchema = raw
		}
		discovery.Tools = append(discovery.Tools, observed)
	}
	// the remote session identity is recorded for diagnostics only; it is never Goal/Work/Execution identity
	discovery.SessionID = Redact(session.ID())
	if c.child != nil && c.child.Process != nil {
		discovery.ProcessID = c.child.Process.Pid
	}
	// R1-P0-1: an ownership claim that arrives over the wire is refused here as well, not merely recorded
	if err := discovery.OwnershipStaysExternal(); err != nil {
		return err
	}
	c.mu.Lock()
	c.discovery = discovery
	c.mu.Unlock()
	return nil
}

// session returns the live SDK session, or a lifecycle error. It is deliberately unexported: handing out the
// raw *mcp.ClientSession would expose a general CallTool capability for any listed remote tool, which is
// broader than the locally admitted tool specifications (R1-P0-2).
func (c *Client) session() (*mcp.ClientSession, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, fmt.Errorf("%w: MCP server %s session is closed", ErrLifecycle, c.binding.ServerID)
	}
	if !c.connected || c.sdkSession == nil {
		return nil, fmt.Errorf("%w: MCP server %s has no session", ErrLifecycle, c.binding.ServerID)
	}
	return c.sdkSession, nil
}

// Discovery returns the truthful record of the last successful discovery.
func (c *Client) Discovery() Discovery {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.discovery
}

// RequestCount reports how many HTTP requests this client actually wrote, so a zero-call claim is observed.
func (c *Client) RequestCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.requests
}

// Dials reports the addresses this client actually dialled (HTTP only).
func (c *Client) Dials() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string{}, c.dials...)
}

// AdmissionFor returns the local admission record for a tool id.
func (c *Client) AdmissionFor(toolID string) (ToolAdmission, bool) {
	for _, admission := range c.admissions {
		if admission.ToolID == toolID {
			return admission, true
		}
	}
	return ToolAdmission{}, false
}

// ObservedTool reports the remote declaration for one admitted tool.
func (c *Client) ObservedTool(mcpToolName string) (ObservedTool, bool) {
	for _, tool := range c.discovery.Tools {
		if tool.Name == mcpToolName {
			return tool, true
		}
	}
	return ObservedTool{}, false
}

// Close releases the session and the child process. It reports the child exit, so cleanup is observable.
func (c *Client) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.connected = false
	session := c.sdkSession
	c.sdkSession = nil
	c.mu.Unlock()

	var sessionErr error
	if session != nil {
		sessionErr = session.Close()
	}
	c.stopChild()
	if sessionErr != nil {
		return fmt.Errorf("%w: MCP server %s session close failed: %v", ErrLifecycle, c.binding.ServerID,
			Redact(sessionErr.Error()))
	}
	return nil
}

// ChildExited reports whether the stdio child process has been reaped (always false for HTTP).
func (c *Client) ChildExited() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.child != nil && c.child.ProcessState != nil
}

func (c *Client) stopChild() {
	if c.child == nil || c.child.Process == nil {
		return
	}
	_ = c.child.Process.Kill()
	_ = c.child.Wait()
}

// CallReadOnly performs at most one real remote CallTool for an admitted READ-ONLY tool. It is the public
// direct-call surface, and it deliberately has no mutating form: a mutating MCP tool is dispatched only by the
// admitted agent loop path, which proves the current verified invocation through MutationAuthorization
// (R1-P0-2). There is no caller-supplied authority string, token or IAM in this module.
//
// Order matters and is the security property: admission is checked locally first, so an unknown,
// discovered-only or unadmitted tool produces ZERO remote calls. A cancelled context is refused before
// dispatch, which is the only case that can prove nothing was sent.
func (c *Client) CallReadOnly(ctx context.Context, toolID string, args map[string]any) (CallOutcome, error) {
	if admission, known := c.AdmissionFor(toolID); known && admission.Admitted &&
		admission.Capability == agentloop.CapabilityMutation {
		return CallOutcome{Refusal: RefusalPolicy}, fmt.Errorf(
			"%w: MCP tool %s is admitted as %s; only the admitted agent loop path may dispatch it",
			ErrMutationRequiresLoop, toolID, admission.Capability)
	}
	return c.dispatch(ctx, toolID, args, false)
}

// dispatch is the single internal call path. loopAuthorized is true only when the caller already proved this
// exact invocation against the accepted loop's durable admission; every public surface passes false, so a
// mutation cannot be dispatched through them.
func (c *Client) dispatch(ctx context.Context, toolID string, args map[string]any,
	loopAuthorized bool) (CallOutcome, error) {
	outcome := CallOutcome{}
	admission, known := c.AdmissionFor(toolID)
	if !known {
		// no local admission record exists: the tool identity itself is unresolved in this runtime
		outcome.Refusal = RefusalToolIdentity
		return outcome, fmt.Errorf("%w: MCP tool %s has no admission record on MCP server %s (no remote call "+
			"was made)", ErrNotAdmitted, toolID, c.binding.ServerID)
	}
	if !admission.Admitted {
		// discovered but not admitted: the identity is resolved, the dispatch was refused by policy
		outcome.Refusal = RefusalPolicy
		return outcome, fmt.Errorf("%w: MCP tool %s is discovered but not admitted for MCP server %s (no "+
			"remote call was made)", ErrNotAdmitted, toolID, c.binding.ServerID)
	}
	if admission.Capability == agentloop.CapabilityMutation && !loopAuthorized {
		outcome.Refusal = RefusalPolicy
		return outcome, fmt.Errorf("%w: MCP tool %s is a mutating tool and this call path carries no verified "+
			"loop admission for it (no remote call was made)", ErrMutationRequiresLoop, toolID)
	}
	session, err := c.session()
	if err != nil {
		outcome.Refusal = RefusalPolicy
		return outcome, err
	}
	if _, ok := c.ObservedTool(admission.MCPToolName); !ok {
		// the remote tool identity is genuinely unresolved: it is not in the server's listing
		outcome.Refusal = RefusalToolIdentity
		return outcome, fmt.Errorf("%w: admitted MCP tool %s (%s) is not present in the listing of %s (no "+
			"remote call was made)", ErrToolNotFound, toolID, admission.MCPToolName, c.binding.ServerID)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		// nothing was dispatched: this is provably no side effect
		outcome.Refusal = RefusalPolicy
		return outcome, fmt.Errorf("%w: MCP tool %s was refused before dispatch: %v", ErrLifecycle, toolID,
			ctxErr)
	}

	callCtx, cancel := context.WithTimeout(ctx, c.binding.callTimeout())
	defer cancel()
	started := time.Now()
	before := c.RequestCount()
	result, callErr := session.CallTool(callCtx, &mcp.CallToolParams{Name: admission.MCPToolName,
		Arguments: args})
	outcome.DurationMillis = time.Since(started).Milliseconds()
	sentAfterWard := c.RequestCount() - before
	outcome.RemoteToolCalls = sentAfterWard
	if sentAfterWard > 0 {
		c.mu.Lock()
		c.discovery.CallCounts["tools/call"]++
		c.mu.Unlock()
	}

	if callErr != nil {
		// was the request really sent? an observed request proves it; for stdio the child stream cannot be
		// observed from here, so a started call that failed is treated as ambiguous, which is the fail-closed
		// reading and keeps the accepted non-replay fence in force.
		sent := sentAfterWard > 0 || c.binding.Transport == TransportStdio
		outcome.Sent = sent
		outcome.Started = sent
		outcome.Ambiguous = sent
		if !sent {
			outcome.Error = fmt.Errorf("%w: MCP tool %s failed before dispatch: %v", ErrTransport, toolID,
				Redact(callErr.Error()))
			return outcome, outcome.Error
		}
		outcome.Error = fmt.Errorf("%w: MCP tool %s was started but its outcome is not classifiable: %v",
			ErrTransport, toolID, Redact(callErr.Error()))
		return outcome, outcome.Error
	}
	outcome.Sent = true
	outcome.Started = true
	if result == nil {
		outcome.Ambiguous = true
		outcome.Error = fmt.Errorf("%w: MCP tool %s returned no result", ErrProtocol, toolID)
		return outcome, outcome.Error
	}
	content, truncated := c.boundContent(result)
	outcome.Content = content
	outcome.Truncated = truncated
	outcome.RemoteError = result.IsError
	if truncated {
		outcome.Error = fmt.Errorf("%w: MCP tool %s returned a result larger than the %d byte bound", ErrBounds,
			toolID, c.binding.maxResponseBytes())
		return outcome, outcome.Error
	}
	return outcome, nil
}

// boundContent extracts the textual content of a result within the declared bound.
func (c *Client) boundContent(result *mcp.CallToolResult) (string, bool) {
	var builder strings.Builder
	max := c.binding.maxResponseBytes()
	for _, content := range result.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			builder.WriteString(text.Text)
		}
		if builder.Len() > max {
			return builder.String()[:max], true
		}
	}
	if result.StructuredContent != nil {
		raw, err := json.Marshal(result.StructuredContent)
		if err == nil && builder.Len()+len(raw) > max {
			remaining := max - builder.Len()
			if remaining < 0 {
				remaining = 0
			}
			builder.WriteString(string(raw[:remaining]))
			return builder.String(), true
		}
		if err == nil {
			builder.Write(raw)
		}
	}
	return builder.String(), false
}

func classifyConnectError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return "the connect deadline or cancellation was reached"
	}
	return Redact(err.Error())
}
