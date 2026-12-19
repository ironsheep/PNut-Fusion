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

// tools/coverage-row.sh finds a release in the report as the report writes it,
// and holds its figures to the record of a run where there is one.
func TestCoverageRowScript(t *testing.T) {
	f := newFixture(t)
	if code, _, errw := f.run("-report", "docs/coverage", "-version", "0.5.0"); code != 0 {
		t.Fatalf("report: exit %d: %s", code, errw)
	}
	const record = "dist/coverage/stats.txt"
	stats := f.read(record)
	for _, tt := range []struct {
		name     string
		version  string
		from, to string // an edit of the record of the run
		want     int
		output   string
	}{
		{"the run's figures", "0.5.0", "", "", 0, "holds 0.5.0: coverage 66.7%, needs-test 1"},
		{"a leading v", "v0.5.0", "", "", 0, "holds 0.5.0"},
		{"other coverage", "0.5.0", "coverage: 66.7", "coverage: 66.8", 1, "coverage 66.7 for 0.5.0; the latest run measured 66.8"},
		{"another needs-test count", "0.5.0", "needs-test: 1", "needs-test: 2", 1, "needs-test 1 for 0.5.0; the latest run measured 2"},
		{"other names", "0.5.0", "names: 3 of", "names: 4 of", 1, "says names 3 of"},
		{"other forms", "0.5.0", "forms: 0 of", "forms: 1 of", 1, "says forms 0 of"},
		{"a release the report does not have", "0.5.1", "", "", 1, "no figures for 0.5.1"},
		{"the start of a version", "0.5", "", "", 1, "no figures for 0.5"},
		{"no version", "", "", "", 2, "usage"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(stats, tt.from) {
				t.Fatalf("the record does not hold %q:\n%s", tt.from, stats)
			}
			f.write(record, strings.Replace(stats, tt.from, tt.to, 1))
			if code, out := f.row(tt.version); code != tt.want || !strings.Contains(out, tt.output) {
				t.Errorf("exit %d, want %d with %q: %s", code, tt.want, tt.output, out)
			}
		})
	}
	// The release workflow runs no coverage.
	if err := os.Remove(filepath.Join(f.root, filepath.FromSlash(record))); err != nil {
		t.Fatal(err)
	}
	if code, out := f.row("0.5.0"); code != 0 {
		t.Errorf("no record of a run: exit %d: %s", code, out)
	}
	if err := os.Remove(filepath.Join(f.root, "docs/coverage/0.5.0/README.md")); err != nil {
		t.Fatal(err)
	}
	if code, out := f.row("0.5.0"); code != 1 || !strings.Contains(out, "has no README.md") {
		t.Errorf("a release whose folder is gone: exit %d: %s", code, out)
	}
	if err := os.RemoveAll(filepath.Join(f.root, "docs")); err != nil {
		t.Fatal(err)
	}
	if code, out := f.row("0.5.0"); code != 2 || !strings.Contains(out, "there is no report") {
		t.Errorf("no report: exit %d: %s", code, out)
	}
}

// row runs tools/coverage-row.sh in the fixture's folder.
func (f *fixture) row(version string) (int, string) {
	f.t.Helper()
	cmd := exec.Command("sh", filepath.Join(repoRoot(f.t), "tools", "coverage-row.sh"), version)
	cmd.Dir = f.root
	return exitCode(f.t, cmd)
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
		"docs/coverage/README.md",
		"docs/coverage/history.json",
		"docs/coverage/0.1.0/README.md",
		"docs/coverage/0.1.0/gaps.md",
		"docs/coverage/0.1.0/language.tsv",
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
