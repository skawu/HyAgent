package realization

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Shared fixtures. Every fixture drives the real public API; no test shortcuts validation, acceptance or
// provenance.

func newRegistry(t *testing.T) (*Registry, string) {
	t.Helper()
	dir := t.TempDir()
	// the authority boundary observes this repository for real; a claim it cannot observe is rejected
	r, err := OpenWithOptions(context.Background(), dir, Options{
		Verifiers: []AuthorityVerifier{GitCommitVerifier{Root: repoRoot(t)}}})
	if err != nil {
		t.Fatalf("open registry: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, dir
}

func ctx() context.Context { return context.Background() }

// repoRoot locates the workspace root from the package directory (runtime/hyagentd/internal/realization).
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", "..", ".."))
}

// moduleDir is the Go module directory (runtime/hyagentd).
func moduleDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// CommandObservation is the result of one real local command execution. The classification follows
// AGENTS.md "Validation command result truthfulness": TOOL_NOT_FOUND, COMMAND_FAILED and PASS stay
// mutually distinguishable, and a missing tool is never reported as an assertion failure or as PASS.
type CommandObservation struct {
	Command    string
	ExitStatus int
	Output     []byte
	Digest     string
	Class      string
}

const (
	ClassPass          = "PASS"
	ClassCommandFailed = "COMMAND_FAILED"
	ClassToolNotFound  = "TOOL_NOT_FOUND"
)

// runLocalCommand really executes a local command and reports what happened.
func runLocalCommand(t *testing.T, dir, name string, args ...string) CommandObservation {
	t.Helper()
	obs := CommandObservation{Command: name + " " + fmt.Sprint(args)}
	resolved, err := exec.LookPath(name)
	if err != nil {
		obs.Class = ClassToolNotFound
		t.Fatalf("tool %s is not resolvable: %v", name, err)
	}
	cmd := exec.Command(resolved, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	obs.Output = out
	sum := sha256.Sum256(out)
	obs.Digest = hex.EncodeToString(sum[:])
	obs.ExitStatus = 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			obs.ExitStatus = exitErr.ExitCode()
			obs.Class = ClassCommandFailed
			return obs
		}
		obs.Class = ClassCommandFailed
		t.Fatalf("process for %s could not be started: %v", name, err)
	}
	obs.Class = ClassPass
	return obs
}

const (
	testRequirementID = "TPR-AGENT-005"
	testMechanismID   = "goal-guard-admission"
	testEvidenceReqID = "er.agent005.bypass-closure"
)

func realRequirementSource() RequirementSource {
	return RequirementSource{
		Document: "docs/product/hyagent-product-requirements-v4.md",
		Section:  "TPR-AGENT-005 — 提出动作不等于获得扩大范围的授权",
		Locator:  "TPR-AGENT-005",
	}
}

type fixture struct {
	reg  *Registry
	req  RequirementRevision
	mech Mechanism
	er   EvidenceRequirement
}

// newFixture builds requirement r1 + one mechanism + one evidence requirement.
func newFixture(t *testing.T, reg *Registry, requirementID, statement string, mechType MechanismType,
	implementationRef, evidenceReqID string) fixture {
	t.Helper()
	req, err := reg.ReviseRequirement(ctx(), RequirementRevision{
		RequirementID: requirementID, Title: "requirement under realization", Statement: statement,
		Priority: "P0", Source: realRequirementSource()})
	if err != nil {
		t.Fatalf("revise requirement: %v", err)
	}
	mech, err := reg.AttachMechanism(ctx(), Mechanism{
		MechanismID: requirementID + ":" + testMechanismSuffix(mechType), Type: mechType,
		ImplementationRef: implementationRef, RequirementID: requirementID})
	if err != nil {
		t.Fatalf("attach mechanism: %v", err)
	}
	er, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: evidenceReqID, RequirementID: requirementID, MechanismID: mech.MechanismID,
		ProvesWhat:         "the mechanism actually refuses the unsafe path",
		Target:             implementationRef,
		SemanticAcceptance: "the unsafe path is refused and no authority is issued",
		FreshnessSeconds:   365 * 24 * 3600,
		RequiredProvenance: []string{"contract", "kind", "source", "requirement_id", "revision",
			"mechanism_id", "evidence_requirement_id"},
		Binding: TransportBinding{Transport: TransportLocal}})
	if err != nil {
		t.Fatalf("define evidence requirement: %v", err)
	}
	return fixture{reg: reg, req: req, mech: mech, er: er}
}

