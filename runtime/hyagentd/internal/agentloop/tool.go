package agentloop

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
)

// The tool boundary (packet §6/§7). A tool declares its capability explicitly; the loop never guesses
// read-only behaviour from a tool name, and a tool that is not declared cannot be invoked at all.
//
// Command result truthfulness (AGENTS.md "Validation command result truthfulness", #104/#105): a tool
// outcome must attest the resolution and the process invocation it actually performed. A tool cannot reach
// PASS by asserting a zero exit status and a satisfied assertion: the loop requires
//
//	executable resolved → process started → exit status accepted → semantic assertion satisfied
//
// and keeps TOOL_NOT_FOUND / COMMAND_FAILED / ASSERTION_FAILED / PASS distinguishable. A tool that cannot
// attest resolution or start fails closed instead of fabricating success.

// ToolRequest is what a tool may know about the authorized action.
type ToolRequest struct {
	InvocationID     string
	ExecutionID      string
	WorkID           string
	GoalID           string
	GoalRevision     int64
	ActionID         string
	TargetResourceID string
	Args             map[string]string
}

// ResolutionState is the command-resolution attestation: was a real executable/tool resolved?
type ResolutionState string

const (
	ResolutionResolved     ResolutionState = "RESOLVED"
	ResolutionNotFound     ResolutionState = "NOT_FOUND"
	ResolutionNotAttempted ResolutionState = "NOT_ATTEMPTED"
)

// SideEffectState is the tool's attestation about what happened to external state. It is deliberately
// independent of the command result state: a command that exits non-zero may still have changed state
// partially, and only the tool that performed the work can attest otherwise (#88 R2-P0-3).
type SideEffectState string

const (
	// SideEffectNotStarted: provably nothing was touched (unresolved command, refused start, no side effect
	// was attempted). Only this state keeps a mutation out of the uncertainty fence.
	SideEffectNotStarted SideEffectState = "NOT_STARTED"
	// SideEffectUnknown: the side effect may have partially happened. This is the fail-closed reading of a
	// started mutation that did not succeed.
	SideEffectUnknown SideEffectState = "UNKNOWN"
	// SideEffectApplied: the effect was applied.
	SideEffectApplied SideEffectState = "APPLIED"
)

// ToolOutcome is the raw outcome of one invocation. The loop turns it into a durable Result; the tool
// itself never decides authorization, evidence validity or acceptance.
type ToolOutcome struct {
	// Resolution and Started are the attestations the accepted rule requires. ResolutionNotAttempted (or an
	// empty value) means the tool did not prove it resolved anything; Started=false means no process or
	// exchange was actually started. Neither can be PASS, and TOOL_NOT_FOUND is reserved for
	// ResolutionNotFound.
	Resolution ResolutionState
	Started    bool
	// ResolvedExecutable / Transport record what was actually run and how (packet §19).
	ResolvedExecutable string
	Transport          string
	// ExitStatus is the resolved process/tool exit status. A non-zero status is COMMAND_FAILED.
	ExitStatus int
	// Stdout / Stderr are raw streams; the loop stores digests plus a bounded excerpt. Empty output is never
	// a PASS by itself, and a satisfied assertion with empty output is a legitimate PASS: absence of output
	// is not absence of execution.
	Stdout string
	Stderr string
	// Assertion names the semantic assertion that was evaluated, and AssertionSatisfied reports its
	// outcome. PASS requires resolution + start + an accepted exit status AND a satisfied assertion.
	Assertion          string
	AssertionSatisfied bool
	// Inconclusive marks a run whose result cannot be classified either way.
	Inconclusive bool
	// SideEffect states what the tool believes happened to external state. An empty value is
	// treated as UNKNOWN for a started mutation, which is the fail-closed reading.
	SideEffect SideEffectState
	// ProducedEvidence names evidence identities this invocation produced. Producing evidence is not
	// acceptance.
	ProducedEvidence []string
	Summary          string
	// Err reports that the invocation did not complete (transport failure, timeout, unavailable provider).
	// The loop decides retryability from the invocation's capability and from whether the process was
	// actually started: an incomplete MUTATION that did start is uncertain and is never blindly retried,
	// while a mutation whose process never started provably had no effect.
	Err error
}

// Tool is one declared capability.
type Tool interface {
	Spec() ToolSpec
	Invoke(ctx context.Context, req ToolRequest) ToolOutcome
}

