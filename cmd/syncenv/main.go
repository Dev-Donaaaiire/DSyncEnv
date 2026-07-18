package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"

	"github.com/syncenv/pkg/config"
	"github.com/syncenv/pkg/crypto"
	"github.com/syncenv/pkg/diff"
	"github.com/syncenv/pkg/prompt"
	"github.com/syncenv/pkg/runner"
	"github.com/syncenv/pkg/storage"
	"github.com/syncenv/pkg/tui"
)

const configPath = ".syncenv.json"
const profileName = "default"
const storageDir = ".syncenv_storage"

var rootCmd = &cobra.Command{
	Use:   "syncenv",
	Short: "SyncEnv securely synchronizes development environments",
	Long:  `SyncEnv is a CLI tool for end-to-end encrypted management and synchronization of dotfiles and environment variables.`,
}

func getStorage() storage.Storage {
	token := os.Getenv("SYNCENV_GITHUB_TOKEN")
	gistID := os.Getenv("SYNCENV_GITHUB_GIST_ID")
	if token != "" && gistID != "" {
		fmt.Println("[Using Remote GitHub Gist Storage]")
		return storage.NewGitHubGistStorage(token, gistID)
	}
	return storage.NewLocalStorage(storageDir)
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize SyncEnv configuration",
	Run: func(cmd *cobra.Command, args []string) {
		if _, err := os.Stat(configPath); err == nil {
			fmt.Println("SyncEnv is already initialized.")
			return
		}
		profile := config.NewProfile([]string{"EXAMPLE_VAR"}, []string{})
		if err := config.SaveProfile(profile, configPath); err != nil {
			fmt.Printf("Failed to initialize: %v\n", err)
			return
		}
		fmt.Printf("Initialized SyncEnv profile at %s\n", configPath)
	},
}

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Encrypt and push the environment state",
	Run: func(cmd *cobra.Command, args []string) {
		profile, err := config.LoadProfile(configPath)
		if err != nil {
			fmt.Printf("Error loading profile: %v\n", err)
			return
		}

		payload, err := config.BuildPayload(profile)
		if err != nil {
			fmt.Printf("Error building payload: %v\n", err)
			return
		}

		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			fmt.Printf("Error marshaling payload: %v\n", err)
			return
		}

		passphrase, err := prompt.ReadPassword("Enter master passphrase: ")
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			return
		}

		salt, err := crypto.GenerateSalt()
		if err != nil {
			fmt.Printf("Error generating salt: %v\n", err)
			return
		}

		key := crypto.DeriveKey(passphrase, salt)
		ciphertext, err := crypto.Encrypt(payloadBytes, key)
		if err != nil {
			fmt.Printf("Error encrypting payload: %v\n", err)
			return
		}

		finalData := append(salt, ciphertext...)
		store := getStorage()
		if err := store.Push(finalData, profileName); err != nil {
			fmt.Printf("Error pushing to storage: %v\n", err)
			return
		}

		fmt.Println("Environment successfully encrypted and pushed!")
	},
}

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull and decrypt the environment state (updates dotfiles)",
	Run: func(cmd *cobra.Command, args []string) {
		passphrase, err := prompt.ReadPassword("Enter master passphrase: ")
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			return
		}

		store := getStorage()
		data, err := store.Pull(profileName)
		if err != nil {
			fmt.Printf("Error pulling from storage: %v\n", err)
			return
		}

		if len(data) < 16 {
			fmt.Println("Invalid payload data")
			return
		}

		salt, ciphertext := data[:16], data[16:]
		key := crypto.DeriveKey(passphrase, salt)
		plaintext, err := crypto.Decrypt(ciphertext, key)
		if err != nil {
			fmt.Println("Failed to decrypt. Incorrect passphrase or corrupted data.")
			return
		}

		var payload config.Payload
		if err := json.Unmarshal(plaintext, &payload); err != nil {
			fmt.Printf("Error parsing payload: %v\n", err)
			return
		}

		// Pull updates local dotfiles
		for path, content := range payload.Dotfiles {
			if err := os.WriteFile(path, content, 0644); err != nil {
				fmt.Printf("Warning: failed to write dotfile %s: %v\n", path, err)
			} else {
				fmt.Printf("Updated dotfile: %s\n", path)
			}
		}

		fmt.Println("Pull completed successfully. Run commands using 'syncenv run' to inject environment variables.")
	},
}

