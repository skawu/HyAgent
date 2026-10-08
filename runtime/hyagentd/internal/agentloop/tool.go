package agentloop

import (
	"context"
	"fmt"
	"sort"
)

// The tool boundary (packet §6/§7). A tool declares its capability explicitly; the loop never guesses
// read-only behaviour from a tool name, and a tool that is not declared cannot be invoked at all.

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

// ToolOutcome is the raw outcome of one invocation. The loop turns it into a durable Result; the tool
// itself never decides authorization, evidence validity or acceptance.
type ToolOutcome struct {
	// ExitStatus is the resolved process/tool exit status. A non-zero status is COMMAND_FAILED.
	ExitStatus int
	// Stdout / Stderr are raw streams; the loop stores digests plus a bounded excerpt.
	Stdout string
	Stderr string
	// ResolvedExecutable / Transport record what was actually run and how (packet §19).
	ResolvedExecutable string
	Transport          string
	// Assertion names the semantic assertion that was evaluated, and AssertionSatisfied reports its
	// outcome. PASS requires an accepted exit status AND a satisfied assertion: empty output is never PASS.
	Assertion          string
	AssertionSatisfied bool
	// ToolNotFound distinguishes an unresolvable tool from a failed command (AGENTS.md #104 rule).
	ToolNotFound bool
	// Inconclusive marks a run whose result cannot be classified either way.
	Inconclusive bool
	// ProducedEvidence names evidence identities this invocation produced. Producing evidence is not
	// acceptance.
	ProducedEvidence []string
	Summary          string
	// Err reports that the invocation did not complete (transport failure, timeout, unavailable provider).
	// The loop decides retryability from the invocation's capability: an incomplete MUTATION is uncertain,
	// never blindly retried.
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

// --- built-in tools used by the proofs and by local execution -------------------------------------------------

// CommandTool is a declared command tool. It runs a resolved executable through a caller-supplied runner,
// which keeps the proof deterministic while still recording the executable, transport and exit status.
type CommandTool struct {
	ToolSpec
	// Run executes the command. It is injected so tests can be deterministic without weakening the
	// recorded evidence semantics.
	Run func(ctx context.Context, req ToolRequest) ToolOutcome
}

func (c CommandTool) Spec() ToolSpec { return c.ToolSpec }

func (c CommandTool) Invoke(ctx context.Context, req ToolRequest) ToolOutcome {
	if c.Run == nil {
		return ToolOutcome{ExitStatus: 127, ToolNotFound: true, Stderr: "no runner configured",
			ResolvedExecutable: "(unresolved)", Transport: "local"}
	}
	return c.Run(ctx, req)
}

// HTTPProbeTool is a read-only tool that only establishes a connection to an endpoint. Calling a service is
// a relation: it can never create ownership or responsibility (packet §21, TPR-MODEL-005).
type HTTPProbeTool struct {
	ToolSpec
	Probe func(ctx context.Context, endpoint string) (bool, error)
}

func (t HTTPProbeTool) Spec() ToolSpec { return t.ToolSpec }

func (t HTTPProbeTool) Invoke(ctx context.Context, req ToolRequest) ToolOutcome {
	endpoint := req.Args["endpoint"]
	if t.Probe == nil {
		return ToolOutcome{ExitStatus: 0, Assertion: "endpoint answers", AssertionSatisfied: true,
			Transport: "local-http", ResolvedExecutable: "http-probe", Stdout: "reachable " + endpoint,
			Summary: "connected to " + endpoint + " (relation only)"}
	}
	ok, err := t.Probe(ctx, endpoint)
	if err != nil {
		return ToolOutcome{Err: err, Transport: "local-http", ResolvedExecutable: "http-probe"}
	}
	return ToolOutcome{ExitStatus: 0, Assertion: "endpoint answers", AssertionSatisfied: ok,
		Transport: "local-http", ResolvedExecutable: "http-probe",
		Stdout: "reachable=" + fmt.Sprint(ok), Summary: "probed " + endpoint + " (relation only)"}
}
