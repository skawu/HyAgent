package realization

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TP-23 proofs (contract "TP-23 Minimum Proof", packet §12). Each proof starts from a real accepted
// requirement identity, binds a real mechanism of this repository, records evidence produced by a real
// local execution (never a claim), runs an explicit validation, and records the authority decision that
// actually happened. Human evidence is never invented: where an existing Human artifact is only the
// authority source it is expressed as the authority source, not as runtime evidence.

// Proof A — DETERMINISTIC_ENFORCEMENT: proposal != authorization, enforced by the Goal Guard.
func TestTP23ProofA_DeterministicEnforcement(t *testing.T) {
	reg, dir := newRegistry(t)
	f := newFixture(t, reg, testRequirementID,
		"提出动作不等于获得扩大范围的授权：未经准入的动作不得执行，且不得获得 mutation authority",
		MechanismDeterministicEnforcement,
		"runtime/hyagentd/internal/goalguard (admission + opaque single-use Grant)", testEvidenceReqID)

	// the mechanism is exercised for real: the Goal Guard bypass negative proofs are executed locally
	ev := recordRealEvidence(t, f, "tp23.a.evidence", moduleDir(t), "go", "test",
		"./internal/goalguard/", "-run", "TestBypass", "-count=1")

	validation, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "tp23.a.validation", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if validation.Result != ValidationPass {
		t.Fatalf("proof A validation did not pass: %+v", validation)
	}

	ref := registerMergeAuthority(t, reg, "tp23.a.authority",
		"https://github.com/skawu/HyAgent/pull/120", "dc21ac08f9e2284bf7e78dfb26233ee9ac8fea0b")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "tp23.a.acceptance", Authority: AuthorityOwnerEngineering,
		AuthorityReferenceID: ref.AuthorityReferenceID, RequirementID: testRequirementID,
		ValidationRefs: []string{validation.ValidationID}, Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
		t.Fatalf("acceptance: %v", err)
	}

	explanation, err := reg.Explain(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	assertProofComplete(t, explanation, "runtime/hyagentd/internal/goalguard")

	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	after, err := reopened.Explain(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("explain after restart: %v", err)
	}
	assertProofComplete(t, after, "runtime/hyagentd/internal/goalguard")
}

// Proof B — OWNER_REVIEW: machine validation PASS is not Engineering Acceptance; the Owner decision is a
// separate, registered authority act.
func TestTP23ProofB_OwnerReview(t *testing.T) {
	reg, dir := newRegistry(t)
	const ownerRequirementID = "TPR-ACC-001"
	f := newFixture(t, reg, ownerRequirementID,
		"工程验收由 HyAgent 交付体系负责：基于证据判断实现、验证、风险和需求对齐是否满足可交付条件",
		MechanismOwnerReview,
		"Owner review of the integrated change (PR review + merge record)", "er.acc001.owner-review")

	// real machine evidence: the reviewed change is integrated at the recorded commit
	ev := recordRealEvidence(t, f, "tp23.b.evidence", repoRoot(t), "git", "show", "-s",
		"--format=%H%n%an", "a549a29838f9d49e0dd3d32de81cdc2af4c9c333")

	validation, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "tp23.b.validation", RequirementID: ownerRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if validation.Result != ValidationPass {
		t.Fatalf("proof B validation did not pass: %+v", validation)
	}

	// machine PASS is explicitly not acceptance
	status, err := reg.Status(ctx(), ownerRequirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Validation != ValidatedYes || status.Acceptance != AcceptedNo {
		t.Fatalf("machine PASS must not be acceptance: %+v", status)
	}

	ref := registerMergeAuthority(t, reg, "tp23.b.authority",
		"https://github.com/skawu/HyAgent/pull/122", "a549a29838f9d49e0dd3d32de81cdc2af4c9c333")
	acceptance, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "tp23.b.acceptance", Authority: AuthorityOwnerEngineering,
		AuthorityReferenceID: ref.AuthorityReferenceID, RequirementID: ownerRequirementID,
		ValidationRefs: []string{validation.ValidationID}, Result: AcceptanceAccepted, Actor: "owner"})
	if err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if acceptance.Authority != AuthorityOwnerEngineering || acceptance.AuthorityReferenceID != ref.AuthorityReferenceID {
		t.Fatalf("acceptance does not carry its authority: %+v", acceptance)
	}

	explanation, err := reg.Explain(ctx(), ownerRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	assertProofComplete(t, explanation, "Owner review")
	joined := strings.Join(explanation.Reasons, " ")
	if !strings.Contains(joined, "authority_evidence=") || !strings.Contains(joined, "verifier=git-commit-verifier") {
		t.Fatalf("explanation does not name the verified authority artifact: %v", explanation.Reasons)
	}
	evidence, err := reg.CurrentAuthorityEvidence(ctx(), ref.AuthorityEvidenceID)
	if err != nil || evidence.State != VerificationVerified {
		t.Fatalf("verified authority not durable: %+v (%v)", evidence, err)
	}
	if !strings.Contains(joined, evidence.CanonicalIdentity) {
		t.Fatalf("explanation does not name the verified canonical identity %s: %v",
			evidence.CanonicalIdentity, explanation.Reasons)
	}

	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	after, err := reopened.Explain(ctx(), ownerRequirementID)
	if err != nil {
		t.Fatalf("explain after restart: %v", err)
	}
	assertProofComplete(t, after, "Owner review")
}

