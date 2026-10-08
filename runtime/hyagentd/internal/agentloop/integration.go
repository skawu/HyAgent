package agentloop

import (
	"context"
	"fmt"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/realization"
)

// Requirement Realization integration (packet §18/§33, #101 + #123).
//
// The loop writes Results and Produced Evidence and may request Validation. It can never write Acceptance:
// the narrow interface below has no acceptance method at all, so "tool success => acceptance" is not a
// discipline the loop must remember — it is structurally impossible.

// ValidationRequest asks Requirement Realization to validate one evidence requirement.
type ValidationRequest struct {
	ValidationID          string
	RequirementID         string
	MechanismID           string
	EvidenceRequirementID string
	Rule                  string
	EvidenceRefs          []string
}

// ValidationOutcome reports the validation verdict. PASS here is a validation result, not acceptance.
type ValidationOutcome struct {
	ValidationID string
	Result       string
	Reason       string
	Passed       bool
}

// ValidationRunner is the only Requirement Realization surface the loop may use.
type ValidationRunner interface {
	RunValidation(ctx context.Context, req ValidationRequest) (ValidationOutcome, error)
	RequirementAccepted(ctx context.Context, requirementID string) (bool, error)
}

// RequestValidation asks for validation of one evidence requirement through the configured runner. When no
// runner is configured the loop fails closed instead of assuming a pass.
func (l *Loop) RequestValidation(ctx context.Context, req ValidationRequest) (ValidationOutcome, error) {
	if l.validation == nil {
		return ValidationOutcome{}, fmt.Errorf("%w: no validation runner is configured",
			ErrInvalidRequest)
	}
	outcome, err := l.validation.RunValidation(ctx, req)
	if err != nil {
		return ValidationOutcome{}, err
	}
	return outcome, nil
}

// RequirementAccepted reports whether a requirement currently observes an accepted realization. It is a
// read-only query: the loop uses it to avoid claiming acceptance that does not exist.
func (l *Loop) RequirementAccepted(ctx context.Context, requirementID string) (bool, error) {
	if l.validation == nil {
		return false, nil
	}
	return l.validation.RequirementAccepted(ctx, requirementID)
}

// RealizationValidator adapts the accepted Requirement Realization registry to the loop's narrow interface.
// The adapter deliberately exposes only the query and validation paths; acceptance stays behind #101's
// verified-authority-artifact requirement.
type RealizationValidator struct {
	Registry *realization.Registry
}

// NewRealizationValidator wires the accepted registry.
func NewRealizationValidator(registry *realization.Registry) RealizationValidator {
	return RealizationValidator{Registry: registry}
}

func (v RealizationValidator) RunValidation(ctx context.Context, req ValidationRequest) (ValidationOutcome, error) {
	if v.Registry == nil {
		return ValidationOutcome{}, fmt.Errorf("%w: nil realization registry", ErrInvalidRequest)
	}
	validation, err := v.Registry.RecordValidation(ctx, realization.ValidationInput{
		ValidationID:          req.ValidationID,
		RequirementID:         req.RequirementID,
		MechanismID:           req.MechanismID,
		EvidenceRequirementID: req.EvidenceRequirementID,
		Rule:                  req.Rule,
		Transport:             realization.TransportLocal,
		TransportAvailable:    true,
		EvidenceRefs:          req.EvidenceRefs,
	})
	if err != nil {
		return ValidationOutcome{}, err
	}
	return ValidationOutcome{ValidationID: validation.ValidationID, Result: string(validation.Result),
		Passed: validation.Result == realization.ValidationPass}, nil
}

func (v RealizationValidator) RequirementAccepted(ctx context.Context, requirementID string) (bool, error) {
	if v.Registry == nil {
		return false, fmt.Errorf("%w: nil realization registry", ErrInvalidRequest)
	}
	status, err := v.Registry.Status(ctx, requirementID, 0)
	if err != nil {
		return false, err
	}
	return status.Acceptance == realization.AcceptedYes, nil
}