func testMechanismSuffix(t MechanismType) string {
	switch t {
	case MechanismDeterministicEnforcement:
		return "deterministic"
	case MechanismOwnerReview:
		return "owner-review"
	default:
		return "runtime-evidence"
	}
}

// recordRealEvidence runs a real local command and records the observation as produced evidence.
func recordRealEvidence(t *testing.T, f fixture, evidenceID, workdir, name string, args ...string) ProducedEvidence {
	t.Helper()
	obs := runLocalCommand(t, workdir, name, args...)
	ev, err := f.reg.RecordProducedEvidence(ctx(), ProducedEvidence{
		ProducedEvidenceID: evidenceID, EvidenceRequirementID: f.er.EvidenceRequirementID,
		Source:         obs.Command + " (cwd " + workdir + ")",
		Command:        obs.Command,
		ExitStatus:     obs.ExitStatus,
		ObservedResult: obs.Class,
		OutputDigest:   obs.Digest,
		Transport:      TransportLocal,
		ExecutedAt:     timeNow(),
	})
	if err != nil {
		t.Fatalf("record produced evidence: %v", err)
	}
	if obs.Class != ClassPass {
		t.Fatalf("the local command used as evidence did not pass: %s (exit %d)\n%s",
			obs.Class, obs.ExitStatus, string(obs.Output))
	}
	return ev
}

// 1-7. Requirement → Mechanism → Evidence → Validation → Acceptance, then query and explain.
func TestRealizationChainAndExplain(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "提出动作不等于获得扩大范围的授权", MechanismDeterministicEnforcement,
		"runtime/hyagentd/internal/goalguard", testEvidenceReqID)

	current, err := reg.CurrentRequirement(ctx(), testRequirementID)
	if err != nil || current.Revision != 1 {
		t.Fatalf("expected current r1, got %+v (%v)", current, err)
	}
	ev := recordRealEvidence(t, f, "ev.agent005.bypass", moduleDir(t), "go", "test",
		"./internal/goalguard/", "-run", "TestBypass", "-count=1")

	validation, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.agent005", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportLocal, TransportAvailable: true,
		EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("record validation: %v", err)
	}
	if validation.Result != ValidationPass {
		t.Fatalf("expected PASS, got %s %v", validation.Result, validation.Reasons)
	}

	// validation PASS alone is not acceptance
	status, err := reg.Status(ctx(), testRequirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Validation != ValidatedYes || status.Acceptance != AcceptedNo {
		t.Fatalf("expected VALIDATED but NOT_ACCEPTED, got %+v", status)
	}

	ref := registerMergeAuthority(t, reg, "ref.pr120", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	acceptance, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.agent005", Authority: AuthorityOwnerEngineering, AuthorityReferenceID: ref.AuthorityReferenceID,
		RequirementID: testRequirementID, ValidationRefs: []string{validation.ValidationID},
		Result: AcceptanceAccepted, Actor: "owner"})
	if err != nil {
		t.Fatalf("record acceptance: %v", err)
	}
	if acceptance.Result != AcceptanceAccepted || acceptance.RequirementRevision != 1 {
		t.Fatalf("unexpected acceptance: %+v", acceptance)
	}

	chain, err := reg.Chain(ctx(), testRequirementID, 0)
	if err != nil {
		t.Fatalf("chain: %v", err)
	}
	if len(chain.Mechanisms) != 1 || len(chain.EvidenceRequirements) != 1 || len(chain.ProducedEvidence) != 1 ||
		len(chain.Validations) != 1 || len(chain.Acceptances) != 1 {
		t.Fatalf("chain is incomplete: %+v", chain)
	}
	if len(chain.Relations) == 0 {
		t.Fatal("chain has no durable relations")
	}

	explanation, err := reg.Explain(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.Status.Acceptance != AcceptedYes || explanation.Status.Validation != ValidatedYes ||
		explanation.Status.Realization != RealizedYes {
		t.Fatalf("explain status wrong: %+v", explanation.Status)
	}
	if explanation.Status.Freshness != FreshnessCurrent {
		t.Fatalf("expected CURRENT freshness, got %s", explanation.Status.Freshness)
	}
	if len(explanation.Reasons) < 6 {
		t.Fatalf("explain must return the chain, not a boolean: %v", explanation.Reasons)
	}
	joined := fmt.Sprint(explanation.Reasons)
	for _, want := range []string{testRequirementID, f.mech.MechanismID, testEvidenceReqID, "val.agent005", "acc.agent005"} {
		if !containsString(joined, want) {
			t.Fatalf("explanation does not mention %s: %s", want, joined)
		}
	}
}

