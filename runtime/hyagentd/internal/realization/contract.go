// Package realization implements the Requirement Realization canonical chain
//
//	Requirement → Mechanism → Evidence → Validation → Acceptance
//
// as durable runtime facts, relations and current projections on the accepted #87 Factstore (V11).
//
// Authority:
//   - docs/implementation/p0a-requirement-realization-contract-v1.md (Goal, Required Properties, Invariants)
//   - docs/product/hyagent-product-requirements-v4.md (TPR-GOAL/AGENT/PROG/ACC requirement identities)
//   - Product Design V5 §14 (progress/realization separation) · §13 (blocked/stale evidence)
//   - Internal Architecture V3 §14 (Requirement Realization Contract, RequirementRealization object)
//   - Detailed Design V2 §4 (Traceability is not Realization) · §7/§8 (evidence semantics)
//   - Technology Selection V3 §2/§5 (durable facts, deterministic guard, fact repository)
//   - AGENTS.md "Validation execution policy" with canonical Human Evidence HRE-20260928-027
//
// Boundary (packet §15): Goal Guard governs whether a workspace mutation may happen; this package
// records whether a requirement has actually been realized, validated and accepted. They are related, not
// nested: this package reuses the accepted validation-transport rule from the Goal Guard instead of
// carrying a second copy, and does not make Requirement Realization a Goal Guard submodule.
//
// No new persistence layer and no schema change: every object below is a generic factstore.Fact plus a
// current projection and explicit relations.
package realization

import (
	"context"
	"time"
)

// Fact kind namespace. These are data values on the existing generic fact/relation/current-projection
// surface, not schema changes (SchemaVersion stays 11).
const (
	KindRequirement         = "req.requirement"
	KindMechanism           = "req.mechanism"
	KindEvidenceRequirement = "req.evidence_requirement"
	KindProducedEvidence    = "req.produced_evidence"
	KindValidation          = "req.validation"
	KindAcceptance          = "req.acceptance"
	KindAuthorityEvidence   = "req.authority_evidence"
	KindAuthorityReference  = "req.authority_reference"
	KindHumanEvidence       = "req.human_evidence"

	// Relation types of the canonical chain.
	RelationRealizedBy       = "realized_by"       // requirement revision -> mechanism
	RelationRequiresEvidence = "requires_evidence" // mechanism -> evidence requirement
	RelationSatisfies        = "satisfies"         // produced evidence -> evidence requirement
	RelationValidates        = "validates"         // validation -> produced evidence
	RelationValidatedBy      = "validated_by"      // evidence requirement -> validation
	RelationAccepts          = "accepts"           // acceptance -> validation, requirement revision -> acceptance
	RelationSupersedes       = "supersedes"        // newer object -> superseded object

	DefaultRealizationScope = "req-realization-v1"
	ProvenanceContractID    = "p0a-requirement-realization-contract-v1"
)

// MechanismType is the minimum mechanism vocabulary of the accepted contract.
type MechanismType string

const (
	MechanismDeterministicEnforcement  MechanismType = "DETERMINISTIC_ENFORCEMENT"
	MechanismOwnerReview               MechanismType = "OWNER_REVIEW"
	MechanismRuntimeEvidenceValidation MechanismType = "RUNTIME_EVIDENCE_VALIDATION"
)

func knownMechanismType(t MechanismType) bool {
	switch t {
	case MechanismDeterministicEnforcement, MechanismOwnerReview, MechanismRuntimeEvidenceValidation:
		return true
	default:
		return false
	}
}

// Transport is the execution channel that produces evidence. It is a property of evidence production,
// never of evidence semantics; the binding rule is the accepted Goal Guard / HRE-20260928-027 rule.
type Transport string

const (
	TransportLocal        Transport = "LOCAL"
	TransportWorkflow     Transport = "WORKFLOW"
	TransportRemoteRunner Transport = "REMOTE_RUNNER"
)

// TransportBinding records where a piece of evidence is expected to be produced, and whether that
// channel is a *required* path (which requires explicit Human authority for anything but the local
// default).
type TransportBinding struct {
	Transport         Transport `json:"transport"`
	RequiredPath      bool      `json:"required_path"`
	HumanAuthorityRef string    `json:"human_authority_ref,omitempty"`
	PipelineDesignRef string    `json:"pipeline_design_ref,omitempty"`
	// Authorized records explicit Human authority for a non-local *required* path (PASS 12/13 of the
	// accepted transport rule). EquivalentAuthorized records that an authorized local equivalent exists,
	// which is what keeps an unavailable workflow from becoming a blocker (PASS 11).
	Authorized           bool `json:"authorized,omitempty"`
	EquivalentAuthorized bool `json:"authorized_equivalent_local,omitempty"`
}

