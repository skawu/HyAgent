// Package responsibility implements the Responsibility / Resource Attribution semantics of TP-24 as
// durable runtime facts, relations, projections and a deterministic write validator.
//
// Authority (every semantic below maps to one of these; none of them is invented here):
//   - TPR-CORE-008 关联不等于归属或责任【P0】: 必须区分调用、依赖、关联、运行位置、服务对象、所有权、
//     生命周期责任、资源责任和产品责任；不得从"有关联"自动推出"属于 HyAgent / 由 HyAgent 负责"，
//     依据不足时保持未知。
//   - TPR-FORM-005 Desktop 必须具有明确安装、运行与资源边界【P0】: 外部模型运行时、外部工具和用户自有服务的
//     资源消耗与 HyAgent 自身资源预算分离。
//   - TPR-MODEL-005 外部模型运行时不自动成为 HyAgent 自身运行责任【P0】: 仅因调用接口不能推导模型运行时
//     属于 HyAgent，也不能默认把其部署、显存、算力和生命周期计入 HyAgent Desktop 自身责任与资源预算。
//   - Detailed Design V2 §5.1/§5.2/§5.3 Relationship Fact vs Responsibility Fact, 不变量
//     `relationship != responsibility`, 未知责任必须保持 UNKNOWN / UNRESOLVED。
//   - Detailed Design V2 §13 Managed Resource 五分类与 Resource Attribution 六问。
//   - Detailed Design V2 §14 Provider Runtime Binding 不自动转移生命周期责任。
//   - Internal Architecture V3 §6.1 (calls/uses/depends_on/runs_on/serves/owned_by/lifecycle_responsible_by/
//     resource_responsible_by/product_responsible_by 分开表达；一个关系不能自动推出另一个关系)。
//   - `.agents/requirements/analysis/responsibility-boundary-system-invariant-v1.md` RB-I1..RB-I5
//     (Relation Does Not Imply Responsibility / Responsibility Requires Explicit Evidence /
//     Orthogonal Dimensions Stay Orthogonal / Derived Projection Must Use Responsibility Facts /
//     Conflict Blocks Projection)。
//   - `.agents/requirements/analysis/responsibility-boundary-confusion-prevention-v1.md`
//     责任边界卡字段、稳定判定规则、Case A–D metamorphic tests、§8 Local Model Provider 正确表示。
//   - implementation-wbs-v2.md P0A-04 (#93 / TP-24): Responsibility Write Validator, Projection Guard,
//     managed resource / resource owner, lifecycle/packaging/failure/data/authority boundary,
//     cross-artifact consistency, metamorphic tests.
//
// Boundary (packet §20, related != belongs): Goal Guard governs whether a responsibility mutation may
// happen; Requirement Realization proves the requirement was implemented/validated/accepted; this package
// owns responsibility semantics. It does not absorb either of them.
package responsibility

import "time"

// Fact kind namespace. These are data values on the existing generic fact/relation/current-projection
// surface of the accepted #87 Factstore (SchemaVersion stays 11), not schema changes.
const (
	KindResource               = "resp.resource"
	KindRelation               = "resp.relation"
	KindResponsibilityClaim    = "resp.responsibility_claim"
	KindResponsibilityEvidence = "resp.responsibility_evidence"
	KindAuthorityConstraint    = "resp.authority_constraint"
	KindAttribution            = "resp.attribution"
	KindConflict               = "resp.conflict"

	// Relation types between responsibility objects (verifiable via the Factstore relation surface).
	RelationClaimAboutResource = "responsibility_of" // claim -> resource
	RelationClaimEvidencedBy   = "evidenced_by"      // claim -> responsibility evidence
	RelationRelationToResource = "relates_to"        // relation fact -> resource
	RelationClaimSupersedes    = "supersedes"        // newer claim -> older claim
	RelationConstrains         = "constrains"        // resource -> authority constraint

	DefaultResponsibilityScope = "responsibility-v1"
	ProvenanceContractID       = "p0a-responsibility-resource-attribution-contract-v1"
)

// Dimension is the responsibility axis. They stay orthogonal (RB-I3): nothing changes more than one.
type Dimension string

const (
	DimensionLifecycle Dimension = "LIFECYCLE" // start / stop / restart / upgrade / teardown
	DimensionResource  Dimension = "RESOURCE"  // CPU / memory / disk / port / process lifetime
	DimensionPackaging Dimension = "PACKAGING" // bundle / install / version / update / dependency distribution
	DimensionFailure   Dimension = "FAILURE"   // detect / retry / recover / surface error / escalate
	DimensionData      Dimension = "DATA"      // create / retain / mutate / delete / backup / access boundary
	DimensionAuthority Dimension = "AUTHORITY" // may mutate / start-stop / reconfigure / accept / approve / revoke
)

