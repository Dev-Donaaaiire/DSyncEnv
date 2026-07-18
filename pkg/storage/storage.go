package storage

import (
	"os"
	"path/filepath"
)

// Storage defines the interface for saving and retrieving encrypted payloads.
type Storage interface {
	Push(data []byte, identifier string) error
	Pull(identifier string) ([]byte, error)
}

// LocalStorage implements the Storage interface for the local file system.
type LocalStorage struct {
	baseDir string
}

// NewLocalStorage creates a new LocalStorage immutable instance.
func NewLocalStorage(baseDir string) *LocalStorage {
	return &LocalStorage{
		baseDir: baseDir,
	}
}

// Push saves the data to a file named after the identifier in the base directory.
func (l *LocalStorage) Push(data []byte, identifier string) error {
	if err := os.MkdirAll(l.baseDir, 0755); err != nil {
		return err
	}
	targetPath := filepath.Join(l.baseDir, identifier)
	return os.WriteFile(targetPath, data, 0644)
}

// Pull retrieves the data from a file named after the identifier in the base directory.
func (l *LocalStorage) Pull(identifier string) ([]byte, error) {
	targetPath := filepath.Join(l.baseDir, identifier)
	return os.ReadFile(targetPath)
}
