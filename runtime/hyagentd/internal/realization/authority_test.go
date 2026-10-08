package realization

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Acceptance authority authenticity (P1 rework, #123). These tests are the mechanical answer to
// "could an ordinary caller manufacture an Owner/Human acceptance?".

// fixtureVerifier is a controlled import boundary used by tests: it decides about one synthetic external
// observation. It lets the suite exercise the boundary contract (including rejection and a changed
// artifact) without any network or GitHub integration.
type fixtureVerifier struct {
	locator   string
	identity  string
	digest    string
	reject    bool
	verifyErr error
}

func (v *fixtureVerifier) Supports(t ReferenceType) bool { return t == ReferenceOwnerReviewRecord }

func (v *fixtureVerifier) Verify(_ context.Context, obs ExternalObservation) (VerificationResult, error) {
	if v.verifyErr != nil {
		return VerificationResult{}, v.verifyErr
	}
	if v.reject || obs.Locator != v.locator {
		return VerificationResult{Verified: false, Verifier: "fixture-verifier",
			Reason: "the import boundary cannot observe " + obs.Locator}, nil
	}
	return VerificationResult{Verified: true, CanonicalIdentity: v.identity, Digest: v.digest,
		Observation: "fixture observation of " + obs.Locator, Verifier: "fixture-verifier"}, nil
}

// authorityFixture builds a PASS-validated requirement that is ready for an authority decision.
func authorityFixture(t *testing.T, verifiers ...AuthorityVerifier) (*Registry, fixture, Validation) {
	t.Helper()
	dir := t.TempDir()
	opts := Options{}
	if len(verifiers) > 0 {
		opts.Verifiers = verifiers
	} else {
		opts.Verifiers = []AuthorityVerifier{GitCommitVerifier{Root: repoRoot(t)}}
	}
	reg, err := OpenWithOptions(context.Background(), dir, opts)
	if err != nil {
		t.Fatalf("open registry: %v", err)
	}
	t.Cleanup(func() { _ = reg.Close() })
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.authority", timeNow(), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.authority", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil || v.Result != ValidationPass {
		t.Fatalf("validation: %+v (%v)", v, err)
	}
	return reg, f, v
}

// humanEvidenceCopy copies the canonical Human evidence artifact so a test can modify or delete it.
func humanEvidenceCopy(t *testing.T) string {
	t.Helper()
	source := filepath.Join(repoRoot(t), ".agents", "requirements", "evidence",
		"HRE-20260928-027-local-build-test-default-workflow-opt-in.md")
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("read canonical Human evidence: %v", err)
	}
	target := filepath.Join(t.TempDir(), "HRE-20260928-027.md")
	if err := os.WriteFile(target, data, 0o644); err != nil {
		t.Fatalf("copy Human evidence: %v", err)
	}
	return target
}

func acceptInput(id string, authority AcceptanceAuthority, refID string, requirementID string,
	validationID string, actor string) AcceptanceInput {
	return AcceptanceInput{AcceptanceID: id, Authority: authority, AuthorityReferenceID: refID,
		RequirementID: requirementID, ValidationRefs: []string{validationID},
		Result: AcceptanceAccepted, Actor: actor}
}

