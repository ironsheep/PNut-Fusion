package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

const (
	repoRoot    = "../../.."
	researchRel = "testdata/p1/spinc-research"
)

// TestCommittedBaselineIsWhatTheToolGenerates regenerates the baseline from
// the committed research and the corpus and requires it to be the committed
// file.
func TestCommittedBaselineIsWhatTheToolGenerates(t *testing.T) {
	research := filepath.Join(repoRoot, filepath.FromSlash(researchRel))
	corpus := filepath.Join(repoRoot, "testdata", "p1")
	b, err := generate(research, corpus)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(corpus, "spinc-classes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got := b.text(); got != string(want) {
		t.Errorf("testdata/p1/spinc-classes.txt is not what the tool generates; run: go run ./internal/tools/p1spinc -out testdata/p1/spinc-classes.txt")
	}
}

func TestKindOf(t *testing.T) {
	for _, tc := range []struct {
		outcome   string
		os, spinc int
		want      spinc.Kind
		bad       bool
	}{
		{identical, 10, 10, "", false},
		{bothFail, 0, 0, "", false},
		{sameSizeDiffers, 10, 10, spinc.ImageSameSize, false},
		{sizeDiffers, 10, 18, spinc.SpincLarger, false},
		{sizeDiffers, 18, 10, spinc.SpincSmaller, false},
		{sizeDiffers, 10, 10, "", true},
		{spincFails, 0, 0, spinc.SpincRejects, false},
		{osFails, 0, 0, spinc.OpenSpinRejects, false},
		{"mystery", 0, 0, "", true},
	} {
		got, err := kindOf(tc.outcome, tc.os, tc.spinc)
		if (err != nil) != tc.bad || got != tc.want {
			t.Errorf("%s %d %d: got %q, %v; want %q, error %v", tc.outcome, tc.os, tc.spinc, got, err, tc.want, tc.bad)
		}
	}
}

func TestLegReview(t *testing.T) {
	def := legResult{kind: spinc.ImageSameSize, classes: []string{"LABEL"}}
	for _, tc := range []struct {
		name    string
		review  legReview
		outcome string
		def     legResult
		want    legResult
		wantErr string
	}{
		{"agrees and is not reviewed", legReview{}, identical, legResult{}, legResult{}, ""},
		{"both reject", legReview{}, bothFail, legResult{}, legResult{}, ""},
		{"reviewed but agrees", as("PI"), identical, legResult{}, legResult{}, "reviewed as [PI] but recorded as identical"},
		{"carried but agrees", carry, identical, def, legResult{}, "recorded as identical"},
		{"differs and is not reviewed", legReview{}, sameSizeDiffers, legResult{}, legResult{}, "not reviewed"},
		{"a same-size difference", as("PI"), sameSizeDiffers, legResult{}, legResult{kind: spinc.ImageSameSize, classes: []string{"PI"}}, ""},
		{"a rejection", as("REJ-BOM"), spincFails, legResult{}, legResult{kind: spinc.SpincRejects, classes: []string{"REJ-BOM"}}, ""},
		{"a size difference with no order", as("U-STUB"), sizeDiffers, legResult{}, legResult{}, "not different"},
		{"spinc larger", more("U-STUB"), sizeDiffers, legResult{}, legResult{kind: spinc.SpincLarger, classes: []string{"U-STUB"}}, ""},
		{"spinc smaller", less("U-SPINC-MORE"), sizeDiffers, legResult{}, legResult{kind: spinc.SpincSmaller, classes: []string{"U-SPINC-MORE"}}, ""},
		{"carried", carry, sameSizeDiffers, def, legResult{kind: spinc.ImageSameSize, classes: []string{"LABEL"}}, ""},
		{"carried from a default that agrees", carry, sameSizeDiffers, legResult{}, legResult{}, "default leg that agrees"},
		{"carried with a size difference after a same-size one", carry, sizeDiffers, def, legResult{}, "not different"},
	} {
		got, err := tc.review.leg(tc.outcome, tc.def)
		switch {
		case tc.wantErr != "":
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("%s: error %v, want one holding %q", tc.name, err, tc.wantErr)
			}
		case err != nil || got.kind != tc.want.kind || strings.Join(got.classes, ",") != strings.Join(tc.want.classes, ","):
			t.Errorf("%s: got %+v, %v; want %+v", tc.name, got, err, tc.want)
		}
	}
}