// 8. The query explains which link is missing when a requirement is not accepted.
func TestExplainWithoutAcceptanceNamesTheMissingLink(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "提出动作不等于获得扩大范围的授权", MechanismDeterministicEnforcement,
		"runtime/hyagentd/internal/goalguard", testEvidenceReqID)
	ev := recordRealEvidence(t, f, "ev.agent005.step8", moduleDir(t), "go", "test",
		"./internal/goalguard/", "-run", "TestBypass", "-count=1")
	if _, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.step8", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}}); err != nil {
		t.Fatalf("validation: %v", err)
	}
	explanation, err := reg.Explain(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.Status.Acceptance != AcceptedNo {
		t.Fatalf("expected NOT_ACCEPTED before any authority decision: %+v", explanation.Status)
	}
	if !containsString(fmt.Sprint(explanation.Reasons), "validation val.step8") {
		t.Fatalf("explanation does not report the validation link: %v", explanation.Reasons)
	}
}

// 9. The chain is rebuilt from durable facts: a restart observes the same realization.
func TestRealizationSurvivesRestart(t *testing.T) {
	reg, dir := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "提出动作不等于获得扩大范围的授权", MechanismDeterministicEnforcement,
		"runtime/hyagentd/internal/goalguard", testEvidenceReqID)
	ev := recordRealEvidence(t, f, "ev.agent005.restart", moduleDir(t), "go", "test",
		"./internal/goalguard/", "-run", "TestBypass", "-count=1")
	validation, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.restart", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	ref := registerMergeAuthority(t, reg, "ref.restart", "https://github.com/skawu/HyAgent/pull/122", "a549a29")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.restart", Authority: AuthorityOwnerEngineering, AuthorityReferenceID: ref.AuthorityReferenceID,
		RequirementID: testRequirementID, ValidationRefs: []string{validation.ValidationID},
		Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	before, err := reg.Explain(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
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
	if after.Status.Realization != before.Status.Realization ||
		after.Status.Validation != before.Status.Validation ||
		after.Status.Acceptance != before.Status.Acceptance ||
		after.Status.Freshness != before.Status.Freshness ||
		after.Status.Revision != before.Status.Revision {
		t.Fatalf("status changed across restart: %+v -> %+v", before.Status, after.Status)
	}
	if len(after.Chain.Mechanisms) != 1 || len(after.Chain.ProducedEvidence) != 1 ||
		len(after.Chain.Validations) != 1 || len(after.Chain.Acceptances) != 1 {
		t.Fatalf("chain not restored: %+v", after.Chain)
	}
	if v, err := reopened.SchemaVersion(ctx()); err != nil || v != 11 {
		t.Fatalf("schema version changed: %d (%v)", v, err)
	}
}