// 1. A caller-built locator cannot become verified authority.
func TestAuthority01CallerBuiltLocatorIsNotAuthority(t *testing.T) {
	reg, _, _ := authorityFixture(t)
	_, err := reg.VerifyAuthority(ctx(), ExternalObservation{
		AuthorityEvidenceID: "ae.forged", Type: ReferenceMergedPullRequest,
		Locator: "https://example.invalid/pr/9999", Subject: "whatever",
		ObservedIdentity: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef", Source: "caller"})
	if !errors.Is(err, ErrAuthorityUnverified) {
		t.Fatalf("expected ErrAuthorityUnverified for an unobservable claim, got %v", err)
	}
	evidence, err := reg.CurrentAuthorityEvidence(ctx(), "ae.forged")
	if err != nil {
		t.Fatalf("the rejection must be durable: %v", err)
	}
	if evidence.State != VerificationUnverified || evidence.Verified() {
		t.Fatalf("a caller claim became authority: %+v", evidence)
	}
	// and it cannot be turned into a reference
	if _, err := reg.RegisterAuthorityReference(ctx(), AuthorityReference{
		AuthorityReferenceID: "ref.forged", AuthorityEvidenceID: "ae.forged"}); !errors.Is(err, ErrAuthorityUnverified) {
		t.Fatalf("expected ErrAuthorityUnverified, got %v", err)
	}
}

// 2 + 3 + 4. No caller name grants authority: the verified artifact is the only root.
func TestAuthority02ActorNamesCarryNoAuthority(t *testing.T) {
	reg, _, v := authorityFixture(t)
	// no reference at all
	for _, actor := range []string{"owner", "human", "admin", "reviewer", "administrator", "cto"} {
		if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.name."+actor, AuthorityOwnerEngineering,
			"missing-reference", testRequirementID, v.ValidationID, actor)); err == nil {
			t.Fatalf("actor %q created an acceptance without a reference", actor)
		}
	}
	// an observation the configured boundary cannot observe is rejected, never assumed
	if _, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.unverified",
		Type: ReferenceOwnerReviewRecord, Locator: "fixture://nothing", Subject: "s",
		Source: "caller"}); !errors.Is(err, ErrAuthorityUnverified) {
		t.Fatalf("expected ErrAuthorityUnverified for an unobservable claim, got %v", err)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 5. A verified artifact cannot be used with a wrong requirement/validation basis.
func TestAuthority05VerifiedArtifactWrongBasis(t *testing.T) {
	reg, _, v := authorityFixture(t)
	ref := registerMergeAuthority(t, reg, "ref.wrong-basis", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	// wrong requirement
	if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.wrong-req", AuthorityOwnerEngineering,
		ref.AuthorityReferenceID, "TPR-DOES-NOT-EXIST", v.ValidationID, "owner")); err == nil {
		t.Fatal("a verified artifact authorized an unknown requirement")
	}
	// wrong validation
	if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.wrong-val", AuthorityOwnerEngineering,
		ref.AuthorityReferenceID, testRequirementID, "val-does-not-exist", "owner")); !errors.Is(err, ErrValidationNotRun) {
		t.Fatalf("expected ErrValidationNotRun, got %v", err)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 6 + 7. Verified-but-no-longer-current authority is refused, and it invalidates existing acceptances.
func TestAuthority06And07StaleAuthorityIsRefused(t *testing.T) {
	reg, _, v := authorityFixture(t)
	ref := registerMergeAuthority(t, reg, "ref.stale", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.stale", AuthorityOwnerEngineering,
		ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "owner")); err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if _, err := reg.SupersedeAuthorityEvidence(ctx(), ref.AuthorityEvidenceID, "superseded by a newer decision"); err != nil {
		t.Fatalf("supersede authority: %v", err)
	}
	// the new acceptance must not consume the old artifact
	if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.stale2", AuthorityOwnerEngineering,
		ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "owner")); !errors.Is(err, ErrAuthorityUnverified) &&
		!errors.Is(err, ErrAuthorityStale) {
		t.Fatalf("expected a stale-authority refusal, got %v", err)
	}
	// and the existing acceptance must stop presenting itself as valid
	acc, err := reg.CurrentAcceptance(ctx(), "acc.stale")
	if err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if !acc.Stale || !acc.RevalidationRequired {
		t.Fatalf("an acceptance over superseded authority is still valid: %+v", acc)
	}
	status, err := reg.Status(ctx(), testRequirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Acceptance != AcceptedNo || status.Freshness != FreshnessRevalidationNeeded {
		t.Fatalf("invalidated acceptance still projects as accepted: %+v", status)
	}
	// registering a reference over superseded authority is refused too
	if _, err := reg.RegisterAuthorityReference(ctx(), AuthorityReference{
		AuthorityReferenceID: "ref.stale2", AuthorityEvidenceID: ref.AuthorityEvidenceID}); !errors.Is(err, ErrAuthorityUnverified) {
		t.Fatalf("expected ErrAuthorityUnverified, got %v", err)
	}
}

