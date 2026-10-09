package provider

import (
	"fmt"
	"sort"
	"strings"
)

// TurnContext is the minimal provider-visible context. Every field is derived from current durable facts by
// the caller: the provider's own session history is integration state, never the source of truth
// (technology-selection-v3.md §11, packet §25 of the #88 contract).
type TurnContext struct {
	GoalID           string
	GoalRevision     int64
	GuardState       string
	WorkID           string
	WorkState        string
	WorkClass        string
	AllowedWork      []string
	ForbiddenWork    []string
	BlockedWork      []string
	BlockerID        string
	BlockerReason    string
	RequiredEvidence []string
	StopConditions   []string
	RecentEvidence   []string
	Tools            []ToolContract
}

// SystemPrompt is the fixed protocol instruction. It is versioned so a change is reviewable.
const SystemPrompt = `You are one HyAgent provider turn. Answer with exactly one JSON object and nothing else.
Required schema: {"final": <bool>, "summary": <string>, "proposals": [{"action_id": <string>, "tool_id": <string>, "target_resource_id": <string>, "args": {<string>: <string>}}]}
Rules:
- propose only tools listed in the user message;
- a turn that completes the work sets "final": true and proposes nothing;
- a turn that still needs work sets "final": false and proposes at least one action;
- never invent tool ids, never include credentials or secrets, and never claim that work is done when it is not.
`

// BuildUserPrompt renders the durable context deterministically, so two runs over the same facts produce the
// same prompt and a test can assert it.
func BuildUserPrompt(turn TurnContext) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Goal: %s\n", fallback(turn.GoalID, "<unset>"))
	fmt.Fprintf(&b, "Goal revision: %d\n", turn.GoalRevision)
	fmt.Fprintf(&b, "Guard state: %s\n", fallback(turn.GuardState, "<unset>"))
	fmt.Fprintf(&b, "Work: %s (state %s", fallback(turn.WorkID, "<unset>"), fallback(turn.WorkState, "<unset>"))
	if turn.WorkClass != "" {
		fmt.Fprintf(&b, ", class %s", turn.WorkClass)
	}
	b.WriteString(")\n")
	writeList(&b, "Allowed work", turn.AllowedWork)
	writeList(&b, "Forbidden work", turn.ForbiddenWork)
	writeList(&b, "Blocked work", turn.BlockedWork)
	if turn.BlockerID != "" || turn.BlockerReason != "" {
		fmt.Fprintf(&b, "Blocker: %s %s\n", turn.BlockerID, turn.BlockerReason)
	}
	writeList(&b, "Required evidence", turn.RequiredEvidence)
	writeList(&b, "Recent evidence", turn.RecentEvidence)
	writeList(&b, "Stop conditions", turn.StopConditions)
	if len(turn.Tools) == 0 {
		b.WriteString("Declared tools: none (this turn may only close the work)\n")
	} else {
		b.WriteString("Declared tools:\n")
		tools := append([]ToolContract{}, turn.Tools...)
		sort.Slice(tools, func(i, j int) bool { return tools[i].ToolID < tools[j].ToolID })
		for _, tool := range tools {
			fmt.Fprintf(&b, "- %s capability=%s", tool.ToolID, fallback(tool.Capability, "<unstated>"))
			if tool.MutationKind != "" {
				fmt.Fprintf(&b, " mutation_kind=%s", tool.MutationKind)
			}
			if tool.Governed {
				b.WriteString(" governed=true")
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

func writeList(b *strings.Builder, label string, values []string) {
	if len(values) == 0 {
		fmt.Fprintf(b, "%s: none\n", label)
		return
	}
	sorted := append([]string{}, values...)
	sort.Strings(sorted)
	fmt.Fprintf(b, "%s: %s\n", label, strings.Join(sorted, ", "))
}

func fallback(value, whenEmpty string) string {
	if strings.TrimSpace(value) == "" {
		return whenEmpty
	}
	return value
}
