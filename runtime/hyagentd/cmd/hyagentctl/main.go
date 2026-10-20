// Command hyagentctl is the minimal Human-facing surface of the first trial-able version.
//
// It exists so a Human can carry one real goal to acceptance without a desktop client:
//
//	hyagentctl plan   --workspace <root> --plan plan.json [--ownership ownership.json]
//	hyagentctl run    --workspace <root> --plan plan.json [--ownership ownership.json] [--allow a,b,c]
//	hyagentctl status --workspace <root> --plan plan.json
//	hyagentctl accept --workspace <root> --goal <id> --actor <name> --note <text>
//
// The plan file is the Human-confirmed decision: the CLI never decomposes a goal on its own, and it never
// reports a step as successful unless the loop itself completed it.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialaccept"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialdecompose"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialrun"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialtools"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	if err := run(context.Background(), os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "hyagentctl: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `hyagentctl — minimal surface for the first trial-able version

  plan   --workspace <root> --plan <file.json> [--ownership <file.json>]
  run    --workspace <root> --plan <file.json> [--ownership <file.json>] [--allow a,b,c]
  status --workspace <root> --plan <file.json>
  draft  --workspace <root> --goal <id> --statement <text> --proposals <file.json> --out <file.json>
  accept --workspace <root> --goal <id> --actor <name> --note <text>
