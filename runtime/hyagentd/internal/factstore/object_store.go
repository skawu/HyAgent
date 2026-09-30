package factstore

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var ErrObjectDigestMismatch = errors.New("factstore: object digest mismatch")

// Committing a content-addressed object is a compare-and-set of an immutable
// name. When several writers race for the same digest, the loser must observe
// the winner's content rather than fail, so the commit is re-checked with a
// short bounded retry. The window exists on platforms whose rename cannot
// atomically replace a target that another writer is replacing at the same
// instant (notably Windows, where it surfaces as ERROR_ACCESS_DENIED), and it
// also covers the brief interval in which the target is momentarily absent
// while a competing replace is in flight.
const (
	objectCommitRetries    = 100
	objectCommitRetryDelay = 2 * time.Millisecond
)

func (s *Store) PutObject(data []byte) (string, error) {
	digest := digestBytes(data)
	path := s.objectPath(digest)
	if existing, err := os.ReadFile(path); err == nil {
		if digestBytes(existing) != digest {
			return "", ErrObjectDigestMismatch
		}
		return digest, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".hyagent-object-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, path); err != nil {
		// On platforms where rename does not replace an existing target (notably
		// Windows), another writer may have committed the same digest first. That
		// race is success iff the target is already the exact content requested.
		for attempt := 0; attempt < objectCommitRetries; attempt++ {
			existing, readErr := os.ReadFile(path)
			if readErr == nil {
				if digestBytes(existing) == digest {
					return digest, nil
				}
				return "", ErrObjectDigestMismatch
			}
			if errors.Is(readErr, os.ErrNotExist) {
				// No writer has committed the target yet; retry this rename so a
				// transient failure does not lose an otherwise valid commit.
				if retryErr := os.Rename(tmpName, path); retryErr == nil {
					return digest, nil
				}
			}
			time.Sleep(objectCommitRetryDelay)
		}
		return "", err
	}
	return digest, nil
}

func (s *Store) ReadObject(digest string) ([]byte, error) {
	if !validSHA256Digest(digest) {
		return nil, fmt.Errorf("factstore: invalid sha256 digest")
	}
	data, err := os.ReadFile(s.objectPath(digest))
	if err != nil {
		return nil, err
	}
	if digestBytes(data) != digest {
		return nil, ErrObjectDigestMismatch
	}
	return data, nil
}

func (s *Store) VerifyObject(digest string) error {
	_, err := s.ReadObject(digest)
	return err
}

func validSHA256Digest(digest string) bool {
	if len(digest) != 64 {
		return false
	}
	decoded, err := hex.DecodeString(digest)
	if err != nil || len(decoded) != 32 {
		return false
	}
	// Content-addressed paths use one canonical representation only.
	return hex.EncodeToString(decoded) == digest
}

func (s *Store) objectPath(digest string) string {
	return filepath.Join(s.objectsDir, digest[:2], digest)
}
