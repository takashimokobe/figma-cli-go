package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/takashimokobe/figma-cli-go/internal/config"
	"github.com/takashimokobe/figma-cli-go/internal/utils"

	"github.com/spf13/cobra"
)

const updateCacheTTL = 24 * time.Hour

var (
	updateCheckURL    = "https://api.github.com/repos/takashimokobe/figma-cli-go/releases/latest"
	updateCheckForced bool
)

type updateCache struct {
	CheckedAt string `json:"checked_at"`
	Latest    string `json:"latest"`
}

func maybeNotifyUpdate(cmd *cobra.Command) {
	if jsonOutput {
		return
	}
	if !updateCheckForced && !utils.IsStderrTerminal() {
		return
	}
	if version == "" || version == "dev" {
		return
	}
	if skipUpdateNotice(cmd) {
		return
	}

	latest, ok := latestRelease()
	if !ok || !isNewerRelease(latest, version) {
		return
	}
	utils.Info(fmt.Sprintf("A newer version is available: %s (you have %s)", latest, version))
}

func skipUpdateNotice(cmd *cobra.Command) bool {
	if cmd == nil {
		return true
	}
	if cmd.Name() == "help" || cmd.Name() == "completion" {
		return true
	}
	if cmd.Flags() != nil && cmd.Flags().Changed("help") {
		return true
	}
	return false
}

func latestRelease() (string, bool) {
	cachePath, cache, fresh := readUpdateCache()
	if fresh && cache.Latest != "" {
		return cache.Latest, true
	}

	tag, err := fetchLatestRelease()
	if err != nil || tag == "" {
		return "", false
	}
	writeUpdateCache(cachePath, tag)
	return tag, true
}

func fetchLatestRelease() (string, error) {
	req, err := http.NewRequest(http.MethodGet, updateCheckURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "fig/"+version)
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}

	var payload struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}
	return strings.TrimPrefix(strings.TrimSpace(payload.TagName), "v"), nil
}

func updateCachePath() (string, error) {
	dir, err := config.CacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "update-check.json"), nil
}

func readUpdateCache() (string, updateCache, bool) {
	path, err := updateCachePath()
	if err != nil {
		return "", updateCache{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return path, updateCache{}, false
	}
	var cache updateCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return path, updateCache{}, false
	}
	checked, err := time.Parse(time.RFC3339, cache.CheckedAt)
	if err != nil {
		return path, cache, false
	}
	if time.Since(checked) < updateCacheTTL {
		return path, cache, true
	}
	return path, cache, false
}

func writeUpdateCache(path, latest string) {
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return
	}
	data, err := json.Marshal(updateCache{
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
		Latest:    latest,
	})
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0600)
}

func isNewerRelease(latest, current string) bool {
	latest = strings.TrimPrefix(latest, "v")
	current = strings.TrimPrefix(current, "v")
	if latest == "" || current == "" || current == "dev" {
		return false
	}
	if latest == current {
		return false
	}
	return compareSemver(latest, current) > 0
}

func compareSemver(a, b string) int {
	as := parseSemver(a)
	bs := parseSemver(b)
	for i := 0; i < 3; i++ {
		if as[i] > bs[i] {
			return 1
		}
		if as[i] < bs[i] {
			return -1
		}
	}
	return 0
}

func parseSemver(v string) [3]int {
	v = strings.SplitN(v, "-", 2)[0]
	v = strings.SplitN(v, "+", 2)[0]
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}
