// Package agentloop implements the Native Agent Loop + Goal Guard integration (P0A-05 / #88, TP-11 with
// TP-12 durability). It is a *consumer* of the accepted governance runtimes, never a second one:
//
//   - Goal Guard (#100, accepted): admission before every side effect, drift detection, freeze, explicit
//     replan, blocker / Allowed Work Set, governed mutation grants. The loop calls these APIs; it does not
//     copy the admission engine, the drift rules, the blocker logic or the allowed-work derivation.
//   - Requirement Realization (#101, accepted): the loop writes Results and Produced Evidence and may
//     request Validation; it can never write Acceptance.
//   - Responsibility / Resource Attribution (#93, accepted): before a resource mutation the loop asks who
//     is responsible for that resource and dimension; it never infers ownership from a relation.
//   - Factstore V11 (#87, accepted): facts, relations, current projections, provenance, WithTx. Schema
//     version stays 11 and no migration is added.
//
// Authority (each semantic below maps to one of these):
//   - TPR-GOAL-002 HyAgent 对目标持续负责 / TPR-GOAL-003 Human 不作为"继续"按钮: the loop keeps going
//     through ordinary internal events and stops only for a real blocker, cancel, or Human authority.
//   - TPR-GOAL-004 Agent / 模型可替换，目标责任不可丢: Goal, Work and Execution history survive a
//     session, provider or process restart.
//   - TPR-GOAL-006 目标必须形成可执行目标合同 (Stop Conditions, Required Evidence, Blocking Boundary).
//   - TPR-GOAL-007 新动作必须经过目标与范围准入; TPR-AGENT-005 提出动作不等于获得扩大范围的授权:
//     proposal != authorization, mechanically.
//   - TPR-GOAL-008 阻塞时必须收缩工作并支持自动重新规划 (blocker-aware execution + replan/resume).
//   - TPR-AGENT-004 执行者不得自行改变产品决策事实.
//   - TPR-ACC-001 / #101: Result != Evidence != Acceptance.
//   - TPR-MODEL-005 外部模型运行时不自动成为 HyAgent 自身运行责任 (TP-11 Proof D).
//   - Detailed Design V2 §6 Admission Decision, §7 Blocking Boundary / Allowed Work Set, §8 Goal Drift
//     Assessment, §9 Drift Guard, §10 Deferred Work Candidate, §12 Desktop Host Runtime, §13/§14 resource
//     and provider boundaries.
//   - Internal Architecture V3 §11 blockers, §12 drift, §28.1 Goal 持续交付, §28.2 偏航恢复.
//   - `HRE-20260928-018/019/020` (continuous execution must not drift or hide current state) and
//     `HRE-20260928-021` (product rules must be enforced by the system, not by agent discipline).
//   - implementation-wbs-v2.md P0A-05 (#88 / TP-11 + TP-12).
package agentloop

