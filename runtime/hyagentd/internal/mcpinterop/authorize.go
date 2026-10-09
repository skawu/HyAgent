package mcpinterop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// MutationAuthorization is the seam that lets a mutating MCP tool be dispatched only while the accepted
// Native Agent Loop is really executing that exact invocation.
//
// It is **privileged in-process code**, not a provider-config field, not a caller-supplied string and not a
// mintable token: the reference implementation below answers from the accepted loop's own durable state. A
// process that can replace this implementation is already privileged inside the runtime, which is exactly the
// boundary documented in docs/implementation/p0a-mcp-interop-contract-v1.md §5 (R1-P0-2): the exported Client
// surface offers a read-only diagnostic call, the mutating dispatch lives behind this seam, and an
// unprivileged caller (raw session, public call, forged admission record) cannot produce a remote mutation.
type MutationAuthorization interface {
	// AuthorizeMutation reports nil only when the accepted loop is currently, durably executing exactly this
	// invocation of this mutating tool under an ALLOW admission. Anything else (unknown identity, stale or
	// finished invocation, denied or missing admission, read-only tool) is a refusal.
	AuthorizeMutation(ctx context.Context, request MutationRequest) error
}

// MutationRequest is the identity a mutating dispatch must prove. Every field comes from the accepted loop's
// ToolRequest; none of them is authority on its own.
//
// It carries the **complete** action request, not just its identity fields (R2-P0-1): TargetResourceID and the
// full argument set are part of what the loop admitted, so a legitimate invocation record must not be reusable
// for a different payload or a different target.
type MutationRequest struct {
	InvocationID     string
	ExecutionID      string
	WorkID           string
	GoalID           string
	GoalRevision     int64
	ActionID         string
	ToolID           string
	MutationKind     string
	TargetResourceID string
	Args             map[string]string
}

// ErrMutationNotAuthorized is the categorical refusal for a mutating dispatch that the accepted loop is not
// currently executing. It is never a PASS and never a TOOL_NOT_FOUND: the tool identity is resolved, the
// dispatch was refused by authority.
var ErrMutationNotAuthorized = errors.New("mcpinterop: mutating MCP dispatch is not authorized")

// ErrMutationRequiresLoop is returned when a mutation is attempted through a surface that has no loop
// authorization at all (the public read-only call, or a tool constructed without the seam).
var ErrMutationRequiresLoop = errors.New(
	"mcpinterop: mutating MCP tools are only dispatched by the admitted agent loop path")

// FactstoreMutationAuthorization verifies a mutating dispatch against the accepted loop's durable invocation
// fact: the invocation must currently be STARTED, must carry the Goal Guard's own ALLOW admission outcome for
// a real decision fact, and must match the requested identity exactly. It mints nothing and holds no cache,
// so a finished, stale, replayed or invented identity is refused.
type FactstoreMutationAuthorization struct {
	// Store is the accepted Factstore V11 the loop writes to (same workspace, same scope).
	Store *factstore.Store
	// Scope is the loop's fact scope; empty means agentloop.DefaultAgentScope.
	Scope string
}

// OpenFactstoreMutationAuthorization opens the accepted store of one workspace and returns the reference
// authorization. It adds no schema and no migration: it only reads facts the accepted loop already writes.
func OpenFactstoreMutationAuthorization(ctx context.Context, workspaceRoot string) (*FactstoreMutationAuthorization,
	error) {
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot open the accepted factstore for MCP mutation authorization: %v",
			ErrMutationNotAuthorized, err)
	}
	return &FactstoreMutationAuthorization{Store: store, Scope: agentloop.DefaultAgentScope}, nil
}

// Close releases the store handle this authorization opened.
func (a *FactstoreMutationAuthorization) Close() error {
	if a == nil || a.Store == nil {
		return nil
	}
	return a.Store.Close()
}

