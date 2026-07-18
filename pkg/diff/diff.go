package diff

import (
	"bytes"
	"fmt"

	"github.com/syncenv/pkg/config"
)

// PrintDiff compares local and remote payloads and prints the differences.
func PrintDiff(local, remote config.Payload) {
	fmt.Println("--- Environment Differences ---")
	
	// EnvVars Diff
	for k, remoteVal := range remote.EnvVars {
		localVal, exists := local.EnvVars[k]
		if !exists {
			fmt.Printf("[+] EnvVar Added: %s\n", k)
		} else if localVal != remoteVal {
			fmt.Printf("[~] EnvVar Modified: %s\n", k)
		}
	}
	
	for k := range local.EnvVars {
		if _, exists := remote.EnvVars[k]; !exists {
			fmt.Printf("[-] EnvVar Removed: %s\n", k)
		}
	}

	// Dotfiles Diff
	for k, remoteVal := range remote.Dotfiles {
		localVal, exists := local.Dotfiles[k]
		if !exists {
			fmt.Printf("[+] Dotfile Added: %s\n", k)
		} else if !bytes.Equal(localVal, remoteVal) {
			fmt.Printf("[~] Dotfile Modified: %s\n", k)
		}
	}

	for k := range local.Dotfiles {
		if _, exists := remote.Dotfiles[k]; !exists {
			fmt.Printf("[-] Dotfile Removed: %s\n", k)
		}
	}

	fmt.Println("-------------------------------")
}
