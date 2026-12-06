package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot is the repository root: this package is two levels below it.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// exitCode runs cmd and returns its exit status; a command that cannot start
// fails the test.
func exitCode(t *testing.T, cmd *exec.Cmd) (int, string) {
	t.Helper()
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0, string(out)
	case errors.As(err, &exit):
		return exit.ExitCode(), string(out)
	}
	t.Fatalf("%v: %v", cmd.Args, err)
	return -1, ""
}

// rowScript runs tools/coverage-row.sh for version against a Coverage.md with
// the given content (nothing when md is nil) and a coverage-check record.
func rowScript(t *testing.T, version string, md *string, stats string) (int, string) {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("sh", filepath.Join(repoRoot(t), "tools", "coverage-row.sh"), version)
	cmd.Env = append(os.Environ(), "COVERAGE_MD="+filepath.Join(dir, "Coverage.md"), "COVERAGE_STATS="+filepath.Join(dir, "stats.txt"))
	if md != nil {
		if err := os.WriteFile(filepath.Join(dir, "Coverage.md"), []byte(*md), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if stats != "" {
		if err := os.WriteFile(filepath.Join(dir, "stats.txt"), []byte(stats), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return exitCode(t, cmd)
}

func TestCoverageRowScript(t *testing.T) {
	const stats = "coverage: 92.6\nneeds-test: 333\ndefensive: 34\nhost-failure: 16\n"
	table := func(rows ...string) *string {
		s := "# Coverage\n\n| Version | Coverage | Needs-test |\n|---|---|---|\n" + strings.Join(rows, "\n") + "\n"
		return &s
	}
	tests := []struct {
		name    string
		version string
		md      *string
		stats   string
		want    int
		stderr  string
	}{
		{"the row matches", "0.1.0", table("| 0.1.0 | 92.6% | 333 |"), stats, 0, ""},
		{"the row matches beside the previous release", "0.1.0", table("| `v0.1.0` | 92.6% (was 91.0%) | 333 (was 340) | [detail](x) |", "| 0.0.9 | 1.0% | 1 |"), stats, 0, ""},
		{"no row for the version", "0.1.0", table("| 0.0.9 | 92.6% | 333 |"), stats, 1, "no row for 0.1.0"},
		{"no Coverage.md", "0.1.0", nil, stats, 1, "does not exist"},
		{"the coverage differs in the first decimal", "0.1.0", table("| 0.1.0 | 92.7% | 333 |"), stats, 1, "92.7% for 0.1.0; the latest run measured 92.6%"},
		{"the needs-test count differs", "0.1.0", table("| 0.1.0 | 92.6% | 332 |"), stats, 1, "needs-test 332"},
		{"a coverage figure with a second decimal", "0.1.0", table("| 0.1.0 | 92.65% | 333 |"), stats, 1, "is not"},
		{"another version's row is not taken for this one", "0.1.1", table("| 0.1.0 | 92.6% | 333 |"), stats, 1, "no row for 0.1.1"},
		{"no coverage-check record", "0.1.0", table("| 0.1.0 | 92.6% | 333 |"), "", 2, "no record"},
		{"no version", "", table("| 0.1.0 | 92.6% | 333 |"), stats, 2, "usage"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out := rowScript(t, tt.version, tt.md, tt.stats)
			if code != tt.want {
				t.Fatalf("exit %d, want %d: %s", code, tt.want, out)
			}
			if !strings.Contains(out, tt.stderr) {
				t.Errorf("output lacks %q: %s", tt.stderr, out)
			}
		})
	}
}

// TestReportFilesAreNotIgnored runs git check-ignore with the repository's own
// .gitignore: the report is committed, and the profiles and root-level
// coverage outputs are not.
func TestReportFilesAreNotIgnored(t *testing.T) {
	root := repoRoot(t)
	ignored := func(path string) bool {
		t.Helper()
		code, out := exitCode(t, exec.Command("git", "-C", root, "check-ignore", "-q", "--no-index", "--", path))
		if code > 1 {
			t.Fatalf("git check-ignore %s: exit %d: %s", path, code, out)
		}
		return code == 0
	}
	for _, p := range []string{
		"docs/coverage/index.html",
		"docs/coverage/history.json",
		"docs/coverage/0.1.0/coverage.html",
		"docs/coverage/0.1.0/gaps.html",
		"docs/coverage/0.1.0/coverage.out",
	} {
		if ignored(p) {
			t.Errorf("%s is ignored; the committed report would lose it", p)
		}
	}
	for _, p := range []string{"coverage.html", "coverage.txt", "coverage.xml", "coverage.out"} {
		if !ignored(p) {
			t.Errorf("%s at the root is not ignored", p)
		}
	}
}