// 12 + 13. Transport bindings: LOCAL is the default, WORKFLOW needs explicit authority.
func TestTransportBindingRules(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "提出动作不等于获得扩大范围的授权", MechanismDeterministicEnforcement,
		"runtime/hyagentd/internal/goalguard", testEvidenceReqID)

	// WORKFLOW as a required path without Human authority is refused at definition time
	if _, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.workflow.unauthorized", RequirementID: testRequirementID,
		MechanismID: f.mech.MechanismID, ProvesWhat: "x", Target: "y", SemanticAcceptance: "z",
		FreshnessSeconds: 60, RequiredProvenance: []string{"kind"},
		Binding: TransportBinding{Transport: TransportWorkflow, RequiredPath: true}}); !errors.Is(err, ErrTransportRefused) {
		t.Fatalf("expected ErrTransportRefused for an unauthorized required WORKFLOW path, got %v", err)
	}

	// with explicit authority, but without the Human-facing pipeline design, it is still refused
	if _, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.workflow.no-design", RequirementID: testRequirementID,
		MechanismID: f.mech.MechanismID, ProvesWhat: "x", Target: "y", SemanticAcceptance: "z",
		FreshnessSeconds: 60, RequiredProvenance: []string{"kind"},
		Binding: TransportBinding{Transport: TransportWorkflow, RequiredPath: true, Authorized: true,
			HumanAuthorityRef: "HRE-20260928-027"}}); !errors.Is(err, ErrTransportRefused) {
		t.Fatalf("expected ErrTransportRefused without a pipeline design, got %v", err)
	}

	// 13. an explicitly authorized WORKFLOW binding (with its Human-facing design) is expressible
	authorized, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.workflow.authorized", RequirementID: testRequirementID,
		MechanismID: f.mech.MechanismID, ProvesWhat: "workflow validation", Target: "pipeline",
		SemanticAcceptance: "the pipeline job validated the change", FreshnessSeconds: 3600,
		RequiredProvenance: []string{"kind", "source", "requirement_id", "revision", "mechanism_id",
			"evidence_requirement_id"},
		Binding: TransportBinding{Transport: TransportWorkflow, RequiredPath: true, Authorized: true,
			HumanAuthorityRef: "HRE-20260928-027", PipelineDesignRef: "pipeline design §jobs"}})
	if err != nil {
		t.Fatalf("authorized WORKFLOW binding rejected: %v", err)
	}

	// the required transport being unavailable without an authorized equivalent is INCOMPLETE, not FAIL
	ev, err := reg.RecordProducedEvidence(ctx(), ProducedEvidence{
		ProducedEvidenceID: "ev.workflow.missing", EvidenceRequirementID: authorized.EvidenceRequirementID,
		Source: "workflow run", ExitStatus: 0, ObservedResult: ClassPass, Transport: TransportWorkflow,
		ExecutedAt: timeNow()})
	if err != nil {
		t.Fatalf("record evidence: %v", err)
	}
	missing, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.workflow.missing", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: authorized.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportWorkflow, TransportAvailable: false,
		EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if missing.Result != ValidationIncomplete {
		t.Fatalf("expected INCOMPLETE when the required transport is unavailable, got %s", missing.Result)
	}

	// 12. LOCAL remains the default and needs no authority
	evLocal := recordRealEvidence(t, f, "ev.local.default", moduleDir(t), "git", "rev-parse", "HEAD")
	local, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.local.default", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{evLocal.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("local validation: %v", err)
	}
	if local.Result != ValidationPass {
		t.Fatalf("LOCAL default did not validate: %s %v", local.Result, local.Reasons)
	}
}

