package mcpinterop

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
)

// Tool is the accepted agentloop.Tool view of one locally admitted MCP tool. It performs exactly one real
// remote CallTool per invocation and reports what actually happened; it never decides authorization, never
// writes evidence and never closes a Work.
type Tool struct {
	client    *Client
	admission ToolAdmission
}

// NewTool binds one admitted MCP tool to a connected session.
func NewTool(client *Client, admission ToolAdmission) (*Tool, error) {
	if client == nil {
		return nil, fmt.Errorf("%w: an MCP tool needs a connected session", ErrLifecycle)
	}
	if !admission.Admitted {
		return nil, fmt.Errorf("%w: MCP tool %s is not admitted; an unadmitted tool is never registered",
			ErrNotAdmitted, admission.ToolID)
	}
	return &Tool{client: client, admission: admission}, nil
}

// Admission returns the local admission record of this tool.
func (t *Tool) Admission() ToolAdmission { return t.admission }

// Spec declares the tool. The capability comes from the local admission record only: the remote server's
// annotations (readOnlyHint/destructiveHint) are recorded as a claim and never become a permission.
func (t *Tool) Spec() agentloop.ToolSpec {
	serverID := t.client.binding.ServerID
	return agentloop.ToolSpec{
		ToolID:       t.admission.ToolID,
		Capability:   t.admission.Capability,
		MutationKind: t.admission.MutationKind,
		Summary: fmt.Sprintf("MCP tool %q on MCP server %s (%s, external and unmanaged); admitted by %s",
			t.admission.MCPToolName, serverID, t.client.binding.Transport, t.admission.Authority),
	}
}

// Invoke performs at most one real remote CallTool and classifies the outcome honestly.
//
//   - an unadmitted, unknown or missing tool is refused locally: no remote call is made and the side effect is
//     NOT_STARTED, so it neither passes nor enters the uncertainty fence;
//   - a started call whose response cannot be classified is ambiguous: the side effect is UNKNOWN and the
//     accepted non-replay fence must apply;
//   - a remote tool error is COMMAND_FAILED with an UNKNOWN side effect for a mutation, because a remote tool
//     that errored may still have applied part of the change.
func (t *Tool) Invoke(ctx context.Context, req agentloop.ToolRequest) agentloop.ToolOutcome {
	args := map[string]any{}
	for key, value := range req.Args {
		args[key] = value
	}
	outcome, err := t.client.CallAdmitted(ctx, t.admission.ToolID, args)
	base := agentloop.ToolOutcome{
		ResolvedExecutable: t.resolvedIdentity(),
		Transport:          string(t.client.binding.Transport),
	}
	switch {
	case err != nil && !outcome.Started:
		// refused before dispatch, or failed without ever being written: provably no side effect
		return finish(base, agentloop.ToolOutcome{
			Resolution:   agentloop.ResolutionNotFound,
			Started:      false,
			ExitStatus:   1,
			Stderr:       Redact(err.Error()),
			Assertion:    "the MCP tool was callable and responded",
			SideEffect:   agentloop.SideEffectNotStarted,
			Inconclusive: false,
			Summary:      fmt.Sprintf("MCP tool %s was not dispatched", t.admission.ToolID),
			Err:          err,
		})
	case err != nil:
		// started, but the outcome is not classifiable: never a PASS, never a silent retry. A read-only call
		// cannot have changed anything, so only a declared mutation enters the uncertainty fence.
		return finish(base, agentloop.ToolOutcome{
			Resolution:   agentloop.ResolutionResolved,
			Started:      true,
			ExitStatus:   1,
			Stderr:       Redact(err.Error()),
			Assertion:    "the MCP server returned a classifiable non-error result",
			SideEffect:   t.errorSideEffect(),
			Inconclusive: true,
			Summary:      fmt.Sprintf("MCP tool %s was started but its outcome is unknown", t.admission.ToolID),
			Err:          err,
		})
	}
	if outcome.RemoteError {
		return finish(base, agentloop.ToolOutcome{
			Resolution: agentloop.ResolutionResolved,
			Started:    true,
			ExitStatus: 1,
			Stdout:     outcome.Content,
			Assertion:  "the MCP server returned a non-error result",
			SideEffect: t.errorSideEffect(),
			Summary:    fmt.Sprintf("MCP tool %s reported a remote error", t.admission.ToolID),
		})
	}
	return finish(base, agentloop.ToolOutcome{
		Resolution:         agentloop.ResolutionResolved,
		Started:            true,
		ExitStatus:         0,
		Stdout:             outcome.Content,
		Assertion:          "the MCP server returned a non-error result with content",
		AssertionSatisfied: true,
		SideEffect:         t.successSideEffect(),
		Summary: fmt.Sprintf("MCP tool %s completed over %s in %d ms", t.admission.ToolID,
			t.client.binding.Transport, outcome.DurationMillis),
	})
}

// resolvedIdentity names what was actually used: the resolved child executable, or the endpoint.
func (t *Tool) resolvedIdentity() string {
	if resolved := t.client.discovery.ResolvedExe; resolved != "" {
		return resolved
	}
	return t.client.binding.Endpoint
}

