package config

import (
	"encoding/json"
	"os"
)

// Profile represents the local configuration mapping of what to track.
type Profile struct {
	EnvVars  []string `json:"env_vars"`
	Dotfiles []string `json:"dotfiles"`
}

// Payload represents the actual data that will be encrypted and pushed.
type Payload struct {
	EnvVars  map[string]string `json:"env_vars"`
	Dotfiles map[string][]byte `json:"dotfiles"`
}

// NewProfile creates a new Profile immutably.
func NewProfile(envVars, dotfiles []string) Profile {
	envCopy := make([]string, len(envVars))
	copy(envCopy, envVars)

	dotfilesCopy := make([]string, len(dotfiles))
	copy(dotfilesCopy, dotfiles)

	return Profile{
		EnvVars:  envCopy,
		Dotfiles: dotfilesCopy,
	}
}

// LoadProfile reads a JSON configuration from the given path.
func LoadProfile(path string) (Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}

	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return Profile{}, err
	}
	return p, nil
}

// SaveProfile writes a Profile to the given path in JSON format.
func SaveProfile(p Profile, path string) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// BuildPayload reads the environment variables and files defined in the Profile
// and constructs a Payload ready to be encrypted.
func BuildPayload(p Profile) (Payload, error) {
	payload := Payload{
		EnvVars:  make(map[string]string),
		Dotfiles: make(map[string][]byte),
	}

	for _, ev := range p.EnvVars {
		if val, exists := os.LookupEnv(ev); exists {
			payload.EnvVars[ev] = val
		}
	}

	for _, df := range p.Dotfiles {
		data, err := os.ReadFile(df)
		if err != nil {
			// If a dotfile is missing, we could either fail or ignore.
			// Let's log or ignore for now, or maybe return an error.
			// Returning an error ensures strict synchronization.
			if !os.IsNotExist(err) {
				return Payload{}, err
			}
			// For this implementation, if it doesn't exist, we just skip it,
			// or we can fail. Let's not fail on IsNotExist to be robust,
			// but if there are permission issues, it will fail.
		} else {
			payload.Dotfiles[df] = data
		}
	}

	return payload, nil
}