// 8 + 9 + 10 + 11. Human authority source currentness.
func TestAuthorityHumanSourceCurrentness(t *testing.T) {
	newHumanRegistry := func(t *testing.T, path string) (*Registry, fixture, Validation, AuthorityReference) {
		t.Helper()
		reg, f, v := authorityFixture(t)
		if _, err := reg.RegisterHumanEvidence(ctx(), HumanEvidence{HumanEvidenceID: "HRE-20260928-027",
			SourcePath: path, Summary: "local validation policy"}); err != nil {
			t.Fatalf("register human evidence: %v", err)
		}
		evidence, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.human",
			Type: ReferenceHumanDecision, Locator: path, Subject: "policy", HumanEvidenceID: "HRE-20260928-027",
			Source: "file"})
		if err != nil {
			t.Fatalf("verify human authority: %v", err)
		}
		ref, err := reg.RegisterAuthorityReference(ctx(), AuthorityReference{
			AuthorityReferenceID: "ref.human", AuthorityEvidenceID: evidence.AuthorityEvidenceID})
		if err != nil {
			t.Fatalf("register human reference: %v", err)
		}
		return reg, f, v, ref
	}

	t.Run("happy path then deleted source", func(t *testing.T) {
		path := humanEvidenceCopy(t)
		reg, _, v, ref := newHumanRegistry(t, path)
		if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.human", AuthorityHuman,
			ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "owner")); err != nil {
			t.Fatalf("human acceptance: %v", err)
		}
		// the source disappears: the next decision must fail closed
		if err := os.Remove(path); err != nil {
			t.Fatalf("remove source: %v", err)
		}
		if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.human2", AuthorityHuman,
			ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "owner")); !errors.Is(err, ErrHumanEvidenceChanged) {
			t.Fatalf("expected ErrHumanEvidenceChanged after deletion, got %v", err)
		}
	})

	t.Run("changed source content", func(t *testing.T) {
		path := humanEvidenceCopy(t)
		reg, _, v, ref := newHumanRegistry(t, path)
		if err := os.WriteFile(path, []byte("rewritten Human statement"), 0o644); err != nil {
			t.Fatalf("modify source: %v", err)
		}
		if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.changed", AuthorityHuman,
			ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "owner")); !errors.Is(err, ErrHumanEvidenceChanged) {
			t.Fatalf("expected ErrHumanEvidenceChanged after a content change, got %v", err)
		}
		assertNotAccepted(t, reg, testRequirementID)
	})

	t.Run("wrong human evidence id", func(t *testing.T) {
		path := humanEvidenceCopy(t)
		reg, _, _, _ := newHumanRegistry(t, path)
		if _, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.human.wrong",
			Type: ReferenceHumanDecision, Locator: path, Subject: "policy",
			HumanEvidenceID: "HRE-OTHER", Source: "file"}); !errors.Is(err, ErrAuthorityRequired) {
			t.Fatalf("expected ErrAuthorityRequired for a wrong Human evidence id, got %v", err)
		}
	})

	t.Run("forged locator", func(t *testing.T) {
		path := humanEvidenceCopy(t)
		reg, _, _, _ := newHumanRegistry(t, path)
		if _, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.human.forged",
			Type: ReferenceHumanDecision, Locator: filepath.Join(filepath.Dir(path), "not-the-artifact.md"),
			Subject: "policy", HumanEvidenceID: "HRE-20260928-027", Source: "file"}); !errors.Is(err, ErrAuthorityRequired) {
			t.Fatalf("expected ErrAuthorityRequired for a forged Human locator, got %v", err)
		}
	})

	t.Run("re-registering a changed source invalidates prior authority", func(t *testing.T) {
		path := humanEvidenceCopy(t)
		reg, _, v, ref := newHumanRegistry(t, path)
		if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.re-register", AuthorityHuman,
			ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "owner")); err != nil {
			t.Fatalf("human acceptance: %v", err)
		}
		if err := os.WriteFile(path, []byte("the Human statement was re-issued"), 0o644); err != nil {
			t.Fatalf("modify source: %v", err)
		}
		if _, err := reg.RegisterHumanEvidence(ctx(), HumanEvidence{HumanEvidenceID: "HRE-20260928-027",
			SourcePath: path, Summary: "re-issued"}); err != nil {
			t.Fatalf("re-register: %v", err)
		}
		evidence, err := reg.CurrentAuthorityEvidence(ctx(), ref.AuthorityEvidenceID)
		if err != nil {
			t.Fatalf("authority evidence: %v", err)
		}
		if evidence.State != VerificationStale {
			t.Fatalf("authority verified against the previous content is still VERIFIED: %+v", evidence)
		}
		acc, err := reg.CurrentAcceptance(ctx(), "acc.re-register")
		if err != nil {
			t.Fatalf("acceptance: %v", err)
		}
		if !acc.RevalidationRequired {
			t.Fatalf("the acceptance was not invalidated when its authority source changed: %+v", acc)
		}
	})
}

