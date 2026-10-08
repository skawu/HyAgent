package realization

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Acceptance authority authenticity (P1 rework).
//
//	Validation PASS → Verified Authority Artifact → RecordAcceptance(...)
//
// The previous model let a caller register an authority reference from loose strings and then assert
// `Actor: "owner"`. That satisfied neither "machine result != acceptance" nor "acceptance authority !=
// caller self assertion". Authority now has to come from a durable, verified observation:
//
//   - a caller may describe an ExternalObservation, but only a configured AuthorityVerifier can turn it
//     into VERIFIED authority evidence;
//   - an AuthorityReference can only point at an existing verified evidence record (it carries no caller
//     supplied authority strings at all);
//   - an acceptance re-verifies the artifact inside its own transaction, so a deleted file, an edited
//     source, a rewritten commit or a superseded artifact all fail closed.
//
// Actor remains audit metadata only. There is deliberately no name-based allow list: "owner", "reviewer",
// "human" and "administrator" carry exactly as much authority as any other string, which is none.

// VerifyAuthority hands a candidate observation to the controlled verification boundary and records the
// outcome durably. A verifier that cannot observe the artifact produces a rejected (UNVERIFIED/INVALID)
// record and an error; it never guesses.
func (r *Registry) VerifyAuthority(ctx context.Context, obs ExternalObservation) (AuthorityEvidence, error) {
	if obs.Type == "" || obs.Locator == "" || obs.Subject == "" {
		return AuthorityEvidence{}, fmt.Errorf("%w: authority type, locator and subject are required", ErrInvalidRequest)
	}
	if obs.AuthorityEvidenceID == "" {
		obs.AuthorityEvidenceID = obs.Type.String() + ":" + obs.Locator
	}
	if obs.HumanEvidenceID == "" && obs.Type == ReferenceHumanDecision {
		return AuthorityEvidence{}, fmt.Errorf("%w: a Human decision observation must name its Human evidence",
			ErrAuthorityRequired)
	}

	var result VerificationResult
	var humanFactID string
	if err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		var err error
		if obs.Type == ReferenceHumanDecision {
			result, err = r.verifyHumanDecision(ctx, tx, obs)
			if err == nil {
				if fact, ferr := tx.CurrentFact(ctx, KindHumanEvidence, obs.HumanEvidenceID, r.scope); ferr == nil {
					humanFactID = fact.ID
				}
			}
		} else {
			verifier, ok := r.verifierFor(obs.Type)
			if !ok {
				return fmt.Errorf("%w: %s", ErrNoVerifier, obs.Type)
			}
			result, err = verifier.Verify(ctx, obs)
		}
		return err
	}); err != nil {
		return AuthorityEvidence{}, err
	}

	evidence := AuthorityEvidence{
		AuthorityEvidenceID: obs.AuthorityEvidenceID,
		Type:                obs.Type,
		Locator:             obs.Locator,
		Subject:             obs.Subject,
		Observation:         obs.Observation,
		ObservedIdentity:    obs.ObservedIdentity,
		CanonicalIdentity:   result.CanonicalIdentity,
		Digest:              result.Digest,
		HumanEvidenceID:     obs.HumanEvidenceID,
		Verifier:            result.Verifier,
		VerifierType:        string(obs.Type),
		Reason:              result.Reason,
		VerifiedAt:          time.Now().UTC(),
	}
	if result.Observation != "" {
		evidence.Observation = result.Observation
	}
	if result.Verified {
		evidence.State = VerificationVerified
	} else {
		evidence.State = VerificationUnverified
	}
	evidenceFactID := uniqueFactID("req:authority_evidence:" + evidence.AuthorityEvidenceID)
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		if err := tx.ResolveCurrentFact(ctx, KindAuthorityEvidence, evidence.AuthorityEvidenceID, r.scope,
			factstore.Fact{ID: evidenceFactID, Type: KindAuthorityEvidence, Subject: evidence.AuthorityEvidenceID,
				Scope: r.scope, Provenance: r.authorityProvenance(evidence), Payload: mustJSON(evidence),
				RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		// link the source artifact to the evidence it produced, so re-registering a changed Human artifact
		// can invalidate exactly the authority that depended on the previous content
		if humanFactID != "" {
			return tx.AddFactRelation(ctx, factstore.FactRelation{
				ID:         uniqueFactID("req:rel:human-authority:" + evidence.AuthorityEvidenceID),
				FromFactID: humanFactID, Type: RelationValidatedBy, ToFactID: evidenceFactID,
				Provenance: r.authorityProvenance(evidence), RecordedAt: time.Now().UTC(),
			})
		}
		return nil
	})
	if err != nil {
		return AuthorityEvidence{}, err
	}
	if !result.Verified {
		return AuthorityEvidence{}, fmt.Errorf("%w: %s (%s)", ErrAuthorityUnverified, obs.Locator, result.Reason)
	}
	evidence.FactID = evidenceFactID
	return evidence, nil
}

