package goalguard

import "time"

// AdmissionRequest is a proposal to enter the execution mainline. It is a proposal only: it carries
// no execution authority (Product Design V5 §11 "提出动作的能力不等于批准扩大范围的权力").
type AdmissionRequest struct {
	ActionID         string   `json:"action_id"`
	GoalID           string   `json:"goal_id"`
	ExpectedRevision int64    `json:"expected_revision"`
	ServesOutcome    string   `json:"serves_outcome"`
	AdvancesEvidence []string `json:"advances_evidence"`
	ActionClass      string   `json:"action_class"`
	// MutationClass declares the governed mutation this action intends to perform (empty for a
	// non-mutating action). It is part of the admission contract: the issued Grant authorizes exactly
	// this mutation class, so an authority obtained for one intent cannot be replayed for another.
	MutationClass    string `json:"mutation_class,omitempty"`
	ReadOnly         bool   `json:"read_only"`
	ChangesScope     bool   `json:"changes_scope"`
	RequiresHuman    bool   `json:"requires_human"`
	MutatesWorkspace bool   `json:"mutates_workspace"`

	// Slice 2 (#121 D) evidence assertions. An action may rely on evidence facts it did not author, so
	// the evidence it relies on must be named here and is then checked against durable facts. A claim
	// without a durable, current, provenance-valid record is evidence drift, not a pass.
	ClaimsEvidenceSatisfied []string      `json:"claims_evidence_satisfied,omitempty"`
	EvidenceRefs            []EvidenceRef `json:"evidence_refs,omitempty"`

	// Validation requirement vs execution transport (accepted contract, "Validation Transport Rule"):
	// the requirement says what evidence is needed; the transport says where/how it is produced, and
	// the binding must be explicit and authority-backed.
	RequiresEvidence       bool      `json:"requires_evidence"`
	ValidationRequirement  string    `json:"validation_requirement"`
	ExecutionTransport     Transport `json:"execution_transport"`
	TransportAuthorized    bool      `json:"transport_authorized"`
	TransportAvailable     bool      `json:"transport_available"`
	EquivalentAuthorized   bool      `json:"equivalent_authorized_transport"`
	WorkflowPipelineDesign bool      `json:"workflow_pipeline_design"`
}

// AdmissionDecision is the persisted admission result (contract §5). Only Admit allows a side
// effect; every other outcome must leave the workspace untouched.
type AdmissionDecision struct {
	ActionID   string           `json:"action_id"`
	GoalID     string           `json:"goal_id"`
	Revision   int64            `json:"revision"`
	GuardState GuardState       `json:"guard_state"`
	Outcome    AdmissionOutcome `json:"outcome"`
	Reasons    []string         `json:"reasons"`
	FactID     string           `json:"-"`
	DecidedAt  time.Time        `json:"decided_at"`
	ContractID string           `json:"contract_id"`
	Allowed    bool             `json:"allowed"`
	// Grant is the single-use admission authority, produced only by an ALLOW outcome. It is the only
	// mechanical way to perform a governed mutation (see grant.go).
	Grant *Grant `json:"-"`
}

type admissionPayload struct {
	Request    AdmissionRequest `json:"request"`
	Decision   AdmissionOutcome `json:"decision"`
	Reasons    []string         `json:"reasons"`
	Revision   int64            `json:"goal_revision"`
	GuardState GuardState       `json:"guard_state"`
	DecidedAt  time.Time        `json:"decided_at"`
	ContractID string           `json:"contract_id"`
}

// BlockingBoundary is the structured blocking fact (Internal Architecture V3 §11; Detailed Design
// V2 §7). A blocker must not freeze unrelated work.
//
// Slice 2 (#121 B) adds the structured, deterministically evaluable recovery condition. The Slice 1
// free-text `RecoveryCondition` stays as the human-readable description; `Recovery` is what the guard
// actually evaluates. A blocker without a structured condition evaluates to UNKNOWN and keeps affected
// work fail-closed (never "probably fine").
type BlockingBoundary struct {
	BlockerID                  string             `json:"blocker_id"`
	BlockerType                string             `json:"blocker_type"`
	BlockedOutcome             string             `json:"blocked_outcome"`
	AffectedWork               []string           `json:"affected_work"`
	StillAllowedWork           []string           `json:"still_allowed_work"`
	ForbiddenExpansion         []string           `json:"forbidden_expansion"`
	SafetyAuthorityConsequence string             `json:"safety_authority_consequence"`
	Freshness                  string             `json:"freshness"`
	RecoveryCondition          string             `json:"recovery_condition"`
	Recovery                   *RecoveryCondition `json:"recovery,omitempty"`
	// Cleared marks a boundary whose blocker was removed after its recovery condition was satisfied.
	// Removal is append-only: the boundary fact is rewritten as cleared rather than deleted, so history
	// and provenance stay intact.
	Cleared    bool      `json:"cleared,omitempty"`
	RecordedAt time.Time `json:"recorded_at"`
}

// AllowedWorkSet is derived from current Goal Contract + blocker + dependencies + Authority
// (Detailed Design V2 §7). It is a mechanically judgeable set, never prompt text.
type AllowedWorkSet struct {
	AllowedWork     []string  `json:"allowed_work"`
	ForbiddenWork   []string  `json:"forbidden_work"`
	BlockedWork     []string  `json:"blocked_work"`
	DerivationBasis []string  `json:"derivation_basis"`
	RecordedAt      time.Time `json:"recorded_at"`
}

// DriftAssessment records the four-delta comparison (Detailed Design V2 §8, Architecture V3 §12).
type DriftAssessment struct {
	GoalID        string    `json:"goal_id"`
	ActionID      string    `json:"action_id"`
	ScopeDelta    string    `json:"scope_delta"`
	EvidenceDelta string    `json:"evidence_delta"`
	OutcomeDelta  string    `json:"outcome_delta"`
	BlockerDelta  string    `json:"blocker_delta"`
	Criteria      []string  `json:"criteria"`
	Drift         bool      `json:"drift"`
	AssessedAt    time.Time `json:"assessed_at"`
}
