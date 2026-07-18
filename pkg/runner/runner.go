package runner

import (
	"os"
	"os/exec"
)

// PrepareCommand prepares an exec.Cmd with the injected environment variables.
func PrepareCommand(args []string, injectedEnvs map[string]string) *exec.Cmd {
	if len(args) == 0 {
		return nil
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = os.Environ() // Start with base environment

	// Inject new variables
	for k, v := range injectedEnvs {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd
}
