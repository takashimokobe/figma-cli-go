package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func TestIsNewerRelease(t *testing.T) {
	tests := []struct {
		latest  string
		current string
		want    bool
	}{
		{latest: "1.2.4", current: "1.2.3", want: true},
		{latest: "v1.3.0", current: "1.2.9", want: true},
		{latest: "1.2.3", current: "1.2.3", want: false},
		{latest: "1.2.2", current: "1.2.3", want: false},
		{latest: "2.0.0", current: "dev", want: false},
		{latest: "", current: "1.0.0", want: false},
	}
	for _, tt := range tests {
		if got := isNewerRelease(tt.latest, tt.current); got != tt.want {
			t.Errorf("isNewerRelease(%q, %q) = %v, want %v", tt.latest, tt.current, got, tt.want)
		}
	}
}

func TestSkipUpdateNotice(t *testing.T) {
	if !skipUpdateNotice(nil) {
		t.Error("nil command should skip")
	}
	if !skipUpdateNotice(&cobra.Command{Use: "help"}) {
		t.Error("help should skip")
	}
	if !skipUpdateNotice(&cobra.Command{Use: "completion"}) {
		t.Error("completion should skip")
	}
	if skipUpdateNotice(&cobra.Command{Use: "file"}) {
		t.Error("file should not skip")
	}
}

func TestMaybeNotifyUpdateUsesCache(t *testing.T) {
	origVersion := version
	origURL := updateCheckURL
	origForced := updateCheckForced
	origJSON := jsonOutput
	t.Cleanup(func() {
		version = origVersion
		updateCheckURL = origURL
		updateCheckForced = origForced
		jsonOutput = origJSON
	})

	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	t.Setenv("HOME", t.TempDir())

	dir := filepath.Join(cacheDir, "fig")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(updateCache{
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
		Latest:    "9.9.9",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "update-check.json"), data, 0600); err != nil {
		t.Fatal(err)
	}

	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write([]byte(`{"tag_name":"9.9.9"}`))
	}))
	defer server.Close()

	updateCheckURL = server.URL
	updateCheckForced = true
	jsonOutput = false
	version = "1.0.0"

	maybeNotifyUpdate(&cobra.Command{Use: "file"})
	if hits != 0 {
		t.Errorf("fresh cache should skip network, got %d requests", hits)
	}
}

func TestMaybeNotifyUpdateSkippedForJSON(t *testing.T) {
	origVersion := version
	origForced := updateCheckForced
	origJSON := jsonOutput
	t.Cleanup(func() {
		version = origVersion
		updateCheckForced = origForced
		jsonOutput = origJSON
	})

	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
	}))
	defer server.Close()

	updateCheckURL = server.URL
	updateCheckForced = true
	jsonOutput = true
	version = "1.0.0"

	maybeNotifyUpdate(&cobra.Command{Use: "file"})
	if hits != 0 {
		t.Errorf("--json should skip update check, got %d requests", hits)
	}
}

func TestMaybeNotifyUpdateFetchesWhenStale(t *testing.T) {
	origVersion := version
	origURL := updateCheckURL
	origForced := updateCheckForced
	origJSON := jsonOutput
	t.Cleanup(func() {
		version = origVersion
		updateCheckURL = origURL
		updateCheckForced = origForced
		jsonOutput = origJSON
	})

	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	t.Setenv("HOME", t.TempDir())

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("expected User-Agent")
		}
		_, _ = w.Write([]byte(`{"tag_name":"2.0.0"}`))
	}))
	defer server.Close()

	updateCheckURL = server.URL
	updateCheckForced = true
	jsonOutput = false
	version = "1.0.0"

	maybeNotifyUpdate(&cobra.Command{Use: "file"})

	data, err := os.ReadFile(filepath.Join(cacheDir, "fig", "update-check.json"))
	if err != nil {
		t.Fatalf("expected cache file: %v", err)
	}
	if !strings.Contains(string(data), "2.0.0") {
		t.Errorf("cache = %s, want latest 2.0.0", data)
	}
}

func TestFetchLatestReleaseFailureIsSilent(t *testing.T) {
	origVersion := version
	origURL := updateCheckURL
	origForced := updateCheckForced
	origJSON := jsonOutput
	t.Cleanup(func() {
		version = origVersion
		updateCheckURL = origURL
		updateCheckForced = origForced
		jsonOutput = origJSON
	})

	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	updateCheckURL = server.URL
	updateCheckForced = true
	jsonOutput = false
	version = "1.0.0"

	maybeNotifyUpdate(&cobra.Command{Use: "file"})
}
