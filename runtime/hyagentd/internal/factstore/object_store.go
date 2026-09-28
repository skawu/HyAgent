package factstore

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrObjectDigestMismatch = errors.New("factstore: object digest mismatch")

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
		existing, readErr := os.ReadFile(path)
		if readErr == nil {
			if digestBytes(existing) == digest {
				return digest, nil
			}
			return "", ErrObjectDigestMismatch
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