func AllDimensions() []Dimension {
	return []Dimension{DimensionLifecycle, DimensionResource, DimensionPackaging,
		DimensionFailure, DimensionData, DimensionAuthority}
}

func knownDimension(d Dimension) bool {
	for _, candidate := range AllDimensions() {
		if candidate == d {
			return true
		}
	}
	return false
}

// ResponsibleParty identifies who is responsible. UNKNOWN is a legitimate value, but it is expressed by
// the *absence* of a claim (state UNKNOWN), never by writing a claim whose party is UNKNOWN.
type ResponsibleParty string

const (
	PartyHyAgent         ResponsibleParty = "HYAGENT"
	PartyUser            ResponsibleParty = "USER"
	PartyEnterprise      ResponsibleParty = "ENTERPRISE"
	PartyThirdParty      ResponsibleParty = "THIRD_PARTY"
	PartyProvider        ResponsibleParty = "PROVIDER"
	PartyExecutionTarget ResponsibleParty = "EXECUTION_TARGET"
	PartyExternalService ResponsibleParty = "EXTERNAL_SERVICE"
)

func knownParty(p ResponsibleParty) bool {
	switch p {
	case PartyHyAgent, PartyUser, PartyEnterprise, PartyThirdParty, PartyProvider,
		PartyExecutionTarget, PartyExternalService:
		return true
	default:
		return false
	}
}

// ResponsibilityState is the attribution state of one (resource, dimension) pair. UNKNOWN is not an
// error and never gets filled in by inference; CONFLICT blocks projection until an accepted superseding
// resolution exists (RB-I5).
type ResponsibilityState string

const (
	StateKnown    ResponsibilityState = "KNOWN"
	StateUnknown  ResponsibilityState = "UNKNOWN"
	StateConflict ResponsibilityState = "CONFLICT"
)

// ManagementClassification is the accepted five-way Managed Resource classification (Detailed Design V2
// §13). It is a *derived* classification: it is produced from responsibility facts, never asserted by a
// caller, so "runs on localhost" cannot be written as "HyAgent-owned".
type ManagementClassification string

const (
	ClassHyAgentOwned           ManagementClassification = "HYAGENT_OWNED"
	ClassHyAgentManagedExternal ManagementClassification = "HYAGENT_MANAGED_EXTERNAL"
	ClassUserManagedExternal    ManagementClassification = "USER_MANAGED_EXTERNAL"
	ClassProviderManagedRemote  ManagementClassification = "PROVIDER_MANAGED_REMOTE"
	ClassExecutionTargetOwned   ManagementClassification = "EXECUTION_TARGET_OWNED"
	ClassUnclassified           ManagementClassification = "UNCLASSIFIED"
)

// RelationKind is a pure relationship. None of these implies ownership, lifecycle, resource, packaging,
// data or authority responsibility (RB-I1).
type RelationKind string

const (
	RelationUses       RelationKind = "USES"
	RelationCalls      RelationKind = "CALLS"
	RelationDependsOn  RelationKind = "DEPENDS_ON"
	RelationConnectsTo RelationKind = "CONNECTS_TO"
	RelationExecutes   RelationKind = "EXECUTES"
	RelationHosts      RelationKind = "HOSTS"
	RelationObserves   RelationKind = "OBSERVES"
	RelationReads      RelationKind = "READS"
	RelationWrites     RelationKind = "WRITES"
)

func knownRelationKind(k RelationKind) bool {
	switch k {
	case RelationUses, RelationCalls, RelationDependsOn, RelationConnectsTo, RelationExecutes,
		RelationHosts, RelationObserves, RelationReads, RelationWrites:
		return true
	default:
		return false
	}
}

// Resource is a Managed Resource: a stable identity plus descriptive, observed attributes.
//
// Identity is never a locator: the same host may carry a HyAgent-owned child process, a user-started model
// runtime, an external database, a system service and a third-party tool, and they are different
// resources. The descriptive boundaries and the management classification are *not* fields here — they are
// derived from responsibility facts (RB-I4), so a caller cannot assert them.
type Resource struct {
	ResourceID  string    `json:"resource_id"`
	Kind        string    `json:"kind"`
	DisplayName string    `json:"display_name"`
	Locator     string    `json:"locator,omitempty"`
	External    bool      `json:"external,omitempty"`
	Revision    int64     `json:"revision"`
	Superseded  bool      `json:"superseded,omitempty"`
	RecordedAt  time.Time `json:"recorded_at"`
	FactID      string    `json:"-"`
}

