package database

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func createPassword(path string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", err
	}
	// Never overwrite credentials if the daemon changed or the volume was lost.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", fmt.Errorf("initialize %s, check the Docker context and credentials: %w", path, err)
	}
	password := rand.Text()
	_, writeErr := f.WriteString(password)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return "", errors.Join(err, os.Remove(path))
	}
	return password, nil
}

func readPassword(path string) (string, error) {
	password, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("restore the credentials at %s: %w", path, err)
	}
	if len(password) == 0 {
		return "", fmt.Errorf("empty credentials at %s", path)
	}
	return string(password), nil
}