// ValidationResult is the explicit validation outcome vocabulary (contract §Validation).
type ValidationResult string

const (
	ValidationPass       ValidationResult = "PASS"
	ValidationFail       ValidationResult = "FAIL"
	ValidationNotRun     ValidationResult = "NOT_RUN"
	ValidationIncomplete ValidationResult = "INCOMPLETE"
	ValidationInvalid    ValidationResult = "INVALID"
	ValidationStale      ValidationResult = "STALE"
)

// AcceptanceAuthority separates the three layers that must never collapse into each other:
// machine validation result, Owner engineering acceptance, Human acceptance.
type AcceptanceAuthority string

const (
	AuthorityOwnerEngineering AcceptanceAuthority = "OWNER_ENGINEERING_ACCEPTANCE"
	AuthorityHuman            AcceptanceAuthority = "HUMAN_ACCEPTANCE"
)

// AcceptanceResult is the outcome of an authority decision (not of a validation).
type AcceptanceResult string

const (
	AcceptanceAccepted AcceptanceResult = "ACCEPTED"
	AcceptanceRejected AcceptanceResult = "REJECTED"
)

// ReferenceType is the kind of authority artifact an acceptance may rest on. An acceptance may not
// invent its own authority: the reference must be registered separately first.
type ReferenceType string

const (
	ReferenceOwnerReviewRecord ReferenceType = "OWNER_REVIEW_RECORD"
	ReferenceMergedPullRequest ReferenceType = "MERGED_PULL_REQUEST"
	ReferenceHumanDecision     ReferenceType = "HUMAN_DECISION"
)

// Realization / validation / acceptance status vocabulary of the query API (contract §Query).
const (
	RealizedYes = "REALIZED"
	RealizedNo  = "NOT_REALIZED"

	ValidatedYes = "VALIDATED"
	ValidatedNo  = "NOT_VALIDATED"

	AcceptedYes = "ACCEPTED"
	AcceptedNo  = "NOT_ACCEPTED"

	FreshnessCurrent            = "CURRENT"
	FreshnessStale              = "STALE"
	FreshnessRevalidationNeeded = "REVALIDATION_REQUIRED"
)

// RequirementSource records where a requirement identity canonically comes from. A requirement is never
// identified by its display text.
type RequirementSource struct {
	Document string `json:"document"`
	Section  string `json:"section,omitempty"`
	Locator  string `json:"locator,omitempty"`
}

// RequirementRevision is one durable revision of a stable requirement identity.
type RequirementRevision struct {
	RequirementID  string            `json:"requirement_id"`
	Revision       int64             `json:"revision"`
	Title          string            `json:"title"`
	Statement      string            `json:"statement"`
	Priority       string            `json:"priority,omitempty"`
	Source         RequirementSource `json:"source"`
	PreviousFactID string            `json:"previous_fact_id,omitempty"`
	Superseded     bool              `json:"superseded,omitempty"`
	SupersededBy   int64             `json:"superseded_by_revision,omitempty"`
	FactID         string            `json:"-"`
	RecordedAt     time.Time         `json:"recorded_at"`
}

// Mechanism is the implementation that is claimed to guarantee one requirement revision.
type Mechanism struct {
	MechanismID         string        `json:"mechanism_id"`
	Type                MechanismType `json:"type"`
	ImplementationRef   string        `json:"implementation_ref"`
	RequirementID       string        `json:"requirement_id"`
	RequirementRevision int64         `json:"requirement_revision"`
	Superseded          bool          `json:"superseded,omitempty"`
	SupersededBy        string        `json:"superseded_by,omitempty"`
	FactID              string        `json:"-"`
	RecordedAt          time.Time     `json:"recorded_at"`
}

// EvidenceRequirement states what must be proven, for which target, under which semantic acceptance
// requirement and freshness. It is never the same thing as produced evidence.
type EvidenceRequirement struct {
	EvidenceRequirementID string           `json:"evidence_requirement_id"`
	RequirementID         string           `json:"requirement_id"`
	RequirementRevision   int64            `json:"requirement_revision"`
	MechanismID           string           `json:"mechanism_id"`
	ProvesWhat            string           `json:"proves_what"`
	Target                string           `json:"target"`
	SemanticAcceptance    string           `json:"semantic_acceptance"`
	FreshnessSeconds      int64            `json:"freshness_seconds"`
	RequiredProvenance    []string         `json:"required_provenance"`
	Binding               TransportBinding `json:"transport_binding"`
	Superseded            bool             `json:"superseded,omitempty"`
	FactID                string           `json:"-"`
	RecordedAt            time.Time        `json:"recorded_at"`
}

