package runner_test

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/syncenv/pkg/runner"
)

func TestRunCommand(t *testing.T) {
	envs := map[string]string{
		"SYNCENV_TEST_VAR": "injected_value",
	}

	var cmdArgs []string
	if runtime.GOOS == "windows" {
		cmdArgs = []string{"cmd", "/C", "echo %SYNCENV_TEST_VAR%"}
	} else {
		cmdArgs = []string{"sh", "-c", "echo $SYNCENV_TEST_VAR"}
	}

	cmd := runner.PrepareCommand(cmdArgs, envs)

	var out bytes.Buffer
	cmd.Stdout = &out

	err := cmd.Run()
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}

	output := strings.TrimSpace(out.String())
	if output != "injected_value" {
		t.Errorf("expected 'injected_value', got %q", output)
	}
}

func TestPrepareCommandImmutability(t *testing.T) {
	envs := map[string]string{
		"A": "1",
	}

	cmd1 := runner.PrepareCommand([]string{"echo"}, envs)
	envs["A"] = "2" // Mutate original map

	// Since we pass map, maps are reference types, but PrepareCommand should inject what's currently there.
	// Actually, PrepareCommand builds the cmd.Env slice.
	
	found := false
	for _, e := range cmd1.Env {
		if e == "A=1" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected A=1 to be in cmd environment despite later mutation")
	}
}
