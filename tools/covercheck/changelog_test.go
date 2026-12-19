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