func TestGroupResultCheck(t *testing.T) {
	ok := groupResult{rep: "a/Top.spin", def: legResult{kind: spinc.SpincRejects, classes: []string{"REJ-ATAT"}}}
	if err := ok.check(); err != nil {
		t.Errorf("a consistent group: %v", err)
	}
	for _, tc := range []struct {
		name string
		g    groupResult
		want string
	}{
		{"a class that cannot show the kind", groupResult{rep: "a", def: legResult{kind: spinc.SpincRejects, classes: []string{"PI"}}}, "class PI does not admit it"},
		{"no class", groupResult{rep: "a", unused: legResult{kind: spinc.SpincLarger}}, "has no class"},
		{"a class that is not one", groupResult{rep: "a", def: legResult{kind: spinc.ImageSameSize, classes: []string{"?BITINC"}}}, "?BITINC is not a class"},
		{"classes on a leg that agrees", groupResult{rep: "a", def: legResult{classes: []string{"PI"}}}, "agrees but has classes"},
	} {
		if err := tc.g.check(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want one holding %q", tc.name, err, tc.want)
		}
	}
}

// fixture writes a research folder and a corpus folder small enough to read,
// and returns them.
//
// The research holds five cases: Pkg/Pi.spin, in the first run, a PI case
// whose unused leg differs too; Pkg/Rej.spin, in the first run, which spinc
// rejects; Lib/Label.spin, outside the first run, reviewed as LABEL;
// Gone/Demo.SPIN, which the command line refuses; and the Sensirion Demo top
// every research holds, which the fixture's corpus lacks.
func fixture(t *testing.T, mutate func(files map[string]string)) (research, corpus string) {
	t.Helper()
	files := map[string]string{
		"research/corpus/s11-result.json": `{"kept": [["Pkg/Pi.spin", ["Pkg/Pi.spin", "Copy/Pi.spin"]], ["Pkg/Rej.spin", ["Pkg/Rej.spin"]],
			["Lib/Label.spin", ["Lib/Label.spin"]], ["Gone/Demo.SPIN", ["Gone/Demo.SPIN"]]]}`,
		"research/corpus/s14-not-run.json": `["Lib/Label.spin", "Gone/Demo.SPIN"]`,
		"research/corpus/s15-result.json": `[["Lib/Label.spin", "B", {"d": "same-size-differs", "u": "same-size-differs"}],
			["Gone/Demo.SPIN", "B", {"d": "identical", "u": "identical"}],
			["Sensirion Demo/SensirionDemo.spin", "B", {"d": "identical", "u": "identical"}]]`,
		"research/spinc/results.txt": "1|same-size-differs|same-size-differs|3|3|100|100|90|90|./Copy/Pi.spin\n" +
			"2|spinc-fails|spinc-fails|0|0|50|0|50|0|./Pkg/Rej.spin\n" +
			"3|same-size-differs|same-size-differs|3|3|100|100|90|90|./Pkg/Pi.spin\n",
		"research/spinc/classes/PI.txt":       "3|./Pkg/Pi.spin\n1|./Copy/Pi.spin\n",
		"research/spinc/classes/REJ-ATAT.txt": "2|./Pkg/Rej.spin\n",

		"corpus/PROGRAMS/MANIFEST": "case Lib_Label\n\tfile Label.spin\n\trun Label.spin quiet\n\trun Label.spin quiet unused\n" +
			"case Pkg\n\tfile Pi.spin\n\tfile Rej.spin\n" +
			"\trun Pi.spin quiet\n\trun Pi.spin quiet unused\n\trun Pi.spin unused listing\n" +
			"\trun Rej.spin quiet\n\trun Rej.spin quiet unused\n",
		"corpus/PROGRAMS/Pkg/Pi.spin":          "PUB main\n",
		"corpus/PROGRAMS/Pkg/Rej.spin":         "PUB main\n",
		"corpus/PROGRAMS/Lib_Label/Label.spin": "PUB main\n",
		"corpus/SOURCES.md": "# Sources\n\n## Case folders\n\n| Case folder | Folder in `All/` | Case tops |\n|---|---|---|\n" +
			"| `Pkg` | `Pkg` | `Pi.spin`, `Rej.spin` |\n| `Lib_Label` | `Lib` | `Label.spin` |\n\n" +
			"### Tops left out by the licence rule\n\n| Top | Class | Why |\n|---|---|---|\n| `X/Y.spin` | terms | no |\n\n" +
			"## Duplicate tops\n\n| Top | Folded into |\n|---|---|\n| `Copy/Pi.spin` | `Pkg/Pi.spin` |\n\n" +
			"## Tops not kept\n\n| Top | Case folder | Folded into |\n|---|---|---|\n| `Far/Away.spin` | `Far` |  |\n\n" +
			"## Tops the command line refuses\n\n- `Gone/Demo.SPIN`\n",
		"corpus/NONCOMPILING.md": "# Register\n\n| Top | Category |\n|---|---|\n| `Z/Z.spin` | dependency absent |\n",
	}
	for name := range classFiles {
		if key := "research/spinc/classes/" + name; files[key] == "" {
			files[key] = "" // a list with no member
		}
	}
	if mutate != nil {
		mutate(files)
	}
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "research"), filepath.Join(root, "corpus")
}

