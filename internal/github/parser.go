package github

import (
	"fmt"
	"net/url"
	"strings"
)

// ParseTarget accepts either a GitHub username (e.g., "torvalds")
// or a direct Star List URL (e.g., "https://github.com").
func ParseTarget(raw string) (TargetInput, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return TargetInput{}, fmt.Errorf("target username or URL cannot be empty")
	}

	// Check if input looks like a URL
	if strings.HasPrefix(cleaned, "http://") || strings.HasPrefix(cleaned, "https://") || strings.Contains(cleaned, "https://github.com") {
		if !strings.HasPrefix(cleaned, "http") {
			cleaned = "https://" + cleaned
		}
		u, err := url.Parse(cleaned)
		if err != nil {
			return TargetInput{}, fmt.Errorf("invalid URL: %w", err)
		}

		// Expected path format: /stars/<username>/lists/<slug>
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) >= 4 && parts[0] == "stars" && parts[2] == "lists" {
			return TargetInput{
				Username: parts[1],
				ListSlug: parts[3],
			}, nil
		}
		return TargetInput{}, fmt.Errorf("invalid Star List URL format; expected https://github.com<user>/lists/<list-name>")
	}

	// Otherwise treat as a plain GitHub username (strip leading @ if user typed @username)
	username := strings.TrimPrefix(cleaned, "@")
	if strings.Contains(username, "/") {
		return TargetInput{}, fmt.Errorf("invalid username %q", raw)
	}

	return TargetInput{Username: username}, nil
}
