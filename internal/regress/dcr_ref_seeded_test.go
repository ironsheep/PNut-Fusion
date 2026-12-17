package regress

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/tools/dcrprune/prunetree"
)

// The reference legs are shown able to fail: each rule is broken in a program of
// a few lines, by a tool, a compiler or a census file made to err, and the leg
// must name the program and the rule. PNut-Fusion's own compiler stands in for the
// reference, so none of this needs pnut-ts, OpenSpin or the corpus.

// seedTopRunTime keeps a table whose neighbour is removed and walks it with a
// length known only at run time: an exposure site of the run-time class.
const seedTopRunTime = `VAR
  long table[4]
VAR
  long spare

PUB main() | i
  i := getct()
  longfill(@table, 0, i)
`

// seedTopSharedPin takes the address of one variable of a VAR statement and
// names the other, so the pin keeps the other whole beside it.
const seedTopSharedPin = `VAR
  long first, second

PUB main() | i
  i := @first
  second := i
`

// seedTopUncalled is seedTop with a method nothing calls.
const seedTopUncalled = seedTop + `
PRI neverCalled()
  used := 7
`

// seedDCR is the legs for P2 programs with the real tool, ours the compiler under
// test and ref the stand-in for the reference, running Leg C for every program.
func seedDCR(ref Runner) dcrCheck {
	return dcrCheck{
		chip: dcrP2, ours: InProcess{Bare: true}, ref: ref, prune: prunetree.Prune,
		minimal: func(string) bool { return true },
	}
}

// lenientRunner is a compiler that accepts every program and writes the same
// image for it.
type lenientRunner struct{}

func (lenientRunner) Name() string { return "lenient compiler" }

func (lenientRunner) Run(_ string, args []string) Result {
	if err := os.WriteFile(outputOf(args), []byte("image"), 0o644); err != nil {
		return Result{ExitCode: 1, Stderr: []byte(err.Error())}
	}
	return Result{}
}

// dcrProblemWith fails t unless one of the problems of the outcome holds text.
func dcrProblemWith(t *testing.T, o dcrOutcome, text string) {
	t.Helper()
	if !slices.ContainsFunc(o.problems, func(p string) bool { return strings.Contains(p, text) }) {
		t.Errorf("no problem holds %q: %q", text, o.problems)
	}
}

// Programs that make the legs' rules true pass them: a program with removals and
// one with none, each deleted item refused and no site of the run-time class.
func TestDCRLegsPassRightPrograms(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{"P2/seed/dead", map[string]string{"top.spin2": seedTopDead, "live.spin2": seedLiveDead}},
		{"P2/seed/plain", map[string]string{"top.spin2": seedTop, "live.spin2": seedLive}},
	} {
		p := seedProgram(t, tc.name, tc.files)
		o := seedDCR(InProcess{Bare: true}).check(t, p)
		m := o.minimal
		if len(o.problems) != 0 || o.skipped || o.explained != "" || !o.ranMinimal {
			t.Errorf("%s: %+v", tc.name, o)
		}
		// The method, the object and the two variables the program keeps.
		if m.items != 4 || m.compiles != 4 || m.refused != 4 || m.retained != 0 || m.undeletable != 0 {
			t.Errorf("%s: Leg C: %+v", tc.name, m)
		}
		if len(o.runTime) != 0 {
			t.Errorf("%s: run-time sites in a program with none: %q", tc.name, o.runTime)
		}
	}
}

// A tree with a method deleted that the program calls is one the reference
// refuses, and Leg B says so, naming the program. The compiler under test is made
// to accept any tree, so it is the reference that judges.
func TestDCRLegBFailsAWrongRemoval(t *testing.T) {
	p := seedProgram(t, "P2/seed/wrong-removal", map[string]string{"top.spin2": seedTopDead, "live.spin2": seedLiveDead})
	c := seedDCR(InProcess{Bare: true})
	c.ours = lenientRunner{}
	c.minimal = nil
	c.prune = func(cfg prunetree.Config) (*prunetree.Result, error) {
		res, err := prunetree.Prune(cfg)
		if err != nil {
			return nil, err
		}
		return res, os.WriteFile(filepath.Join(cfg.Out, "live.spin2"), []byte("PUB other() : r\n  r := 0\n"), 0o644)
	}
	o, tree := c.legB(t, p)
	dcrProblemWith(t, o, "the reference refuses the pruned tree")
	if tree != nil {
		t.Error("a tree the reference refuses is given to Leg C")
	}
}