// invalidateAuthorityForHumanEvidence marks the authority evidence that consumed a Human artifact as stale
// and re-evaluates the acceptances that used it. It runs inside the caller's transaction.
func (r *Registry) invalidateAuthorityForHumanEvidence(ctx context.Context, w factWriter, humanEvidenceID, reason string) error {
	facts, err := r.walkFromObject(ctx, w, KindHumanEvidence, humanEvidenceID, 4)
	if err != nil {
		return nil // nothing reachable is fine: a never-consumed artifact has no dependent authority
	}
	seen := map[string]bool{}
	for _, fact := range facts {
		if fact.Type != KindAuthorityEvidence {
			continue
		}
		evidence, err := decodeAuthorityEvidenceFact(fact)
		if err != nil || seen[evidence.AuthorityEvidenceID] {
			continue
		}
		seen[evidence.AuthorityEvidenceID] = true
		current, err := r.currentAuthorityEvidence(ctx, w, evidence.AuthorityEvidenceID)
		if err != nil || current.Superseded {
			continue
		}
		current.State = VerificationStale
		current.Superseded = true
		current.SupersededReason = reason
		staleFactID := uniqueFactID("req:authority_evidence:" + current.AuthorityEvidenceID + ":stale")
		relations := []factstore.FactRelation{{
			ID: uniqueFactID("req:rel:authority-stale:" + current.AuthorityEvidenceID), FromFactID: staleFactID,
			Type: RelationSupersedes, ToFactID: current.FactID, Provenance: r.authorityProvenance(current),
			RecordedAt: time.Now().UTC(),
		}}
		if err := w.ResolveCurrentFact(ctx, KindAuthorityEvidence, current.AuthorityEvidenceID, r.scope,
			factstore.Fact{ID: staleFactID,
				Type: KindAuthorityEvidence, Subject: current.AuthorityEvidenceID, Scope: r.scope,
				Provenance: r.authorityProvenance(current), Payload: mustJSON(current),
				RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.invalidateAcceptancesForAuthorityEvidence(ctx, w, current.AuthorityEvidenceID, reason); err != nil {
			return err
		}
	}
	return nil
}

func (r *Registry) authorityProvenance(evidence AuthorityEvidence) json.RawMessage {
	prov, err := provenance(KindAuthorityEvidence, map[string]any{
		"authority_evidence_id": evidence.AuthorityEvidenceID,
		"authority_type":        string(evidence.Type),
		"locator":               evidence.Locator,
		"subject":               evidence.Subject,
		"state":                 string(evidence.State),
		"verified_by":           evidence.Verifier,
		"canonical_identity":    evidence.CanonicalIdentity,
		"digest":                evidence.Digest,
		"human_evidence_id":     evidence.HumanEvidenceID,
	})
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return prov
}

func mustJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return raw
}

// CurrentAuthorityEvidence resolves one authority evidence projection.
func (r *Registry) CurrentAuthorityEvidence(ctx context.Context, id string) (AuthorityEvidence, error) {
	return r.currentAuthorityEvidence(ctx, r.store, id)
}

func (r *Registry) currentAuthorityEvidence(ctx context.Context, rd factReader, id string) (AuthorityEvidence, error) {
	fact, err := rd.CurrentFact(ctx, KindAuthorityEvidence, id, r.scope)
	if err != nil {
		return AuthorityEvidence{}, fmt.Errorf("%w: authority evidence %s", ErrNotFound, id)
	}
	return decodeAuthorityEvidenceFact(fact)
}

// decodeAuthorityEvidenceFact refuses a fact that merely looks like authority evidence: the provenance
// written by the verification boundary carries the verifier identity, so a VERIFIED record without a
// verifier is not authority at all.
func decodeAuthorityEvidenceFact(fact factstore.Fact) (AuthorityEvidence, error) {
	if fact.Type != KindAuthorityEvidence {
		return AuthorityEvidence{}, fmt.Errorf("%w: fact %s has kind %s", ErrEvidenceForeign, fact.ID, fact.Type)
	}
	var ev AuthorityEvidence
	if err := json.Unmarshal(fact.Payload, &ev); err != nil {
		return AuthorityEvidence{}, err
	}
	if ev.AuthorityEvidenceID == "" || ev.Locator == "" {
		return AuthorityEvidence{}, fmt.Errorf("%w: fact %s is not authority evidence", ErrInvalidRequest, fact.ID)
	}
	var prov struct {
		Kind     string `json:"kind"`
		Locator  string `json:"locator"`
		State    string `json:"state"`
		Verified string `json:"verified_by"`
	}
	if err := json.Unmarshal(fact.Provenance, &prov); err != nil {
		return AuthorityEvidence{}, fmt.Errorf("%w: %v", ErrAuthorityUnverified, err)
	}
	if prov.Kind != KindAuthorityEvidence || prov.Locator != ev.Locator || prov.State != string(ev.State) {
		return AuthorityEvidence{}, fmt.Errorf("%w: fact %s provenance disagrees with its body", ErrAuthorityUnverified, fact.ID)
	}
	if ev.State == VerificationVerified && strings.TrimSpace(prov.Verified) == "" {
		return AuthorityEvidence{}, fmt.Errorf("%w: fact %s claims verification without a verifier", ErrAuthorityUnverified, fact.ID)
	}
	ev.FactID = fact.ID
	return ev, nil
}

// SupersedeAuthorityEvidence invalidates a verified authority artifact and, in the same transaction,
// re-evaluates the acceptances that consumed it: a new acceptance must not use the old authority, and an
// existing one must stop presenting itself as validly accepted.
func (r *Registry) SupersedeAuthorityEvidence(ctx context.Context, authorityEvidenceID, reason string) (AuthorityEvidence, error) {
	if authorityEvidenceID == "" {
		return AuthorityEvidence{}, fmt.Errorf("%w: authority evidence id is required", ErrInvalidRequest)
	}
	var result AuthorityEvidence
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		evidence, err := r.currentAuthorityEvidence(ctx, tx, authorityEvidenceID)
		if err != nil {
			return err
		}
		if evidence.Superseded {
			return fmt.Errorf("%w: authority evidence %s", ErrAlreadySuperseded, authorityEvidenceID)
		}
		evidence.Superseded = true
		evidence.SupersededReason = reason
		evidence.State = VerificationStale
		relations := []factstore.FactRelation{{
			ID:         uniqueFactID("req:rel:authority-supersedes:" + authorityEvidenceID),
			FromFactID: uniqueFactID("req:authority_evidence:" + authorityEvidenceID + ":stale"),
			Type:       RelationSupersedes, ToFactID: evidence.FactID,
			Provenance: r.authorityProvenance(evidence), RecordedAt: time.Now().UTC(),
		}}
		if err := tx.ResolveCurrentFact(ctx, KindAuthorityEvidence, authorityEvidenceID, r.scope, factstore.Fact{
			ID: relations[0].FromFactID, Type: KindAuthorityEvidence, Subject: authorityEvidenceID,
			Scope: r.scope, Provenance: r.authorityProvenance(evidence), Payload: mustJSON(evidence),
			RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("authority.supersede"); err != nil {
			return err
		}
		if err := r.invalidateAcceptancesForAuthorityEvidence(ctx, tx, authorityEvidenceID,
			"authority artifact superseded: "+reason); err != nil {
			return err
		}
		result = evidence
		return nil
	})
	if err != nil {
		return AuthorityEvidence{}, err
	}
	return result, nil
}

// reverifyAuthority re-checks a verified artifact at acceptance time. Everything here happens against the
// caller's reader, so an acceptance re-verifies inside its own transaction and a change between the
// verification and the acceptance fails closed.
func (r *Registry) reverifyAuthority(ctx context.Context, rd factReader, evidence AuthorityEvidence) error {
	if !evidence.Verified() {
		return fmt.Errorf("%w: %s is %s", ErrAuthorityUnverified, evidence.AuthorityEvidenceID, evidence.State)
	}
	if evidence.Superseded {
		return fmt.Errorf("%w: %s was superseded (%s)", ErrAuthorityStale, evidence.AuthorityEvidenceID,
			evidence.SupersededReason)
	}
	obs := ExternalObservation{
		Type: evidence.Type, Locator: evidence.Locator, Subject: evidence.Subject,
		ObservedIdentity: evidence.ObservedIdentity, Observation: evidence.Observation,
		HumanEvidenceID: evidence.HumanEvidenceID, Source: evidence.Verifier,
	}
	var result VerificationResult
	var err error
	if evidence.Type == ReferenceHumanDecision {
		result, err = r.verifyHumanDecision(ctx, rd, obs)
	} else {
		verifier, ok := r.verifierFor(evidence.Type)
		if !ok {
			return fmt.Errorf("%w: %s", ErrNoVerifier, evidence.Type)
		}
		result, err = verifier.Verify(ctx, obs)
	}
	if err != nil {
		return err
	}
	if !result.Verified {
		return fmt.Errorf("%w: %s (%s)", ErrAuthorityChanged, evidence.Locator, result.Reason)
	}
	if result.CanonicalIdentity != evidence.CanonicalIdentity || result.Digest != evidence.Digest {
		return fmt.Errorf("%w: %s was %s/%s, now %s/%s", ErrAuthorityChanged, evidence.Locator,
			evidence.CanonicalIdentity, evidence.Digest, result.CanonicalIdentity, result.Digest)
	}
	return nil
}

// Verified reports whether the artifact may be consumed as authority.
func (e AuthorityEvidence) Verified() bool {
	return e.State == VerificationVerified && !e.Superseded
}

// verifyHumanDecision is the built-in verification for a Human decision observation: the Human evidence
// must be registered, its source file must still exist, and its content digest must still match. It can
// never be satisfied by a caller supplied string.
func (r *Registry) verifyHumanDecision(ctx context.Context, rd factReader, obs ExternalObservation) (VerificationResult, error) {
	if obs.HumanEvidenceID == "" {
		return VerificationResult{}, fmt.Errorf("%w: a Human decision observation must name its Human evidence",
			ErrAuthorityRequired)
	}
	fact, err := rd.CurrentFact(ctx, KindHumanEvidence, obs.HumanEvidenceID, r.scope)
	if err != nil {
		return VerificationResult{}, fmt.Errorf("%w: Human evidence %s is not registered", ErrAuthorityRequired,
			obs.HumanEvidenceID)
	}
	var he HumanEvidence
	if err := json.Unmarshal(fact.Payload, &he); err != nil {
		return VerificationResult{}, err
	}
	if he.SourcePath == "" {
		return VerificationResult{}, fmt.Errorf("%w: Human evidence %s has no source", ErrAuthorityRequired,
			obs.HumanEvidenceID)
	}
	// wrong HumanEvidenceID / forged locator: the claimed locator must be the registered artifact
	if locator := filepath.Clean(obs.Locator); locator != filepath.Clean(he.SourcePath) {
		return VerificationResult{}, fmt.Errorf("%w: Human decision locator %s is not the registered source %s",
			ErrAuthorityRequired, obs.Locator, he.SourcePath)
	}
	data, err := os.ReadFile(he.SourcePath)
	if err != nil {
		return VerificationResult{}, fmt.Errorf("%w: Human evidence source %s is not readable: %v",
			ErrHumanEvidenceChanged, he.SourcePath, err)
	}
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	if digest != he.ContentDigest {
		return VerificationResult{}, fmt.Errorf("%w: Human evidence source %s changed after registration",
			ErrHumanEvidenceChanged, he.SourcePath)
	}
	return VerificationResult{
		Verified:          true,
		CanonicalIdentity: "human-evidence:" + he.HumanEvidenceID,
		Digest:            digest,
		Observation:       "Human evidence artifact observed at " + he.SourcePath,
		Verifier:          "human-artifact-verifier",
	}, nil
}

// GitCommitVerifier verifies an external claim against the local git repository. It is the built-in
// observation boundary: it performs no network call and no GitHub API integration. A claim naming a commit
// the repository cannot observe is rejected, which is what keeps "a caller wrote a URL" from becoming
// verified authority.
type GitCommitVerifier struct {
	Root string
}

// Supports reports that this verifier decides merged-PR and Owner-review claims.
func (GitCommitVerifier) Supports(t ReferenceType) bool {
	return t == ReferenceMergedPullRequest || t == ReferenceOwnerReviewRecord
}

// Verify observes the commit named by the observation and reports the repository's own view of it.
func (v GitCommitVerifier) Verify(ctx context.Context, obs ExternalObservation) (VerificationResult, error) {
	root := v.Root
	if root == "" {
		root = "."
	}
	candidate := obs.ObservedIdentity
	if candidate == "" {
		candidate = obs.Locator
	}
	commit := extractCommit(candidate)
	if commit == "" {
		return VerificationResult{Verified: false, Verifier: "git-commit-verifier",
			Reason: "no commit identity could be observed in the claim"}, nil
	}
	out, err := gitOutput(ctx, root, "show", "-s", "--format=%H%n%an%n%s", commit)
	if err != nil {
		return VerificationResult{Verified: false, Verifier: "git-commit-verifier",
			Reason: "the repository cannot observe commit " + commit}, nil
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) < 3 {
		return VerificationResult{Verified: false, Verifier: "git-commit-verifier",
			Reason: "unexpected git output for " + commit}, nil
	}
	resolved, author, subject := lines[0], lines[1], lines[2]
	sum := sha256.Sum256([]byte(resolved + "\n" + author + "\n" + subject))
	return VerificationResult{
		Verified:          true,
		CanonicalIdentity: resolved,
		Digest:            hex.EncodeToString(sum[:]),
		Observation:       "observed commit " + resolved + " by " + author + ": " + subject,
		Verifier:          "git-commit-verifier",
	}, nil
}

func gitOutput(ctx context.Context, root string, args ...string) ([]byte, error) {
	resolved, err := exec.LookPath("git")
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, resolved, args...)
	cmd.Dir = root
	return cmd.Output()
}

