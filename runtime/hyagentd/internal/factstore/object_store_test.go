package factstore

import (
	"context"
	"testing"
)

func TestObjectDigestMustBeCanonicalSHA256(t *testing.T) {
	s, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	invalid := []string{
		"short",
		"zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
		"../aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	for _, digest := range invalid {
		if _, err := s.ReadObject(digest); err == nil {
			t.Fatalf("invalid digest accepted: %q", digest)
		}
	}
}