// Relation is a relationship fact between a subject and a resource.
type Relation struct {
	RelationID string       `json:"relation_id"`
	Kind       RelationKind `json:"kind"`
	From       string       `json:"from"`
	ResourceID string       `json:"resource_id"`
	Note       string       `json:"note,omitempty"`
	Superseded bool         `json:"superseded,omitempty"`
	RecordedAt time.Time    `json:"recorded_at"`
	FactID     string       `json:"-"`
}

// ResponsibilityEvidenceKind is the accepted evidence basis vocabulary (RB-I2: Human confirmation,
// accepted Product/Architecture/Technology decision, verifiable product/install/config/deployment fact,
// official contract/license, or a controlled derivation from known responsibility facts with provenance).
type ResponsibilityEvidenceKind string

const (
	EvidenceProductAuthority           ResponsibilityEvidenceKind = "PRODUCT_AUTHORITY"
	EvidenceArchitectureAuthority      ResponsibilityEvidenceKind = "ARCHITECTURE_AUTHORITY"
	EvidenceHumanDecision              ResponsibilityEvidenceKind = "HUMAN_DECISION"
	EvidenceVerifiedRuntimeObservation ResponsibilityEvidenceKind = "VERIFIED_RUNTIME_OBSERVATION"
	EvidenceManagedResourceContract    ResponsibilityEvidenceKind = "MANAGED_RESOURCE_CONTRACT"
)

// ObservationKind qualifies a VERIFIED_RUNTIME_OBSERVATION. The inadmissible kinds are exactly the ones
// that only prove a relation or a locator (packet §16): hostname, PID, port, socket and API availability
// are Resource/Relation evidence, never ownership evidence.
type ObservationKind string

const (
	ObservationManagedLaunch ObservationKind = "MANAGED_LAUNCH"
	ObservationHostname      ObservationKind = "HOSTNAME"
	ObservationPID           ObservationKind = "PID"
	ObservationPort          ObservationKind = "PORT"
	ObservationSocket        ObservationKind = "SOCKET"
	ObservationAPIAvailable  ObservationKind = "API_AVAILABILITY"
)

func admissibleObservation(k ObservationKind) bool {
	return k == ObservationManagedLaunch
}

// ResponsibilityEvidence is the durable basis a responsibility claim may cite. A relation fact can never
// be evidence: evidence must be registered here, with an accepted kind and a locator that points at a real
// artifact (a document section, a Human evidence id, or a managed resource contract).
type ResponsibilityEvidence struct {
	EvidenceID      string                     `json:"evidence_id"`
	Kind            ResponsibilityEvidenceKind `json:"kind"`
	Locator         string                     `json:"locator"`
	Basis           string                     `json:"basis"`
	Observation     ObservationKind            `json:"observation,omitempty"`
	HumanEvidenceID string                     `json:"human_evidence_id,omitempty"`
	// CoveredDimensions is used by MANAGED_RESOURCE_CONTRACT: a managed child contract covers exactly what
	// it declares, so lifecycle/resource/failure responsibility does not silently spread to DATA /
	// AUTHORITY / PACKAGING (packet §10, negative proof 18).
	CoveredDimensions []Dimension `json:"covered_dimensions,omitempty"`
	ManagedResourceID string      `json:"managed_resource_id,omitempty"`
	// ContentDigest is the digest of the Human evidence artifact at registration time. It is re-checked
	// when a claim is written, so a re-issued Human statement cannot keep supporting responsibility.
	ContentDigest    string    `json:"content_digest,omitempty"`
	Superseded       bool      `json:"superseded,omitempty"`
	SupersededReason string    `json:"superseded_reason,omitempty"`
	RecordedAt       time.Time `json:"recorded_at"`
	FactID           string    `json:"-"`
}

// AuthorityConstraint is an accepted statement that forbids a party from being responsible for a
// (resource, dimension). It is how cross-artifact consistency is enforced mechanically: TPR-MODEL-005 and
// Detailed Design V2 §8/§13 say an external local model runtime is not HyAgent's lifecycle/packaging/
// resource responsibility, so a claim that asserts the opposite conflicts with accepted authority.
type AuthorityConstraint struct {
	ConstraintID         string           `json:"constraint_id"`
	ResourceID           string           `json:"resource_id"`
	Dimension            Dimension        `json:"dimension"`
	ForbiddenParty       ResponsibleParty `json:"forbidden_party"`
	Basis                string           `json:"basis"`
	SourceEvidenceID     string           `json:"source_evidence_id"`
	Superseded           bool             `json:"superseded,omitempty"`
	SupersededByEvidence string           `json:"superseded_by_evidence,omitempty"`
	RecordedAt           time.Time        `json:"recorded_at"`
	FactID               string           `json:"-"`
}