// AuthorizeMutation implements MutationAuthorization over the accepted durable state.
func (a *FactstoreMutationAuthorization) AuthorizeMutation(ctx context.Context, request MutationRequest) error {
	if a == nil || a.Store == nil {
		return fmt.Errorf("%w: no accepted factstore is wired, so no mutating dispatch is possible",
			ErrMutationNotAuthorized)
	}
	if request.InvocationID == "" || request.ToolID == "" {
		return fmt.Errorf("%w: an invocation identity is required", ErrMutationNotAuthorized)
	}
	scope := a.Scope
	if scope == "" {
		scope = agentloop.DefaultAgentScope
	}
	fact, err := a.Store.CurrentFact(ctx, agentloop.KindToolInvocation, request.InvocationID, scope)
	if err != nil {
		return fmt.Errorf("%w: no current invocation %s is recorded by the accepted loop",
			ErrMutationNotAuthorized, request.InvocationID)
	}
	var invocation agentloop.ToolInvocation
	if err := json.Unmarshal(fact.Payload, &invocation); err != nil {
		return fmt.Errorf("%w: the recorded invocation %s cannot be read", ErrMutationNotAuthorized,
			request.InvocationID)
	}
	switch {
	case invocation.State != agentloop.InvocationStarted:
		return fmt.Errorf(
			"%w: invocation %s is %s, not currently started by the accepted loop (a finished, denied or "+
				"replayed identity is refused)", ErrMutationNotAuthorized, request.InvocationID, invocation.State)
	case invocation.Capability != agentloop.CapabilityMutation:
		return fmt.Errorf("%w: invocation %s is not a mutation invocation", ErrMutationNotAuthorized,
			request.InvocationID)
	case invocation.AdmissionOutcome != string(goalguard.Allow):
		return fmt.Errorf("%w: invocation %s carries admission outcome %q, not ALLOW", ErrMutationNotAuthorized,
			request.InvocationID, invocation.AdmissionOutcome)
	case invocation.AdmissionFactID == "":
		return fmt.Errorf("%w: invocation %s carries no Goal Guard decision fact", ErrMutationNotAuthorized,
			request.InvocationID)
	case invocation.ExecutionID != request.ExecutionID || invocation.WorkID != request.WorkID ||
		invocation.GoalID != request.GoalID || invocation.GoalRevision != request.GoalRevision ||
		invocation.ActionID != request.ActionID || invocation.ToolID != request.ToolID ||
		invocation.MutationKind != request.MutationKind:
		return fmt.Errorf(
			"%w: the recorded invocation %s does not match the requested execution/work/goal/action/tool "+
				"identity", ErrMutationNotAuthorized, request.InvocationID)
	case invocation.TargetResource != request.TargetResourceID:
		return fmt.Errorf(
			"%w: the recorded invocation %s was admitted for target %q but the dispatch targets %q",
			ErrMutationNotAuthorized, request.InvocationID, invocation.TargetResource, request.TargetResourceID)
	case invocation.ActionIdentity != agentloop.WorkActionIdentity(request.ActionID, request.ToolID,
		request.TargetResourceID, request.Args):
		// the exact action identity the accepted loop persisted: ActionID, ToolID, target and the complete
		// canonicalised argument set. A changed argument or target is a different, unadmitted action.
		return fmt.Errorf(
			"%w: the recorded invocation %s was admitted for a different action payload (its action identity "+
				"covers the action, tool, target and every argument)", ErrMutationNotAuthorized,
			request.InvocationID)
	case invocation.AuthorizedArgsDigest == "":
		// a record written before the exact-argument fingerprint existed. The legacy ActionIdentity is not
		// injective over argument maps (#90 R3-P0-1), so it cannot prove the exact payload: fail closed rather
		// than infer a grant, and never mint one.
		return fmt.Errorf(
			"%w: invocation %s carries no authorized argument digest, so the exact argument set cannot be "+
				"proven; a legacy record is refused instead of inferred", ErrMutationNotAuthorized,
			request.InvocationID)
	case invocation.AuthorizedArgsDigest != agentloop.CanonicalActionArgsDigest(request.Args):
		// R3-P0-1: the discriminating check. Two different argument maps can share one legacy ActionIdentity
		// (unescaped `key=value;` concatenation), so admission requires the unambiguous argument fingerprint
		// written by the accepted loop for the exact admitted arguments.
		return fmt.Errorf(
			"%w: the recorded invocation %s was admitted for a different exact argument set (its canonical "+
				"argument digest differs), even if the legacy action identity matches", ErrMutationNotAuthorized,
			request.InvocationID)
	}
	return nil
}