// A reference that makes other bytes than ours for the tree fails Leg B naming
// where they differ, unless the program's run carries the ledger entries that
// correct the reference, in which case the difference, or the refusal, is counted
// as explained.
func TestDCRLegBFailsADifferentImage(t *testing.T) {
	files := map[string]string{"top.spin2": seedTopDead, "live.spin2": seedLiveDead}
	flipped := tweakRunner{Runner: InProcess{Bare: true}, tweak: func(_ string, args []string, r Result) Result {
		image, err := os.ReadFile(outputOf(args))
		if err != nil {
			return r // a compile that wrote nothing
		}
		image[len(image)-1] ^= 0xff
		if err := os.WriteFile(outputOf(args), image, 0o644); err != nil {
			t.Fatal(err)
		}
		return r
	}}
	p := seedProgram(t, "P2/seed/different-image", files)
	o := seedDCR(flipped).check(t, p)
	dcrProblemWith(t, o, "and they differ at byte")

	p.corrects = []int{39}
	o = seedDCR(flipped).check(t, p)
	if len(o.problems) != 0 || !strings.Contains(o.explained, "differ from ours") || !strings.Contains(o.explained, "39") {
		t.Errorf("a difference the ledger explains: %+v", o)
	}

	refuses := tweakRunner{Runner: InProcess{Bare: true}, tweak: func(_ string, _ []string, r Result) Result {
		r.ExitCode = 1
		return r
	}}
	p = seedProgram(t, "P2/seed/refused", files)
	o = seedDCR(refuses).check(t, p)
	dcrProblemWith(t, o, "the reference refuses the pruned tree")
	p.corrects = []int{39}
	o = seedDCR(refuses).check(t, p)
	if len(o.problems) != 0 || !strings.Contains(o.explained, "refuses") || o.ranMinimal {
		t.Errorf("a refusal the ledger explains: %+v", o)
	}
}

// A method the tool keeps and the program does not need is one the reference
// compiles the program without, and Leg C says so, naming the method. The tool is
// made to keep it by a call recorded from the root that the code does not make.
func TestDCRLegCFailsAnOverKeep(t *testing.T) {
	p := seedProgram(t, "P2/seed/over-keep", map[string]string{"top.spin2": seedTopUncalled, "live.spin2": seedLive})
	c := seedDCR(InProcess{Bare: true})
	c.prune = func(cfg prunetree.Config) (*prunetree.Result, error) {
		cfg.Adjust = func(add prunetree.Recorder, root dce.Node) {
			add.AddEdge(dce.Edge{Kind: dce.Call, From: root, To: dce.MethodNode(root.Key, "NEVERCALLED")})
		}
		return prunetree.Prune(cfg)
	}
	o := c.check(t, p)
	dcrProblemWith(t, o, "the reference accepts the pruned tree without method NEVERCALLED")
	if o.minimal.compiles-o.minimal.refused != 1 {
		t.Errorf("Leg C: exactly one deletion is accepted: %+v", o.minimal)
	}
	for _, problem := range o.problems {
		if !strings.Contains(problem, "NEVERCALLED") {
			t.Errorf("a problem for an item the program needs: %s", problem)
		}
	}

	clean := seedProgram(t, "P2/seed/no-over-keep", map[string]string{"top.spin2": seedTopUncalled, "live.spin2": seedLive})
	if o := seedDCR(InProcess{Bare: true}).check(t, clean); len(o.problems) != 0 {
		t.Errorf("the same program without the over-keep: %q", o.problems)
	}
}

// A variable the code names and a pin keeps whole beside another is deleted with
// the pins of its object left out, and the reference refuses the tree that is
// left; one a pin alone keeps is not deleted.
func TestDCRLegCDeletesAnItemAPinKeeps(t *testing.T) {
	p := seedProgram(t, "P2/seed/shared-pin", map[string]string{"top.spin2": seedTopSharedPin})
	o := seedDCR(InProcess{Bare: true}).check(t, p)
	if len(o.problems) != 0 {
		t.Fatalf("problems: %q", o.problems)
	}
	if m := o.minimal; m.items != 2 || m.unpinned == 0 || m.retained != 0 || m.compiles != 2 || m.refused != 2 {
		t.Errorf("Leg C: %+v", m)
	}

	p = seedProgram(t, "P2/seed/pinned-neighbour", map[string]string{"top.spin2": seedTopRunTime})
	o = seedDCR(InProcess{Bare: true}).check(t, p)
	if len(o.problems) != 0 {
		t.Fatalf("problems: %q", o.problems)
	}
	if m := o.minimal; m.items != 1 || m.compiles != 1 || m.refused != 1 {
		t.Errorf("Leg C: %+v", m)
	}
}

// A variable kept for the alignment of a later long is one the reference compiles
// the program without, and Leg C does not delete it: its reported reason excuses
// it, as a pin's or a marker's does, and it is not counted as kept by another
// record.
func TestDCRLegCExcusesAVariableKeptForAlignment(t *testing.T) {
	p := seedProgram(t, "P2/seed/aligned", map[string]string{"top.spin2": "VAR\n  byte one\n  byte pad[7]\n  long b\n\nPUB main()\n  one := 1\n  b := one + 1\n"})
	o := seedDCR(InProcess{Bare: true}).check(t, p)
	if len(o.problems) != 0 {
		t.Fatalf("problems: %q", o.problems)
	}
	if m := o.minimal; m.excused != 1 || m.retained != 0 || m.items != 2 || m.compiles != 2 || m.refused != 2 {
		t.Errorf("Leg C: %+v", m)
	}
}