// ResponsibilityClaim is the first-class responsibility fact. It is the only source an ownership or
// responsibility projection may use.
type ResponsibilityClaim struct {
	ClaimID        string           `json:"claim_id"`
	ResourceID     string           `json:"resource_id"`
	Dimension      Dimension        `json:"dimension"`
	Party          ResponsibleParty `json:"party"`
	PartyRef       string           `json:"party_ref,omitempty"`
	EvidenceID     string           `json:"evidence_id"`
	Basis          string           `json:"basis"`
	AssertedBy     string           `json:"asserted_by,omitempty"` // audit metadata only, never authority
	Revision       int64            `json:"revision"`
	Superseded     bool             `json:"superseded,omitempty"`
	SupersededBy   string           `json:"superseded_by,omitempty"`
	Conflicting    bool             `json:"conflicting,omitempty"`
	ConflictReason string           `json:"conflict_reason,omitempty"`
	RecordedAt     time.Time        `json:"recorded_at"`
	FactID         string           `json:"-"`
}

// Conflict is the durable conflict projection of one (resource, dimension).
type Conflict struct {
	ConflictID string    `json:"conflict_id"`
	ResourceID string    `json:"resource_id"`
	Dimension  Dimension `json:"dimension"`
	ClaimIDs   []string  `json:"claim_ids"`
	Parties    []string  `json:"parties"`
	Reason     string    `json:"reason"`
	Resolved   bool      `json:"resolved,omitempty"`
	Resolution string    `json:"resolution,omitempty"`
	RecordedAt time.Time `json:"recorded_at"`
	FactID     string    `json:"-"`
}

// DimensionAttribution is the derived state of one dimension. UNKNOWN is reported as UNKNOWN: it is never
// coerced into a party, and a CONFLICT is reported as CONFLICT instead of "the most likely one".
type DimensionAttribution struct {
	Dimension   Dimension           `json:"dimension"`
	State       ResponsibilityState `json:"state"`
	Party       ResponsibleParty    `json:"party,omitempty"`
	PartyRef    string              `json:"party_ref,omitempty"`
	ClaimID     string              `json:"claim_id,omitempty"`
	EvidenceID  string              `json:"evidence_id,omitempty"`
	Basis       string              `json:"basis,omitempty"`
	ConflictIDs []string            `json:"conflict_ids,omitempty"`
	Reasons     []string            `json:"reasons,omitempty"`
}

// Attribution is the complete Resource Attribution: identity, relations and every dimension.
type Attribution struct {
	Resource            Resource                 `json:"resource"`
	Relations           []Relation               `json:"relations"`
	Dimensions          []DimensionAttribution   `json:"dimensions"`
	Classification      ManagementClassification `json:"management_classification"`
	ClassificationBasis []string                 `json:"management_classification_basis,omitempty"`
}

// Explanation answers "why is this party responsible for this resource/dimension?" with the chain
// Resource → Responsibility Fact → Evidence/Authority → provenance. It never returns a bare answer.
type Explanation struct {
	ResourceID  string                  `json:"resource_id"`
	Dimension   Dimension               `json:"dimension"`
	State       ResponsibilityState     `json:"state"`
	Party       ResponsibleParty        `json:"party,omitempty"`
	Claim       *ResponsibilityClaim    `json:"claim,omitempty"`
	Evidence    *ResponsibilityEvidence `json:"evidence,omitempty"`
	Constraints []AuthorityConstraint   `json:"constraints,omitempty"`
	Conflicts   []Conflict              `json:"conflicts,omitempty"`
	Reasons     []string                `json:"reasons"`
}

// ProjectionName is an upper-layer projection that must not show UNKNOWN as KNOWN (RB-I4 / packet §13).
type ProjectionName string

const (
	ProjectionInstaller      ProjectionName = "INSTALLER"
	ProjectionResourceBudget ProjectionName = "RESOURCE_BUDGET"
	ProjectionProcessTree    ProjectionName = "PROCESS_TREE"
	ProjectionFailureAttrib  ProjectionName = "FAILURE_ATTRIBUTION"
	ProjectionSecurityBound  ProjectionName = "SECURITY_BOUNDARY"
)

// ProjectionDecision is the deterministic verdict of the Projection Guard. UNKNOWN and CONFLICT are
// reported as themselves; a projection may only proceed when the required responsibility is KNOWN and
// held by the party the projection assumes.
type ProjectionDecision struct {
	Projection ProjectionName      `json:"projection"`
	ResourceID string              `json:"resource_id"`
	Dimension  Dimension           `json:"dimension"`
	Allowed    bool                `json:"allowed"`
	State      ResponsibilityState `json:"state"`
	Party      ResponsibleParty    `json:"party,omitempty"`
	Required   ResponsibleParty    `json:"required_party"`
	EvidenceID string              `json:"evidence_id,omitempty"`
	Reasons    []string            `json:"reasons"`
}