// 12 + 13. A fake authority never produces a current acceptance, and every rejection is clean.
func TestAuthority12And13FakeAuthorityLeavesNoAcceptance(t *testing.T) {
	reg, _, v := authorityFixture(t)
	// a machine PASS plus a caller-claimed Owner authority
	if _, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.fake",
		Type: ReferenceMergedPullRequest, Locator: "https://github.com/skawu/HyAgent/pull/999999",
		Subject: "s", ObservedIdentity: "0123456789abcdef0123456789abcdef01234567",
		Source: "caller"}); !errors.Is(err, ErrAuthorityUnverified) {
		t.Fatalf("expected ErrAuthorityUnverified, got %v", err)
	}
	if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.fake", AuthorityOwnerEngineering,
		"ae.fake", testRequirementID, v.ValidationID, "owner")); err == nil {
		t.Fatal("an unverified artifact produced an acceptance")
	}
	status, err := reg.Status(ctx(), testRequirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Validation != ValidatedYes || status.Acceptance != AcceptedNo {
		t.Fatalf("validation PASS plus fake authority must stay NOT_ACCEPTED: %+v", status)
	}
	if _, err := reg.Chain(ctx(), testRequirementID, 0); err != nil {
		t.Fatalf("chain: %v", err)
	}
	if _, err := reg.CurrentAcceptance(ctx(), "acc.fake"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a rejected acceptance left a projection: %v", err)
	}
}

// 14 + 15. Verified authority survives a restart; stale authority stays unusable.
func TestAuthorityRestartRecovery(t *testing.T) {
	dir := t.TempDir()
	open := func() *Registry {
		reg, err := OpenWithOptions(ctx(), dir, Options{
			Verifiers: []AuthorityVerifier{GitCommitVerifier{Root: repoRoot(t)}}})
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		return reg
	}
	reg := open()
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.restart-auth", timeNow(), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.restart-auth", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	ref := registerMergeAuthority(t, reg, "ref.restart-auth", "https://github.com/skawu/HyAgent/pull/122", "a549a29")
	staleRef := registerMergeAuthority(t, reg, "ref.restart-stale", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.SupersedeAuthorityEvidence(ctx(), staleRef.AuthorityEvidenceID, "superseded"); err != nil {
		t.Fatalf("supersede: %v", err)
	}
	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	reopened := open()
	defer reopened.Close()
	evidence, err := reopened.CurrentAuthorityEvidence(ctx(), ref.AuthorityEvidenceID)
	if err != nil || evidence.State != VerificationVerified {
		t.Fatalf("verified authority not recovered: %+v (%v)", evidence, err)
	}
	if _, err := reopened.RecordAcceptance(ctx(), acceptInput("acc.restart-auth", AuthorityOwnerEngineering,
		ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "owner")); err != nil {
		t.Fatalf("a recovered verified authority must be usable: %v", err)
	}
	staleEvidence, err := reopened.CurrentAuthorityEvidence(ctx(), staleRef.AuthorityEvidenceID)
	if err != nil || staleEvidence.State != VerificationStale {
		t.Fatalf("stale authority not preserved: %+v (%v)", staleEvidence, err)
	}
	if _, err := reopened.RecordAcceptance(ctx(), acceptInput("acc.restart-stale", AuthorityOwnerEngineering,
		staleRef.AuthorityReferenceID, testRequirementID, v.ValidationID, "owner")); err == nil {
		t.Fatal("stale authority became usable after a restart")
	}
	if vv, err := reopened.SchemaVersion(ctx()); err != nil || vv != 11 {
		t.Fatalf("schema version changed: %d (%v)", vv, err)
	}
}

// Positive proof 1: a real verified Owner artifact produces Engineering Acceptance, and Explain shows the
// whole authority chain (Acceptance → AuthorityReference → verified evidence → locator/verifier).
func TestAuthorityPositiveOwnerEngineering(t *testing.T) {
	reg, _, v := authorityFixture(t)
	ref := registerMergeAuthority(t, reg, "ref.positive", "https://github.com/skawu/HyAgent/pull/120",
		"dc21ac08f9e2284bf7e78dfb26233ee9ac8fea0b")
	acceptance, err := reg.RecordAcceptance(ctx(), acceptInput("acc.positive", AuthorityOwnerEngineering,
		ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "executor"))
	if err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if acceptance.Result != AcceptanceAccepted {
		t.Fatalf("unexpected acceptance: %+v", acceptance)
	}
	explanation, err := reg.Explain(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	joined := strings.Join(explanation.Reasons, " ")
	for _, want := range []string{"authority_reference=", "authority_evidence=", "canonical=",
		"verifier=git-commit-verifier", "dc21ac08f9e2284bf7e78dfb26233ee9ac8fea0b"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("explain does not show %q: %s", want, joined)
		}
	}
	if explanation.Status.Acceptance != AcceptedYes {
		t.Fatalf("positive proof is not accepted: %+v", explanation.Status)
	}
}

// Positive proof 2: a verified Human artifact over the real Human evidence produces Human Acceptance, and
// the boundary fixture controls a synthetic observation honestly.
func TestAuthorityPositiveHumanAcceptance(t *testing.T) {
	path := humanEvidenceCopy(t)
	reg, _, v := authorityFixture(t)
	he, err := reg.RegisterHumanEvidence(ctx(), HumanEvidence{HumanEvidenceID: "HRE-20260928-027",
		SourcePath: path, Summary: "local build/test default; workflow opt-in only"})
	if err != nil {
		t.Fatalf("register human evidence: %v", err)
	}
	if len(he.ContentDigest) != 64 {
		t.Fatalf("digest not recorded: %+v", he)
	}
	evidence, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.human-positive",
		Type: ReferenceHumanDecision, Locator: path, Subject: "local validation policy",
		ObservedIdentity: "HRE-20260928-027", HumanEvidenceID: "HRE-20260928-027", Source: "file"})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if evidence.Verifier != "human-artifact-verifier" || evidence.Digest != he.ContentDigest {
		t.Fatalf("human verification did not observe the artifact: %+v", evidence)
	}
	ref, err := reg.RegisterAuthorityReference(ctx(), AuthorityReference{AuthorityReferenceID: "ref.human-positive",
		AuthorityEvidenceID: evidence.AuthorityEvidenceID})
	if err != nil {
		t.Fatalf("register reference: %v", err)
	}
	if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.human-positive", AuthorityHuman,
		ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "executor")); err != nil {
		t.Fatalf("human acceptance: %v", err)
	}
	explanation, err := reg.Explain(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.Status.Acceptance != AcceptedYes {
		t.Fatalf("human acceptance not reflected: %+v", explanation.Status)
	}
	if !strings.Contains(strings.Join(explanation.Reasons, " "), "verifier=human-artifact-verifier") {
		t.Fatalf("explain does not name the Human verification boundary: %v", explanation.Reasons)
	}
}