// 14. Superseded history stays queryable: a new revision is not the old one, and both remain readable.
func TestSupersededRevisionHistoryRemainsQueryable(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "提出动作不等于获得扩大范围的授权", MechanismDeterministicEnforcement,
		"runtime/hyagentd/internal/goalguard", testEvidenceReqID)
	ev := recordRealEvidence(t, f, "ev.rev1", moduleDir(t), "git", "rev-parse", "HEAD")
	validation, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.rev1", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	ref := registerMergeAuthority(t, reg, "ref.rev1", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.rev1", Authority: AuthorityOwnerEngineering, AuthorityReferenceID: ref.AuthorityReferenceID,
		RequirementID: testRequirementID, ValidationRefs: []string{validation.ValidationID},
		Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
		t.Fatalf("acceptance: %v", err)
	}

	revised, err := reg.ReviseRequirement(ctx(), RequirementRevision{
		RequirementID: testRequirementID, Title: "requirement under realization r2",
		Statement: "提出动作不等于获得扩大范围的授权（含 Slice 2 语义）", Priority: "P0", Source: realRequirementSource()})
	if err != nil {
		t.Fatalf("revise: %v", err)
	}
	if revised.Revision != 2 {
		t.Fatalf("expected r2, got %+v", revised)
	}
	history, err := reg.RequirementHistory(ctx(), testRequirementID)
	if err != nil || len(history) != 2 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	// r1 keeps its accepted realization and stays queryable
	chain1, err := reg.Chain(ctx(), testRequirementID, 1)
	if err != nil {
		t.Fatalf("chain r1: %v", err)
	}
	if len(chain1.Acceptances) != 1 || chain1.Acceptances[0].Result != AcceptanceAccepted {
		t.Fatalf("r1 realization lost: %+v", chain1.Acceptances)
	}
	// r2 is a new revision: nothing is inherited
	chain2, err := reg.Chain(ctx(), testRequirementID, 2)
	if err != nil {
		t.Fatalf("chain r2: %v", err)
	}
	if len(chain2.Acceptances) != 0 || len(chain2.Validations) != 0 {
		t.Fatalf("r2 inherited realizations from r1: %+v", chain2)
	}
	status2, err := reg.Status(ctx(), testRequirementID, 0)
	if err != nil {
		t.Fatalf("status r2: %v", err)
	}
	if status2.Acceptance != AcceptedNo || status2.Validation != ValidatedNo {
		t.Fatalf("r2 must start unrealized: %+v", status2)
	}
	if status2.Freshness != FreshnessRevalidationNeeded {
		t.Fatalf("r2 must require revalidation explicitly, got %s", status2.Freshness)
	}
}

// registerMergeAuthority verifies a real merged change through the configured boundary and registers the
// resulting verified artifact. Callers cannot express authority directly any more: this path runs the
// verifier, and a claim the repository cannot observe fails.
func registerMergeAuthority(t *testing.T, reg *Registry, id, locator, commit string) AuthorityReference {
	t.Helper()
	evidence, err := reg.VerifyAuthority(ctx(), ExternalObservation{
		AuthorityEvidenceID: "ae." + id, Type: ReferenceMergedPullRequest, Locator: locator,
		Subject: "HyAgent integration of " + commit, ObservedIdentity: commit,
		Observation: "merged change observed in the local repository", Source: "git"})
	if err != nil {
		t.Fatalf("verify authority: %v", err)
	}
	if evidence.State != VerificationVerified || evidence.CanonicalIdentity == "" {
		t.Fatalf("authority was not verified: %+v", evidence)
	}
	ref, err := reg.RegisterAuthorityReference(ctx(), AuthorityReference{
		AuthorityReferenceID: id, AuthorityEvidenceID: evidence.AuthorityEvidenceID})
	if err != nil {
		t.Fatalf("register authority reference: %v", err)
	}
	return ref
}

func containsString(haystack, needle string) bool { return strings.Contains(haystack, needle) }

// timeNow keeps the "recorded at" values UTC and explicit.
func timeNow() time.Time { return time.Now().UTC() }