// ToolRegistry holds the declared tools of one loop. Registration is fail-closed: an ambiguous capability
// declaration is rejected instead of being interpreted generously.
type ToolRegistry struct {
	tools map[string]Tool
	order []string
}

func NewToolRegistry(tools ...Tool) (*ToolRegistry, error) {
	registry := &ToolRegistry{tools: map[string]Tool{}}
	for _, tool := range tools {
		if err := registry.Register(tool); err != nil {
			return nil, err
		}
	}
	return registry, nil
}

func (r *ToolRegistry) Register(tool Tool) error {
	if tool == nil {
		return fmt.Errorf("%w: nil tool", ErrToolCapability)
	}
	spec := tool.Spec()
	if spec.ToolID == "" {
		return fmt.Errorf("%w: tool id is required", ErrToolCapability)
	}
	switch spec.Capability {
	case CapabilityReadOnly:
		if spec.MutationKind != "" || spec.GovernedMutationClass != "" {
			return fmt.Errorf("%w: read-only tool %s declares a mutation (%q/%q)", ErrToolCapability,
				spec.ToolID, spec.MutationKind, spec.GovernedMutationClass)
		}
	case CapabilityMutation:
		if spec.MutationKind == "" && spec.GovernedMutationClass == "" {
			return fmt.Errorf("%w: mutating tool %s must declare its mutation kind", ErrToolCapability,
				spec.ToolID)
		}
	default:
		return fmt.Errorf("%w: tool %s must declare READ_ONLY or MUTATION explicitly",
			ErrToolCapability, spec.ToolID)
	}
	if spec.RequiresResource && len(spec.ResponsibilityChecks) == 0 {
		return fmt.Errorf("%w: tool %s acts on a resource and must declare the responsibility dimensions it needs",
			ErrToolCapability, spec.ToolID)
	}
	if _, exists := r.tools[spec.ToolID]; exists {
		return fmt.Errorf("%w: tool %s is already registered", ErrInvalidRequest, spec.ToolID)
	}
	r.tools[spec.ToolID] = tool
	r.order = append(r.order, spec.ToolID)
	sort.Strings(r.order)
	return nil
}

func (r *ToolRegistry) Get(toolID string) (Tool, bool) {
	tool, ok := r.tools[toolID]
	return tool, ok
}

// Declares reports whether a tool id is declared by this loop. The uncertain-recovery path uses it to check
// that a claimed tool observation really refers to a declared inspection capability.
func (r *ToolRegistry) Declares(toolID string) bool {
	_, ok := r.tools[toolID]
	return ok
}

// Specs returns every declared spec in stable order, for context refresh and diagnostics.
func (r *ToolRegistry) Specs() []ToolSpec {
	out := make([]ToolSpec, 0, len(r.order))
	for _, id := range r.order {
		if tool, ok := r.tools[id]; ok {
			out = append(out, tool.Spec())
		}
	}
	return out
}

func (r *ToolRegistry) IDs() []string {
	out := make([]string, len(r.order))
	copy(out, r.order)
	return out
}

// --- process execution -----------------------------------------------------------------------------------

// ProcessResult is the outcome of one real process invocation. Resolution and Started are produced by the
// runner from actual operating-system operations, not asserted by a caller.
type ProcessResult struct {
	Resolution ResolutionState
	Started    bool
	Executable string
	ExitStatus int
	Stdout     string
	Stderr     string
	Err        error
}

// ProcessRunner resolves and runs one command. It exists so that resolution and process start are real,
// attributable operations; a deterministic runner may be injected, but a runner that cannot attest what it
// did must fail closed rather than report success.
type ProcessRunner interface {
	Run(ctx context.Context, executable string, args []string, dir string) ProcessResult
}

// OSProcessRunner is the production runner: it resolves through exec.LookPath and starts the process
// through os/exec, capturing exit status and output.
type OSProcessRunner struct{}

