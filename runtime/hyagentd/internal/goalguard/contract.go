// Package goalguard implements the first bounded slice of P0A-02 Goal Guard on top of the accepted
// #87 Semantic Fact Repository (V11).
//
// Authority (see docs/implementation/p0a-goal-guard-contract-v1.md for the full mapping):
//   - TPR-GOAL-006/007/008, TPR-PROG-005/007/008 (Product Requirements V4)
//   - Product Design V5 §10 目标合同 / §11 动作准入 / §12 偏航控制 / §13 阻塞恢复
//   - Internal Architecture V3 §10 Admission / §11 Blocking Boundary + Allowed Work Set /
//     §12 Drift Assessment / §13 Drift Guard
//   - Detailed Design V2 §6 Admission Decision / §7 Blocking Boundary + Allowed Work Set /
//     §8 Goal Drift Assessment
//   - Technology Selection V3 §2 (durable facts + deterministic guard + evidence) / §5 (fact repository)
//
// No new persistence layer and no new schema: every object below is stored as a generic
// factstore.Fact plus a current projection (see guard.go §Persistence).
package goalguard

import "time"

// Fact type ("kind") namespace used by the first slice. These are data values on the existing
// generic fact/current-projection surface, not schema changes.
const (
	KindGoalRevision      = "goal.revision"
	KindGuardState        = "goal.guard_state"
	KindBlockingBoundary  = "goal.blocking_boundary"
	KindAllowedWorkSet    = "goal.allowed_work_set"
	KindAdmissionDecision = "goal.admission_decision"
	KindDriftAssessment   = "goal.drift_assessment"
	KindCurrentGoal       = "goal.current"
	KindDeferredWork      = "goal.deferred_work"
	DefaultGuardScope     = "goal-guard-v1"
	ProvenanceContractID  = "goal-guard-contract-v1"
)

// GuardState is the current guard state of a Goal (contract §4.2).
type GuardState string

const (
	GuardActive               GuardState = "ACTIVE"
	GuardFrozenReplanRequired GuardState = "FROZEN_REPLAN_REQUIRED"
)

// AdmissionOutcome is the canonical admission vocabulary (contract §5.2). Internal Architecture V3
// §10 and Detailed Design V2 §6 use different labels for the same semantics; the canonical set is
// the superset and both source labels map onto it:
//
//	ADMIT                    <- ADMIT (A3 §10, D2 §6)
//	BLOCK                    <- DENY (A3 §10) / BLOCK (D2 §6)
//	DEFER                    <- DEFER_TO_FUTURE_WORK (A3 §10) / DEFER (D2 §6)
//	REQUIRE_FACT_REFRESH     <- REQUIRE_FACT_REFRESH (A3 §10)
//	REQUIRE_REPLAN           <- REQUIRE_REPLAN (A3 §10, D2 §6)
//	REQUIRE_HUMAN_AUTHORITY  <- REQUIRE_HUMAN_DECISION (A3 §10) / REQUIRE_HUMAN_AUTHORITY (D2 §6)
type AdmissionOutcome string

const (
	Allow                  AdmissionOutcome = "ALLOW"
	Block                  AdmissionOutcome = "BLOCK"
	Defer                  AdmissionOutcome = "DEFER"
	HumanAuthorityRequired AdmissionOutcome = "HUMAN_AUTHORITY_REQUIRED"
	RequireFactRefresh     AdmissionOutcome = "REQUIRE_FACT_REFRESH"
	RequireReplan          AdmissionOutcome = "REQUIRE_REPLAN"
)

// Transport is the execution transport that produces validation evidence. The accepted contract
// (docs/implementation/p0a-goal-guard-contract-v1.md, "Validation Transport Rule", HRE-20260928-027)
// separates the validation requirement from this binding and requires the binding to be explicit,
// provenance-carrying and authority-backed.
type Transport string

const (
	TransportLocal        Transport = "LOCAL"
	TransportWorkflow     Transport = "WORKFLOW"
	TransportRemoteRunner Transport = "REMOTE_RUNNER"
)

// Drift criterion codes implemented by this slice (contract §7).
const (
	DriftScopeDrift    = "DR1"
	DriftBoundaryDrift = "DR2"
	DriftOutcomeDrift  = "DR3"
	DriftBlockerDrift  = "DR4"
)

// GoalContract is the executable goal contract (TPR-GOAL-006; Product Design V5 §10, 11 fields).
type GoalContract struct {
	Why              string   `json:"why"`
	StateChange      string   `json:"state_change"`
	ExpectedOutcome  string   `json:"expected_outcome"`
	Scope            []string `json:"scope"`
	OutOfScope       []string `json:"out_of_scope"`
	Invariants       []string `json:"invariants"`
	RequiredEvidence []string `json:"required_evidence"`
	Acceptance       []string `json:"acceptance"`
	StopConditions   []string `json:"stop_conditions"`
	BlockingBoundary string   `json:"blocking_boundary"`
	HumanDecisions   []string `json:"human_decision_changes"`
}

// goalRevisionPayload is the persisted body of one goal revision fact. PreviousFactID forms the
// immutable history chain read back by Guard.History.
type goalRevisionPayload struct {
	GoalID         string       `json:"goal_id"`
	Revision       int64        `json:"revision"`
	Contract       GoalContract `json:"contract"`
	PreviousFactID string       `json:"previous_fact_id,omitempty"`
	Previous       int64        `json:"previous_revision,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
}

// CurrentGoal is the resolved current goal projection.
type CurrentGoal struct {
	GoalID     string
	Revision   int64
	Contract   GoalContract
	FactID     string
	GuardState GuardState
}
