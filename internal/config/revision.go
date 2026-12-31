package config

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type configRevision struct {
	path            string
	tracked, exists bool
	hash            [sha256.Size]byte
}

// CanonicalPath resolves aliases before comparing revisions. When a file or
// directory does not exist yet, resolve the nearest existing ancestor and
// append the missing components. On Windows this also keeps a short (8.3)
// temporary-directory alias from becoming a different revision identity after
// its missing children are created.
func CanonicalPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	current := abs
	var missing []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			for i := len(missing) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, missing[i])
			}
			return resolved, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		// Do not treat a dangling symlink as an ordinary missing component.
		if _, statErr := os.Lstat(current); statErr == nil {
			return "", err
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return "", statErr
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}

func sameConfigPath(a, b string) bool {
	if windowsPaths() {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func (r configRevision) check(path string) error {
	if !r.tracked {
		return nil
	}
	if !sameConfigPath(r.path, path) {
		return fmt.Errorf("configuration path changed; restart Marchine")
	}
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	exists := err == nil
	if exists != r.exists || (exists && sha256.Sum256(b) != r.hash) {
		return fmt.Errorf("configuration changed on disk; restart Marchine before saving")
	}
	return nil
}
