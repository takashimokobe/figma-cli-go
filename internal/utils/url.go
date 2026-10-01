package utils

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/takashimokobe/figma-cli-go/internal/config"
)

// ExtractFileKey extracts the file key from a Figma URL, alias, or returns the input if it's already a key
// Supports formats:
// - @alias (e.g., @mydesign)
// - Alias name without @ (checks aliases)
// - https://www.figma.com/file/<key>/...
// - https://www.figma.com/design/<key>/...
// - https://figma.com/file/<key>/...
// - https://figma.com/design/<key>/...
// - Just the key itself
func ExtractFileKey(input string) string {
	// Check for @alias syntax first
	if strings.HasPrefix(input, "@") {
		aliasName := strings.TrimPrefix(input, "@")
		if aliasURL, exists := config.GetAlias(aliasName); exists {
			input = aliasURL
		} else {
			// Return the alias name without @ so error messages make sense
			return aliasName
		}
	} else if aliasURL, exists := config.GetAlias(input); exists {
		// Also check if input itself is an alias name (without @)
		input = aliasURL
	}

	// If it doesn't look like a URL, return as-is
	if !strings.HasPrefix(input, "http://") && !strings.HasPrefix(input, "https://") {
		return input
	}

	// Parse the URL
	parsedURL, err := url.Parse(input)
	if err != nil {
		return input
	}

	// Extract file key from path
	// Path format: /file/<key>/... or /design/<key>/...
	path := parsedURL.Path

	// Match patterns like /file/<key> or /design/<key>
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`^/(?:file|design)/([^/]+)`),
		regexp.MustCompile(`/(?:file|design)/([^/]+)`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindStringSubmatch(path)
		if len(matches) > 1 {
			return matches[1]
		}
	}

	// If no pattern matched, return original input
	return input
}

// ExtractNodeID returns the node id from a Figma URL query or fragment.
// Copy-link URLs use ?node-id=1-23; the API expects 1:23.
func ExtractNodeID(input string) string {
	if strings.HasPrefix(input, "@") {
		aliasName := strings.TrimPrefix(input, "@")
		if aliasURL, exists := config.GetAlias(aliasName); exists {
			input = aliasURL
		} else {
			return ""
		}
	} else if aliasURL, exists := config.GetAlias(input); exists {
		input = aliasURL
	}

	if !strings.HasPrefix(input, "http://") && !strings.HasPrefix(input, "https://") {
		return ""
	}

	parsedURL, err := url.Parse(input)
	if err != nil {
		return ""
	}

	if raw := parsedURL.Query().Get("node-id"); raw != "" {
		return normalizeNodeID(raw)
	}

	if frag := parsedURL.Fragment; frag != "" {
		if strings.HasPrefix(frag, "node-id=") {
			return normalizeNodeID(strings.TrimPrefix(frag, "node-id="))
		}
		if vals, err := url.ParseQuery(frag); err == nil {
			if raw := vals.Get("node-id"); raw != "" {
				return normalizeNodeID(raw)
			}
		}
	}

	return ""
}

func normalizeNodeID(id string) string {
	return strings.ReplaceAll(strings.TrimSpace(id), "-", ":")
}