// ProducedEvidence is one real execution that produced evidence. "A test file exists" or "a command
// exists" is not evidence; this object records what actually ran, where, and with which result.
type ProducedEvidence struct {
	ProducedEvidenceID    string    `json:"produced_evidence_id"`
	EvidenceRequirementID string    `json:"evidence_requirement_id"`
	RequirementID         string    `json:"requirement_id"`
	RequirementRevision   int64     `json:"requirement_revision"`
	MechanismID           string    `json:"mechanism_id"`
	Source                string    `json:"source"`
	Command               string    `json:"command,omitempty"`
	ExitStatus            int       `json:"exit_status"`
	ObservedResult        string    `json:"observed_result"`
	OutputDigest          string    `json:"output_digest,omitempty"`
	Transport             Transport `json:"transport"`
	Superseded            bool      `json:"superseded,omitempty"`
	SupersededReason      string    `json:"superseded_reason,omitempty"`
	FactID                string    `json:"-"`
	ExecutedAt            time.Time `json:"executed_at"`
}

// Validation is an explicit durable object: it is never derived automatically from evidence.
type Validation struct {
	ValidationID          string           `json:"validation_id"`
	RequirementID         string           `json:"requirement_id"`
	RequirementRevision   int64            `json:"requirement_revision"`
	MechanismID           string           `json:"mechanism_id"`
	EvidenceRequirementID string           `json:"evidence_requirement_id"`
	EvidenceRefs          []string         `json:"evidence_refs"`
	Rule                  string           `json:"rule"`
	Result                ValidationResult `json:"result"`
	Reasons               []string         `json:"reasons,omitempty"`
	Superseded            bool             `json:"superseded,omitempty"`
	FactID                string           `json:"-"`
	ExecutedAt            time.Time        `json:"executed_at"`
}

// Acceptance is an authority decision over a validation basis. Only the authority named here can create
// it, and it is never implied by a validation result.
type Acceptance struct {
	AcceptanceID         string              `json:"acceptance_id"`
	Authority            AcceptanceAuthority `json:"authority"`
	AuthorityReferenceID string              `json:"authority_reference_id"`
	RequirementID        string              `json:"requirement_id"`
	RequirementRevision  int64               `json:"requirement_revision"`
	ValidationRefs       []string            `json:"validation_refs"`
	EvidenceRefs         []string            `json:"evidence_refs"`
	Result               AcceptanceResult    `json:"result"`
	Stale                bool                `json:"stale,omitempty"`
	RevalidationRequired bool                `json:"revalidation_required,omitempty"`
	Reasons              []string            `json:"reasons,omitempty"`
	FactID               string              `json:"-"`
	DecidedAt            time.Time           `json:"decided_at"`
}

// VerificationState is the authenticity state of an authority artifact. Only VERIFIED (and current)
// authority may produce an ACCEPTED acceptance.
type VerificationState string

const (
	VerificationUnverified VerificationState = "UNVERIFIED"
	VerificationVerified   VerificationState = "VERIFIED"
	VerificationStale      VerificationState = "STALE"
	VerificationInvalid    VerificationState = "INVALID"
)

// ExternalObservation is a *candidate* claim about the outside world handed to a controlled verifier. It
// carries no authority by itself: a caller may build one, but only the verifier boundary may turn it into
// verified authority evidence. This is the structural difference between "the caller says this PR was
// merged" and "a verifier observed this PR's merge".
type ExternalObservation struct {
	// AuthorityEvidenceID optionally names the durable record the boundary should write; when empty the
	// boundary derives one from the type and locator.
	AuthorityEvidenceID string        `json:"authority_evidence_id,omitempty"`
	Type                ReferenceType `json:"type"`
	Locator             string        `json:"locator"`
	Subject             string        `json:"subject"`
	ObservedIdentity    string        `json:"observed_identity"`
	Observation         string        `json:"observation"`
	ClaimedDigest       string        `json:"claimed_digest,omitempty"`
	HumanEvidenceID     string        `json:"human_evidence_id,omitempty"`
	Source              string        `json:"source"`
}