import (
	"errors"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Fact kind namespace. These are data values on the accepted generic fact/current-projection surface
// (SchemaVersion 11), not schema changes.
const (
	KindWork             = "agent.work"
	KindExecution        = "agent.execution"
	KindSession          = "agent.session"
	KindProviderTurn     = "agent.provider_turn"
	KindToolInvocation   = "agent.tool_invocation"
	KindResult           = "agent.result"
	KindProducedEvidence = "agent.produced_evidence"
	// KindRecoveryDecision is the durable, attributable reconciliation decision that may release an
	// uncertainty fence (#88 B2).
	KindRecoveryDecision = "agent.recovery_decision"

	DefaultAgentScope    = "agent-loop-v1"
	ProvenanceContractID = "p0a-native-agent-loop-contract-v1"
)

// Errors are fail-closed with respect to durable state: every transition validates and writes inside one
// factstore transaction and reads its result back inside that same transaction, so a call returning one of
// these has produced no committed state change. The single documented exception is the external tool side
// effect itself, which is never inside the database transaction (see InvocationState and §24 of the
// rework packet): an invocation that may have reached the outside world is recorded as UNCERTAIN and
// requires recovery instead of being retried blindly.
var (
	ErrInvalidRequest     = errors.New("agentloop: invalid request")
	ErrNotFound           = errors.New("agentloop: object not found")
	ErrIllegalTransition  = errors.New("agentloop: illegal execution state transition")
	ErrNotAuthorized      = errors.New("agentloop: action was not authorized by admission")
	ErrProposalNotAllowed = errors.New("agentloop: the model proposal is not authorized to execute")
	ErrToolNotDeclared    = errors.New("agentloop: the tool is not declared in this registry")
	ErrToolCapability     = errors.New("agentloop: the tool capability declaration is invalid")
	ErrResponsibilityGate = errors.New("agentloop: resource responsibility does not permit this mutation")
	ErrCancelled          = errors.New("agentloop: execution was cancelled")
	ErrRecoveryRequired   = errors.New("agentloop: execution requires recovery before it may continue")
	ErrBudgetExhausted    = errors.New("agentloop: bounded turn or invocation budget exhausted")
	ErrStopCondition      = errors.New("agentloop: goal stop condition reached")
	ErrMissingEvidence    = errors.New("agentloop: required evidence is missing")
	// ErrNoCompletionBasis reports that a Work cannot be closed successfully: closing it would rest on a
	// provider's claim rather than on evidence, action facts or an explicit authorization (#88 B4).
	ErrNoCompletionBasis = errors.New("agentloop: no auditable completion basis for this work")
	// ErrNoRetryAuthority reports that the loop cannot establish an accepted authority scoped
	// to authorising a retry of one uncertain side effect. The fence stays closed (#88 R2-P0-1).
	ErrNoRetryAuthority = errors.New("agentloop: no accepted authority authorises a retry of this uncertain action")
	// ErrLegacyCancelledInFlight reports a historical execution that is CANCELLED while a
	// mutating invocation is still STARTED. Recovery refuses before writing anything (#88 R2-P1-4).
	ErrLegacyCancelledInFlight = errors.New("agentloop: legacy cancelled execution still carries an in-flight mutation")
	ErrAcceptanceForbidden     = errors.New("agentloop: the loop may not produce acceptance")
)

// WorkState is the durable state of one bounded unit of work under the current Goal.
type WorkState string

const (
	WorkPending        WorkState = "PENDING"
	WorkInProgress     WorkState = "IN_PROGRESS"
	WorkSucceeded      WorkState = "SUCCEEDED"
	WorkFailed         WorkState = "FAILED"
	WorkBlocked        WorkState = "BLOCKED"
	WorkDeferred       WorkState = "DEFERRED"
	WorkReplanRequired WorkState = "REPLAN_REQUIRED"
	WorkCancelled      WorkState = "CANCELLED"
)

// ExecutionState is the durable lifecycle state of one execution attempt (packet §15). Retry always
// creates a new execution identity; the state machine never rewinds an existing one to an earlier phase.
type ExecutionState string

const (
	ExecCreated              ExecutionState = "CREATED"
	ExecAdmissionPending     ExecutionState = "ADMISSION_PENDING"
	ExecAuthorized           ExecutionState = "AUTHORIZED"
	ExecRunning              ExecutionState = "RUNNING"
	ExecWaitingProvider      ExecutionState = "WAITING_PROVIDER"
	ExecWaitingTool          ExecutionState = "WAITING_TOOL"
	ExecRetryPending         ExecutionState = "RETRY_PENDING"
	ExecFrozenReplanRequired ExecutionState = "FROZEN_REPLAN_REQUIRED"
	ExecRecoveryRequired     ExecutionState = "RECOVERY_REQUIRED"
	ExecSucceeded            ExecutionState = "SUCCEEDED"
	ExecFailed               ExecutionState = "FAILED"
	ExecCancelRequested      ExecutionState = "CANCEL_REQUESTED"
	ExecCancelled            ExecutionState = "CANCELLED"
)

// terminalExecutionStates are final: no transition leaves them.
func terminalExecutionStates() []ExecutionState {
	return []ExecutionState{ExecSucceeded, ExecFailed, ExecCancelled}
}

// allowedTransitions is the deterministic lifecycle contract. An undeclared transition fails closed
// (packet §15, negative proof 20) instead of being silently accepted.
func allowedTransitions(from ExecutionState) []ExecutionState {
	switch from {
	case ExecCreated:
		return []ExecutionState{ExecAdmissionPending, ExecRunning, ExecWaitingProvider, ExecCancelRequested,
			ExecFailed, ExecFrozenReplanRequired, ExecRecoveryRequired}
	case ExecAdmissionPending:
		return []ExecutionState{ExecAuthorized, ExecRunning, ExecFailed, ExecFrozenReplanRequired,
			ExecCancelRequested, ExecRecoveryRequired}
	case ExecAuthorized:
		return []ExecutionState{ExecRunning, ExecWaitingTool, ExecFailed, ExecCancelRequested,
			ExecRecoveryRequired, ExecFrozenReplanRequired}
	case ExecRunning:
		return []ExecutionState{ExecWaitingProvider, ExecWaitingTool, ExecAdmissionPending, ExecSucceeded,
			ExecFailed, ExecRetryPending, ExecFrozenReplanRequired, ExecCancelRequested, ExecRecoveryRequired}
	case ExecWaitingProvider:
		return []ExecutionState{ExecRunning, ExecFailed, ExecRetryPending, ExecFrozenReplanRequired,
			ExecCancelRequested, ExecRecoveryRequired}
	case ExecWaitingTool:
		return []ExecutionState{ExecRunning, ExecFailed, ExecRetryPending, ExecFrozenReplanRequired,
			ExecCancelRequested, ExecRecoveryRequired}
	case ExecRetryPending:
		return []ExecutionState{ExecFailed, ExecCancelRequested, ExecRecoveryRequired}
	case ExecCancelRequested:
		return []ExecutionState{ExecCancelled, ExecFailed, ExecRecoveryRequired}
	case ExecFrozenReplanRequired:
		return []ExecutionState{ExecFailed, ExecCancelRequested, ExecRecoveryRequired}
	case ExecRecoveryRequired:
		return []ExecutionState{ExecFailed, ExecCancelRequested, ExecRetryPending, ExecFrozenReplanRequired}
	default:
		return nil
	}
}

func transitionAllowed(from, to ExecutionState) bool {
	for _, candidate := range allowedTransitions(from) {
		if candidate == to {
			return true
		}
	}
	return false
}

// InvocationState is the durable state of one tool invocation. STARTED means the external side effect may
// have begun: it is the reason a crash inside that window is recovered as UNCERTAIN instead of retried.
type InvocationState string

const (
	InvocationPending   InvocationState = "PENDING"
	InvocationAdmitted  InvocationState = "ADMITTED"
	InvocationDenied    InvocationState = "DENIED"
	InvocationNotRun    InvocationState = "NOT_EXECUTED"
	InvocationStarted   InvocationState = "STARTED"
	InvocationCompleted InvocationState = "COMPLETED"
	InvocationFailed    InvocationState = "FAILED"
	InvocationUncertain InvocationState = "UNCERTAIN"
	// InvocationNotApplied is only written by an authorized reconciliation that observed no
	// side effect. The action may be attempted again, but only under a decision that
	// explicitly permits retry (#88 R2-P0-2).
	InvocationNotApplied InvocationState = "NOT_APPLIED"
	// InvocationReconciledApplied records that the side effect happened and was reconciled. It
	// is NOT "not executed": the same logical action must never run again (#88 R2-P0-2).
	InvocationReconciledApplied InvocationState = "RECONCILED_APPLIED"
)

// ResultState mirrors the accepted validation-command truthfulness rule (AGENTS.md, #104): a command's
// result is PASS only when the tool was resolved, the process started, the exit status was accepted AND
// the semantic assertion was satisfied. Empty output is never a PASS.
type ResultState string

const (
	ResultPass            ResultState = "PASS"
	ResultAssertionFailed ResultState = "ASSERTION_FAILED"
	ResultCommandFailed   ResultState = "COMMAND_FAILED"
	ResultToolNotFound    ResultState = "TOOL_NOT_FOUND"
	ResultInconclusive    ResultState = "INCONCLUSIVE"
)

// RetryClass classifies why an attempt stopped and what may happen next (packet §13). REPLAN_REQUIRED is
// deliberately not a retry: it goes through the Goal Guard replan path.
type RetryClass string

const (
	Retryable      RetryClass = "RETRYABLE"
	NonRetryable   RetryClass = "NON_RETRYABLE"
	ReplanRequired RetryClass = "REPLAN_REQUIRED"
)

// SessionState is the durable provider-session state. A lost session never implies a lost Goal, Work or
// Execution history (packet §4, TP-12 proof A).
type SessionState string

const (
	SessionOpen   SessionState = "OPEN"
	SessionLost   SessionState = "LOST"
	SessionClosed SessionState = "CLOSED"
)

// Capability is the explicit tool declaration that decides admission treatment. It is never inferred from
// a tool name (packet §7).
type Capability string

const (
	CapabilityReadOnly Capability = "READ_ONLY"
	CapabilityMutation Capability = "MUTATION"
)

// StopReason records why a run stopped.
type StopReason string

const (
	StopCompleted      StopReason = "WORK_COMPLETED"
	StopFailed         StopReason = "WORK_FAILED"
	StopBlocked        StopReason = "BLOCKED"
	StopDeferred       StopReason = "DEFERRED"
	StopFrozen         StopReason = "FROZEN_REPLAN_REQUIRED"
	StopHumanAuthority StopReason = "HUMAN_AUTHORITY_REQUIRED"
	StopCancelled      StopReason = "CANCELLED"
	StopBudget         StopReason = "BUDGET_EXHAUSTED"
	StopConditionHit   StopReason = "STOP_CONDITION"
	StopRetryPending   StopReason = "RETRY_PENDING"
	StopRecovery       StopReason = "RECOVERY_REQUIRED"
)

// Work is one bounded unit of work. Its identity is independent of any Task/Execution/Session identity
// (packet §4).
type Work struct {
	WorkID           string   `json:"work_id"`
	GoalID           string   `json:"goal_id"`
	Title            string   `json:"title"`
	WorkClass        string   `json:"work_class"`
	ServesOutcome    string   `json:"serves_outcome"`
	AdvancesEvidence []string `json:"advances_evidence,omitempty"`
	RequiredEvidence []string `json:"required_evidence,omitempty"`
	MutatesWorkspace bool     `json:"mutates_workspace"`
	ActionClass      string   `json:"action_class,omitempty"`
	// ChangesScope / RequiresHuman are declarations made by the caller of the Work, never inferred by the
	// loop. The Goal Guard decides what they mean (scope change belongs to Human authority, TPR-GOAL-006/007).
	ChangesScope  bool `json:"changes_scope,omitempty"`
	RequiresHuman bool `json:"requires_human,omitempty"`
	// RequirementID links the Work to the Requirement Realization requirement it serves, so the loop can
	// report requirement status without ever claiming acceptance itself.
	RequirementID string `json:"requirement_id,omitempty"`
	// NoOpCompletion declares that this Work legitimately needs no new action. The declaration alone never
	// closes the Work: it requires an accepted Work-satisfaction authority scoped to this Work's declared
	// outcome, action class and goal revision. No such authority exists in this repository today, so the
	// positive no-op path fails closed with ErrNoCompletionBasis and UnsupportedNoOpAuthorityPath
	// (#88 R3-P0-1). Requirement Realization acceptance is requirement truth, not a Work completion grant.
	NoOpCompletion bool `json:"no_op_completion,omitempty"`
	// CompletionBasis / CompletionAuthority / CompletionFacts are written durably when a Work is closed, so
	// the reason a Work is considered complete is auditable rather than inferred from a provider message.
	CompletionBasis     CompletionBasis `json:"completion_basis,omitempty"`
	CompletionAuthority string          `json:"completion_authority,omitempty"`
	CompletionFacts     []string        `json:"completion_facts,omitempty"`
	// GoalRevisionAtRegistration records the Goal revision this Work was registered under. The loop always
	// re-reads the current revision before an action; this field is provenance, never current truth.
	GoalRevisionAtRegistration int64     `json:"goal_revision_at_registration"`
	State                      WorkState `json:"state"`
	StateReason                string    `json:"state_reason,omitempty"`
	BlockerID                  string    `json:"blocker_id,omitempty"`
	ExecutionIDs               []string  `json:"execution_ids,omitempty"`
	Revision                   int64     `json:"revision"`
	RecordedAt                 time.Time `json:"recorded_at"`
	FactID                     string    `json:"-"`
}

// Execution is one attempt at one Work. Several executions may belong to the same Work (retry).
type Execution struct {
	ExecutionID             string         `json:"execution_id"`
	WorkID                  string         `json:"work_id"`
	GoalID                  string         `json:"goal_id"`
	GoalRevision            int64          `json:"goal_revision"`
	Attempt                 int            `json:"attempt"`
	PreviousExecutionID     string         `json:"previous_execution_id,omitempty"`
	RetryReason             string         `json:"retry_reason,omitempty"`
	RetryClass              RetryClass     `json:"retry_class,omitempty"`
	State                   ExecutionState `json:"state"`
	StateReason             string         `json:"state_reason,omitempty"`
	StopReason              StopReason     `json:"stop_reason,omitempty"`
	SessionID               string         `json:"session_id,omitempty"`
	AdmissionDecisionFactID string         `json:"admission_decision_fact_id,omitempty"`
	InvocationIDs           []string       `json:"invocation_ids,omitempty"`
	TurnIDs                 []string       `json:"turn_ids,omitempty"`
	ResultIDs               []string       `json:"result_ids,omitempty"`
	ProducedEvidenceIDs     []string       `json:"produced_evidence_ids,omitempty"`
	TurnCount               int            `json:"turn_count"`
	InvocationCount         int            `json:"invocation_count"`
	CancelRequested         bool           `json:"cancel_requested,omitempty"`
	StartedAt               time.Time      `json:"started_at,omitempty"`
	FinishedAt              time.Time      `json:"finished_at,omitempty"`
	RecordedAt              time.Time      `json:"recorded_at"`
	FactID                  string         `json:"-"`
}

// Session is a provider session. It is disposable: losing it must not lose Goal/Work/Execution state.
type Session struct {
	SessionID   string       `json:"session_id"`
	WorkID      string       `json:"work_id"`
	ExecutionID string       `json:"execution_id"`
	Provider    string       `json:"provider"`
	State       SessionState `json:"state"`
	Reason      string       `json:"reason,omitempty"`
	OpenedAt    time.Time    `json:"opened_at"`
	ClosedAt    time.Time    `json:"closed_at,omitempty"`
	FactID      string       `json:"-"`
}

// ProviderTurn is one durable provider turn record: the boundary between the loop and a provider.
type ProviderTurn struct {
	TurnID        string    `json:"turn_id"`
	ExecutionID   string    `json:"execution_id"`
	SessionID     string    `json:"session_id"`
	WorkID        string    `json:"work_id"`
	GoalRevision  int64     `json:"goal_revision"`
	TurnNumber    int       `json:"turn_number"`
	Purpose       string    `json:"purpose"`
	ProposalCount int       `json:"proposal_count"`
	Summary       string    `json:"summary,omitempty"`
	ContextFacts  []string  `json:"context_facts,omitempty"`
	RecordedAt    time.Time `json:"recorded_at"`
	FactID        string    `json:"-"`
}

// ToolInvocation binds one action to its authorization and its outcome (packet §6). A tool invocation is
// never executed from `tool name + args` alone.
type ToolInvocation struct {
	InvocationID string `json:"invocation_id"`
	// Identity is unique inside one execution; ActionIdentity is the same action seen from the Work level, so
	// an uncertain side effect from an earlier attempt can be recognised by a later attempt (packet §24).
	Identity       string `json:"identity"`
	ActionIdentity string `json:"action_identity"`
	ExecutionID    string `json:"execution_id"`
	WorkID         string `json:"work_id"`
	GoalID         string `json:"goal_id"`
	GoalRevision   int64  `json:"goal_revision"`
	ActionID       string `json:"action_id"`
	// AuthorizedArgsDigest is an additive, optional fingerprint of the exact argument map this invocation was
	// admitted with (CanonicalActionArgsDigest). It exists because the legacy ActionIdentity byte layout is not
	// injective over argument maps (#90 R3-P0-1), so a consumer that must prove the exact arguments — such as an
	// external system call — verifies this digest in addition to the legacy identity. It stores a digest only,
	// never raw argument values, and it changes no existing identity, dedupe or non-replay semantics. Records
	// written before this field existed leave it empty, and a consumer must then fail closed rather than infer
	// an exact-argument grant.
	AuthorizedArgsDigest string          `json:"authorized_args_digest,omitempty"`
	ToolID               string          `json:"tool_id"`
	Capability           Capability      `json:"capability"`
	MutationKind         string          `json:"mutation_kind,omitempty"`
	MutationClass        string          `json:"mutation_class,omitempty"`
	TargetResource       string          `json:"target_resource_id,omitempty"`
	ReadOnly             bool            `json:"read_only"`
	State                InvocationState `json:"state"`
	StateReason          string          `json:"state_reason,omitempty"`
	AdmissionOutcome     string          `json:"admission_outcome,omitempty"`
	AdmissionFactID      string          `json:"admission_decision_fact_id,omitempty"`
	// Resolution / ProcessStarted / AssertionSatisfied / ExitStatus mirror the completion attestation of this
	// invocation, and RecoveryDecisionID records the durable reconciliation decision that released an
	// uncertainty fence (#88 B2). All of them are recorded facts, never caller assertions.
	Resolution          ResolutionState `json:"resolution,omitempty"`
	ProcessStarted      bool            `json:"process_started"`
	AssertionSatisfied  bool            `json:"assertion_satisfied"`
	SideEffect          SideEffectState `json:"side_effect,omitempty"`
	SideEffectBasis     SideEffectBasis `json:"side_effect_basis,omitempty"`
	ExitStatus          int             `json:"exit_status"`
	RecoveryDecisionID  string          `json:"recovery_decision_id,omitempty"`
	ResponsibilityGate  string          `json:"responsibility_gate,omitempty"`
	ResultID            string          `json:"result_id,omitempty"`
	ProducedEvidenceIDs []string        `json:"produced_evidence_ids,omitempty"`
	StartedAt           time.Time       `json:"started_at,omitempty"`
	CompletedAt         time.Time       `json:"completed_at,omitempty"`
	RecordedAt          time.Time       `json:"recorded_at"`
	FactID              string          `json:"-"`
}

// UnsupportedNoOpAuthorityPath labels the missing authority source for a positive no-op Work completion:
// there is no accepted authority scoped to "this Work's declared obligation is already satisfied"
// (#88 R3-P0-1). The loop reports that gap instead of authorising completion from a caller bool.
const UnsupportedNoOpAuthorityPath = "UNSUPPORTED_AUTHORITY_PATH"

// PositiveRecoveryAvailability states that releasing an uncertainty fence through an accepted authority is NOT
// implemented, and UnsupportedReconciliationAuthority labels that missing authority source. The refusal is a
// safety default, not proof that recovery-resume works: verifyObservation validates execution provenance, not
// a semantically matched observation outcome, so allowlisting a gate string would be unsafe (#88 R3).
const (
	PositiveRecoveryAvailability       = "POSITIVE_RECOVERY_NOT_AVAILABLE"
	UnsupportedReconciliationAuthority = "UNSUPPORTED_AUTHORITY_PATH"
)

// CompletionBasis is the durable reason why a Work may be closed successfully. A provider turn that simply
// claims completion is never one of them (#88 B4).
type CompletionBasis string

const (
	// CompletionEvidenceBacked: every required evidence identity of the Work is current in the Goal Guard.
	CompletionEvidenceBacked CompletionBasis = "EVIDENCE_BACKED"
	// CompletionActionBacked: the Work declared no required evidence, and it has at least one committed
	// result from a real executed action.
	CompletionActionBacked CompletionBasis = "ACTION_BACKED"
	// CompletionAuthorizedNoOp: would require an accepted Work-satisfaction authority. None exists, so this
	// basis is never written today: a Work declaring NoOpCompletion fails closed with
	// UnsupportedNoOpAuthorityPath (#88 R3-P0-1). It is kept as a named basis so the seam is explicit.
	CompletionAuthorizedNoOp CompletionBasis = "AUTHORIZED_NO_OP"
)

// Result is the raw outcome of one invocation. It is not Evidence and it is not Acceptance.
type Result struct {
	ResultID           string      `json:"result_id"`
	InvocationID       string      `json:"invocation_id"`
	ExecutionID        string      `json:"execution_id"`
	WorkID             string      `json:"work_id"`
	GoalID             string      `json:"goal_id"`
	GoalRevision       int64       `json:"goal_revision"`
	State              ResultState `json:"result_state"`
	Summary            string      `json:"summary,omitempty"`
	ToolID             string      `json:"tool_id"`
	ResolvedExecutable string      `json:"resolved_executable,omitempty"`
	Transport          string      `json:"transport,omitempty"`
	// Resolution / ProcessStarted / AssertionSatisfied are the durable attestations behind the result state:
	// the accepted truthfulness rule requires binary resolved AND process started AND exit accepted AND
	// assertion satisfied, and keeps a missing tool distinguishable from a failed command.
	Resolution         ResolutionState `json:"resolution"`
	ProcessStarted     bool            `json:"process_started"`
	AssertionSatisfied bool            `json:"assertion_satisfied"`
	// SideEffect is the side-effect state the loop is willing to act on, and SideEffectBasis records why it is
	// trusted. DeclaredSideEffect keeps what the tool claimed, for audit only: a self-declared "no effect" for
	// a started action never changes the fence (#88 R3-P0-2).
	SideEffect          SideEffectState `json:"side_effect"`
	SideEffectBasis     SideEffectBasis `json:"side_effect_basis,omitempty"`
	DeclaredSideEffect  SideEffectState `json:"declared_side_effect,omitempty"`
	ExitStatus          int             `json:"exit_status"`
	StdoutDigest        string          `json:"stdout_digest,omitempty"`
	StderrDigest        string          `json:"stderr_digest,omitempty"`
	StdoutExcerpt       string          `json:"stdout_excerpt,omitempty"`
	StderrExcerpt       string          `json:"stderr_excerpt,omitempty"`
	Assertion           string          `json:"assertion,omitempty"`
	StartedAt           time.Time       `json:"started_at"`
	FinishedAt          time.Time       `json:"finished_at"`
	ProducedEvidenceIDs []string        `json:"produced_evidence_ids,omitempty"`
	RecordedAt          time.Time       `json:"recorded_at"`
	FactID              string          `json:"-"`
}

// ProducedEvidence links a Result to an evidence identity that a requirement or Goal Contract can consume.
// Producing evidence is not acceptance.
type ProducedEvidence struct {
	LinkID           string    `json:"link_id"`
	EvidenceID       string    `json:"evidence_id"`
	ResultID         string    `json:"result_id"`
	InvocationID     string    `json:"invocation_id"`
	ExecutionID      string    `json:"execution_id"`
	WorkID           string    `json:"work_id"`
	GoalID           string    `json:"goal_id"`
	GoalRevision     int64     `json:"goal_revision"`
	Digest           string    `json:"digest"`
	Source           string    `json:"source"`
	RecordedIntoGoal bool      `json:"recorded_into_goal"`
	RecordedAt       time.Time `json:"recorded_at"`
	FactID           string    `json:"-"`
}

// ToolSpec is the explicit capability declaration of a tool.
type ToolSpec struct {
	ToolID     string     `json:"tool_id"`
	Capability Capability `json:"capability"`
	// Two different kinds of mutation are kept apart on purpose. MutationKind is the tool's own declared
	// intent for an ordinary workspace action (edit a file, run a command with side effects): it is
	// declared, never inferred from the tool name. GovernedMutationClass is set only when the tool performs
	// a Goal Guard *governed* mutation (recording evidence, revising the goal, changing guard state) —
	// only then does the action need an admission Grant, because only then is the mutation itself governed
	// state.
	MutationKind          string `json:"mutation_kind,omitempty"`
	GovernedMutationClass string `json:"governed_mutation_class,omitempty"`
	// RequiresResource declares that the tool acts on one Managed Resource, and which responsibility
	// dimensions must be KNOWN and held by the required party before the mutation may run.
	RequiresResource     bool                  `json:"requires_resource,omitempty"`
	ResponsibilityChecks []ResponsibilityCheck `json:"responsibility_checks,omitempty"`
	// ProductionTimeout is the maximum time the loop waits for one invocation. It belongs to the loop, not
	// to the tool, so a hung tool is classified as a retryable transport timeout.
	Summary string `json:"summary,omitempty"`
}

// ResponsibilityCheck is one responsibility question the loop must answer through #93 before a resource
// mutation. It never infers ownership: UNKNOWN and CONFLICT both refuse the mutation.
type ResponsibilityCheck struct {
	Dimension     responsibility.Dimension        `json:"dimension"`
	RequiredParty responsibility.ResponsibleParty `json:"required_party"`
}

// ContextSnapshot is the minimum context rebuilt from durable facts for every provider turn (packet §25).
// Session history is an input, never the only truth.
type ContextSnapshot struct {
	GoalID              string               `json:"goal_id"`
	GoalRevision        int64                `json:"goal_revision"`
	GuardState          goalguard.GuardState `json:"guard_state"`
	AllowedWork         []string             `json:"allowed_work,omitempty"`
	ForbiddenWork       []string             `json:"forbidden_work,omitempty"`
	BlockedWork         []string             `json:"blocked_work,omitempty"`
	BlockerID           string               `json:"blocker_id,omitempty"`
	BlockerReason       string               `json:"blocker_reason,omitempty"`
	BlockedOutcome      string               `json:"blocked_outcome,omitempty"`
	RequiredEvidence    []string             `json:"required_evidence,omitempty"`
	StopConditions      []string             `json:"stop_conditions,omitempty"`
	WorkID              string               `json:"work_id"`
	WorkState           WorkState            `json:"work_state"`
	WorkClass           string               `json:"work_class"`
	ExecutionID         string               `json:"execution_id"`
	ExecutionState      ExecutionState       `json:"execution_state"`
	Attempt             int                  `json:"attempt"`
	RecentResults       []string             `json:"recent_results,omitempty"`
	ProducedEvidence    []string             `json:"produced_evidence,omitempty"`
	ResponsibilityNotes []string             `json:"responsibility_notes,omitempty"`
	RequirementStatus   string               `json:"requirement_status,omitempty"`
	RefreshedFrom       []string             `json:"refreshed_from,omitempty"`
	RefreshedAt         time.Time            `json:"refreshed_at"`
}

// Budget bounds one run (packet §17). The values are implementation defaults, not product-permanent
// constants: no accepted authority fixes them, so they stay configurable.
type Budget struct {
	MaxTurns           int `json:"max_turns"`
	MaxToolInvocations int `json:"max_tool_invocations"`
}

const (
	// DefaultMaxTurns is the implementation default bound on provider turns per execution.
	DefaultMaxTurns = 8
	// DefaultMaxToolInvocations is the implementation default bound on tool invocations per execution.
	DefaultMaxToolInvocations = 16
)

func (b Budget) withDefaults() Budget {
	if b.MaxTurns <= 0 {
		b.MaxTurns = DefaultMaxTurns
	}
	if b.MaxToolInvocations <= 0 {
		b.MaxToolInvocations = DefaultMaxToolInvocations
	}
	return b
}

// RunOutcome reports what happened to one Work during one run.
type RunOutcome struct {
	WorkID      string         `json:"work_id"`
	ExecutionID string         `json:"execution_id"`
	Attempt     int            `json:"attempt"`
	WorkState   WorkState      `json:"work_state"`
	Execution   ExecutionState `json:"execution_state"`
	StopReason  StopReason     `json:"stop_reason"`
	RetryClass  RetryClass     `json:"retry_class,omitempty"`
	Reasons     []string       `json:"reasons,omitempty"`
	BlockedWork []string       `json:"blocked_work,omitempty"`
	ReplanHint  string         `json:"replan_hint,omitempty"`
	// CompletionBasis / CompletionFacts report the auditable basis of a successful Work (#88 B4).
	CompletionBasis CompletionBasis `json:"completion_basis,omitempty"`
	CompletionFacts []string        `json:"completion_facts,omitempty"`
}
