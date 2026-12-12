package main

import (
	"os/exec"
	"strings"
	"testing"
)

// `go generate ./...` reads test files, so a fixture with a //go:generate line at the start of a line is a directive
// to it. Two were, and the command failed after writing the website (ROADMAP 341). It must list the website's
// directive alone, and succeed.
func TestGoGenerateRunsOnlyTheWebsiteDirective(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	cmd := exec.Command("go", "generate", "-n", "./...")
	cmd.Dir = "../.."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go generate -n ./...: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], "sitegen") {
		t.Fatalf("want the sitegen directive alone, got:\n%s", out)
	}
}
