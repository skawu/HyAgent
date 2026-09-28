package factstore

import (
	"context"
	"strings"
	"sync"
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
		strings.ToUpper(digestBytes([]byte("uppercase-is-not-canonical"))),
	}
	for _, digest := range invalid {
		if _, err := s.ReadObject(digest); err == nil {
			t.Fatalf("invalid digest accepted: %q", digest)
		}
	}
}

func TestConcurrentPutObjectSameDigestIsIdempotent(t *testing.T) {
	s, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	data := []byte("same immutable payload")
	want := digestBytes(data)
	const writers = 16
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := s.PutObject(data)
			if err != nil {
				errs <- err
				return
			}
			if got != want {
				errs <- ErrObjectDigestMismatch
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent identical PutObject failed: %v", err)
	}
	if err := s.VerifyObject(want); err != nil {
		t.Fatalf("final object verification failed: %v", err)
	}
}