// Proof C — RUNTIME_EVIDENCE_VALIDATION: the accepted validation-transport semantics
// (HRE-20260928-027: LOCAL default, WORKFLOW opt-in only) with its Human authority source.
func TestTP23ProofC_RuntimeEvidenceValidation(t *testing.T) {
	reg, dir := newRegistry(t)
	const policyRequirementID = "HRE-20260928-027-LOCAL-VALIDATION-DEFAULT"
	hrePath := filepath.Join(repoRoot(t), ".agents", "requirements", "evidence",
		"HRE-20260928-027-local-build-test-default-workflow-opt-in.md")
	if _, err := os.Stat(hrePath); err != nil {
		t.Fatalf("canonical Human evidence is missing: %v", err)
	}

	// the requirement's stable identity is sourced to the Human evidence it derives from
	req, err := reg.ReviseRequirement(ctx(), RequirementRevision{
		RequirementID: policyRequirementID, Title: "本地构建/测试为默认验证路径；workflow 需 Human 显式授权",
		Statement: "验证默认以本地构建/测试为准；workflow/CI 只有在 Human 明确要求并完成 pipeline 设计后才成为验证路径",
		Priority:  "P0",
		Source: RequirementSource{
			Document: ".agents/requirements/evidence/HRE-20260928-027-local-build-test-default-workflow-opt-in.md",
			Section:  "Accepted Meaning",
			Locator:  "HRE-20260928-027"}})
	if err != nil {
		t.Fatalf("revise requirement: %v", err)
	}
	mechanism, err := reg.AttachMechanism(ctx(), Mechanism{
		MechanismID: "runtime-evidence-validation.transport-rule", Type: MechanismRuntimeEvidenceValidation,
		ImplementationRef: "runtime/hyagentd/internal/goalguard (ValidateTransportBinding) + AGENTS.md validation policy",
		RequirementID:     policyRequirementID})
	if err != nil {
		t.Fatalf("attach mechanism: %v", err)
	}
	er, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.hre027.local-default", RequirementID: policyRequirementID,
		MechanismID: mechanism.MechanismID, ProvesWhat: "validation runs locally by default and PASS is asserted",
		Target: "runtime/hyagentd module", SemanticAcceptance: "the local command ran and exited zero",
		FreshnessSeconds: 365 * 24 * 3600, RequiredProvenance: []string{"contract", "kind", "source",
			"requirement_id", "revision", "mechanism_id", "evidence_requirement_id"},
		Binding: TransportBinding{Transport: TransportLocal}})
	if err != nil {
		t.Fatalf("evidence requirement: %v", err)
	}
	// a real, bounded local execution (this package's own test binary is already the outer execution, so
	// the evidence command must not re-run it)
	ev := recordRealEvidence(t, fixture{reg: reg, req: req, mech: mechanism, er: er}, "tp23.c.evidence",
		moduleDir(t), "go", "build", "./internal/realization/")

	// the transport rule itself is exercised, not described
	if _, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.hre027.workflow-unauthorized", RequirementID: policyRequirementID,
		MechanismID: mechanism.MechanismID, ProvesWhat: "p", Target: "t", SemanticAcceptance: "s",
		FreshnessSeconds: 60, RequiredProvenance: []string{"kind"},
		Binding: TransportBinding{Transport: TransportWorkflow, RequiredPath: true}}); !errors.Is(err, ErrTransportRefused) {
		t.Fatalf("an unauthorized WORKFLOW required path was accepted: %v", err)
	}
	authorized, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.hre027.workflow-authorized", RequirementID: policyRequirementID,
		MechanismID: mechanism.MechanismID, ProvesWhat: "p", Target: "t", SemanticAcceptance: "s",
		FreshnessSeconds: 3600, RequiredProvenance: er.RequiredProvenance,
		Binding: TransportBinding{Transport: TransportWorkflow, RequiredPath: true, Authorized: true,
			HumanAuthorityRef: "HRE-20260928-027", PipelineDesignRef: "pipeline design", EquivalentAuthorized: true}})
	if err != nil {
		t.Fatalf("authorized WORKFLOW binding rejected: %v", err)
	}
	evWorkflow, err := reg.RecordProducedEvidence(ctx(), ProducedEvidence{
		ProducedEvidenceID: "tp23.c.workflow-evidence", EvidenceRequirementID: authorized.EvidenceRequirementID,
		Source: "authorized local equivalent run", ExitStatus: 0, ObservedResult: ClassPass,
		Transport: TransportLocal, ExecutedAt: timeNow()})
	if err != nil {
		t.Fatalf("workflow evidence: %v", err)
	}
	equivalent, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "tp23.c.validation.equivalent", RequirementID: policyRequirementID,
		MechanismID: mechanism.MechanismID, EvidenceRequirementID: authorized.EvidenceRequirementID,
		Rule: RuleAllEvidenceObservedPass, Transport: TransportWorkflow, TransportAvailable: false,
		EvidenceRefs: []string{evWorkflow.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("equivalent validation: %v", err)
	}
	if equivalent.Result != ValidationPass {
		t.Fatalf("an unavailable workflow with an authorized local equivalent blocked validation: %+v", equivalent)
	}

	validation, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "tp23.c.validation", RequirementID: policyRequirementID, MechanismID: mechanism.MechanismID,
		EvidenceRequirementID: er.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if validation.Result != ValidationPass {
		t.Fatalf("proof C validation did not pass: %+v", validation)
	}
	// still not accepted: the authority decision has not happened yet
	status, err := reg.Status(ctx(), policyRequirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Acceptance != AcceptedNo {
		t.Fatalf("an acceptance was synthesised: %+v", status)
	}

	// the Human evidence artifact is registered as the authority source, and is not claimed as runtime
	// evidence: it is the authority behind the requirement, while the runtime evidence above is the
	// produced execution.
	he, err := reg.RegisterHumanEvidence(ctx(), HumanEvidence{HumanEvidenceID: "HRE-20260928-027",
		SourcePath: hrePath, Summary: "Human requirement: local build/test default; workflow opt-in only"})
	if err != nil {
		t.Fatalf("register human evidence: %v", err)
	}
	if len(he.ContentDigest) != 64 {
		t.Fatalf("human evidence digest was not recorded: %+v", he)
	}
	// a Human acceptance cannot consume an Owner-review artifact
	ownerRef := registerMergeAuthority(t, reg, "tp23.c.owner-ref", "https://github.com/skawu/HyAgent/pull/122", "a549a29")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "tp23.c.wrong-authority", Authority: AuthorityHuman,
		AuthorityReferenceID: ownerRef.AuthorityReferenceID, RequirementID: policyRequirementID,
		ValidationRefs: []string{validation.ValidationID}, Result: AcceptanceAccepted,
		Actor: "owner"}); !errors.Is(err, ErrAuthorityMismatch) {
		t.Fatalf("expected ErrAuthorityMismatch, got %v", err)
	}
	humanEvidence, err := reg.VerifyAuthority(ctx(), ExternalObservation{
		AuthorityEvidenceID: "tp23.c.human-evidence", Type: ReferenceHumanDecision, Locator: hrePath,
		Subject: "local validation policy", ObservedIdentity: "HRE-20260928-027",
		Observation: "Human decision artifact observed", HumanEvidenceID: "HRE-20260928-027", Source: "file"})
	if err != nil {
		t.Fatalf("verify human authority: %v", err)
	}
	if humanEvidence.State != VerificationVerified {
		t.Fatalf("Human authority was not verified: %+v", humanEvidence)
	}
	humanRef, err := reg.RegisterAuthorityReference(ctx(), AuthorityReference{
		AuthorityReferenceID: "tp23.c.human-authority",
		AuthorityEvidenceID:  humanEvidence.AuthorityEvidenceID})
	if err != nil {
		t.Fatalf("register human authority: %v", err)
	}
	acceptance, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "tp23.c.acceptance", Authority: AuthorityHuman,
		AuthorityReferenceID: humanRef.AuthorityReferenceID, RequirementID: policyRequirementID,
		ValidationRefs: []string{validation.ValidationID}, Result: AcceptanceAccepted, Actor: "owner"})
	if err != nil {
		t.Fatalf("human acceptance: %v", err)
	}
	if acceptance.Authority != AuthorityHuman {
		t.Fatalf("unexpected acceptance authority: %+v", acceptance)
	}

	explanation, err := reg.Explain(ctx(), policyRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	assertProofComplete(t, explanation, "ValidateTransportBinding")
	if explanation.Status.Acceptance != AcceptedYes {
		t.Fatalf("proof C is not accepted: %+v", explanation.Status)
	}

	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	after, err := reopened.Explain(ctx(), policyRequirementID)
	if err != nil {
		t.Fatalf("explain after restart: %v", err)
	}
	assertProofComplete(t, after, "ValidateTransportBinding")
	if after.Status.Acceptance != AcceptedYes {
		t.Fatalf("proof C acceptance lost across restart: %+v", after.Status)
	}
}

// assertProofComplete checks the full Requirement → Mechanism → Evidence → Validation → Acceptance chain
// is present, explicable and accepted.
func assertProofComplete(t *testing.T, e Explanation, mechanismNeedle string) {
	t.Helper()
	if e.Status.Realization != RealizedYes || e.Status.Validation != ValidatedYes || e.Status.Acceptance != AcceptedYes {
		t.Fatalf("proof incomplete: %+v\n%s", e.Status, strings.Join(e.Reasons, "\n"))
	}
	if len(e.Chain.Mechanisms) == 0 || len(e.Chain.EvidenceRequirements) == 0 ||
		len(e.Chain.ProducedEvidence) == 0 || len(e.Chain.Validations) == 0 || len(e.Chain.Acceptances) == 0 {
		t.Fatalf("proof chain is incomplete: %+v", e.Chain)
	}
	joined := strings.Join(e.Reasons, " ")
	if !strings.Contains(joined, mechanismNeedle) {
		t.Fatalf("explanation does not describe the mechanism %q: %s", mechanismNeedle, joined)
	}
	if !strings.Contains(joined, "status: REALIZED/VALIDATED/ACCEPTED") {
		t.Fatalf("explanation does not state the accepted status: %s", joined)
	}
}