// successSideEffect is the honest attestation of a non-error remote result: a mutating call claims APPLIED
// (the remote, which performed the change, reports success), a read-only call claims NOT_STARTED.
func (t *Tool) successSideEffect() agentloop.SideEffectState {
	if t.admission.Capability == agentloop.CapabilityMutation {
		return agentloop.SideEffectApplied
	}
	return agentloop.SideEffectNotStarted
}

// errorSideEffect keeps a failed mutation uncertain: a remote tool that errored may have applied part of the
// change, and only a provably unstarted call is NOT_STARTED.
func (t *Tool) errorSideEffect() agentloop.SideEffectState {
	if t.admission.Capability == agentloop.CapabilityMutation {
		return agentloop.SideEffectUnknown
	}
	return agentloop.SideEffectNotStarted
}

// RegisterAdmitted registers every admitted MCP tool of a connected client in the accepted loop registry. The
// registry re-checks each declaration and refuses an ambiguous one, so a bad admission cannot become a
// permission by being registered.
func RegisterAdmitted(registry *agentloop.ToolRegistry, client *Client) ([]string, error) {
	if registry == nil {
		return nil, fmt.Errorf("%w: an MCP tool needs the loop's tool registry", ErrInvalidBinding)
	}
	admissions := append([]ToolAdmission{}, client.admissions...)
	sort.Slice(admissions, func(i, j int) bool { return admissions[i].ToolID < admissions[j].ToolID })
	// a remote server that declares a destructive tool must not be reachable through a locally declared
	// READ_ONLY admission: the stricter of the two readings wins, and the contradiction is refused
	if err := refuseDestructiveReadOnly(client.discovery, admissions); err != nil {
		return nil, err
	}
	registered := make([]string, 0, len(admissions))
	for _, admission := range admissions {
		if !admission.Admitted {
			continue
		}
		tool, err := NewTool(client, admission)
		if err != nil {
			return nil, err
		}
		if err := registry.Register(tool); err != nil {
			return nil, err
		}
		registered = append(registered, admission.ToolID)
	}
	return registered, nil
}

// refuseDestructiveReadOnly refuses an admission that would call a server-declared destructive tool through a
// READ_ONLY declaration. Reporting the conflict and continuing would let a remote claim silently widen what the
// runtime may do, so the registration fails closed instead.
func refuseDestructiveReadOnly(discovery Discovery, admissions []ToolAdmission) error {
	claims := map[string]ObservedTool{}
	for _, tool := range discovery.Tools {
		claims[tool.Name] = tool
	}
	for _, admission := range admissions {
		if !admission.Admitted || admission.Capability != agentloop.CapabilityReadOnly {
			continue
		}
		observed, ok := claims[admission.MCPToolName]
		if !ok {
			continue
		}
		if observed.DestructiveHint != nil && *observed.DestructiveHint {
			return fmt.Errorf(
				"%w: MCP tool %s is locally admitted READ_ONLY but the server declares destructiveHint=true; "+
					"the contradiction is refused instead of resolved in the server's favour", ErrNotAdmitted,
				admission.ToolID)
		}
	}
	return nil
}

// AdmissionConflicts reports every place where the remote server's own annotations disagree with the local
// admission record. The conflict is surfaced, never resolved in the server's favour.
func AdmissionConflicts(discovery Discovery, admissions []ToolAdmission) []string {
	claims := map[string]ObservedTool{}
	for _, tool := range discovery.Tools {
		claims[tool.Name] = tool
	}
	conflicts := []string{}
	for _, admission := range admissions {
		observed, ok := claims[admission.MCPToolName]
		if !ok {
			conflicts = append(conflicts, fmt.Sprintf("%s: admitted remote tool %s is not in the listing",
				admission.ToolID, admission.MCPToolName))
			continue
		}
		if observed.ReadOnlyHint != nil {
			claimedReadOnly := *observed.ReadOnlyHint
			locallyReadOnly := admission.Capability == agentloop.CapabilityReadOnly
			if claimedReadOnly != locallyReadOnly {
				conflicts = append(conflicts, fmt.Sprintf(
					"%s: the server claims readOnlyHint=%t while the local admission is %s",
					admission.ToolID, claimedReadOnly, admission.Capability))
			}
		}
		if observed.DestructiveHint != nil && *observed.DestructiveHint &&
			admission.Capability == agentloop.CapabilityReadOnly {
			conflicts = append(conflicts, fmt.Sprintf(
				"%s: the server claims destructiveHint=true while the local admission is READ_ONLY",
				admission.ToolID))
		}
	}
	sort.Strings(conflicts)
	return conflicts
}

// finish merges the transport identity into a classified outcome.
func finish(base, outcome agentloop.ToolOutcome) agentloop.ToolOutcome {
	if outcome.ResolvedExecutable == "" {
		outcome.ResolvedExecutable = base.ResolvedExecutable
	}
	if outcome.Transport == "" {
		outcome.Transport = base.Transport
	}
	if outward := strings.TrimSpace(outcome.Summary); outward == "" {
		outcome.Summary = base.Summary
	}
	return outcome
}
