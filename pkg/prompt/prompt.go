package prompt

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

// ReadPassword prompts the user for a password securely without echoing it.
func ReadPassword(promptText string) ([]byte, error) {
	fmt.Print(promptText)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println() // Print a newline after user presses Enter
	if err != nil {
		return nil, err
	}
	return password, nil
}