func TestGenerateJoinsTheResearchToTheCorpus(t *testing.T) {
	saved := reviewedTops
	reviewedTops = map[string]reviewedTop{"Lib/Label.spin": {def: as("LABEL"), unused: carry}}
	defer func() { reviewedTops = saved }()

	research, corpus := fixture(t, nil)
	b, err := generate(research, corpus)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSuffix(spinc.FormatEntries(b.entries), "\n"), "\n")
	want := []string{
		"PROGRAMS/Lib_Label/Label.spin\tdefault\tLABEL",
		"PROGRAMS/Lib_Label/Label.spin\tunused\tLABEL",
		"PROGRAMS/Pkg/Pi.spin\tdefault\tPI",
		"PROGRAMS/Pkg/Pi.spin\tunused\tPI",
		"PROGRAMS/Pkg/Rej.spin\tdefault\tREJ-ATAT",
		"PROGRAMS/Pkg/Rej.spin\tunused\tREJ-ATAT",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("lines\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if b.researchTop != 5 || b.committed != 3 || len(b.gone) != 2 || b.gone[0].rep != "Gone/Demo.SPIN" {
		t.Errorf("research %d, committed %d, gone %v", b.researchTop, b.committed, b.gone)
	}
	if !strings.Contains(b.gone[0].why, "refused by the command line") {
		t.Errorf("the reason %q", b.gone[0].why)
	}
	// The unused-compile-with-listing run of Pi.spin is no leg of this detector.
	if pi := b.stats["PI"]; pi.research != 1 || pi.committed != 1 || pi.total() != 2 {
		t.Errorf("PI stats %+v", pi)
	}
	text := b.text()
	for _, want := range []string{
		"# Generated by internal/tools/p1spinc; do not edit by hand.",
		"# PI: 1 research case, 1 committed top; 2 lines: image-differs-same-size 2",
		"#   Gone/Demo.SPIN: refused by the command line",
		"PROGRAMS/Pkg/Rej.spin\tdefault\tREJ-ATAT\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the baseline lacks %q", want)
		}
	}
	entries, err := spinc.ParseBaseline("generated", strings.NewReader(text))
	if err != nil || len(entries) != len(want) {
		t.Errorf("the generated text parses to %d entries, %v; want %d", len(entries), err, len(want))
	}
}

