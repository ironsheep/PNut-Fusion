package regression_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p2/regression"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

func TestPreReport(t *testing.T) {
	lines := []source.Line{
		{Text: "' #define A 1", Num: 1},
		{Text: "x = Ã©", Num: 12},
		{Text: "", Num: 13},
	}
	// The date is month, day, year, each in two digits, whatever the zone.
	run := time.Date(2026, time.March, 4, 23, 59, 0, 0, time.UTC)
	want := "' Report for regression testing\n" +
		"' Run: 03/04/2026\n" +
		"#\n" +
		"' ---------------------------------------\n" +
		"[000] 1: ' #define A 1\n" +
		"[001] 12: x = Ã©\n" +
		"[002] 13: \n" +
		"' ---------------------------------------\n"
	if got := string(regression.PreReport(lines, run)); got != want {
		t.Errorf("PreReport =\n%q\nwant\n%q", got, want)
	}
}

func TestPreReportIndexGrowsPastThreeDigits(t *testing.T) {
	lines := make([]source.Line, 1002)
	for i := range lines {
		lines[i] = source.Line{Text: "x", Num: i + 1}
	}
	got := string(regression.PreReport(lines, time.Time{}))
	for _, want := range []string{"\n[999] 1000: x\n", "\n[1000] 1001: x\n", "\n[1001] 1002: x\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("report lacks %q", want)
		}
	}
}

func TestIntermediate(t *testing.T) {
	lines := []source.Line{{Text: "a"}, {Text: ""}, {Text: "b  "}}
	if got, want := string(regression.Intermediate(lines)), "a\n\nb  \n"; got != want {
		t.Errorf("Intermediate = %q, want %q", got, want)
	}
	if got := regression.Intermediate(nil); len(got) != 0 {
		t.Errorf("Intermediate of no lines = %q", got)
	}
}

func TestReportNames(t *testing.T) {
	for _, tc := range []struct{ dir, base, pre, inter string }{
		{".", "top.spin2", "top.pre", "top__pre.spin2"},
		{"sub", "top.spin2", "sub/top.pre", "sub/top__pre.spin2"},
		{"/abs/dir", "a.b.spin2", "/abs/dir/a.b.pre", "/abs/dir/a.b__pre.spin2"},
		// Only the lower-case extension is taken off, so an upper-case
		// source keeps it and gets ".pre" after it.
		{".", "FOO.SPIN2", "FOO.SPIN2.pre", "FOO.SPIN2__pre.spin2"},
		{"./x/../y", "n.spin2", "y/n.pre", "y/n__pre.spin2"},
	} {
		if got := regression.PreName(tc.dir, tc.base); got != tc.pre {
			t.Errorf("PreName(%q, %q) = %q, want %q", tc.dir, tc.base, got, tc.pre)
		}
		if got := regression.IntermediateName(tc.dir, tc.base); got != tc.inter {
			t.Errorf("IntermediateName(%q, %q) = %q, want %q", tc.dir, tc.base, got, tc.inter)
		}
	}
}
