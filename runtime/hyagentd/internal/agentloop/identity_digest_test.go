package agentloop

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"
)

// TestCanonicalActionArgsDigestIsUnambiguous pins the #90 R3-P0-1 fix: the digest must distinguish argument
// maps that the legacy ActionIdentity concatenation conflates, while being fully deterministic.
func TestCanonicalActionArgsDigestIsUnambiguous(t *testing.T) {
	t.Run("collision pairs under the legacy identity now differ", func(t *testing.T) {
		pairs := []struct {
			name     string
			left     map[string]string
			right    map[string]string
			actionID string
			toolID   string
			target   string
		}{
			{name: "semicolon and key separator", left: map[string]string{"text": "authorized;u=1"},
				right: map[string]string{"text": "authorized", "u": "1"}},
			{name: "embedded pair", left: map[string]string{"a": "x;b=y"},
				right: map[string]string{"a": "x", "b": "y"}},
			{name: "three pairs", left: map[string]string{"p": "1;q=2;r=3"},
				right: map[string]string{"p": "1", "q": "2", "r": "3"}},
			{name: "empty values", left: map[string]string{"m": "", "n": ""},
				right: map[string]string{"m": ";n="}},
		}
		for _, pair := range pairs {
			pair := pair
			t.Run(pair.name, func(t *testing.T) {
				// the legacy identity is deliberately unchanged and genuinely conflates these maps
				legacyLeft := WorkActionIdentity("act-1", "mcp.note", "resource.a", pair.left)
				legacyRight := WorkActionIdentity("act-1", "mcp.note", "resource.a", pair.right)
				if legacyLeft != legacyRight {
					t.Fatalf("this case is not a legacy collision (%q vs %q); pick a genuine collision pair",
						legacyLeft, legacyRight)
				}
				if CanonicalActionArgsDigest(pair.left) == CanonicalActionArgsDigest(pair.right) {
					t.Fatalf("the argument digest must distinguish the two maps: %v vs %v", pair.left, pair.right)
				}
			})
		}
	})

	t.Run("deterministic and order independent", func(t *testing.T) {
		first := CanonicalActionArgsDigest(map[string]string{"b": "2", "a": "1", "c": "3"})
		second := CanonicalActionArgsDigest(map[string]string{"c": "3", "a": "1", "b": "2"})
		if first == "" || first != second {
			t.Fatalf("the digest must be deterministic across map iteration order: %q vs %q", first, second)
		}
		if CanonicalActionArgsDigest(map[string]string{"a": "1", "b": "2"}) ==
			CanonicalActionArgsDigest(map[string]string{"a": "1"}) {
			t.Fatal("a different key set must produce a different digest")
		}
		if CanonicalActionArgsDigest(map[string]string{"a": "1"}) ==
			CanonicalActionArgsDigest(map[string]string{"a": " 1"}) {
			t.Fatal("a different value must produce a different digest")
		}
	})

	t.Run("nil and empty normalise to one representation", func(t *testing.T) {
		nilDigest := CanonicalActionArgsDigest(nil)
		emptyDigest := CanonicalActionArgsDigest(map[string]string{})
		if nilDigest == "" || nilDigest != emptyDigest {
			t.Fatalf("nil and empty arguments must share one representation: %q vs %q", nilDigest, emptyDigest)
		}
		if nilDigest == CanonicalActionArgsDigest(map[string]string{"a": ""}) {
			t.Fatal("an empty map must differ from a map with an empty-valued key")
		}
	})

	t.Run("unicode, separators and escapes are injective", func(t *testing.T) {
		cases := [][2]map[string]string{
			{{"text": "资源|with|pipes"}, {"text": "资源", "with": "pipes"}},
			{{"a": "line\nbreak"}, {"a": "line", "break": ""}},
			{{"a": "quote\"inside"}, {"a": "quote", "inside": ""}},
			{{"a": "\u2028line"}, {"a": "", "line": ""}},
			{{"": "empty-key"}, {"empty": ""}},
		}
		for _, pair := range cases {
			if CanonicalActionArgsDigest(pair[0]) == CanonicalActionArgsDigest(pair[1]) {
				t.Fatalf("escaped payloads must stay distinguishable: %v vs %v", pair[0], pair[1])
			}
		}
	})

	t.Run("domain separated from a bare JSON digest", func(t *testing.T) {
		args := map[string]string{"text": "authorized"}
		encoded, err := json.Marshal(args)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		bare := sha256.Sum256(encoded)
		if CanonicalActionArgsDigest(args) == hex.EncodeToString(bare[:]) {
			t.Fatal("the digest must be domain separated from an undomained hash of the same bytes")
		}
		if len(CanonicalActionArgsDigest(args)) != 64 {
			t.Fatalf("the digest must be a hex SHA-256: %q", CanonicalActionArgsDigest(args))
		}
	})
}
