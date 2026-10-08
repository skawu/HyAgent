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

// RequirementAcceptance is the recognized authority verdict for one requirement: whether it is currently
// accepted, and which accepted decision authorised that acceptance. It is the *only* trusted decision path
// the loop consults when a Work declares that it legitimately produces no new evidence (#88 R2-P0-1): a
// documentation file, a provider turn or an unchanged workspace establishes nothing.
type RequirementAcceptance struct {
	RequirementID        string
	Revision             int64
	Accepted             bool
	AcceptanceID         string
	Authority            string
	AuthorityReferenceID string
	Freshness            string
	Reasons              []string
}

// ValidationRunner is the only Requirement Realization surface the loop may use.
type ValidationRunner interface {
	RunValidation(ctx context.Context, req ValidationRequest) (ValidationOutcome, error)
	RequirementAccepted(ctx context.Context, requirementID string) (bool, error)
	// RequirementAcceptance reports the acceptance verdict together with the accepted decision it rests on.
	RequirementAcceptance(ctx context.Context, requirementID string) (RequirementAcceptance, error)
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

// RequirementAcceptance queries the configured runner. Without a runner the loop fails closed: it never
// assumes that a requirement is accepted.
func (l *Loop) RequirementAcceptance(ctx context.Context, requirementID string) (RequirementAcceptance, error) {
	if requirementID == "" {
		return RequirementAcceptance{}, fmt.Errorf("%w: requirement id is required", ErrInvalidRequest)
	}
	if l.validation == nil {
		return RequirementAcceptance{}, fmt.Errorf(
			"%w: no validation runner is configured, so no accepted realization can be established",
			ErrNoCompletionBasis)
	}
	return l.validation.RequirementAcceptance(ctx, requirementID)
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

// RequirementAcceptance reports the accepted decision behind a requirement, so the loop can record an
// auditable basis instead of a bare boolean.
func (v RealizationValidator) RequirementAcceptance(ctx context.Context, requirementID string) (RequirementAcceptance, error) {
	if v.Registry == nil {
		return RequirementAcceptance{}, fmt.Errorf("%w: nil realization registry", ErrInvalidRequest)
	}
	status, err := v.Registry.Status(ctx, requirementID, 0)
	if err != nil {
		return RequirementAcceptance{}, err
	}
	acceptance := RequirementAcceptance{RequirementID: status.RequirementID, Revision: status.Revision,
		Accepted: status.Acceptance == realization.AcceptedYes, Freshness: status.Freshness,
		Reasons: status.Reasons}
	if !acceptance.Accepted {
		return acceptance, nil
	}
	// the accepted decision itself: which acceptance record, which authority, which authority reference
	explanation, err := v.Registry.Explain(ctx, requirementID)
	if err != nil {
		return RequirementAcceptance{}, err
	}
	for _, record := range explanation.Chain.Acceptances {
		if record.Result != realization.AcceptanceAccepted {
			continue
		}
		acceptance.AcceptanceID = record.AcceptanceID
		acceptance.Authority = string(record.Authority)
		acceptance.AuthorityReferenceID = record.AuthorityReferenceID
	}
	if acceptance.AcceptanceID == "" || acceptance.AuthorityReferenceID == "" {
		// an acceptance without a durable accepted decision and its authority reference is not a trusted path
		return RequirementAcceptance{}, fmt.Errorf(
			"%w: requirement %s reports acceptance without an auditable acceptance/authority reference",
			ErrNoCompletionBasis, requirementID)
	}
	return acceptance, nil
}