// extractCommit accepts either a bare commit hash or a locator containing one.
func extractCommit(s string) string {
	for _, field := range strings.FieldsFunc(s, func(r rune) bool {
		return r == '/' || r == ' ' || r == ':' || r == ',' || r == '#' || r == '@' || r == '\n' || r == '\t'
	}) {
		field = strings.TrimSpace(field)
		if isHex(field) && len(field) >= 7 && len(field) <= 40 {
			return field
		}
	}
	return ""
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

// invalidateAcceptancesForAuthorityEvidence re-evaluates every acceptance that consumed one authority
// artifact, after that artifact was superseded.
func (r *Registry) invalidateAcceptancesForAuthorityEvidence(ctx context.Context, w factWriter, authorityEvidenceID, reason string) error {
	facts, err := r.walkFromObject(ctx, w, KindAuthorityEvidence, authorityEvidenceID, 4)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, fact := range facts {
		if fact.Type != KindAcceptance {
			continue
		}
		acc, err := decodeAcceptanceFact(fact)
		if err != nil || seen[acc.AcceptanceID] {
			continue
		}
		seen[acc.AcceptanceID] = true
		current, err := r.currentAcceptance(ctx, w, acc.AcceptanceID)
		if err != nil {
			continue
		}
		if err := r.markAcceptanceStale(ctx, w, current, reason); err != nil {
			return err
		}
	}
	return nil
}

// ReferenceType implements a stable string for the verification identity of an observation.
func (t ReferenceType) String() string { return string(t) }
