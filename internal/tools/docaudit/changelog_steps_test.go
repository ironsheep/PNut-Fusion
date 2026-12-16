package main

import (
	"strings"
	"testing"
)

func changelogProse(text string) []proseLine {
	var prose []proseLine
	for i, l := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		prose = append(prose, proseLine{N: i + 1, Text: l})
	}
	return prose
}

func stepFindings(doc, version, text string) []Finding {
	return checkSteps(doc, changelogProse(text), Truth{GateSteps: 14, Version: version}, &Examined{})
}

const changelogFixture = "# Changelog\n\nThe release gate runs thirteen steps.\n\n## [v0.3.0] (2026-12-20)\n\n- `make release-gate` runs thirteen steps.\n\n## [v0.2.0] (2026-12-14)\n\n- `make release-gate` runs thirteen steps.\n"

// The section the binary's version names is held to the gate's count.
func TestChangelogSectionOfTheBinaryIsJudged(t *testing.T) {
	got := stepFindings("CHANGELOG.md", "0.3.0", changelogFixture)
	if len(got) != 2 || got[0].Line != 3 || got[1].Line != 7 {
		t.Errorf("findings %v, want the pre-heading line 3 and the v0.3.0 line 7", got)
	}
}

// Another release's section, dated or not, keeps its own count.
func TestChangelogOtherSectionsKeepTheirCount(t *testing.T) {
	text := "# Changelog\n\n## [v0.3.0] (2026-12-20)\n\n- `make release-gate` runs fourteen steps.\n\n## [v0.2.0] (2026-12-14)\n\n- `make release-gate` runs thirteen steps.\n"
	if got := stepFindings("CHANGELOG.md", "0.3.0", text); len(got) != 0 {
		t.Errorf("findings %v, want none", got)
	}
}

// A version that names no section, as a local build's does, judges only the text
// before the first section.
func TestChangelogNoMatchingSectionJudgesThePreambleOnly(t *testing.T) {
	got := stepFindings("CHANGELOG.md", "0.2.0-21-g534a533d-dirty", changelogFixture)
	if len(got) != 1 || got[0].Line != 3 {
		t.Errorf("findings %v, want only line 3", got)
	}
}

// Other documents are judged whole, whatever their headings say.
func TestStepClaimsOutsideTheChangelogAreAllJudged(t *testing.T) {
	text := "## [v0.2.0] (2026-12-14)\n\n`make release-gate` runs thirteen steps.\n"
	if got := stepFindings("Testing.md", "0.3.0", text); len(got) != 1 {
		t.Errorf("findings %v, want one", got)
	}
}
