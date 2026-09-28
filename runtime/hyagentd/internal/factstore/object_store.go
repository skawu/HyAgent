package factstore

import (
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
		return "", err
	}
	return digest, nil
}

func (s *Store) ReadObject(digest string) ([]byte, error) {
	if len(digest) != 64 {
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

func (s *Store) objectPath(digest string) string {
	prefix := "invalid"
	if len(digest) >= 2 {
		prefix = digest[:2]
	}
	return filepath.Join(s.objectsDir, prefix, digest)
}
