package cmd

import (
	"testing"
)

func TestFormatVersion(t *testing.T) {
	origVersion, origDate, origCommit := version, buildDate, gitCommit
	t.Cleanup(func() {
		version, buildDate, gitCommit = origVersion, origDate, origCommit
	})

	tests := []struct {
		name      string
		version   string
		buildDate string
		gitCommit string
		want      string
	}{
		{
			name:      "dev defaults",
			version:   "dev",
			buildDate: "unknown",
			gitCommit: "unknown",
			want:      "fig version dev (unknown) unknown",
		},
		{
			name:      "rfc3339 date is shortened",
			version:   "1.2.3",
			buildDate: "2026-09-30T15:04:05Z",
			gitCommit: "abc1234",
			want:      "fig version 1.2.3 (2026-09-30) abc1234",
		},
		{
			name:      "already-short date is left as-is",
			version:   "1.2.3",
			buildDate: "2026-09-30",
			gitCommit: "abc1234",
			want:      "fig version 1.2.3 (2026-09-30) abc1234",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version, buildDate, gitCommit = tt.version, tt.buildDate, tt.gitCommit
			if got := formatVersion(); got != tt.want {
				t.Errorf("formatVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}
