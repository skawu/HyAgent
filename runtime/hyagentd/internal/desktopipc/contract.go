// Package desktopipc implements the P0A-08 Desktop <-> Runtime local IPC surface (#91, TP-02 subset).
//
// It is a *projection and control* surface over the accepted runtimes, never a second authority:
//
//   - Goal, guard state, allowed work, blockers and human attention come from the accepted Goal Guard (#100);
//     Work/Execution/Result projection reads the accepted durable records of the Native Agent Loop (#88) out of
//     Factstore V11 (#87). Nothing here invents Goal truth, and the desktop cannot write any of it;
//   - the transport is local only: the server binds the loopback interface, and every call must carry the
//     per-launch session identity that the runtime publishes in the workspace endpoint file. A foreign caller, a
//     wrong workspace identity or an incompatible protocol revision is refused categorically, without mutating
//     any fact;
//   - there is no arbitrary shell, no Acceptance write and no authority minting in this
//     contract at all. The admitted control operations are a graceful stop of the runtime's *own* work and a
//     Goal-Guard-gated request to execute a Work (RequestWork); the desktop never mints authority.
package desktopipc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc/gen/hyagentv1"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

const (
	// ProtocolVersion is the contract revision this runtime implements. It must match the generated bindings and
	// the desktop's expectation; a mismatch fails closed.
	ProtocolVersion uint32 = 1
	// MetadataSessionKey carries the per-launch session identity.
	MetadataSessionKey = "x-hyagent-session"
	// MetadataWorkspaceKey carries the workspace identity the caller believes it targets.
	MetadataWorkspaceKey = "x-hyagent-workspace"
	// MetadataProtocolKey carries the protocol revision the caller implements.
	MetadataProtocolKey = "x-hyagent-protocol"
	// EndpointRelativePath is the workspace-scoped endpoint record. It lives in the workspace's own runtime
	// directory (not in the `.agents` governance root), so runtime state stays separate from accepted facts.
	EndpointRelativePath = ".hyagent/runtime/endpoint.json"
	// ApplicationVersion is the runtime application version reported in the handshake.
	ApplicationVersion = "0.1.0-p0a08"
	// An explicit daemon launch policy, not proof inferred from localhost,
	// a matching workspace, renderer presence, or a session credential.
	LaunchModeWorkbench = "WORKBENCH_MANAGED"
)

// Errors.
var (
	// ErrAlreadyRunning: another live runtime already owns this workspace.
	ErrAlreadyRunning = errors.New("desktopipc: a live runtime already owns this workspace")
	// ErrNoEndpoint: this workspace has no runtime endpoint record.
	ErrNoEndpoint = errors.New("desktopipc: no runtime endpoint is recorded for this workspace")
	// ErrProtocolVersion: the caller speaks an unsupported contract revision.
	ErrProtocolVersion = errors.New("desktopipc: unsupported protocol version")
	// ErrWorkspaceMismatch: the caller targets a different workspace identity.
	ErrWorkspaceMismatch = errors.New("desktopipc: workspace identity mismatch")
	// ErrUnidentifiedClient: the caller did not present the workspace session identity.
	ErrUnidentifiedClient = errors.New("desktopipc: unidentified client")
)

// Endpoint is the workspace-scoped record a desktop uses to find and authenticate its runtime.
type Endpoint struct {
	ProtocolVersion   uint32 `json:"protocol_version"`
	AppVersion        string `json:"app_version"`
	RuntimeInstanceID string `json:"runtime_instance_id"`
	// Only a daemon started with the explicit Workbench lifecycle option
	// advertises managed shutdown; the default is externally controlled.
	LaunchMode         string `json:"launch_mode,omitempty"`
	PID                int    `json:"pid"`
	Port               int    `json:"port"`
	WorkspaceID        string `json:"workspace_id"`
	SessionToken       string `json:"session_token"`
	FactsSchemaVersion uint64 `json:"facts_schema_version"`
	StartedUnixMS      int64  `json:"started_unix_ms"`
}

// Address is the loopback address the runtime listens on.
func (e Endpoint) Address() string { return fmt.Sprintf("127.0.0.1:%d", e.Port) }