var runCmd = &cobra.Command{
	Use:   "run [command]",
	Short: "Run a command with decrypted environment variables injected",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		passphrase, err := prompt.ReadPassword("Enter master passphrase: ")
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			return
		}

		store := getStorage()
		data, err := store.Pull(profileName)
		if err != nil {
			fmt.Printf("Error pulling from storage: %v\n", err)
			return
		}

		if len(data) < 16 {
			fmt.Println("Invalid payload data")
			return
		}

		salt, ciphertext := data[:16], data[16:]
		key := crypto.DeriveKey(passphrase, salt)
		plaintext, err := crypto.Decrypt(ciphertext, key)
		if err != nil {
			fmt.Println("Failed to decrypt. Incorrect passphrase or corrupted data.")
			return
		}

		var payload config.Payload
		if err := json.Unmarshal(plaintext, &payload); err != nil {
			fmt.Printf("Error parsing payload: %v\n", err)
			return
		}

		runnerCmd := runner.PrepareCommand(args, payload.EnvVars)
		if err := runnerCmd.Run(); err != nil {
			fmt.Printf("Command error: %v\n", err)
			os.Exit(1)
		}
	},
}

var evalCmd = &cobra.Command{
	Use:   "eval [shell]",
	Short: "Output environment variables for the specified shell (bash, fish)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		shell := args[0]
		passphrase, err := prompt.ReadPassword("Enter master passphrase: ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading password: %v\n", err)
			return
		}

		store := getStorage()
		data, err := store.Pull(profileName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error pulling from storage: %v\n", err)
			return
		}

		if len(data) < 16 {
			fmt.Fprintln(os.Stderr, "Invalid payload data")
			return
		}

		salt, ciphertext := data[:16], data[16:]
		key := crypto.DeriveKey(passphrase, salt)
		plaintext, err := crypto.Decrypt(ciphertext, key)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Failed to decrypt. Incorrect passphrase or corrupted data.")
			return
		}

		var payload config.Payload
		if err := json.Unmarshal(plaintext, &payload); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing payload: %v\n", err)
			return
		}

		for k, v := range payload.EnvVars {
			if shell == "fish" {
				fmt.Printf("set -gx %s %q;\n", k, v)
			} else {
				fmt.Printf("export %s=%q;\n", k, v)
			}
		}
	},
}

var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Show differences between local state and remote encrypted state",
	Run: func(cmd *cobra.Command, args []string) {
		profile, err := config.LoadProfile(configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading profile: %v\n", err)
			return
		}

		localPayload, err := config.BuildPayload(profile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error building local payload: %v\n", err)
			return
		}

		passphrase, err := prompt.ReadPassword("Enter master passphrase: ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading password: %v\n", err)
			return
		}

		store := getStorage()
		data, err := store.Pull(profileName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error pulling from storage: %v\n", err)
			return
		}

		if len(data) < 16 {
			fmt.Fprintln(os.Stderr, "Invalid payload data")
			return
		}

		salt, ciphertext := data[:16], data[16:]
		key := crypto.DeriveKey(passphrase, salt)
		plaintext, err := crypto.Decrypt(ciphertext, key)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Failed to decrypt. Incorrect passphrase or corrupted data.")
			return
		}

		var remotePayload config.Payload
		if err := json.Unmarshal(plaintext, &remotePayload); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing payload: %v\n", err)
			return
		}

		diff.PrintDiff(localPayload, remotePayload)
	},
}

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch the interactive Terminal User Interface",
	Run: func(cmd *cobra.Command, args []string) {
		if err := tui.Start(); err != nil {
			fmt.Printf("TUI error: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(pushCmd)
	rootCmd.AddCommand(pullCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(evalCmd)
	rootCmd.AddCommand(diffCmd)
	rootCmd.AddCommand(tuiCmd)
}

func main() {
	// Try to load .env file if it exists, ignore if not
	_ = godotenv.Load()

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
