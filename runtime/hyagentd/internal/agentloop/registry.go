package agentloop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Options wires the loop to the accepted runtimes. Nothing here re-implements governance: the Goal Guard
// owns admission/drift/replan/blocker, #93 owns responsibility, the validation runner owns validation.
type Options struct {
	// Provider is the model/provider boundary. Provider selection, routing and fallback belong to #89 and
	// are deliberately not part of this loop.
	Provider Provider
	// Tools is the declared tool registry. A tool that is not declared cannot be invoked.
	Tools *ToolRegistry
	// Responsibility is the accepted #93 runtime. A tool that requires resource responsibility fails closed
	// when this is nil.
	Responsibility *responsibility.Registry
	// Validation is the narrow Requirement Realization surface the loop may use. Acceptance is not part of
	// it by construction.
	Validation ValidationRunner
	// Scope isolates this loop's facts; defaults to DefaultAgentScope.
	Scope string
	// WorkspaceRoot is the root used to resolve relative authority references (a Human evidence id under
	// .agents/requirements/evidence/, or a repository artifact). It defaults to the workspace the factstore
	// was opened on.
	WorkspaceRoot string
}

// Loop is the Native Agent Loop. It consumes Goal Guard, Requirement Realization and Responsibility; it
// never duplicates them.
type Loop struct {
	store          *factstore.Store
	guard          *goalguard.Guard
	responsibility *responsibility.Registry
	validation     ValidationRunner
	provider       Provider
	tools          *ToolRegistry
	scope          string
	workspaceRoot  string
	fault          func(stage string) error
}

// Open opens the loop against one workspace. The Goal Guard is opened on the same workspace root so the
// loop and the guard observe the same factstore (V11), never a second database.
func Open(ctx context.Context, workspaceRoot string, opts Options) (*Loop, error) {
	if opts.Provider == nil {
		return nil, fmt.Errorf("%w: a provider is required", ErrInvalidRequest)
	}
	if opts.Tools == nil {
		return nil, fmt.Errorf("%w: a tool registry is required", ErrInvalidRequest)
	}
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, err
	}
	guard, err := goalguard.Open(ctx, workspaceRoot)
	if err != nil {
		_ = store.Close()
		return nil, err
	}
	scope := opts.Scope
	if scope == "" {
		scope = DefaultAgentScope
	}
	root := opts.WorkspaceRoot
	if root == "" {
		root = workspaceRoot
	}
	return &Loop{store: store, guard: guard, responsibility: opts.Responsibility,
		validation: opts.Validation, provider: opts.Provider, tools: opts.Tools, scope: scope,
		workspaceRoot: root}, nil
}

func (l *Loop) Close() error {
	err := l.guard.Close()
	if closeErr := l.store.Close(); err == nil {
		err = closeErr
	}
	return err
}

func (l *Loop) DBPath() string { return l.store.DBPath() }
func (l *Loop) Scope() string  { return l.scope }

// SchemaVersion reports the reused factstore schema version (read-only diagnostic).
func (l *Loop) SchemaVersion(ctx context.Context) (int, error) { return l.store.SchemaVersion(ctx) }

func (l *Loop) failAt(stage string) error {
	if l.fault == nil {
		return nil
	}
	return l.fault(stage)
}

func provenance(kind string, extra map[string]any) (json.RawMessage, error) {
	payload := map[string]any{
		"contract":    ProvenanceContractID,
		"kind":        kind,
		"source":      "native-agent-loop-v1",
		"authority":   "docs/implementation/" + ProvenanceContractID + ".md",
		"recorded_at": time.Now().UTC().Format(time.RFC3339Nano),
	}
	for k, v := range extra {
		payload[k] = v
	}
	return json.Marshal(payload)
}

var factIDCounter atomic.Uint64

func uniqueFactID(prefix string) string {
	return fmt.Sprintf("%s:%d:%d", prefix, time.Now().UTC().UnixNano(), factIDCounter.Add(1))
}

// workActionIdentity identifies one logical action independently of the execution attempt that proposed it.
// It is what lets a later attempt refuse to repeat an action whose earlier side effect is still uncertain.
func workActionIdentity(actionID, toolID, target string, args map[string]string) string {
	return invocationIdentity("", actionID, toolID, target, args)
}

