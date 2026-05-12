package generator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Platform string

const (
	GitHub Platform = "github"
	GitLab Platform = "gitlab"
)

type UploadResult struct {
	Success bool
	URL     string
	Message string
}

func UploadPublicKey(platform Platform, token string, publicKey []byte, title string) (*UploadResult, error) {
	switch platform {
	case GitHub:
		return uploadGitHubKey(token, publicKey, title)
	case GitLab:
		return uploadGitLabKey(token, publicKey, title)
	default:
		return nil, fmt.Errorf("unsupported platform: %s", platform)
	}
}

func uploadGitHubKey(token string, publicKey []byte, title string) (*UploadResult, error) {
	body := map[string]string{
		"title":     title,
		"key":       strings.TrimSpace(string(publicKey)),
		"read_only": "false",
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "https://api.github.com/user/keys", bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var response map[string]interface{}
		json.Unmarshal(respBody, &response)
		if id, ok := response["id"].(float64); ok {
			return &UploadResult{
				Success: true,
				URL:     fmt.Sprintf("https://github.com/settings/keys/%d", int(id)),
				Message: "Key uploaded to GitHub successfully",
			}, nil
		}
		return &UploadResult{
			Success: true,
			Message: "Key uploaded to GitHub successfully",
		}, nil
	}

	return &UploadResult{
		Success: false,
		Message: string(respBody),
	}, fmt.Errorf("GitHub API error: %s", resp.Status)
}

func uploadGitLabKey(token string, publicKey []byte, title string) (*UploadResult, error) {
	body := map[string]interface{}{
		"title": title,
		"key":   strings.TrimSpace(string(publicKey)),
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "https://gitlab.com/api/v4/keys", bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("PRIVATE-TOKEN", token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return &UploadResult{
			Success: true,
			Message: "Key uploaded to GitLab successfully",
		}, nil
	}

	return &UploadResult{
		Success: false,
		Message: string(respBody),
	}, fmt.Errorf("GitLab API error: %s", resp.Status)
}

func ReadTokenFromEnv() (string, error) {
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		return token, nil
	}
	if token := os.Getenv("GITLAB_TOKEN"); token != "" {
		return token, nil
	}
	return "", fmt.Errorf("no API token found in environment (set GITHUB_TOKEN or GITLAB_TOKEN)")
}