// The verifier boundary is the only producer of verified authority: a controlled import fixture can verify
// a synthetic observation, and a claim it cannot observe is rejected.
func TestAuthorityVerifierBoundary(t *testing.T) {
	verifier := &fixtureVerifier{locator: "fixture://owner-review/1", identity: "review-1", digest: "digest-1"}
	reg, _, v := authorityFixture(t, verifier)

	// an observation the boundary cannot observe is rejected and recorded as unverified
	if _, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.fixture.bad",
		Type: ReferenceOwnerReviewRecord, Locator: "fixture://other", Subject: "s", Source: "caller"}); !errors.Is(err, ErrAuthorityUnverified) {
		t.Fatalf("expected ErrAuthorityUnverified, got %v", err)
	}
	// an observation it can observe becomes verified authority and can be consumed
	evidence, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.fixture.ok",
		Type: ReferenceOwnerReviewRecord, Locator: "fixture://owner-review/1", Subject: "s", Source: "fixture"})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if evidence.State != VerificationVerified || evidence.Verifier != "fixture-verifier" {
		t.Fatalf("unexpected evidence: %+v", evidence)
	}
	ref, err := reg.RegisterAuthorityReference(ctx(), AuthorityReference{AuthorityReferenceID: "ref.fixture",
		AuthorityEvidenceID: evidence.AuthorityEvidenceID})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.fixture", AuthorityOwnerEngineering,
		ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "executor")); err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	// the boundary decides authenticity: if it stops observing the artifact, consumption fails closed
	verifier.reject = true
	if _, err := reg.RecordAcceptance(ctx(), acceptInput("acc.fixture.changed", AuthorityOwnerEngineering,
		ref.AuthorityReferenceID, testRequirementID, v.ValidationID, "executor")); !errors.Is(err, ErrAuthorityChanged) {
		t.Fatalf("expected ErrAuthorityChanged when the artifact no longer verifies, got %v", err)
	}
}

// A forgotten verification boundary fails closed instead of granting authority.
func TestAuthorityWithoutVerifierFailsClosed(t *testing.T) {
	reg, _, v := authorityFixture(t)
	reg.SetVerifiers()
	if _, err := reg.VerifyAuthority(ctx(), ExternalObservation{AuthorityEvidenceID: "ae.none",
		Type: ReferenceMergedPullRequest, Locator: "https://github.com/skawu/HyAgent/pull/120",
		Subject: "s", ObservedIdentity: "dc21ac0", Source: "caller"}); !errors.Is(err, ErrNoVerifier) {
		t.Fatalf("expected ErrNoVerifier, got %v", err)
	}
	assertNotAccepted(t, reg, testRequirementID)
	_ = v
}