// WorkActionIdentity is a read-only projection of the accepted action identity, for consumers that must prove a
// dispatch matches the exact action the loop admitted before they touch an external system. It computes exactly
// the value the loop persists in ToolInvocation.ActionIdentity (ActionID, ToolID, TargetResourceID and the full
// canonicalised argument set) and changes no algorithm, admission or recovery behaviour; an external system
// consumer must never re-implement this identity. The parity between this wrapper and the internal function is
// asserted by identity_test.go.
//
// The legacy identity byte layout is NOT injective over argument maps (#90 R3-P0-1): it concatenates unescaped
// `key=value;` pairs, so `{"text":"authorized;u=1"}` and `{"text":"authorized","u":"1"}` produce the same bytes
// and therefore the same identity. It is kept unchanged on purpose, because changing it would silently change
// durable dedupe and the UNCERTAIN non-replay semantics of accepted #88. A consumer that must prove the exact
// arguments uses CanonicalActionArgsDigest instead, which is persisted alongside the invocation.
func WorkActionIdentity(actionID, toolID, target string, args map[string]string) string {
	return workActionIdentity(actionID, toolID, target, args)
}

// actionArgsDigestDomain separates this fingerprint from any other digest of the same bytes.
const actionArgsDigestDomain = "hyagent:action-args-digest:v1\x00"

// CanonicalActionArgsDigest returns an unambiguous, deterministic fingerprint of one action's complete
// argument set (#90 R3-P0-1).
//
// It is independent of the legacy ActionIdentity encoding: the argument map is serialised with
// encoding/json.Marshal, which emits the keys in a deterministic sorted order and escapes every string
// unambiguously, so two different maps cannot produce the same bytes (unlike the legacy `key=value;`
// concatenation). A nil map is normalised to an empty map, so "no arguments" has exactly one representation.
//
// Only the digest is persisted; raw argument values (which may carry sensitive content) never are. An empty
// return value means "no digest could be produced" and consumers must treat it as absent and fail closed.
func CanonicalActionArgsDigest(args map[string]string) string {
	normalized := args
	if normalized == nil {
		normalized = map[string]string{}
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		// unreachable for map[string]string; an empty digest is treated as absent, never as a match
		return ""
	}
	sum := sha256.Sum256(append([]byte(actionArgsDigestDomain), encoded...))
	return hex.EncodeToString(sum[:])
}

// invocationIdentity is the dedupe identity of one proposed action inside one execution (packet §17/§19).
// It is a function of the execution, the action, the tool, the target and the arguments only, so an
// identical repeated proposal maps to the same identity and cannot be executed twice.
func invocationIdentity(executionID, actionID, toolID, target string, args map[string]string) string {
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sortStrings(keys)
	var b strings.Builder
	b.WriteString(executionID)
	for _, part := range []string{"|", actionID, "|", toolID, "|", target, "|"} {
		b.WriteString(part)
	}
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(args[k])
		b.WriteString(";")
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func digestText(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func appendUnique(list []string, values ...string) []string {
	for _, v := range values {
		if !contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}

// errReason renders a sentinel-prefixed reason string. It exists so reason text keeps the sentinel wording
// without wrapping an error that is never returned (reason strings are durable payload, not errors).
func errReason(sentinel error, format string, args ...any) string {
	return sentinel.Error() + ": " + fmt.Sprintf(format, args...)
}

func excerpt(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return text[:limit] + "…"
}

// readFact decodes one current projection.
func readFact(ctx context.Context, rd interface {
	CurrentFact(ctx context.Context, kind, subjectKey, scope string) (factstore.Fact, error)
}, kind, subjectKey, scope string, out any) (factstore.Fact, error) {
	fact, err := rd.CurrentFact(ctx, kind, subjectKey, scope)
	if err != nil {
		return factstore.Fact{}, err
	}
	if err := json.Unmarshal(fact.Payload, out); err != nil {
		return factstore.Fact{}, err
	}
	return fact, nil
}