// focusedFixture adds a focused area with one case to a fixture, and the
// research's adjudication files.
func focusedFixture(focused, agrees string) func(f map[string]string) {
	return func(f map[string]string) {
		f["corpus/SPIN-tests/MANIFEST"] = "case one\n\tfile top.spin\n\trun top.spin quiet\n\trun top.spin quiet unused\n\trun top.spin listing\n"
		f["corpus/SPIN-tests/one/top.spin"] = "PUB main\n"
		f["research/spinc/focused.txt"] = focused
		f["research/spinc/agrees.txt"] = agrees
	}
}

func TestGenerateAddsTheAdjudication(t *testing.T) {
	saved := reviewedTops
	reviewedTops = map[string]reviewedTop{"Lib/Label.spin": {def: as("LABEL"), unused: carry}}
	defer func() { reviewedTops = saved }()

	research, corpus := fixture(t, focusedFixture(
		"SPIN-tests/one/top.spin|default|image-differs-same-size|PI\nSPIN-tests/one/top.spin|unused|spinc-rejects|REJ-ATAT\n",
		"PROGRAMS/Pkg/Pi.spin|unused|the case lacks a child spinc needs\n"))
	b, err := generate(research, corpus)
	if err != nil {
		t.Fatal(err)
	}
	got := spinc.FormatEntries(b.entries)
	for _, want := range []string{"SPIN-tests/one/top.spin\tdefault\tPI\n", "SPIN-tests/one/top.spin\tunused\tREJ-ATAT\n", "PROGRAMS/Pkg/Pi.spin\tdefault\tPI\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the lines lack %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "PROGRAMS/Pkg/Pi.spin\tunused") {
		t.Errorf("a leg that now agrees has a line:\n%s", got)
	}
	if pi := b.stats["PI"]; pi.focused != 1 || pi.committed != 1 || pi.total() != 2 {
		t.Errorf("PI stats %+v", pi)
	}
	text := b.text()
	for _, want := range []string{
		"# PI: 1 research case, 1 committed top, 1 focused top; 2 lines: image-differs-same-size 2",
		"#   PROGRAMS/Pkg/Pi.spin [unused]: class PI; the case lacks a child spinc needs",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the baseline lacks %q", want)
		}
	}
}

func TestGenerateStopsOnABadAdjudication(t *testing.T) {
	saved := reviewedTops
	reviewedTops = map[string]reviewedTop{"Lib/Label.spin": {def: as("LABEL"), unused: carry}}
	defer func() { reviewedTops = saved }()

	for _, tc := range []struct {
		name, focused, agrees, want string
	}{
		{"a leg the run does not judge", "SPIN-tests/one/top.spin|listing|spinc-rejects|REJ-ATAT\n", "",
			"not a leg the spinc run judges in a focused area"},
		{"an unknown class", "SPIN-tests/one/top.spin|default|spinc-rejects|NOPE\n", "", "not a class of the baseline"},
		{"a kind the class does not admit", "SPIN-tests/one/top.spin|default|spinc-rejects|PI\n", "",
			"the class does not admit the kind spinc-rejects"},
		{"a leg listed twice", "SPIN-tests/one/top.spin|default|spinc-rejects|REJ-ATAT\nSPIN-tests/one/top.spin|default|spinc-rejects|REJ-ATAT\n", "",
			"listed twice"},
		{"an agreeing leg nothing reaches", "", "PROGRAMS/Pkg/Nope.spin|default|why\n",
			"PROGRAMS/Pkg/Nope.spin [default] is not a disagreeing leg of a committed top"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			research, corpus := fixture(t, focusedFixture(tc.focused, tc.agrees))
			if _, err := generate(research, corpus); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want one holding %q", err, tc.want)
			}
		})
	}
}

