package storage_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/syncenv/pkg/storage"
)

func TestLocalStoragePushPull(t *testing.T) {
	baseDir := t.TempDir()
	store := storage.NewLocalStorage(baseDir)

	data := []byte("encrypted-payload-data")
	identifier := "env-prod"

	// Test Push
	err := store.Push(data, identifier)
	if err != nil {
		t.Fatalf("Push failed: %v", err)
	}

	// Verify file exists
	expectedPath := filepath.Join(baseDir, identifier)
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Fatalf("expected file %s to exist", expectedPath)
	}

	// Test Pull
	pulledData, err := store.Pull(identifier)
	if err != nil {
		t.Fatalf("Pull failed: %v", err)
	}

	if !bytes.Equal(data, pulledData) {
		t.Errorf("expected pulled data %q, got %q", data, pulledData)
	}
}

func TestLocalStoragePullNonExistent(t *testing.T) {
	baseDir := t.TempDir()
	store := storage.NewLocalStorage(baseDir)

	_, err := store.Pull("non-existent-id")
	if err == nil {
		t.Fatal("expected error pulling non-existent identifier")
	}
}

func TestLocalStoragePushCreatesDir(t *testing.T) {
	baseDir := filepath.Join(t.TempDir(), "nested", "dir")
	store := storage.NewLocalStorage(baseDir)

	err := store.Push([]byte("data"), "test-id")
	if err != nil {
		t.Fatalf("Push failed to create necessary directories: %v", err)
	}
}