// WorkspaceIdentity derives the stable identity of a workspace from its canonical root path. The identity is
// deliberately about the workspace directory (where the accepted Factstore lives), never about a host or a pid,
// so two windows or two processes on the same workspace agree on it and different workspaces never collide.
func WorkspaceIdentity(workspaceRoot string) (string, error) {
	absolute, err := filepath.Abs(workspaceRoot)
	if err != nil {
		return "", fmt.Errorf("desktopipc: resolving the workspace root failed: %w", err)
	}
	canonical := filepath.Clean(absolute)
	sum := sha256.Sum256([]byte("hyagent-workspace-v1\x00" + canonical))
	return "ws-" + hex.EncodeToString(sum[:])[:16], nil
}

// NewInstanceIdentity creates independent per-launch public identity and secret session credentials.
// InstanceID is included in status/diagnostic projections, so it MUST NOT reveal or derive the bearer token.
// Only the private workspace endpoint record may contain the token.
func NewInstanceIdentity() (instanceID, token string, err error) {
	var publicID [16]byte
	if _, err := rand.Read(publicID[:]); err != nil {
		return "", "", fmt.Errorf("desktopipc: generating the runtime identity failed: %w", err)
	}
	var sessionSecret [32]byte
	if _, err := rand.Read(sessionSecret[:]); err != nil {
		return "", "", fmt.Errorf("desktopipc: generating the session secret failed: %w", err)
	}
	return "rt-" + hex.EncodeToString(publicID[:]), hex.EncodeToString(sessionSecret[:]), nil
}

// EndpointPath returns the absolute endpoint path of a workspace.
func EndpointPath(workspaceRoot string) string {
	return filepath.Join(workspaceRoot, filepath.FromSlash(EndpointRelativePath))
}

// WriteEndpoint publishes the endpoint record, failing closed if a live runtime already owns the workspace.
func WriteEndpoint(workspaceRoot string, endpoint Endpoint) (string, error) {
	path := EndpointPath(workspaceRoot)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("desktopipc: creating the runtime directory failed: %w", err)
	}
	// A restrictive directory DACL/mode must exist BEFORE a bearer token file
	// is created. Windows does not reliably implement owner-only ACL via 0700.
	if err := secureEndpointPath(filepath.Dir(path), true); err != nil {
		return "", fmt.Errorf("desktopipc: private endpoint directory is required: %w", err)
	}
	// The caller must already hold the workspace ownership lock (AcquireWorkspaceLock). With the lock held, no
	// other runtime can be starting, serving or taking over this workspace, which is exactly what makes the
	// stale-record takeover below safe: the read, the judgement and the removal can no longer interleave with a
	// competing start. The pid check remains as defence in depth, and a live record is never displaced.
	if existing, err := ReadEndpoint(workspaceRoot); err == nil {
		if ProcessAlive(existing.PID) {
			return "", fmt.Errorf("%w: pid %d already serves %s", ErrAlreadyRunning, existing.PID,
				existing.WorkspaceID)
		}
		// the previous runtime is gone: its record is stale, and taking over re-reads all accepted facts
		_ = os.Remove(path)
	}
	payload, err := json.MarshalIndent(endpoint, "", "  ")
	if err != nil {
		return "", fmt.Errorf("desktopipc: encoding the endpoint failed: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return "", fmt.Errorf("%w: %s", ErrAlreadyRunning, path)
		}
		return "", fmt.Errorf("desktopipc: writing the endpoint failed: %w", err)
	}
	// Protect and verify the newly-created file while it is still empty.
	// Never publish secret bytes into a file whose ACL cannot be proven safe.
	if err := secureEndpointPath(path, false); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return "", fmt.Errorf("desktopipc: endpoint token ACL cannot be secured: %w", err)
	}
	if _, err := file.Write(payload); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return "", fmt.Errorf("desktopipc: writing the endpoint failed: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("desktopipc: closing the endpoint failed: %w", err)
	}
	if err := verifyEndpointPath(path, false); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("desktopipc: endpoint ACL changed during publication: %w", err)
	}
	return path, nil
}

