package mcpinterop

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// Environment variables the child MCP server reads. The child is this test binary re-executed, which is a
// genuine second process: its pid, its journal and its exit are observed rather than assumed.
// childStartedMarker is the journal entry a stdio child writes when it starts.
const childStartedMarker = "__child_started"

const (
	childEnvVar     = "MCP90_CHILD"
	journalEnvVar   = "MCP90_JOURNAL"
	notePathEnvVar  = "MCP90_NOTE_PATH"
	childTokenEnvV  = "MCP90_TOKEN"
	childExpectEnvV = "MCP90_EXPECT_TOKEN"
)

func TestMain(main *testing.M) {
	if os.Getenv(childEnvVar) != "" {
		os.Exit(runChildServer())
	}
	os.Exit(main.Run())
}

// journalPath returns the per-test journal the tool handlers append to. The path travels to the child through
// the parent environment, so a test can observe what the *server process* really received.
func journalPath(t *testing.T) string {
	t.Helper()
	return t.TempDir() + string(os.PathSeparator) + "mcp-calls.jsonl"
}

type recordedCall struct {
	Tool      string `json:"tool"`
	PID       int    `json:"pid"`
	Method    string `json:"method,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

func appendCall(path string, call recordedCall) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = file.Close() }()
	raw, err := json.Marshal(call)
	if err != nil {
		return
	}
	_, _ = file.Write(append(raw, '\n'))
}

// readCalls reads the journal. A missing journal means no call was ever served, which is a meaningful
// observation (zero calls), not an error.
func readCalls(path string) []recordedCall {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	calls := []recordedCall{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var call recordedCall
		if err := json.Unmarshal([]byte(line), &call); err == nil {
			calls = append(calls, call)
		}
	}
	return calls
}

func countCalls(path, tool string) int {
	count := 0
	for _, call := range readCalls(path) {
		if call.Tool == tool {
			count++
		}
	}
	return count
}

// newServer builds the MCP server the child process and the HTTP fixture both serve.
func newServer(name string, journalPath, notePath string, versions []string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: name, Version: "1.4.2"},
		&mcp.ServerOptions{Capabilities: &mcp.ServerCapabilities{},
			Instructions:              "fixture MCP server for TP-06",
			SupportedProtocolVersions: versions})
	server.AddTool(&mcp.Tool{Name: "echo", Title: "Echo", Description: "returns the text it was given",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true}},
		func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			appendCall(journalPath, recordedCall{Tool: "echo", PID: os.Getpid(),
				Arguments: string(req.Params.Arguments)})
			return &mcp.CallToolResult{Content: []mcp.Content{
				&mcp.TextContent{Text: `{"echo_ok":true,"pid":` + fmt.Sprint(os.Getpid()) + `}`}}}, nil
		})
	server.AddTool(&mcp.Tool{Name: "write_note", Title: "Write note", Description: "appends a note to a file",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: ptr(false)}},
		func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			arguments := map[string]any{}
			_ = json.Unmarshal(req.Params.Arguments, &arguments)
			text, _ := arguments["text"].(string)
			appendCall(journalPath, recordedCall{Tool: "write_note", PID: os.Getpid(), Arguments: text})
			file, err := os.OpenFile(notePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			if err != nil {
				return nil, err
			}
			defer func() { _ = file.Close() }()
			if _, err := file.WriteString(text + "\n"); err != nil {
				return nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{
				&mcp.TextContent{Text: `{"note_appended":true}`}}}, nil
		})
	server.AddTool(&mcp.Tool{Name: "read_declared_readonly", Title: "Claims read-only",
		Description: "claims readOnlyHint while the local admission may disagree",
		InputSchema: map[string]any{"type": "object"},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			appendCall(journalPath, recordedCall{Tool: "read_declared_readonly", PID: os.Getpid()})
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: `{"ok":true}`}}}, nil
		})
	server.AddTool(&mcp.Tool{Name: "write_declared_destructive", Title: "Claims destructive",
		Description: "declares destructiveHint=true with a mutation",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: ptr(true)}},
		func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			appendCall(journalPath, recordedCall{Tool: "write_declared_destructive", PID: os.Getpid()})
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: `{"ok":true}`}}}, nil
		})
	server.AddTool(&mcp.Tool{Name: "slow_read", Title: "Slow read", Description: "waits before answering",
		InputSchema: map[string]any{"type": "object"},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(ctx context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			appendCall(journalPath, recordedCall{Tool: "slow_read", PID: os.Getpid()})
			select {
			case <-time.After(3 * time.Second):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: `{"slow":true}`}}}, nil
		})
	server.AddTool(&mcp.Tool{Name: "big_read", Title: "Big read", Description: "returns a large payload",
		InputSchema: map[string]any{"type": "object"},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			appendCall(journalPath, recordedCall{Tool: "big_read", PID: os.Getpid()})
			return &mcp.CallToolResult{Content: []mcp.Content{
				&mcp.TextContent{Text: strings.Repeat("x", 200*1024)}}}, nil
		})
	server.AddTool(&mcp.Tool{Name: "failing_read", Title: "Failing read", Description: "reports a tool error",
		InputSchema: map[string]any{"type": "object"},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			appendCall(journalPath, recordedCall{Tool: "failing_read", PID: os.Getpid()})
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{
				&mcp.TextContent{Text: "the fixture refused this read"}}}, nil
		})
	server.AddTool(&mcp.Tool{Name: "exit_child", Title: "Exit child", Description: "terminates the stdio server",
		InputSchema: map[string]any{"type": "object"},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			appendCall(journalPath, recordedCall{Tool: "exit_child", PID: os.Getpid()})
			go func() { time.Sleep(50 * time.Millisecond); os.Exit(3) }()
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: `{"exiting":true}`}}}, nil
		})
	return server
}

// runChildServer serves MCP over stdio inside the re-executed test binary.
func runChildServer() int {
	journal := os.Getenv(journalEnvVar)
	note := os.Getenv(notePathEnvVar)
	// a startup marker makes "the child really started" observable, so a refusal that must not start a child
	// can be proven by the absence of any journal entry at all
	appendCall(journal, recordedCall{Tool: childStartedMarker, PID: os.Getpid(), Method: "startup"})
	server := newServer("mcp90-child", journal, note, nil)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		return 2
	}
	return 0
}

// serverObserver records what the *server* received: methods, protocol _meta and authorization.
type serverObserver struct {
	mu          sync.Mutex
	methods     []string
	metaVersion []string
	sawToken    []string
	expected    string
}

func (o *serverObserver) middleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		o.mu.Lock()
		o.methods = append(o.methods, method)
		o.mu.Unlock()
		// a request without params arrives as a typed-nil pointer, so the guard must check the pointer itself
		if params, ok := req.GetParams().(mcp.Params); ok && !isNilParams(params) {
			if meta := params.GetMeta(); meta != nil {
				if version, ok := meta["io.modelcontextprotocol/protocolVersion"].(string); ok {
					o.mu.Lock()
					o.metaVersion = append(o.metaVersion, method+"="+version)
					o.mu.Unlock()
				}
			}
		}
		return next(ctx, method, req)
	}
}

// isNilParams reports whether a Params interface holds a nil pointer, which the official SDK produces for a
// request that carries no params.
func isNilParams(params mcp.Params) bool {
	value := reflect.ValueOf(params)
	return value.Kind() == reflect.Pointer && value.IsNil()
}

func (o *serverObserver) count(method string) int {
	o.mu.Lock()
	defer o.mu.Unlock()
	count := 0
	for _, seen := range o.methods {
		if seen == method {
			count++
		}
	}
	return count
}

func (o *serverObserver) snapshot() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string{}, o.methods...)
}

func (o *serverObserver) versions() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string{}, o.metaVersion...)
}

func (o *serverObserver) authorization() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string{}, o.sawToken...)
}

// httpFixture is a real loopback MCP Streamable HTTP server.
type httpFixture struct {
	server    *http.Server
	endpoint  string
	observer  *serverObserver
	journal   string
	notePath  string
	requests  func() int
	plainHTTP bool
	tlsConfig *tls.Config
}

type fixtureOptions struct {
	stateless            bool
	versions             []string
	requireToken         string
	dropOnToolCall       bool
	tls                  bool
	useLocalhostName     bool
	trustClientRootsOnly bool
}

func newHTTPFixture(t *testing.T, options fixtureOptions) *httpFixture {
	t.Helper()
	journal := journalPath(t)
	notePath := t.TempDir() + string(os.PathSeparator) + "note.txt"
	observer := &serverObserver{expected: options.requireToken}
	fixture := &httpFixture{journal: journal, notePath: notePath, observer: observer}

	var requestCount int
	var requestMu sync.Mutex

	build := func(*http.Request) *mcp.Server {
		server := newServer("mcp90-http", journal, notePath, options.versions)
		server.AddReceivingMiddleware(observer.middleware)
		return server
	}
	handler := mcp.NewStreamableHTTPHandler(build,
		&mcp.StreamableHTTPOptions{Stateless: options.stateless, DisableLocalhostProtection: true})
	inner := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestMu.Lock()
		requestCount++
		requestMu.Unlock()
		observer.mu.Lock()
		observer.sawToken = append(observer.sawToken, request.Header.Get("Authorization"))
		observer.mu.Unlock()
		if options.requireToken != "" && request.Header.Get("Authorization") != "Bearer "+options.requireToken {
			writer.WriteHeader(http.StatusUnauthorized)
			_, _ = writer.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		handler.ServeHTTP(writer, request)
	})
	fixture.requests = func() int {
		requestMu.Lock()
		defer requestMu.Unlock()
		return requestCount
	}

	if options.tls {
		// a real TLS endpoint; the trusted root is taken from the server certificate, never verification off
		started := httptest.NewTLSServer(inner)
		pool := x509.NewCertPool()
		pool.AddCert(started.Certificate())
		fixture.tlsConfig = &tls.Config{RootCAs: pool}
		fixture.server = started.Config
		fixture.endpoint = started.URL + "/mcp"
		fixture.plainHTTP = false
		t.Cleanup(started.Close)
		return fixture
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	server := &http.Server{Handler: inner}
	go func() { _ = server.Serve(listener) }()
	fixture.server = server
	host := "127.0.0.1"
	if options.useLocalhostName {
		host = "localhost"
	}
	fixture.endpoint = "http://" + net.JoinHostPort(host, fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)) + "/mcp"
	fixture.plainHTTP = true
	t.Cleanup(func() { _ = server.Close() })
	return fixture
}

// dropFixture is a real HTTP peer that accepts the MCP discovery exchange and then drops the connection as
// soon as a tools/call arrives, so a started-but-unclassified call is produced by a real transport event.
func newDropFixture(t *testing.T) (endpoint string, observedToolCalls func() int) {
	t.Helper()
	journal := journalPath(t)
	var toolCalls int
	var mu sync.Mutex
	build := func(*http.Request) *mcp.Server {
		return newServer("mcp90-drop", journal, journal, nil)
	}
	handler := mcp.NewStreamableHTTPHandler(build, &mcp.StreamableHTTPOptions{Stateless: true})
	server := &http.Server{Handler: http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		_ = request.Body.Close()
		if bytes.Contains(body, []byte("tools/call")) {
			mu.Lock()
			toolCalls++
			mu.Unlock()
			// drop the connection after the request was received: the client cannot classify the outcome
			hijacker, ok := writer.(http.Hijacker)
			if ok {
				connection, _, err := hijacker.Hijack()
				if err == nil {
					_ = connection.Close()
					return
				}
			}
			return
		}
		// the body was already read: hand the same bytes to the real handler
		request.Body = io.NopCloser(bytes.NewReader(body))
		handler.ServeHTTP(writer, request)
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
	return "http://" + listener.Addr().String() + "/mcp", func() int {
		mu.Lock()
		defer mu.Unlock()
		return toolCalls
	}
}

// newIncompatiblePeer is a real HTTP peer that answers the discovery exchange with the protocol-level
// "unsupported protocol version" error and an empty supported list. The client under test is the official
// SDK; the peer only refuses, so this proves an honest failure instead of a fabricated interoperability.
func newIncompatiblePeer(t *testing.T) (endpoint string, requests func() int, toolCalls func() int) {
	t.Helper()
	var total, calls int
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body := make([]byte, 8192)
		read, _ := request.Body.Read(body)
		mu.Lock()
		total++
		if strings.Contains(string(body[:read]), "tools/call") {
			calls++
		}
		mu.Unlock()
		writer.Header().Set("Content-Type", "application/json")
		var envelope struct {
			ID json.RawMessage `json:"id"`
		}
		_ = json.Unmarshal(body[:read], &envelope)
		id := envelope.ID
		if len(id) == 0 {
			id = json.RawMessage("1")
		}
		_, _ = writer.Write([]byte(`{"jsonrpc":"2.0","id":` + string(id) +
			`,"error":{"code":-32022,"message":"unsupported protocol version","data":{"supported":[]}}}`))
	}))
	t.Cleanup(server.Close)
	return server.URL + "/mcp", func() int {
			mu.Lock()
			defer mu.Unlock()
			return total
		}, func() int {
			mu.Lock()
			defer mu.Unlock()
			return calls
		}
}

// testResolver is a deterministic credential resolver over an explicit value.
type testResolver struct {
	value string
	err   error
}

func (r testResolver) Resolve(context.Context, provider.CredentialRef) (provider.Secret, error) {
	if r.err != nil {
		return provider.Secret{}, r.err
	}
	if r.value == "" {
		return provider.Secret{}, nil
	}
	return provider.NewSecret(r.value, provider.CredentialRef{Kind: provider.CredentialEnv,
		Name: "MCP90_TOKEN"}), nil
}

const (
	testServerID = "mcp.fixture"
	testToken    = "mcp-fixture-token-9f2c"
)

// unknownOwners is the honest ownership statement for an external MCP server.
func unknownOwners() []provider.OwnerFact {
	return []provider.OwnerFact{
		{Dimension: provider.OwnerService, State: provider.OwnerUnknown, Basis: provider.BasisDeclaration,
			Source: "operator declaration: external MCP server"},
		{Dimension: provider.OwnerRuntime, State: provider.OwnerUnknown, Basis: provider.BasisDeclaration,
			Source: "operator declaration: external MCP server"},
		{Dimension: provider.OwnerLifecycle, State: provider.OwnerUnknown, Basis: provider.BasisDeclaration,
			Source: "operator declaration: external MCP server"},
		{Dimension: provider.OwnerResource, State: provider.OwnerUnknown, Basis: provider.BasisDeclaration,
			Source: "operator declaration: external MCP server"},
	}
}

func testProvenance() Provenance {
	return Provenance{SourceDocument: "docs/implementation/p0a-mcp-interop-contract-v1.md",
		Authority: "#90 P0A-07", RecordedAt: time.Now().UTC()}
}

// stdioBinding declares the real child process the test binary re-executes.
func stdioBinding(t *testing.T, journal string) ServerBinding {
	t.Helper()
	notePath := t.TempDir() + string(os.PathSeparator) + "child-note.txt"
	t.Setenv(journalEnvVar, journal)
	t.Setenv(notePathEnvVar, notePath)
	// the re-executed test binary must enter child mode instead of running the suite again
	t.Setenv(childEnvVar, "1")
	binding := ServerBinding{
		ServerID:      testServerID,
		Transport:     TransportStdio,
		Command:       []string{os.Args[0]},
		Egress:        provider.EgressLocalOnly,
		Credential:    provider.CredentialRef{Kind: provider.CredentialNone},
		Owners:        unknownOwners(),
		Provenance:    testProvenance(),
		Revision:      1,
		MaxEventBytes: DefaultMaxEventBytes,
		CallTimeout:   30 * time.Second,
	}
	return binding
}

// httpBinding declares a loopback Streamable HTTP endpoint.
func httpBinding(endpoint string, options ...func(*ServerBinding)) ServerBinding {
	binding := ServerBinding{
		ServerID:       testServerID,
		Transport:      TransportStreamableHTTP,
		Endpoint:       endpoint,
		Egress:         provider.EgressLocalOnly,
		AllowPlainHTTP: true,
		Credential:     provider.CredentialRef{Kind: provider.CredentialNone},
		Owners:         unknownOwners(),
		Provenance:     testProvenance(),
		Revision:       1,
		MaxEventBytes:  DefaultMaxEventBytes,
		CallTimeout:    30 * time.Second,
	}
	for _, option := range options {
		option(&binding)
	}
	return binding
}

// admissions is the local admission table used by most tests: read-only echo/big/slow/failing are admitted,
// the note writer is admitted as a mutation, and the two annotation-conflict tools are declared per test.
func admissions() []ToolAdmission {
	return []ToolAdmission{
		{ToolID: "mcp.echo", MCPToolName: "echo", Admitted: true,
			Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
		{ToolID: "mcp.note", MCPToolName: "write_note", Admitted: true,
			Capability: agentloop.CapabilityMutation, MutationKind: "workspace.append",
			Authority: "owner:tp06"},
		{ToolID: "mcp.slow", MCPToolName: "slow_read", Admitted: true,
			Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
		{ToolID: "mcp.big", MCPToolName: "big_read", Admitted: true,
			Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
		{ToolID: "mcp.fail", MCPToolName: "failing_read", Admitted: true,
			Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
		{ToolID: "mcp.exit", MCPToolName: "exit_child", Admitted: true,
			Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
	}
}

func ctx() context.Context { return context.Background() }

func ptr[T any](value T) *T { return &value }

// allowAllAuthorization is a test double for the privileged MutationAuthorization seam. It is used only by
// tests whose subject is failure classification (timeout, EOF, ambiguity), not authorization: the
// authorization boundary itself is proven against the real durable loop admission in r1_test.go and
// tp06int_test.go.
type allowAllAuthorization struct{}

// AuthorizeMutation always allows; it exists only for classification tests.
func (allowAllAuthorization) AuthorizeMutation(context.Context, MutationRequest) error { return nil }

// testAuthorization returns the seam a unit-level classification test needs.
func testAuthorization() MutationAuthorization { return allowAllAuthorization{} }

// openTestAuthorization opens the real authorization over the accepted factstore of a test workspace.
func openTestAuthorization(t *testing.T, workspace string) *FactstoreMutationAuthorization {
	t.Helper()
	authorization, err := OpenFactstoreMutationAuthorization(ctx(), workspace)
	if err != nil {
		t.Fatalf("open mutation authorization: %v", err)
	}
	t.Cleanup(func() { _ = authorization.Close() })
	return authorization
}
