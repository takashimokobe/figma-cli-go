package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestRunDoctorNotLoggedIn(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("FIGMA_TOKEN", "")

	err := runDoctor(&cobra.Command{}, nil)
	if err == nil {
		t.Fatal("runDoctor() should fail when not logged in")
	}
	if !strings.Contains(err.Error(), "not logged in") {
		t.Errorf("runDoctor() error = %v, want not logged in", err)
	}
}

func TestConfigWritable(t *testing.T) {
	dir := t.TempDir()
	ok, reason := configWritable(dir)
	if !ok {
		t.Fatalf("configWritable() = false, %s", reason)
	}
}