`)
}

func run(ctx context.Context, command string, args []string) error {
	switch command {
	case "plan":
		return cmdPlan(args)
	case "run":
		return cmdRun(ctx, args)
	case "status":
		return cmdStatus(args)
	case "draft":
		return cmdDraft(args)
	case "accept":
		return cmdAccept(ctx, args)
	default:
		usage()
		return fmt.Errorf("unknown command %q", command)
	}
}

func flagValue(args []string, name string) (string, bool) {
	prefix := "--" + name + "="
	for _, arg := range args {
		if strings.HasPrefix(arg, prefix) {
			return strings.TrimPrefix(arg, prefix), true
		}
	}
	for i, arg := range args {
		if arg == "--"+name && i+1 < len(args) {
			return args[i+1], true
		}
	}
	return "", false
}

func requireFlag(args []string, name string) (string, error) {
	value, ok := flagValue(args, name)
	if !ok || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("--%s is required", name)
	}
	return value, nil
}

// readJSONFile reads one JSON document. A UTF-8 BOM is stripped: Windows PowerShell's Set-Content writes
// one by default, and a plan a Human produced with it must not be rejected as unparseable.
func readJSONFile(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	return json.Unmarshal(data, out)
}

func loadPlan(path string) (trialrun.Plan, error) {
	var plan trialrun.Plan
	if err := readJSONFile(path, &plan); err != nil {
		return plan, fmt.Errorf("parsing the plan: %w", err)
	}
	return plan, nil
}

// loadOwnership reads an optional ownership declaration. A plan without one still runs, and every
// resource-acting step is then refused by the accepted responsibility gate.
func loadOwnership(args []string) (*trialrun.Ownership, error) {
	path, ok := flagValue(args, "ownership")
	if !ok || strings.TrimSpace(path) == "" {
		return nil, nil
	}
	var ownership trialrun.Ownership
	if err := readJSONFile(path, &ownership); err != nil {
		return nil, fmt.Errorf("parsing the ownership declaration: %w", err)
	}
	if err := ownership.Validate(); err != nil {
		return nil, err
	}
	return &ownership, nil
}

func toolsFor(workspace string, allow []string) ([]agentloop.Tool, error) {
	set, err := trialtools.New(trialtools.Options{Root: workspace, Allowlist: allow})
	if err != nil {
		return nil, fmt.Errorf("preparing the trial tools: %w", err)
	}
	return set.Tools(), nil
}

func cmdPlan(args []string) error {
	planPath, err := requireFlag(args, "plan")
	if err != nil {
		return err
	}
	plan, err := loadPlan(planPath)
	if err != nil {
		return err
	}
	if err := plan.Validate(); err != nil {
		return err
	}
	ownership, err := loadOwnership(args)
	if err != nil {
		return err
	}
	fmt.Printf("goal %s — %s\n", plan.GoalID, plan.Contract.ExpectedOutcome)
	fmt.Printf("scope %v · required evidence %v\n", plan.Contract.Scope, plan.Contract.RequiredEvidence)
	if ownership != nil {
		fmt.Printf("ownership %s (%s, %s) resting on %s\n", ownership.ResourceID, ownership.Party,
			ownership.PartyRef, ownership.HumanEvidenceRef)
	} else {
		fmt.Println("ownership NOT DECLARED — resource-acting steps will be refused")
	}
	fmt.Printf("steps %d\n", len(plan.Steps))
	for i, step := range plan.Steps {
		fmt.Printf("  %d. %s [%s] %s%s\n", i+1, step.WorkID, step.ActionClass, step.ToolID,
			mutationSuffix(step.MutatesWorkspace))
	}
	return nil
}

func mutationSuffix(mutates bool) string {
	if mutates {
		return " (mutates)"
	}
	return ""
}

func cmdRun(ctx context.Context, args []string) error {
	workspace, err := requireFlag(args, "workspace")
	if err != nil {
		return err
	}
	planPath, err := requireFlag(args, "plan")
	if err != nil {
		return err
	}
	plan, err := loadPlan(planPath)
	if err != nil {
		return err
	}
	ownership, err := loadOwnership(args)
	if err != nil {
		return err
	}
	tools, err := toolsFor(workspace, allowList(flagValue(args, "allow")))
	if err != nil {
		return err
	}
	results, err := trialrun.Execute(ctx, workspace, plan, ownership, tools)
	if err != nil {
		return err
	}
	return report(results)
}

func report(results []trialrun.StepResult) error {
	incomplete := 0
	for _, result := range results {
		state := string(result.Outcome.WorkState)
		stop := string(result.Outcome.StopReason)
		if result.Err != nil {
			state, stop = "ERROR", result.Err.Error()
		}
		status := "ok"
		if !result.Completed() {
			status = "INCOMPLETE"
			incomplete++
		}
		fmt.Printf("%-28s %-12s %-22s %s\n", result.Step.WorkID, state, stop, status)
		for _, reason := range result.Outcome.Reasons {
			fmt.Printf("    reason: %s\n", reason)
		}
	}
	if incomplete > 0 {
		return fmt.Errorf("%d of %d steps did not complete", incomplete, len(results))
	}
	fmt.Printf("all %d steps completed\n", len(results))
	return nil
}

func cmdStatus(args []string) error {
	workspace, err := requireFlag(args, "workspace")
	if err != nil {
		return err
	}
	planPath, err := requireFlag(args, "plan")
	if err != nil {
		return err
	}
	plan, err := loadPlan(planPath)
	if err != nil {
		return err
	}
	if err := plan.Validate(); err != nil {
		return err
	}
	tools, err := toolsFor(workspace, nil)
	if err != nil {
		return err
	}
	session, err := trialrun.OpenSession(context.Background(), workspace, plan, nil, tools, trialrun.Runner{})
	if err != nil {
		return err
	}
	defer func() { _ = session.Close() }()
	for _, step := range plan.Steps {
		line, err := session.Status(context.Background(), step.WorkID)
		if err != nil {
			fmt.Printf("%-28s UNREADABLE %v\n", step.WorkID, err)
			continue
		}
		fmt.Println(line)
	}
	return nil
}

// cmdDraft maps proposals into a candidate plan. It never executes anything: the output is a file a Human
// reviews, edits and confirms before `run` will touch it.
func cmdDraft(args []string) error {
	workspace, err := requireFlag(args, "workspace")
	if err != nil {
		return err
	}
	goalID, err := requireFlag(args, "goal")
	if err != nil {
		return err
	}
	statement, err := requireFlag(args, "statement")
	if err != nil {
		return err
	}
	proposalsPath, err := requireFlag(args, "proposals")
	if err != nil {
		return err
	}
	outPath, err := requireFlag(args, "out")
	if err != nil {
		return err
	}
	var proposals []agentloop.ToolProposal
	if err := readJSONFile(proposalsPath, &proposals); err != nil {
		return fmt.Errorf("parsing the proposals: %w", err)
	}
	tools, err := toolsFor(workspace, nil)
	if err != nil {
		return err
	}
	specs := make([]agentloop.ToolSpec, 0, len(tools))
	for _, tool := range tools {
		specs = append(specs, tool.Spec())
	}
	// The trial goal contract is minimal on purpose: the Human owns the contract, and this draft path
	// only maps proposals inside it.
	contract := goalguard.GoalContract{
		Why:              statement,
		StateChange:      statement,
		ExpectedOutcome:  statement,
		Scope:            []string{"work.trial"},
		RequiredEvidence: []string{"ev.trial"},
	}
	candidate, err := trialdecompose.ProviderDecomposer{
		Turn: func(_ context.Context, _ trialdecompose.Prompt) ([]agentloop.ToolProposal, error) {
			return proposals, nil
		},
	}.Decompose(context.Background(), trialdecompose.Request{
		GoalID: goalID, Statement: statement, Contract: contract, Tools: specs,
	})
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(candidate, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding the candidate: %w", err)
	}
	if err := os.WriteFile(outPath, encoded, 0o600); err != nil {
		return fmt.Errorf("writing the candidate: %w", err)
	}
	fmt.Printf("candidate %s — %s\n", outPath, candidate.Rationale)
	for _, dropped := range candidate.Dropped {
		fmt.Printf("  dropped: %s\n", dropped)
	}
	fmt.Println("this is a candidate: review it, then confirm it as a plan before running")
	return nil
}

func cmdAccept(ctx context.Context, args []string) error {
	workspace, err := requireFlag(args, "workspace")
	if err != nil {
		return err
	}
	goalID, err := requireFlag(args, "goal")
	if err != nil {
		return err
	}
	actor, err := requireFlag(args, "actor")
	if err != nil {
		return err
	}
	note, err := requireFlag(args, "note")
	if err != nil {
		return err
	}
	factID, err := trialaccept.Record(ctx, workspace, trialaccept.Request{GoalID: goalID, Actor: actor, Note: note})
	if err != nil {
		return err
	}
	fmt.Printf("recorded %s for goal %s by %s\n", factID, goalID, actor)
	return nil
}

// allowList splits a comma-separated allow-list, dropping empties. An absent flag means the empty
// allow-list, which refuses every command: the fail-closed default.
func allowList(raw string, ok bool) []string {
	if !ok || strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	sort.Strings(out)
	return out
}