// ReadEndpoint reads the endpoint record of a workspace.
func ReadEndpoint(workspaceRoot string) (Endpoint, error) {
	path := EndpointPath(workspaceRoot)
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return Endpoint{}, fmt.Errorf("%w: %s", ErrNoEndpoint, path)
	}
	if err := verifyEndpointPath(filepath.Dir(path), true); err != nil {
		return Endpoint{}, fmt.Errorf("desktopipc: refusing insecure endpoint directory: %w", err)
	}
	if err := verifyEndpointPath(path, false); err != nil {
		return Endpoint{}, fmt.Errorf("desktopipc: refusing insecure bearer token file: %w", err)
	}
	payload, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Endpoint{}, fmt.Errorf("%w: %s", ErrNoEndpoint, path)
		}
		return Endpoint{}, fmt.Errorf("desktopipc: reading the endpoint failed: %w", err)
	}
	var endpoint Endpoint
	if err := json.Unmarshal(payload, &endpoint); err != nil {
		return Endpoint{}, fmt.Errorf("desktopipc: decoding the endpoint failed: %w", err)
	}
	return endpoint, nil
}

// RemoveEndpoint removes the endpoint record of a runtime instance. It only removes the record this instance
// owns, so a takeover race cannot delete a live runtime's record.
func RemoveEndpoint(workspaceRoot, instanceID string) error {
	existing, err := ReadEndpoint(workspaceRoot)
	if err != nil {
		return nil
	}
	if instanceID != "" && existing.RuntimeInstanceID != instanceID {
		return fmt.Errorf("%w: %s belongs to instance %s", ErrAlreadyRunning, EndpointPath(workspaceRoot),
			existing.RuntimeInstanceID)
	}
	return os.Remove(EndpointPath(workspaceRoot))
}

// ProcessAlive reports whether a pid is currently running. It is used only to distinguish a live runtime from a
// stale record; control operations never target a pid.
func ProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return processAlive(process)
}

// FactProjection reads the accepted durable records without opening a second authority.
type FactProjection struct {
	store *factstore.Store
	scope string
}

// NewFactProjection wraps the accepted Factstore of one workspace.
func NewFactProjection(store *factstore.Store) *FactProjection {
	return &FactProjection{store: store, scope: agentloop.DefaultAgentScope}
}

// Work reads one accepted Work record.
func (p *FactProjection) Work(ctx context.Context, workID string) (agentloop.Work, error) {
	var work agentloop.Work
	if err := p.read(ctx, agentloop.KindWork, workID, &work); err != nil {
		return agentloop.Work{}, err
	}
	return work, nil
}

// Execution reads one accepted Execution record.
func (p *FactProjection) Execution(ctx context.Context, executionID string) (agentloop.Execution, error) {
	var execution agentloop.Execution
	if err := p.read(ctx, agentloop.KindExecution, executionID, &execution); err != nil {
		return agentloop.Execution{}, err
	}
	return execution, nil
}

// Result reads one accepted Result record.
func (p *FactProjection) Result(ctx context.Context, resultID string) (agentloop.Result, error) {
	var result agentloop.Result
	if err := p.read(ctx, agentloop.KindResult, resultID, &result); err != nil {
		return agentloop.Result{}, err
	}
	return result, nil
}

// Invocation reads one accepted ToolInvocation record.
func (p *FactProjection) Invocation(ctx context.Context, invocationID string) (agentloop.ToolInvocation, error) {
	var invocation agentloop.ToolInvocation
	if err := p.read(ctx, agentloop.KindToolInvocation, invocationID, &invocation); err != nil {
		return agentloop.ToolInvocation{}, err
	}
	return invocation, nil
}

func (p *FactProjection) read(ctx context.Context, kind, subject string, target any) error {
	fact, err := p.store.CurrentFact(ctx, kind, subject, p.scope)
	if err != nil {
		return fmt.Errorf("desktopipc: no current %s fact for %q: %w", kind, subject, err)
	}
	if err := json.Unmarshal(fact.Payload, target); err != nil {
		return fmt.Errorf("desktopipc: decoding the %s fact %q failed: %w", kind, subject, err)
	}
	return nil
}

