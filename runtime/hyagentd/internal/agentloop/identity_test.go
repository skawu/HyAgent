package agentloop

import "testing"

// TestWorkActionIdentityParity pins the read-only exported projection (#90 R2-P0-1) to the accepted private
// identity function. It adds no behaviour: it exists so an external-system consumer can never drift onto a
// subtly different identity algorithm without a test failing here.
func TestWorkActionIdentityParity(t *testing.T) {
	cases := []struct {
		name                     string
		actionID, toolID, target string
		args                     map[string]string
	}{
		{name: "empty args", actionID: "act-1", toolID: "mcp.note", target: "resource.a"},
		{name: "single arg", actionID: "act-1", toolID: "mcp.note", target: "resource.a",
			args: map[string]string{"text": "authorized"}},
		{name: "multiple args", actionID: "act-2", toolID: "mcp.echo", target: "",
			args: map[string]string{"b": "2", "a": "1", "c": "3"}},
		{name: "unicode and separators", actionID: "act-3", toolID: "mcp.note", target: "资源|a",
			args: map[string]string{"text": "值|with|pipes", "empty": ""}},
	}
	for _, testCase := range cases {
		tc := testCase
		t.Run(tc.name, func(t *testing.T) {
			want := workActionIdentity(tc.actionID, tc.toolID, tc.target, tc.args)
			got := WorkActionIdentity(tc.actionID, tc.toolID, tc.target, tc.args)
			if got != want {
				t.Fatalf("the exported projection must equal the accepted identity: got %q want %q", got, want)
			}
		})
	}

	// the identity is what an admission actually covers: any change of target or argument must change it
	base := WorkActionIdentity("act-1", "mcp.note", "resource.a", map[string]string{"text": "authorized"})
	if base == "" {
		t.Fatal("the identity must not be empty")
	}
	if altered := WorkActionIdentity("act-1", "mcp.note", "resource.a",
		map[string]string{"text": "unauthorized"}); altered == base {
		t.Fatal("changed arguments must change the identity")
	}
	if altered := WorkActionIdentity("act-1", "mcp.note", "resource.b",
		map[string]string{"text": "authorized"}); altered == base {
		t.Fatal("a changed target must change the identity")
	}
	if altered := WorkActionIdentity("act-2", "mcp.note", "resource.a",
		map[string]string{"text": "authorized"}); altered == base {
		t.Fatal("a changed action id must change the identity")
	}
	if same := WorkActionIdentity("act-1", "mcp.note", "resource.a",
		map[string]string{"text": "authorized"}); same != base {
		t.Fatal("an identical action must map to the same identity")
	}
}
