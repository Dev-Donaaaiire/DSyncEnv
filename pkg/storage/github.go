package storage

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// GitHubGistStorage implements the Storage interface backing data to a GitHub Gist.
type GitHubGistStorage struct {
	token  string
	gistID string
}

// NewGitHubGistStorage creates a new immutable instance for GitHub Gist storage.
func NewGitHubGistStorage(token, gistID string) *GitHubGistStorage {
	return &GitHubGistStorage{
		token:  token,
		gistID: gistID,
	}
}

type gistFile struct {
	Content string `json:"content"`
}

type gistUpdatePayload struct {
	Files map[string]gistFile `json:"files"`
}

// Push saves the data to a GitHub Gist file named after the identifier.
func (g *GitHubGistStorage) Push(data []byte, identifier string) error {
	if g.token == "" || g.gistID == "" {
		return errors.New("github token or gist ID is missing")
	}

	payload := gistUpdatePayload{
		Files: map[string]gistFile{
			identifier: {
				Content: base64.StdEncoding.EncodeToString(data),
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://api.github.com/gists/%s", g.gistID)
	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("github api error: %s - %s", resp.Status, string(respBody))
	}

	return nil
}

type gistResponse struct {
	Files map[string]struct {
		Content string `json:"content"`
	} `json:"files"`
}

// Pull retrieves the data from a GitHub Gist file named after the identifier.
func (g *GitHubGistStorage) Pull(identifier string) ([]byte, error) {
	if g.token == "" || g.gistID == "" {
		return nil, errors.New("github token or gist ID is missing")
	}

	url := fmt.Sprintf("https://api.github.com/gists/%s", g.gistID)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api error: %s", resp.Status)
	}

	var response gistResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	fileData, exists := response.Files[identifier]
	if !exists {
		return nil, fmt.Errorf("identifier %s not found in gist", identifier)
	}

	return base64.StdEncoding.DecodeString(fileData.Content)
}