// ActiveWorkReportsUncertain reports whether a work has an execution whose effect is not provably settled, so a
// blind stop of a resource serving it must be refused. It answers from accepted durable records only: a running
// execution, or an invocation whose side effect is UNKNOWN, is not safe to stop blindly.
func (p *FactProjection) ActiveWorkReportsUncertain(ctx context.Context, workID string) error {
	work, err := p.Work(ctx, workID)
	if err != nil {
		// an unreadable work record is not evidence of safety
		return fmt.Errorf("desktopipc: work %q cannot be read, so its unsafe state cannot be excluded: %w",
			workID, err)
	}
	for _, executionID := range work.ExecutionIDs {
		execution, err := p.Execution(ctx, executionID)
		if err != nil {
			return fmt.Errorf("desktopipc: execution %q cannot be read: %w", executionID, err)
		}
		switch execution.State {
		case agentloop.ExecSucceeded, agentloop.ExecFailed, agentloop.ExecCancelled:
			continue
		}
		return fmt.Errorf("desktopipc: execution %s of work %s is %s", execution.ExecutionID, workID,
			execution.State)
	}
	for _, executionID := range work.ExecutionIDs {
		execution, err := p.Execution(ctx, executionID)
		if err != nil {
			continue
		}
		for _, invocationID := range execution.InvocationIDs {
			invocation, err := p.Invocation(ctx, invocationID)
			if err != nil {
				continue
			}
			switch invocation.State {
			case agentloop.InvocationUncertain, agentloop.InvocationReconciledApplied:
				return fmt.Errorf("desktopipc: invocation %s of work %s is %s", invocation.InvocationID, workID,
					invocation.State)
			}
		}
	}
	return nil
}

// errorCategoryOf maps an error to the contract's categorical taxonomy, so a caller sees a stable class instead
// of a message that has to be interpreted.
func errorCategoryOf(err error) hyagentv1.ErrorCategory {
	switch {
	case err == nil:
		return hyagentv1.ErrorCategory_ERROR_CATEGORY_OK
	case errors.Is(err, ErrProtocolVersion):
		return hyagentv1.ErrorCategory_ERROR_CATEGORY_PROTOCOL_VERSION
	case errors.Is(err, ErrWorkspaceMismatch):
		return hyagentv1.ErrorCategory_ERROR_CATEGORY_WORKSPACE_MISMATCH
	case errors.Is(err, ErrUnidentifiedClient):
		return hyagentv1.ErrorCategory_ERROR_CATEGORY_UNIDENTIFIED_CLIENT
	case errors.Is(err, ErrAlreadyRunning):
		return hyagentv1.ErrorCategory_ERROR_CATEGORY_UNAUTHORIZED_CONTROL
	case errors.Is(err, errUnsupportedOperation):
		return hyagentv1.ErrorCategory_ERROR_CATEGORY_UNSUPPORTED_OPERATION
	default:
		return hyagentv1.ErrorCategory_ERROR_CATEGORY_INTERNAL
	}
}

// errUnsupportedOperation marks an operation that is deliberately not part of this contract.
var errUnsupportedOperation = errors.New("desktopipc: operation is not part of this contract")

// supportedControls is the complete admitted control surface of this contract. Anything else is refused.
func supportedControls() []string { return []string{"grace_stop", "request_work"} }

// trimForTransport keeps a projected string bounded, so a hostile or runaway record cannot inflate a response.
func trimForTransport(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	if limit <= 0 {
		return "…"
	}
	// Projection limits are byte budgets, but protobuf requires valid UTF-8.
	// Never truncate in the middle of a multi-byte Chinese character or emoji.
	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}
	return value[:limit] + "…"
}

func trimList(values []string, limit int) []string {
	if len(values) <= limit {
		return values
	}
	return append([]string{}, values[:limit]...)
}

// nowMillis is the projection clock.
func nowMillis() int64 { return time.Now().UTC().UnixMilli() }

// NormalizeWorkspaceRoot rejects an empty workspace declaration.
func NormalizeWorkspaceRoot(root string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", fmt.Errorf("desktopipc: a workspace root is required")
	}
	return filepath.Clean(root), nil
}

// AbsoluteWorkspace resolves a workspace root to an absolute cleaned path, so the runtime and the desktop agree
// on the workspace identity regardless of their current directory.
func AbsoluteWorkspace(root string) (string, error) {
	normalized, err := NormalizeWorkspaceRoot(root)
	if err != nil {
		return "", err
	}
	absolute, err := filepath.Abs(normalized)
	if err != nil {
		return "", fmt.Errorf("desktopipc: resolving the workspace root failed: %w", err)
	}
	return filepath.Clean(absolute), nil
}
