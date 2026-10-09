package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// The turn protocol is deliberately strict and tiny. A provider answer is one JSON object; anything else is a
// contract violation, so a model can never smuggle an action past the admission path by being vague.
const (
	// MaxTurnSummaryBytes bounds the human-readable summary of one turn.
	MaxTurnSummaryBytes = 4096
	// MaxTurnProposals bounds how many actions one turn may propose.
	MaxTurnProposals = 8
	// MaxProposalArgs bounds the argument map of one proposal.
	MaxProposalArgs = 16
	// MaxProposalArgBytes bounds one argument key or value.
	MaxProposalArgBytes = 512
)

// ProposedAction is one action a model turn proposes. It is a proposal only: the agent loop admits it before
// anything may happen (packet §5).
type ProposedAction struct {
	ActionID         string            `json:"action_id"`
	ToolID           string            `json:"tool_id"`
	TargetResourceID string            `json:"target_resource_id,omitempty"`
	Args             map[string]string `json:"args,omitempty"`
}

// ModelTurn is one parsed provider answer.
type ModelTurn struct {
	Final     bool             `json:"final"`
	Summary   string           `json:"summary"`
	Proposals []ProposedAction `json:"proposals,omitempty"`
}

// ParseModelTurn parses and validates one provider answer against the tools the caller declared. It fails
// closed: an undeclared tool, a final turn that still proposes work, or a turn that proposes nothing and does
// not close are all contract violations rather than silent no-ops.
func ParseModelTurn(text string, tools []ToolContract) (ModelTurn, error) {
	payload := stripFence(text)
	if strings.TrimSpace(payload) == "" {
		return ModelTurn{}, fmt.Errorf("%w: the provider answered with an empty body",
			ErrProviderContractViolation)
	}
	decoder := json.NewDecoder(bytes.NewReader([]byte(payload)))
	decoder.DisallowUnknownFields()
	var turn ModelTurn
	if err := decoder.Decode(&turn); err != nil {
		return ModelTurn{}, fmt.Errorf("%w: the provider answer is not the required JSON object: %v",
			ErrProviderContractViolation, err)
	}
	if decoder.More() {
		return ModelTurn{}, fmt.Errorf("%w: the provider answered with trailing content",
			ErrProviderContractViolation)
	}
	if len(turn.Summary) > MaxTurnSummaryBytes {
		return ModelTurn{}, fmt.Errorf("%w: the turn summary exceeds %d bytes",
			ErrProviderContractViolation, MaxTurnSummaryBytes)
	}
	if len(turn.Proposals) > MaxTurnProposals {
		return ModelTurn{}, fmt.Errorf("%w: the turn proposes %d actions, above the %d bound",
			ErrProviderContractViolation, len(turn.Proposals), MaxTurnProposals)
	}
	declared := map[string]bool{}
	for _, tool := range tools {
		declared[tool.ToolID] = true
	}
	for _, proposal := range turn.Proposals {
		if strings.TrimSpace(proposal.ActionID) == "" {
			return ModelTurn{}, fmt.Errorf("%w: a proposal has no action id", ErrProviderContractViolation)
		}
		if strings.TrimSpace(proposal.ToolID) == "" {
			return ModelTurn{}, fmt.Errorf("%w: proposal %s has no tool id", ErrProviderContractViolation,
				proposal.ActionID)
		}
		if len(tools) > 0 && !declared[proposal.ToolID] {
			return ModelTurn{}, fmt.Errorf(
				"%w: proposal %s names tool %q, which this work does not declare",
				ErrProviderContractViolation, proposal.ActionID, proposal.ToolID)
		}
		if len(proposal.Args) > MaxProposalArgs {
			return ModelTurn{}, fmt.Errorf("%w: proposal %s declares %d arguments, above the %d bound",
				ErrProviderContractViolation, proposal.ActionID, len(proposal.Args), MaxProposalArgs)
		}
		for key, value := range proposal.Args {
			if len(key) > MaxProposalArgBytes || len(value) > MaxProposalArgBytes {
				return ModelTurn{}, fmt.Errorf("%w: proposal %s has an oversized argument",
					ErrProviderContractViolation, proposal.ActionID)
			}
			if looksLikeSecret(value) {
				return ModelTurn{}, fmt.Errorf(
					"%w: proposal %s would carry a credential-shaped argument", ErrCredentialBoundary,
					proposal.ActionID)
			}
		}
	}
	switch {
	case turn.Final && len(turn.Proposals) > 0:
		return ModelTurn{}, fmt.Errorf(
			"%w: a final turn must not also propose %d action(s)", ErrProviderContractViolation,
			len(turn.Proposals))
	case !turn.Final && len(turn.Proposals) == 0:
		return ModelTurn{}, fmt.Errorf(
			"%w: the turn neither proposes an action nor closes the work", ErrProviderContractViolation)
	}
	return turn, nil
}

// stripFence removes one surrounding ```json ... ``` fence when the model wrapped its answer, which keeps the
// protocol usable without weakening the parse.
func stripFence(text string) string {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "```") {
		return trimmed
	}
	trimmed = strings.TrimPrefix(trimmed, "```")
	if idx := strings.Index(trimmed, "\n"); idx >= 0 {
		language := strings.TrimSpace(trimmed[:idx])
		if language == "" || strings.EqualFold(language, "json") {
			trimmed = trimmed[idx+1:]
		}
	}
	if idx := strings.LastIndex(trimmed, "```"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	return strings.TrimSpace(trimmed)
}