func TestGenerateStopsOnWhatItCannotAccountFor(t *testing.T) {
	saved := reviewedTops
	reviewedTops = map[string]reviewedTop{"Lib/Label.spin": {def: as("LABEL"), unused: carry}}
	defer func() { reviewedTops = saved }()

	for _, tc := range []struct {
		name   string
		mutate func(files map[string]string)
		want   string
	}{
		{"a committed top with no research case", func(f map[string]string) {
			f["corpus/PROGRAMS/MANIFEST"] += "case Zed\n\tfile Zed.spin\n\trun Zed.spin quiet\n\trun Zed.spin quiet unused\n"
			f["corpus/PROGRAMS/Zed/Zed.spin"] = "PUB main\n"
		}, "the committed top Zed/Zed.spin has no research case"},
		{"a member list class the baseline does not know", func(f map[string]string) {
			f["research/spinc/classes/BITINC.txt"] = "3|./Pkg/Pi.spin\n"
		}, "?BITINC is not a class of the baseline"},
		{"a class that cannot show the leg", func(f map[string]string) {
			f["research/spinc/classes/PI.txt"] = "2|./Pkg/Rej.spin\n3|./Pkg/Pi.spin\n"
		}, "class PI does not admit it"},
		{"a leg that disagrees with no class", func(f map[string]string) {
			f["research/spinc/classes/PI.txt"] = "1|./Copy/Pi.spin\n"
		}, "has no class"},
		{"a research case in no run", func(f map[string]string) {
			f["research/corpus/s14-not-run.json"] = `[]`
		}, "is in the research's first run"},
	} {
		research, corpus := fixture(t, tc.mutate)
		_, err := generate(research, corpus)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want one holding %q", tc.name, err, tc.want)
		}
	}
}

// TestEveryReviewedTopIsInTheResearch requires each key of the reviewed table
// to be the top of a research group of the committed research, so a misspelt
// path cannot leave a top unreviewed.
func TestEveryReviewedTopIsInTheResearch(t *testing.T) {
	research := filepath.Join(repoRoot, filepath.FromSlash(researchRel))
	r, err := loadResearch(research)
	if err != nil {
		t.Fatal(err)
	}
	reps := map[string]bool{}
	for _, g := range r.groups {
		reps[g.rep] = true
	}
	for top := range reviewedTops {
		if !reps[top] || !r.notRun[top] {
			t.Errorf("the reviewed top %s is not a research case outside the first run", top)
		}
	}
}

func TestCountPlurals(t *testing.T) {
	if got := count(1, "line"); got != "1 line" {
		t.Errorf("%q", got)
	}
	if got := count(0, "line"); got != "0 lines" {
		t.Errorf("%q", got)
	}
}

func TestWhyGoneNamesWhereEachTopWent(t *testing.T) {
	_, corpus := fixture(t, nil)
	c, err := loadCommitted(corpus)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ rep, want string }{
		{"Copy/Pi.spin", "a duplicate top, folded into Pkg/Pi.spin"},
		{"Far/Away.spin", "not kept: a top of the case folder Far, which the corpus does not keep"},
		{"X/Y.spin", "left out by the licence rule (terms)"},
		{"Gone/Demo.SPIN", "refused by the command line"},
		{"Z/Z.spin", "in the register of tops that do not compile (dependency absent)"},
		{"Nowhere/Top.spin", "not a top of the PROGRAMS manifest, and in none of SOURCES.md's lists"},
	} {
		if got := c.whyGone(tc.rep); !strings.HasPrefix(got, tc.want) {
			t.Errorf("%s: %q, want one starting %q", tc.rep, got, tc.want)
		}
	}
}

func TestLoadCommittedRefusesAMissingTable(t *testing.T) {
	_, corpus := fixture(t, func(f map[string]string) {
		f["corpus/NONCOMPILING.md"] = "# nothing\n"
	})
	if _, err := loadCommitted(corpus); err == nil || !strings.Contains(err.Error(), "lacks a table") {
		t.Errorf("error %v", err)
	}
	if _, err := loadCommitted(filepath.Join(corpus, "absent")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("error %v, want a missing file", err)
	}
}