// VerificationResult is what a verifier actually observed. CanonicalIdentity and Digest are the
// verifier's own values, not the caller's claim, which is what makes later re-verification meaningful.
type VerificationResult struct {
	Verified          bool
	CanonicalIdentity string
	Digest            string
	Observation       string
	Verifier          string
	Reason            string
}

// AuthorityVerifier is the controlled boundary that turns an external observation into verified authority.
// Implementations are supplied by the runtime composition (a local git observation, an import fixture, a
// future provider) — never by an acceptance caller.
type AuthorityVerifier interface {
	// Supports reports whether this verifier can decide about the given reference type.
	Supports(t ReferenceType) bool
	// Verify observes the underlying artifact and reports what it really found. A verifier that cannot
	// observe the artifact returns Verified=false with a reason; it never guesses.
	Verify(ctx context.Context, obs ExternalObservation) (VerificationResult, error)
}

// AuthorityEvidence is the durable projection of one verified (or rejected) external observation. Only the
// verifier boundary writes a VERIFIED record; the canonical identity and digest recorded here are the
// verifier's own observation, so a later acceptance can be re-verified against them.
type AuthorityEvidence struct {
	AuthorityEvidenceID string            `json:"authority_evidence_id"`
	Type                ReferenceType     `json:"type"`
	Locator             string            `json:"locator"`
	Subject             string            `json:"subject"`
	Observation         string            `json:"observation"`
	ObservedIdentity    string            `json:"observed_identity"`
	CanonicalIdentity   string            `json:"canonical_identity,omitempty"`
	Digest              string            `json:"digest,omitempty"`
	HumanEvidenceID     string            `json:"human_evidence_id,omitempty"`
	State               VerificationState `json:"state"`
	Verifier            string            `json:"verifier,omitempty"`
	VerifierType        string            `json:"verifier_type,omitempty"`
	Reason              string            `json:"reason,omitempty"`
	Superseded          bool              `json:"superseded,omitempty"`
	SupersededReason    string            `json:"superseded_reason,omitempty"`
	FactID              string            `json:"-"`
	VerifiedAt          time.Time         `json:"verified_at"`
}

// AuthorityReference is the artifact an acceptance consumes. It no longer carries caller supplied
// strings: it can only point at an existing verified authority evidence record.
type AuthorityReference struct {
	AuthorityReferenceID string            `json:"authority_reference_id"`
	AuthorityEvidenceID  string            `json:"authority_evidence_id"`
	State                VerificationState `json:"state"`
	FactID               string            `json:"-"`
	RecordedAt           time.Time         `json:"recorded_at"`
}

// HumanEvidence is the durable projection of a Human evidence artifact (AGENTS.md "Requirement capture
// order"). The source file must exist and its content digest is recorded, so a Human authority source
// cannot be invented by writing a string.
type HumanEvidence struct {
	HumanEvidenceID string    `json:"human_evidence_id"`
	SourcePath      string    `json:"source_path"`
	Summary         string    `json:"summary"`
	ContentDigest   string    `json:"content_digest"`
	FactID          string    `json:"-"`
	RecordedAt      time.Time `json:"recorded_at"`
}

// Chain is the full realization chain of one requirement revision.
type Chain struct {
	Requirement          RequirementRevision   `json:"requirement"`
	Mechanisms           []Mechanism           `json:"mechanisms"`
	EvidenceRequirements []EvidenceRequirement `json:"evidence_requirements"`
	ProducedEvidence     []ProducedEvidence    `json:"produced_evidence"`
	Validations          []Validation          `json:"validations"`
	Acceptances          []Acceptance          `json:"acceptances"`
	Relations            []ChainRelation       `json:"relations"`
}

// ChainRelation is one durable edge of the chain, reported so the query explains itself instead of
// returning a bare boolean.
type ChainRelation struct {
	FromFactID string `json:"from_fact_id"`
	Type       string `json:"type"`
	ToFactID   string `json:"to_fact_id"`
}

// Status is the deterministic status projection of one requirement revision.
type Status struct {
	RequirementID string   `json:"requirement_id"`
	Revision      int64    `json:"revision"`
	Current       bool     `json:"current"`
	Realization   string   `json:"realization"`
	Validation    string   `json:"validation"`
	Acceptance    string   `json:"acceptance"`
	Freshness     string   `json:"freshness"`
	Reasons       []string `json:"reasons,omitempty"`
}

// Explanation answers "why is this requirement currently considered accepted?" with the chain and the
// per-link reasons, never with a bare boolean.
type Explanation struct {
	Status  Status   `json:"status"`
	Chain   Chain    `json:"chain"`
	Reasons []string `json:"reasons"`
}
