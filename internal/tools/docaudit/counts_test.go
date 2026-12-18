package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var countTruth = Truth{Cases: 893, P1Cases: 1412, GateSteps: 13, MultiErrorCases: 25, P1MultiErrorCases: 24}

// countFindings audits one document with the given text against countTruth and
// returns its COUNT findings.
func countFindings(text string) []Finding {
	findings, _ := audit([]Doc{{Path: "Testing.md", Text: text}}, countTruth)
	var out []Finding
	for _, f := range findings {
		if f.Class == classCount {
			out = append(out, f)
		}
	}
	return out
}

func TestCaseCountsAreCheckedAgainstTheirCorpus(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string // quotes of the findings
	}{
		{"the P2 count", "The P2 golden corpus has 893 cases.", nil},
		{"the P1 count", "The P1 golden corpus has 1,412 cases.", nil},
		{"the P1 count without separator", "The P1 corpus has 1412 cases.", nil},
		{"a wrong P1 count", "The P1 golden corpus has 1,411 cases.", []string{"1,411 cases"}},
		{"a wrong P2 count", "The P2 golden corpus has 892 cases.", []string{"892 cases"}},
		{"a count with no personality is P2's", "The golden corpus has 893 cases.", nil},
		{"the P1 count taken for the unmarked corpus", "The golden corpus has 1,412 cases.", []string{"1,412 cases"}},
		{"both counts on one line", "The P2 corpus has 893 cases and the P1 corpus has 1,412 cases.", nil},
		{"both counts, the P1 one wrong", "The P2 corpus has 893 cases and the P1 corpus has 893 cases.", []string{"893 cases"}},
		{"the P1 count first, then P2's", "The P1 corpus has 1,412 cases, the P2 corpus 893 cases.", nil},
		{"the claim names its corpus", "Regression: 893 P2 golden cases, 1,412 P1 golden cases.", nil},
		{"a claim that names the wrong corpus", "Regression: 893 P1 golden cases.", []string{"893 P1 golden cases"}},
		{"OpenSpin's goldens", "OpenSpin's goldens hold 1,412 cases.", nil},
		{"a P1 pass tally", "The P1 regression run passes 1412/1412 pass.", nil},
		{"a wrong P1 pass tally", "The P1 regression run passes 1412/1411 pass.", []string{"1412/1411 pass"}},
		{"a line that is no claim about the corpus", "The wizard has 7 cases.", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, f := range countFindings(tt.text) {
				got = append(got, f.Quote)
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("findings %q, want %q", got, tt.want)
			}
		})
	}
}