func (OSProcessRunner) Run(ctx context.Context, executable string, args []string, dir string) ProcessResult {
	resolved, err := exec.LookPath(executable)
	if err != nil {
		// the binary could not be resolved: TOOL_NOT_FOUND, never COMMAND_FAILED and never PASS
		return ProcessResult{Resolution: ResolutionNotFound, Executable: executable,
			ExitStatus: -1, Err: err}
	}
	command := exec.CommandContext(ctx, resolved, args...)
	if dir != "" {
		command.Dir = dir
	}
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		// resolved but never started: COMMAND_FAILED
		return ProcessResult{Resolution: ResolutionResolved, Started: false, Executable: resolved,
			ExitStatus: -1, Stdout: stdout.String(), Stderr: stderr.String(), Err: err}
	}
	waitErr := command.Wait()
	exitStatus := 0
	if command.ProcessState != nil {
		exitStatus = command.ProcessState.ExitCode()
	}
	if waitErr != nil {
		// A process that ran to completion with a rejected exit status is a *completed* command: the exit
		// status carries the failure and Err stays empty. Any other wait error means the process did not
		// complete (killed, cancelled, transport failure), which is what makes a mutation uncertain.
		if _, isExit := waitErr.(*exec.ExitError); !isExit {
			return ProcessResult{Resolution: ResolutionResolved, Started: true, Executable: resolved,
				ExitStatus: -1, Stdout: stdout.String(), Stderr: stderr.String(), Err: waitErr}
		}
	}
	return ProcessResult{Resolution: ResolutionResolved, Started: true, Executable: resolved,
		ExitStatus: exitStatus, Stdout: stdout.String(), Stderr: stderr.String()}
}

// CommandTool is a declared command tool. It runs a resolved executable either through an injected runner
// (for deterministic proofs) or through the real OSProcessRunner, and it evaluates a required semantic
// assertion. It can never reach PASS without resolution, process start and a satisfied assertion.
type CommandTool struct {
	ToolSpec
	// Command is the executable to resolve. Required when Run is not set.
	Command string
	Args    []string
	Dir     string
	// Runner performs resolution and invocation. When nil, OSProcessRunner is used.
	Runner ProcessRunner
	// Run may replace the command execution entirely (deterministic fixtures). A replaced execution must
	// still attest resolution and start, otherwise the outcome cannot be PASS.
	Run func(ctx context.Context, req ToolRequest) ToolOutcome
	// AssertionName names the semantic assertion and Assert evaluates it against the real process result.
	// Missing assertion evaluation means the assertion cannot be satisfied, so the outcome is
	// ASSERTION_FAILED — never PASS.
	AssertionName string
	Assert        func(result ProcessResult) bool
}

func (c CommandTool) Spec() ToolSpec { return c.ToolSpec }

func (c CommandTool) Invoke(ctx context.Context, req ToolRequest) ToolOutcome {
	if c.Run != nil {
		return c.Run(ctx, req)
	}
	if c.Command == "" {
		// no execution route configured: fail closed, and never claim the tool was missing
		return ToolOutcome{Resolution: ResolutionNotAttempted, Started: false, ExitStatus: -1,
			Transport: "local", Assertion: c.AssertionName, SideEffect: SideEffectNotStarted,
			Err: errors.New("tool has no command and no runner: it cannot be executed")}
	}
	runner := c.Runner
	if runner == nil {
		runner = OSProcessRunner{}
	}
	result := runner.Run(ctx, c.Command, c.Args, c.Dir)
	outcome := ToolOutcome{
		Resolution:         result.Resolution,
		Started:            result.Started,
		ResolvedExecutable: result.Executable,
		Transport:          "local",
		ExitStatus:         result.ExitStatus,
		Stdout:             result.Stdout,
		Stderr:             result.Stderr,
		Assertion:          c.AssertionName,
		Err:                result.Err,
		Summary:            "ran " + result.Executable,
	}
	if result.Resolution == ResolutionNotFound {
		outcome.Summary = "could not resolve " + c.Command
		outcome.SideEffect = SideEffectNotStarted
		return outcome
	}
	if !result.Started {
		outcome.Summary = "failed to start " + result.Executable
		outcome.SideEffect = SideEffectNotStarted
		return outcome
	}
	if c.Assert == nil {
		outcome.Summary = "no assertion could be evaluated for " + result.Executable
		outcome.SideEffect = declaredSideEffect(outcome)
		return outcome
	}
	outcome.AssertionSatisfied = c.Assert(result)
	outcome.SideEffect = declaredSideEffect(outcome)
	return outcome
}

