package config_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/syncenv/pkg/config"
)

func TestParseProfile(t *testing.T) {
	content := []byte(`{
		"env_vars": ["API_KEY", "DB_URL"],
		"dotfiles": [".bashrc", ".gitconfig"]
	}`)

	tmpFile := filepath.Join(t.TempDir(), ".syncenv.json")
	if err := os.WriteFile(tmpFile, content, 0644); err != nil {
		t.Fatalf("failed to create temp config: %v", err)
	}

	profile, err := config.LoadProfile(tmpFile)
	if err != nil {
		t.Fatalf("failed to load profile: %v", err)
	}

	expectedEnv := []string{"API_KEY", "DB_URL"}
	expectedDotfiles := []string{".bashrc", ".gitconfig"}

	if !reflect.DeepEqual(profile.EnvVars, expectedEnv) {
		t.Errorf("expected env vars %v, got %v", expectedEnv, profile.EnvVars)
	}
	if !reflect.DeepEqual(profile.Dotfiles, expectedDotfiles) {
		t.Errorf("expected dotfiles %v, got %v", expectedDotfiles, profile.Dotfiles)
	}
}

func TestParseProfileNotFound(t *testing.T) {
	_, err := config.LoadProfile("/non/existent/path.json")
	if err == nil {
		t.Fatal("expected error for non-existent file")
	}
}

func TestSaveProfile(t *testing.T) {
	profile := config.NewProfile([]string{"VAR1"}, []string{"file1"})

	tmpFile := filepath.Join(t.TempDir(), "save.json")
	err := config.SaveProfile(profile, tmpFile)
	if err != nil {
		t.Fatalf("failed to save profile: %v", err)
	}

	loaded, err := config.LoadProfile(tmpFile)
	if err != nil {
		t.Fatalf("failed to load saved profile: %v", err)
	}

	if !reflect.DeepEqual(profile, loaded) {
		t.Errorf("expected %v, got %v", profile, loaded)
	}
}

func TestBuildPayload(t *testing.T) {
	// Setup environment and files
	os.Setenv("TEST_SYNCENV_VAR", "secret_value")
	defer os.Unsetenv("TEST_SYNCENV_VAR")

	tmpDir := t.TempDir()
	dotfilePath := filepath.Join(tmpDir, ".testdotfile")
	err := os.WriteFile(dotfilePath, []byte("dotfile_content"), 0644)
	if err != nil {
		t.Fatalf("failed to create dotfile: %v", err)
	}

	profile := config.NewProfile([]string{"TEST_SYNCENV_VAR", "NON_EXISTENT_VAR"}, []string{dotfilePath})

	payload, err := config.BuildPayload(profile)
	if err != nil {
		t.Fatalf("failed to build payload: %v", err)
	}

	if payload.EnvVars["TEST_SYNCENV_VAR"] != "secret_value" {
		t.Errorf("expected env var 'secret_value', got %q", payload.EnvVars["TEST_SYNCENV_VAR"])
	}

	if val, ok := payload.EnvVars["NON_EXISTENT_VAR"]; ok || val != "" {
		t.Errorf("non existent var should be empty or not present, got %q", val)
	}

	if string(payload.Dotfiles[dotfilePath]) != "dotfile_content" {
		t.Errorf("expected dotfile content 'dotfile_content', got %q", payload.Dotfiles[dotfilePath])
	}
}

func TestEncodeDecodePayload(t *testing.T) {
	payload := config.Payload{
		EnvVars: map[string]string{"A": "B"},
		Dotfiles: map[string][]byte{"file": []byte("content")},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	var decoded config.Payload
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}

	if !reflect.DeepEqual(payload, decoded) {
		t.Errorf("expected %v, got %v", payload, decoded)
	}
}