// A changed census without a changed CENSUS fails naming the sites: a run-time
// site the file does not list, and a site the file lists that is not found.
func TestDCRCensusFailsNamingTheSites(t *testing.T) {
	p := seedProgram(t, "P2/seed/site", map[string]string{"top.spin2": seedTopRunTime})
	o := seedDCR(InProcess{Bare: true}).check(t, p)
	if len(o.problems) != 0 || len(o.runTime) != 1 || o.sites[dce.RunTime] != 1 {
		t.Fatalf("the program has one run-time site: %+v", o)
	}
	if !strings.HasPrefix(o.runTime[0], p.name+"\ttop.spin2:") || !strings.Contains(o.runTime[0], "VAR statement 0") {
		t.Errorf("the site does not name the program and the place: %q", o.runTime[0])
	}

	path := filepath.Join(t.TempDir(), "dcr", "CENSUS")
	if err := writeCensus(path, o.runTime); err != nil {
		t.Fatal(err)
	}
	if problems := censusProblems(path, o.runTime); len(problems) != 0 {
		t.Errorf("a file written for the sites: %q", problems)
	}

	// The program changed, so a site is found that the file does not list.
	if err := writeCensus(path, nil); err != nil {
		t.Fatal(err)
	}
	problems := censusProblems(path, o.runTime)
	if len(problems) != 1 || !strings.Contains(problems[0], "not listed") || !strings.Contains(problems[0], o.runTime[0]) {
		t.Errorf("a site found and not listed: %q", problems)
	}

	// The program changed the other way: the file lists a site that is gone.
	if err := writeCensus(path, o.runTime); err != nil {
		t.Fatal(err)
	}
	problems = censusProblems(path, nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "not found") || !strings.Contains(problems[0], o.runTime[0]) {
		t.Errorf("a site listed and not found: %q", problems)
	}

	if problems := censusProblems(filepath.Join(t.TempDir(), "none"), nil); len(problems) != 1 || !strings.Contains(problems[0], "not read") {
		t.Errorf("a census file that is missing: %q", problems)
	}
}

// The committed census file is read, and every line of it names a program, a
// place and what is there.
func TestDCRCommittedCensusIsRead(t *testing.T) {
	sites, err := readCensus(censusPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range sites {
		fields := strings.Split(site, "\t")
		if len(fields) != 3 || !strings.HasPrefix(fields[0], "P1/") && !strings.HasPrefix(fields[0], "P2/") || !strings.Contains(fields[1], ":") {
			t.Errorf("a census line that is not program, place and detail: %q", site)
		}
	}
}

// A reference that is not named, or not there, fails the legs; it is never
// skipped.
func TestDCRReferenceFromEnvFailsClosed(t *testing.T) {
	file := filepath.Join(t.TempDir(), "reference")
	if err := os.WriteFile(file, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	env := func(vars map[string]string) func(string) string { return func(k string) string { return vars[k] } }
	if _, err := dcrReferenceFromEnv(env(nil), dcrP2CompilerEnv, "pnut-ts"); err == nil {
		t.Error("a reference that is not named is accepted")
	}
	if _, err := dcrReferenceFromEnv(env(map[string]string{dcrP2CompilerEnv: file + ".missing"}), dcrP2CompilerEnv, "pnut-ts"); err == nil {
		t.Error("a reference that is not there is accepted")
	}
	if _, err := dcrReferenceFromEnv(env(map[string]string{dcrP2CompilerEnv: filepath.Dir(file)}), dcrP2CompilerEnv, "pnut-ts"); err == nil {
		t.Error("a folder is accepted for a reference")
	}
	ref, err := dcrReferenceFromEnv(env(map[string]string{dcrP2CompilerEnv: file}), dcrP2CompilerEnv, "pnut-ts")
	if err != nil || ref.Path != file {
		t.Errorf("a reference that is there: %v, %q", err, ref.Path)
	}
}

// The tree's arguments are spelled as each reference reads them.
func TestDCRReferenceArguments(t *testing.T) {
	for _, tc := range []struct {
		name string
		chip dcrChip
		tree []string
		want []string
	}{
		{"pnut-ts", dcrP2, []string{"-I", "/t/include0", "-D", "FOO", "-d"},
			[]string{"-I", "/t/include0", "-D", "FOO", "-d", "-q", "-o", "/o", "--", "top.spin2"}},
		{"openspin", dcrP1, []string{"-I", "/t/include0", "-D", "FOO", "-M", "65536"},
			[]string{"-I", "/t/include0", "-D", "FOO", "-M", "65536", "-q", "-o", "/o", "top.spin"}},
		{"openspin without the preprocessor", dcrP1, []string{"--no-preprocess", "-D", "FOO"},
			[]string{"-D", "FOO", "-q", "-o", "/o", "-p", "top.spin"}},
	} {
		top := "top.spin2"
		if tc.chip.name == TargetP1.Name {
			top = "top.spin"
		}
		if got := tc.chip.args(tc.tree, "/o", top); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
