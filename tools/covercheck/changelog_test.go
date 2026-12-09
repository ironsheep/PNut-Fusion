package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// sectionScript runs tools/changelog-section.sh for version against a
// CHANGELOG.md with the given content.
func sectionScript(t *testing.T, version, changelog string) (int, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(path, []byte(changelog), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", filepath.Join(repoRoot(t), "tools", "changelog-section.sh"), version)
	cmd.Env = append(os.Environ(), "CHANGELOG_MD="+path)
	return exitCode(t, cmd)
}

// With no coverage-check record, as on the release runner, tools/coverage-row.sh
// takes the figures from the committed report's history.
func TestCoverageRowFromReportHistory(t *testing.T) {
	const history = "{\n \"releases\": [\n  {\"version\":\"0.1.0\",\"coverage\":\"92.6\",\"needsTest\":333}\n ]\n}\n"
	run := func(t *testing.T, version, row string) (int, string) {
		t.Helper()
		dir := t.TempDir()
		for name, text := range map[string]string{
			"Coverage.md":  "| Version | Coverage | Needs-test |\n|---|---|---|\n" + row + "\n",
			"history.json": history,
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command("sh", filepath.Join(repoRoot(t), "tools", "coverage-row.sh"), version)
		cmd.Env = append(os.Environ(),
			"COVERAGE_MD="+filepath.Join(dir, "Coverage.md"),
			"COVERAGE_STATS="+filepath.Join(dir, "no-such-stats.txt"),
			"COVERAGE_HISTORY="+filepath.Join(dir, "history.json"))
		return exitCode(t, cmd)
	}
	if code, out := run(t, "0.1.0", "| 0.1.0 | 92.6% | 333 |"); code != 0 {
		t.Errorf("a row equal to the history: exit %d: %s", code, out)
	}
	if code, out := run(t, "0.1.0", "| 0.1.0 | 92.5% | 333 |"); code != 1 || !strings.Contains(out, "latest run measured 92.6%") {
		t.Errorf("a row that differs from the history: exit %d: %s", code, out)
	}
	if code, out := run(t, "0.2.0", "| 0.2.0 | 92.6% | 333 |"); code != 2 || !strings.Contains(out, "no coverage and needs-test figures for 0.2.0") {
		t.Errorf("a version the history lacks: exit %d: %s", code, out)
	}
}

func TestChangelogSectionScript(t *testing.T) {
	const log = "# Changelog\n\n" +
		"## [0.1.10] - 2026-12-09\n\nThe tenth patch.\n\n" +
		"## [0.1.1] - 2026-12-06\n\nThe first patch.\n\n\n\nStill the first patch.\n\n" +
		"## [v0.1.0] (2026-12-05)\n\nThe first release.\n\n" +
		"[v0.1.0]: https://example.invalid/releases/tag/v0.1.0\n\n" +
		"## v0.0.8 (2026-10-01)\n\nThe prefix-only heading form.\n\n" +
		"## [0.0.9] - 2026-11-01\n\n"
	tests := []struct {
		name    string
		version string
		log     string
		want    int
		out     string
		notOut  string
	}{
		{"the section is printed", "0.1.0", log, 0, "The first release.", "first patch"},
		{"a leading v is ignored", "v0.1.0", log, 0, "The first release.", ""},
		{"a link definition is left out", "0.1.0", log, 0, "The first release.", "example.invalid"},
		{"a heading without brackets is found", "0.0.8", log, 0, "prefix-only heading form", ""},
		{"0.1.1 is not 0.1.10", "0.1.1", log, 0, "The first patch.", "tenth"},
		{"runs of blank lines are squeezed", "0.1.1", log, 0, "The first patch.\n\nStill the first patch.", ""},
		{"a version with no section", "9.9.9", log, 1, "no section", ""},
		{"a version that is only a prefix of a heading", "0.1", log, 1, "no section", ""},
		{"a section with no text", "0.0.9", log, 1, "no section", ""},
		{"an empty changelog", "0.1.0", "", 1, "no section", ""},
		{"no version", "", log, 2, "usage", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out := sectionScript(t, tt.version, tt.log)
			if code != tt.want {
				t.Fatalf("exit %d, want %d: %s", code, tt.want, out)
			}
			if !strings.Contains(out, tt.out) {
				t.Errorf("output lacks %q: %s", tt.out, out)
			}
			if tt.notOut != "" && strings.Contains(out, tt.notOut) {
				t.Errorf("output holds %q: %s", tt.notOut, out)
			}
		})
	}
}

// corpusLevel is the PNut-TS version the golden corpus was made at, as
// testdata/p2/REFERENCE states it ("pnut-ts 1.55.13").
func corpusLevel(t *testing.T, stamp string) string {
	t.Helper()
	fields := strings.Fields(stamp)
	if len(fields) != 2 || fields[0] != "pnut-ts" {
		t.Fatalf("REFERENCE is %q, want %q", stamp, "pnut-ts <version>")
	}
	return fields[1]
}

// namesLevel reports whether section says the corpus is at level, as a whole
// word: 1.55.1 is not named by 1.55.13.
func namesLevel(section, level string) bool {
	for _, word := range strings.FieldsFunc(section, func(r rune) bool {
		return r != '.' && (r < '0' || r > '9')
	}) {
		if strings.Trim(word, ".") == level {
			return true
		}
	}
	return false
}

func TestNamesLevel(t *testing.T) {
	section := "It matches PNut-TS 1.55.13.\n"
	if !namesLevel(section, "1.55.13") {
		t.Error("the level in the text is not found")
	}
	// 1.55.12 is a prior release, kept here as a version that must not match
	// the level named in the section; the shorter strings are prefixes of it.
	for _, wrong := range []string{"1.55.12", "1.55.1", "1.55"} {
		if namesLevel(section, wrong) {
			t.Errorf("%s is found in text that does not name it", wrong)
		}
	}
}

// TestChangelogNamesTheCorpusLevel keeps the changelog's statement of what the
// release matches equal to the corpus's own stamp, so a corpus moved to a new
// PNut-TS level cannot ship under a changelog that still names the old one.
func TestChangelogNamesTheCorpusLevel(t *testing.T) {
	root := repoRoot(t)
	stamp, err := os.ReadFile(filepath.Join(root, "testdata", "p2", "REFERENCE"))
	if err != nil {
		t.Fatal(err)
	}
	level := corpusLevel(t, string(stamp))
	log, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	// The newest release is the first "## [vX.Y.Z] (date)" heading.
	var version string
	for _, line := range strings.Split(string(log), "\n") {
		if rest, ok := strings.CutPrefix(line, "## [v"); ok {
			version, _, _ = strings.Cut(rest, "]")
			break
		}
	}
	if version == "" {
		t.Fatal("CHANGELOG.md has no release heading")
	}
	cmd := exec.Command("sh", filepath.Join(root, "tools", "changelog-section.sh"), version)
	cmd.Dir = root
	code, section := exitCode(t, cmd)
	if code != 0 {
		t.Fatalf("CHANGELOG.md has no %s section: %s", version, section)
	}
	if !namesLevel(section, level) {
		t.Errorf("the %s section of CHANGELOG.md does not name the corpus level %s that testdata/p2/REFERENCE states:\n%s", version, level, section)
	}
	if !strings.Contains(section, "It matches PNut-TS "+level) {
		t.Errorf("the %s section does not say it matches PNut-TS %s:\n%s", version, level, section)
	}
	if !strings.Contains(section, "PNut v55") {
		t.Errorf("the %s section does not name the PNut runtime level (v55):\n%s", version, section)
	}
	if !strings.Contains(section, "ERRATA.md") {
		t.Errorf("the %s section does not link ERRATA.md:\n%s", version, section)
	}
}

// TestAWrongCorpusLevelIsCaught is the negative leg: a stamp that differs
// from what the changelog names must not satisfy the check above.
func TestAWrongCorpusLevelIsCaught(t *testing.T) {
	section := "It matches PNut-TS 1.55.13.\n"
	if level := corpusLevel(t, "pnut-ts 1.55.14\n"); namesLevel(section, level) {
		t.Errorf("a changelog naming 1.55.13 satisfies a corpus stamped %s", level)
	}
}