// A count on a line that names the multi-error area is a count of the area's
// cases, P2's or P1's as a corpus count is; a corpus count before the area's
// name on the line is still the corpus's.
func TestMultiErrorAreaCountsAreCheckedAgainstTheArea(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{"the P2 area count", "The P2 MULTI-ERROR area has 25 cases.", nil},
		{"the P1 area count", "The P1 MULTI-ERROR area has 24 cases.", nil},
		{"the area unmarked is P2's", "The multi-error area holds 25 cases.", nil},
		{"both area counts", "The multi-error areas hold 25 P2 cases and 24 P1 cases.", nil},
		{"a wrong P2 area count", "The P2 MULTI-ERROR area has 26 cases.", []string{"26 cases"}},
		{"a wrong P1 area count", "The P1 MULTI-ERROR area has 25 cases.", []string{"25 cases"}},
		{"the corpus count taken for the area's", "The P2 MULTI-ERROR area has 893 cases.", []string{"893 cases"}},
		{"an area pass tally", "TestMultiError on the P1 multi-error area: 24/24 pass.", nil},
		{"a wrong area pass tally", "The P2 multi-error area: 24/25 pass.", []string{"24/25 pass"}},
		{"the corpus, then the area", "The P2 golden corpus has 893 cases, beside the multi-error area's 25 cases.", nil},
		{"the area, then the corpus", "Beside the multi-error area's 25 cases, the P2 golden corpus has 893 cases.", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, f := range countFindings(tt.text) {
				got = append(got, f.Quote)
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("findings %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWrongAreaCountNamesTheArea(t *testing.T) {
	got := countFindings("The P1 MULTI-ERROR area has 25 cases.")
	if len(got) != 1 || !strings.Contains(got[0].Verdict, "P1 multi-error area has 24 cases") {
		t.Errorf("findings %+v; want one naming the P1 area count 24", got)
	}
}

// A document stating a wrong area count, audited from disk against the
// repository's own areas, gets a COUNT finding.
func TestFixtureWithAWrongAreaCount(t *testing.T) {
	out := fixtureAudit(t, "The P2 MULTI-ERROR area has 1 case.\n")
	got := findingsOf(out, classCount, "")
	if len(got) != 1 || !strings.Contains(got[0], "1 case") {
		t.Errorf("want one COUNT naming 1 case; got %q\n%s", got, out)
	}
}

func TestWrongP1CountIsReportedAgainstTheP1Corpus(t *testing.T) {
	got := countFindings("The P1 golden corpus has 1,411 cases.")
	if len(got) != 1 || !strings.Contains(got[0].Verdict, "P1 golden corpus has 1412 cases") {
		t.Errorf("findings %+v; want one naming the P1 count 1412", got)
	}
}

func TestStepCountsAreCheckedInParagraphsThatNameTheGate(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{"digits that agree", "`make release-gate` runs all 13 steps.", nil},
		{"a word that agrees", "It runs the thirteen steps of the release gate.", nil},
		{"a capitalised word that agrees", "Release-gate: Thirteen steps run.", nil},
		{"a word that disagrees", "`make release-gate` runs the ten steps.", []string{"ten steps"}},
		{"digits that disagree", "The release gate has 10 steps.", []string{"10 steps"}},
		{"a paragraph that does not name the gate", "The wizard has ten steps.", nil},
		{"the gate named in the paragraph before", "The release gate is run last.\n\nThe wizard has ten steps.", nil},
		{"the gate named on another line of the paragraph", "Run the release gate.\nIt lists the ten steps.", []string{"ten steps"}},
		{"a command block between the sentences", "Run `make release-gate`:\n\n```\nmake release-gate VERSION=1.0.0\n```\n\nIt has the ten steps.", []string{"ten steps"}},
		{"a block, then a paragraph that is another", "Run `make release-gate`:\n\n```\nmake release-gate VERSION=1.0.0\n```\n\nIt has the 13 steps.\n\nThe wizard has ten steps.", nil},
		{"two claims, one wrong", "The release gate runs 13 steps, not ten steps.", []string{"ten steps"}},
		{"a number that counts something else", "The release gate has 13 steps and writes 10 files.", nil},
		{"steps that are no count", "The release gate runs in steps.", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, f := range countFindings(tt.text) {
				got = append(got, f.Quote)
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("findings %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWrongStepCountNamesBothNumbers(t *testing.T) {
	got := countFindings("`make release-gate` runs the ten steps.")
	if len(got) != 1 {
		t.Fatalf("findings %+v, want one", got)
	}
	for _, n := range []string{"has 10 steps", "say 13"} {
		if !strings.Contains(got[0].Verdict, n) {
			t.Errorf("verdict %q lacks %q", got[0].Verdict, n)
		}
	}
	if got[0].Line != 1 || got[0].Doc != "Testing.md" {
		t.Errorf("finding at %s:%d", got[0].Doc, got[0].Line)
	}
}

// gateMakefile returns a Makefile text whose release-gate recipe has the
// labels n/total for each n in 1..labelled.
func gateMakefile(labelled, total int) string {
	var b strings.Builder
	b.WriteString("release-gate:\n\t@[ \"$(origin VERSION)\" = \"command line\" ] || exit 2\n")
	for n := 1; n <= labelled; n++ {
		fmt.Fprintf(&b, "\t@echo \"release-gate $(VERSION): %d/%d step%d\"\n\t@true\n", n, total, n)
	}
	return b.String()
}

func TestGateStepCountReadsTheLabels(t *testing.T) {
	if n, err := gateStepCount(gateMakefile(13, 13)); err != nil || n != 13 {
		t.Errorf("13 labelled steps: %d, %v", n, err)
	}
	if n, err := gateStepCount(gateMakefile(1, 1)); err != nil || n != 1 {
		t.Errorf("1 labelled step: %d, %v", n, err)
	}
	for name, text := range map[string]string{
		"no labels":                   "all:\n\ttrue\n",
		"a label with the old total":  gateMakefile(12, 13)[:strings.LastIndex(gateMakefile(12, 13), "\t@echo")] + "\t@echo \"release-gate $(VERSION): 12/10 old\"\n",
		"fewer labels than the total": gateMakefile(12, 13),
		"a skipped number":            strings.Replace(gateMakefile(3, 3), "2/3", "3/3", 1),
	} {
		if n, err := gateStepCount(text); err == nil {
			t.Errorf("%s: read %d steps, want an error", name, n)
		}
	}
}

// fixtureAudit runs the audit over one document with a Makefile of 13 labelled
// steps and returns the report.
func fixtureAudit(t *testing.T, doc string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Testing.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	makefile := filepath.Join(root, "Makefile")
	if err := os.WriteFile(makefile, []byte(gateMakefile(13, 13)), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := realConfig()
	cfg.Root = root
	cfg.Makefile = makefile
	cfg.List = func(string) ([]string, error) { return []string{"Testing.md"}, nil }
	cfg.ListFiles = cfg.List
	return mustRun(t, cfg)
}

func TestFixtureMakefileOf13StepsAgreesWithTheThirteenSteps(t *testing.T) {
	out := fixtureAudit(t, "`make release-gate` runs the thirteen steps.\n")
	if got := findingsOf(out, classCount, ""); len(got) != 0 {
		t.Errorf("findings for a document that agrees: %q\n%s", got, out)
	}
	if !strings.Contains(out, "release gate: 13 steps") {
		t.Errorf("the truth block does not state the gate's step count:\n%s", out)
	}
}

func TestFixtureMakefileOf13StepsDisagreesWithTheTenSteps(t *testing.T) {
	out := fixtureAudit(t, "`make release-gate` runs the ten steps.\n")
	got := findingsOf(out, classCount, "")
	if len(got) != 1 || !strings.Contains(got[0], "ten steps") || !strings.Contains(got[0], "10") || !strings.Contains(got[0], "13") {
		t.Errorf("want one COUNT naming ten steps, 10 and 13; got %q\n%s", got, out)
	}
}

func TestTruthBlockReportsBothCorpora(t *testing.T) {
	out := mustRun(t, realConfig())
	for _, want := range []string{"P2 golden cases (counted as TestP2", "P1 golden cases (counted as TestP1", "P1 cases (counted as TestMultiError", "release gate: "} {
		if !strings.Contains(out, want) {
			t.Errorf("the truth block lacks %q:\n%s", want, out)
		}
	}
}

func TestRealMakefileLabelsAreRead(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repo, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	n, err := gateStepCount(string(data))
	if err != nil || n < 10 {
		t.Errorf("the repository's Makefile gives %d steps, %v", n, err)
	}
}