// SideEffectBasis records why the loop is willing to act on a side-effect attestation. Only a state the loop
// derived itself, or a state the transport observed for a fully successful action, is trusted. A tool's own
// claim about a started, unsuccessful action is recorded for audit but cannot open the retry fence
// (#88 R3-P0-2).
type SideEffectBasis string

const (
	// SideEffectBasisNotStarted: the loop observed that nothing was started, so no external state can have
	// changed. This is derived from the invocation attestation, never from a tool's claim.
	SideEffectBasisNotStarted SideEffectBasis = "LOOP_DERIVED_NOT_STARTED"
	// SideEffectBasisTransportApplied: a started, fully attested successful action applied its effect.
	SideEffectBasisTransportApplied SideEffectBasis = "TRANSPORT_OBSERVED_APPLIED"
	// SideEffectBasisUnverified: the tool claims a side-effect state the loop cannot independently verify.
	// A started action with this basis is treated as UNKNOWN for fencing purposes, whatever it declares.
	SideEffectBasisUnverified SideEffectBasis = "SELF_REPORTED_UNVERIFIED"
)

// declaredSideEffect is the tool's own attestation, derived only from the transport facts this tool observed.
// It never claims "nothing happened" for a process that was started: such an over-claim would be a bypass.
func declaredSideEffect(outcome ToolOutcome) SideEffectState {
	if !outcome.Started {
		return SideEffectNotStarted
	}
	if outcome.Resolution == ResolutionResolved && outcome.Err == nil && outcome.ExitStatus == 0 &&
		outcome.AssertionSatisfied {
		return SideEffectApplied
	}
	return SideEffectUnknown
}

// TrustedSideEffect derives the side-effect state the loop is willing to act on, together with the basis that
// justifies trusting it. A started action without an independent, accepted proof of "no effect" stays UNKNOWN:
// self-reported NOT_STARTED is insufficient, because a partially applied mutation is indistinguishable from it
// (#88 R3-P0-2). The loop owns no such independent proof today, so a started non-PASS mutation is always
// fenced.
func TrustedSideEffect(outcome ToolOutcome, resultState ResultState) (SideEffectState, SideEffectBasis) {
	if !outcome.Started {
		// the loop itself attests that nothing was started (unresolved executable, refused start, no route)
		return SideEffectNotStarted, SideEffectBasisNotStarted
	}
	if resultState == ResultPass && outcome.Resolution == ResolutionResolved && outcome.Err == nil &&
		outcome.ExitStatus == 0 && outcome.AssertionSatisfied {
		return SideEffectApplied, SideEffectBasisTransportApplied
	}
	return SideEffectUnknown, SideEffectBasisUnverified
}

// HTTPProbeTool is a read-only tool that only establishes a connection to an endpoint. Calling a service is
// a relation: it can never create ownership or responsibility (packet §21, TPR-MODEL-005).
//
// A probe must perform a real exchange. A missing probe transport fails closed: it never fabricates
// reachability.
type HTTPProbeTool struct {
	ToolSpec
	Probe func(ctx context.Context, endpoint string) (bool, error)
}

func (t HTTPProbeTool) Spec() ToolSpec { return t.ToolSpec }

func (t HTTPProbeTool) Invoke(ctx context.Context, req ToolRequest) ToolOutcome {
	endpoint := req.Args["endpoint"]
	if t.Probe == nil {
		return ToolOutcome{Resolution: ResolutionNotAttempted, Started: false, ExitStatus: -1,
			Transport: "local-http", Assertion: "endpoint answers",
			Err: errors.New("probe transport is not configured: no exchange was performed")}
	}
	ok, err := t.Probe(ctx, endpoint)
	if err != nil {
		// the exchange was started but did not complete: COMMAND_FAILED, not a fabricated PASS
		return ToolOutcome{Resolution: ResolutionResolved, Started: true,
			ResolvedExecutable: "http-probe:" + endpoint, Transport: "local-http", ExitStatus: -1,
			Assertion: "endpoint answers", SideEffect: SideEffectNotStarted, Err: err}
	}
	return ToolOutcome{Resolution: ResolutionResolved, Started: true,
		ResolvedExecutable: "http-probe:" + endpoint, Transport: "local-http", ExitStatus: 0,
		Assertion: "endpoint answers", AssertionSatisfied: ok,
		Stdout: "reachable=" + fmt.Sprint(ok), Summary: "probed " + endpoint + " (relation only)"}
}
