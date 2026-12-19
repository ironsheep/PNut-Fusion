package regress

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// runP1Unified is the unified leg: every run of suites under root that gate
// admits is carried out on runner's unified command line and judged by its
// unifiedPlan. The runs gate holds back are not carried out. When the suites
// are done, w gets the leg's count over every run of the corpus, and how many
// runs it carried out.
func runP1Unified(t *testing.T, runner Runner, root string, suites []P1Suite, gate *p1Gate, w io.Writer, dcr *dcrUnusedLegs) {
	t.Helper()
	var (
		mu       sync.Mutex
		count    unifiedCount
		executed int
		trees    treeCount
		elapsed  time.Duration
	)
	t.Cleanup(func() {
		_, _ = io.WriteString(w, count.report()+
			fmt.Sprintf("%s unified leg: %d runs carried out on the binary in %s; %d more are -u builds of the DCR cases, each made on the OpenSpin command line and on the unified one with the same image\n",
				TargetP1.Name, executed, seconds(elapsed), dcr.unified.Load())+
			fmt.Sprintf("%s object trees: %d runs compiled again with -m and --tree, each tree printed equal to the map's, and %d -u builds of the DCR cases; %s\n",
				TargetP1.Name, trees.held, dcr.trees.Load(), workSeconds(trees.spent)))
	})
	start := time.Now()
	defer func() { elapsed = time.Since(start) }()
	t.Run("unified", func(t *testing.T) {
		for _, suite := range suites {
			t.Run(suite.Name, func(t *testing.T) {
				t.Parallel()
				area := filepath.Join(root, suite.Dir)
				m, err := p1run.Load(area, suite.Kind)
				if err != nil {
					t.Fatal(err)
				}
				for _, c := range m.Cases {
					for _, run := range c.Runs {
						leg := p1Leg{area: area, kind: suite.Kind, m: m, c: c, run: run, mode: p1Full}
						plan := leg.unifiedPlan()
						mu.Lock()
						count.add(unifiedID(suite.Name, c, run), plan)
						admitted := plan.skip == "" && gate.admits(suite.Name, leg.class())
						if admitted {
							executed++
						}
						mu.Unlock()
						if !admitted {
							continue
						}
						t.Run(c.Name+"/"+run.ID(), func(t *testing.T) {
							t.Parallel()
							problems, held := leg.judgeUnifiedCounting(t, runner, plan)
							for _, problem := range problems {
								t.Error(problem)
							}
							mu.Lock()
							trees.add(held)
							mu.Unlock()
						})
					}
				}
			})
		}
	})
}

// judgeUnified stages the leg, carries its run out on the unified command
// line and returns its differences from what plan expects.
func (l p1Leg) judgeUnified(t testing.TB, runner Runner, plan unifiedPlan) []string {
	t.Helper()
	problems, _ := l.judgeUnifiedCounting(t, runner, plan)
	return problems
}

// judgeUnifiedCounting is judgeUnified, and says how many object trees it held
// to a map: one, for a run that compiles, and none for any other.
func (l p1Leg) judgeUnifiedCounting(t testing.TB, runner Runner, plan unifiedPlan) (problems []string, trees treeCount) {
	t.Helper()
	j := &p1Judgement{leg: l, runner: runner}
	args, err := p1run.UnifiedArgs(l.run)
	if err != nil {
		j.fail("", "%v", err)
		return j.problems, treeCount{}
	}
	names, err := p1run.NamesOf(l.run, l.kind)
	if err != nil {
		j.fail("", "%v", err)
		return j.problems, treeCount{}
	}
	work, err := p1run.Stage(l.area, l.m, l.c, l.run, t.TempDir())
	if err != nil {
		j.fail("", "%v", err)
		return j.problems, treeCount{}
	}
	j.names, j.work, j.result = names, work, runner.Run(work, args)
	j.compareUnified(args, plan)
	return j.problems, j.trees
}

// compareUnified holds a unified run, carried out with args, to plan.
func (j *p1Judgement) compareUnified(args []string, plan unifiedPlan) {
	r := j.result
	exit := func(want int) {
		if r.ExitCode != want {
			j.fail("", "the unified run %q must exit %d; it exited %d\n%s", strings.Join(args, " "), want, r.ExitCode, j.diagnostics())
		}
	}
	switch plan.class {
	case unifiedImage:
		exit(0)
		j.compareUnifiedImage(args, j.names)
		j.compareUnifiedReports(args)
		j.compareTreeToMap(args)
	case unifiedError:
		exit(1)
		j.requireNoListing(args)
		if plan.err.Text == "" {
			return
		}
		want := plan.err
		want.Line = max(want.Line, 1)
		if !strings.Contains(string(r.Stderr), want.String()) {
			j.fail(j.names.Errout, "the unified stderr must hold %q\n%s", want, j.diagnostics())
		}
		if !strings.Contains(string(r.Stderr), "Offending Item: "+plan.item) && plan.item != "" {
			j.fail(j.names.Errout, "the unified stderr must blame %q\n%s", plan.item, j.diagnostics())
		}
	case unifiedPreprocessor:
		exit(1)
		j.requireNoListing(args)
		var got []string
		for line := range strings.Lines(string(r.Stderr)) {
			if strings.Contains(line, "error:") {
				got = append(got, strings.TrimRight(line, "\r\n"))
			}
		}
		if !slices.Equal(got, plan.preErrors) {
			j.fail(j.names.Stderr, "the unified stderr must hold the errors %q and no other\n%s", plan.preErrors, j.diagnostics())
		}
		top, datOnly, output, _ := unifiedReading(args)
		if image, _ := p1run.UnifiedOutputs(top, datOnly, output); fileExists(filepath.Join(j.work, filepath.FromSlash(image))) {
			j.fail(j.names.Image, "a failing unified compile must write no image, but %s exists", image)
		}
	case unifiedTree:
		exit(0)
		sibling, err := p1run.NamesOf(plan.sibling, j.leg.kind)
		if err != nil {
			j.fail("", "%v", err)
			return
		}
		j.compareUnifiedImage(args, sibling)
		j.compareUnifiedReports(args)
		j.compareTreeFiles()
		j.compareTreeToMap(args)
	case unifiedTreeAlone:
		exit(0)
		j.compareTreeFiles()
		j.compareTreeToMap(args)
	case unifiedUsage:
		exit(1)
	}
}

// compareTreeFiles holds the object tree the unified run of a -t run printed to
// the file names of OpenSpin's tree, which its golden stdout records: each is a
// file of a row of the tree. A run with no such golden asks nothing.
func (j *p1Judgement) compareTreeFiles() {
	golden, ok := j.gold(j.names.Stdout)
	if !ok {
		return
	}
	for _, problem := range treeFilesProblems(golden, j.result.Stdout) {
		j.fail(j.names.Stdout, "%s\n%s", problem, j.diagnostics())
	}
}

// compareTreeToMap carries the unified run out again with -m and --tree, as
// the run asks, and holds the tree it prints to the OBJECT TREE section of the
// map it writes. A compile of DAT blocks alone has no program to lay out.
func (j *p1Judgement) compareTreeToMap(args []string) {
	if slices.Contains(args, "--dat-only") {
		return
	}
	defer func(start time.Time) { j.trees.spent += time.Since(start) }(time.Now())
	again := append(slices.Clone(args), "-m")
	if !slices.Contains(args, "--tree") {
		again = append(again, "--tree")
	}
	r := j.runner.Run(j.work, again)
	if r.ExitCode != 0 {
		j.fail("", "the unified run %q must exit 0; it exited %d\n%s", strings.Join(again, " "), r.ExitCode,
			fmt.Sprintf("--- stdout ---\n%s--- stderr ---\n%s", r.Stdout, r.Stderr))
		return
	}
	top, _, _, _ := unifiedReading(again)
	name := strings.TrimSuffix(top, path.Ext(top)) + ".map"
	mapText, err := os.ReadFile(filepath.Join(j.work, filepath.FromSlash(name)))
	if err != nil {
		j.fail("", "the unified run with -m wrote no map [%s]: %v", name, err)
		return
	}
	for _, problem := range treeProblems(r.Stdout, mapText) {
		j.fail("", "object tree of %q: %s", strings.Join(again, " "), problem)
	}
	j.trees.held++
}

// compareUnifiedImage compares the image the unified run wrote with the image
// golden of names: under -F the .eeprom beside the image with the EEPROM
// image derived from the golden's program part; otherwise the image itself,
// the .dat under --dat-only.
func (j *p1Judgement) compareUnifiedImage(args []string, names p1run.Names) {
	golden, ok := j.gold(names.Image)
	if !ok {
		j.fail(names.Image, "missing GOLDEN output [%s]", names.Image)
		return
	}
	top, datOnly, output, eeprom := unifiedReading(args)
	image, eepromFile := p1run.UnifiedOutputs(top, datOnly, output)
	if names.Format == p1run.FormatEeprom {
		want, err := p1run.DeriveEeprom(golden, names.EepromSize)
		if err != nil {
			j.fail(names.Image, "no eeprom image can be derived from the golden: %v", err)
			return
		}
		got, err := os.ReadFile(filepath.Join(j.work, filepath.FromSlash(eepromFile)))
		if !eeprom || err != nil {
			j.fail(names.Image, "missing compile output [%s] (-F given: %v)", eepromFile, eeprom)
			return
		}
		if d := byteDifference(got, want); d != "" {
			j.fail(names.Image, "[%s] differs from the eeprom derived from the golden: %s", eepromFile, d)
		}
		return
	}
	if err := CompareBinary(filepath.Join(j.work, filepath.FromSlash(image)), j.goldPath(names.Image)); err != nil {
		j.fail(names.Image, "%v", err)
	}
}

// unifiedListing is the file a unified run writes its listing to, a slash path
// relative to the run's working folder: beside the top, as the image is.
func unifiedListing(args []string) string {
	top, _, _, _ := unifiedReading(args)
	return strings.TrimSuffix(top, path.Ext(top)) + ".lst"
}

// requireNoListing holds a unified run that fails to write no listing, as a
// failing P2 build writes none.
func (j *p1Judgement) requireNoListing(args []string) {
	if !slices.Contains(j.leg.terms(), p1corpus.Listing) {
		return
	}
	if name := unifiedListing(args); fileExists(filepath.Join(j.work, filepath.FromSlash(name))) {
		j.fail(j.names.Stdout, "a failing unified compile must write no listing, but %s exists", name)
	}
}

// compareUnifiedReports holds the listing of a unified run that compiled to the
// information in the listing of its OpenSpin run (p1same.go): the symbols,
// clock and sizes of -v in the listing the run wrote. A golden with no such
// report asks nothing.
func (j *p1Judgement) compareUnifiedReports(args []string) {
	stdout, hasStdout := j.gold(j.names.Stdout)
	if !hasStdout || !slices.Contains(j.leg.terms(), p1corpus.Listing) {
		return
	}
	if _, found := readOpenSpinListing(stdout); !found {
		return
	}
	name := unifiedListing(args)
	lst, err := os.ReadFile(filepath.Join(j.work, filepath.FromSlash(name)))
	if err != nil {
		j.fail(j.names.Stdout, "the unified run wrote no listing [%s]: %v", name, err)
	}
	for _, problem := range sameListing(stdout, lst) {
		j.fail(j.names.Stdout, "[%s] lacks what OpenSpin's -v listing tells: %s", name, problem)
	}
}

// unifiedReading reads what the unified arguments ask of the outputs: the
// top (the first word that is not a switch or its value), --dat-only, -o's
// value and -F.
func unifiedReading(args []string) (top string, datOnly bool, output string, eeprom bool) {
	valued := map[string]bool{"-o": true, "-M": true, "-D": true, "-I": true}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--dat-only":
			datOnly = true
		case a == "-F":
			eeprom = true
		case a == "-o" && i+1 < len(args):
			i++
			output = args[i]
		case valued[a]:
			i++
		case !strings.HasPrefix(a, "-") && top == "":
			top = a
		}
	}
	return path.Clean(top), datOnly, output, eeprom
}

// fixtureTree is the OBJECT TREE section of the fixture's program, and
// fixtureMap a map that holds it. fixtureMapRun is the answer of a unified run
// with -m and --tree that writes the map and prints the tree.
const (
	fixtureTree = "=== OBJECT TREE ===\n\n  Instance  Image  Source\n  --------  -----  --------\n  (top)     #1     top.spin\n\n"
	fixtureMap  = "header\n=== SUMMARY ===\n\n" + fixtureTree + "=== MEMORY LAYOUT ===\n\n"
)

var fixtureMapRun = cannedAnswer{
	files:  map[string]string{"top.map": fixtureMap},
	result: Result{Stdout: []byte("pnuts: Wrote top.map\r\n" + fixtureTree)},
}

// unifiedFixture is an area with one case per compared class, and its
// goldens, as OpenSpin's capture writes them.
const unifiedFixture = `case dir_error
	file top.spin
	run top.spin quiet
case eeprom
	file top.spin
	run top.spin quiet eeprom eeprom-size=65536
case fails
	file top.spin
	run top.spin quiet
case image
	file top.spin
	run top.spin quiet
	run top.spin tree
case no_image
	file top.spin
	run raw: -q -o nodir/x.binary top.spin
case too_many
	file top.spin
	run top.spin quiet
case usage
	file top.spin
	run raw: top.spin -M
case whole
	file top.spin
	run raw: top.spin -o -D
`

func unifiedFixtureFiles() map[string]string {
	return map[string]string{
		"dir_error/top.spin":                "#endif\n#error stop here\n#endif\nPUB main\n",
		"dir_error/top.binary.GOLD":         fixtureImage,
		"dir_error/top.stderr.GOLD":         "top.spin:1: error: #endif without matching #if\ntop.spin:2: error: #error:  stop here\ntop.spin:3: error: #endif without matching #if\n",
		"eeprom/top.spin":                   "PUB main\n",
		"eeprom/top.e.M=65536.binary.GOLD":  fixtureImage,
		"fails/top.spin":                    "PUB main\n  x := foo(1 2\n",
		"fails/top.errout.GOLD":             "top.spin(2:14) : error : Expected \",\" or \")\"\nLine:\n  x := foo(1 2\nOffending Item: 2\n",
		"image/top.spin":                    "PUB main\n",
		"image/top.binary.GOLD":             fixtureImage,
		"image/top.loud.t.exit.GOLD":        "1\n",
		"image/top.loud.t.stdout.GOLD":      "top.spin\n",
		"no_image/top.spin":                 "PUB main\n",
		"too_many/top.spin":                 "PUB main\n",
		"too_many/top.errout.GOLD":          "Too many files!\n",
		"too_many/top.exit.GOLD":            "254\n",
		"usage/top.spin":                    "PUB main\n",
		"usage/raw.top.spin.-M.exit.GOLD":   "1\n",
		"usage/raw.top.spin.-M.stderr.GOLD": "usage: openspin\n",
		"whole/top.spin":                    "PUB main\n",

		"no_image/raw.-q.-o.nodir%2Fx.binary.top.spin.exit.GOLD": "0\n",
		"whole/raw.top.spin.-o.-D.exit.GOLD":                     "1\n",
		"whole/raw.top.spin.-o.-D.stderr.GOLD":                   "usage: openspin\n",
	}
}

// TestP1UnifiedLegJudges proves the unified leg on a fixture area: each run
// is classed as its goldens say, carried out on the unified command line, and
// passes with the answer a right compiler gives and fails with a wrong one.
func TestP1UnifiedLegJudges(t *testing.T) {
	const eepromSize = 65536
	right := map[string]cannedAnswer{
		"dir_error: top.spin -q": {result: Result{ExitCode: 1,
			Stderr: []byte("top.spin:1: error: #endif without matching #if\r\ntop.spin:2: error: #error:  stop here\r\n")}},
		"eeprom: top.spin -q -F -M 65536": {files: map[string]string{
			"top.binary": fixtureImage, "top.eeprom": fixtureEeprom(eepromSize)}},
		"eeprom: top.spin -q -F -M 65536 -m --tree": fixtureMapRun,
		"fails: top.spin -q": {result: Result{ExitCode: 1,
			Stderr: []byte("top.spin:2:error:Expected \",\" or \")\"\r\n    Column: 14\r\n")}},
		"image: top.spin -q":           {files: map[string]string{"top.binary": fixtureImage}},
		"image: top.spin -q -m --tree": fixtureMapRun,
		"image: top.spin --tree": {files: map[string]string{"top.binary": fixtureImage},
			result: Result{Stdout: []byte(fixtureTree)}},
		"image: top.spin --tree -m": fixtureMapRun,
		"usage: top.spin -M":        {result: Result{ExitCode: 1}},
		"no_image: top.spin -q -o nodir/x.binary": {result: Result{ExitCode: 1,
			Stderr: []byte("pnuts: ERROR: cannot write nodir/x.binary\r\n")}},
		"too_many: top.spin -q": {result: Result{ExitCode: 1, Stderr: []byte("top.spin:error:too many files\r\n")}},
	}
	wrong := map[string]cannedAnswer{
		"dir_error: top.spin -q":          {files: map[string]string{"top.binary": fixtureImage}},
		"eeprom: top.spin -q -F -M 65536": {files: map[string]string{"top.binary": fixtureImage, "top.eeprom": fixtureEeprom(32768)}},
		"fails: top.spin -q":              {result: Result{ExitCode: 1, Stderr: []byte("top.spin:3:error:Expected \",\" or \")\"\r\n")}},
		"image: top.spin -q":              {files: map[string]string{"top.binary": fixtureImage + "!"}},
		"image: top.spin --tree":          {result: Result{ExitCode: 1}},
		"usage: top.spin -M":              {},
		"too_many: top.spin -q":           {result: Result{ExitCode: p1run.ExitTooManyFiles}},

		"no_image: top.spin -q -o nodir/x.binary": {},
	}
	want := map[string]unifiedClass{
		"dir_error": unifiedPreprocessor, "eeprom": unifiedImage, "fails": unifiedError,
		"image": unifiedImage, "no_image": unifiedError, "too_many": unifiedError, "usage": unifiedUsage,
	}
	area := writeArea(t, unifiedFixture, unifiedFixtureFiles())
	m := mustLoad(t, area)
	for _, c := range m.Cases {
		for _, run := range c.Runs {
			leg := p1Leg{area: area, kind: p1run.Focused, m: m, c: c, run: run, mode: p1Full}
			plan := leg.unifiedPlan()
			if c.Name == "whole" {
				if plan.skip != skipOutputWhole {
					t.Errorf("%s [%s]: plan %+v, want skipped: %s", c.Name, run.ID(), plan, skipOutputWhole)
				}
				continue
			}
			class := want[c.Name]
			if run.Has(p1corpus.Tree) {
				class = unifiedTree
			}
			if plan.skip != "" || plan.class != class {
				t.Errorf("%s [%s]: plan %+v, want class %s", c.Name, run.ID(), plan, class)
				continue
			}
			if problems := leg.judgeUnified(t, &cannedRunner{answers: right}, plan); len(problems) != 0 {
				t.Errorf("%s [%s], the right answer: %q", c.Name, run.ID(), problems)
			}
			if problems := leg.judgeUnified(t, &cannedRunner{answers: wrong}, plan); len(problems) == 0 {
				t.Errorf("%s [%s], a wrong answer passed", c.Name, run.ID())
			}
		}
	}
}

// A corrected run whose image cannot be written ends, on PNut-Fusion's
// OpenSpin command line, in its own message and exit 1. The unified command
// line fails it in its own words, so the unified leg holds it to exit 1 alone.
func TestP1UnifiedLegUnwritableOutput(t *testing.T) {
	const manifest = "case no_write\n\tfile top.spin\n\trun corrects=34 raw: -q -o nodir/x.binary top.spin\n"
	const name = "no_write/raw.-q.-o.nodir%2Fx.binary.top.spin."
	area := writeArea(t, manifest, map[string]string{
		"no_write/top.spin":    "PUB main\n",
		name + "exit.GOLD":     "0\n",
		name + "exit.EXPECT":   "1\n",
		name + "stdout.EXPECT": "top.spin : error : Unable to write output file nodir/x.binary\n",
	})
	ledger, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root), p1corpus.LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(area), p1corpus.LedgerName), ledger, 0o644); err != nil {
		t.Fatal(err)
	}
	m := mustLoad(t, area)
	leg := p1Leg{area: area, kind: p1run.Focused, m: m, c: m.Cases[0], run: m.Cases[0].Runs[0], mode: p1Full}
	plan := leg.unifiedPlan()
	if plan.skip != "" || plan.class != unifiedError || plan.err.Text != "" {
		t.Fatalf("plan %+v, want class %s with no message", plan, unifiedError)
	}
	key := "no_write: top.spin -q -o nodir/x.binary"
	right := map[string]cannedAnswer{key: {result: Result{ExitCode: 1,
		Stderr: []byte("pnuts: ERROR: cannot write nodir/x.binary\r\n")}}}
	if problems := leg.judgeUnified(t, &cannedRunner{answers: right}, plan); len(problems) != 0 {
		t.Errorf("the right answer: %q", problems)
	}
	if problems := leg.judgeUnified(t, &cannedRunner{answers: map[string]cannedAnswer{key: {}}}, plan); len(problems) == 0 {
		t.Error("exit 0 passed")
	}
}

// The unified leg holds the tree a run prints to the map the run writes, and to
// the file names of OpenSpin's tree: a tree that is not the map's, and a tree
// without a file OpenSpin's has, each fail the run.
func TestP1UnifiedLegHoldsTheTree(t *testing.T) {
	answers := func(edit func(map[string]cannedAnswer)) map[string]cannedAnswer {
		a := map[string]cannedAnswer{
			"image: top.spin --tree": {files: map[string]string{"top.binary": fixtureImage},
				result: Result{Stdout: []byte(fixtureTree)}},
			"image: top.spin --tree -m": fixtureMapRun,
		}
		edit(a)
		return a
	}
	area := writeArea(t, unifiedFixture, unifiedFixtureFiles())
	m := mustLoad(t, area)
	var leg p1Leg
	for _, c := range m.Cases {
		for _, run := range c.Runs {
			if c.Name == "image" && run.Has(p1corpus.Tree) {
				leg = p1Leg{area: area, kind: p1run.Focused, m: m, c: c, run: run, mode: p1Full}
			}
		}
	}
	plan := leg.unifiedPlan()
	if plan.class != unifiedTree {
		t.Fatalf("plan %+v", plan)
	}
	judge := func(a map[string]cannedAnswer) ([]string, treeCount) {
		problems, trees := leg.judgeUnifiedCounting(t, &cannedRunner{answers: a}, plan)
		trees.spent = 0 // the time the checks took is not what is held
		return problems, trees
	}
	if problems, trees := judge(answers(func(map[string]cannedAnswer) {})); len(problems) != 0 || trees != (treeCount{held: 1}) {
		t.Fatalf("the right answers: %q, %d trees held to a map", problems, trees)
	}
	for name, tc := range map[string]struct {
		edit func(map[string]cannedAnswer)
		want string
	}{
		"a tree that is not the map's": {func(a map[string]cannedAnswer) {
			a["image: top.spin --tree -m"] = cannedAnswer{files: fixtureMapRun.files,
				result: Result{Stdout: []byte(strings.Replace(fixtureTree, "#1", "#2", 1))}}
		}, "the printed tree is not the map's"},
		"no tree printed": {func(a map[string]cannedAnswer) {
			a["image: top.spin --tree -m"] = cannedAnswer{files: fixtureMapRun.files}
		}, "the run printed no object tree"},
		"no map written": {func(a map[string]cannedAnswer) {
			a["image: top.spin --tree -m"] = cannedAnswer{result: fixtureMapRun.result}
		}, "wrote no map"},
		"a file of OpenSpin's tree missing": {func(a map[string]cannedAnswer) {
			a["image: top.spin --tree"] = cannedAnswer{files: map[string]string{"top.binary": fixtureImage},
				result: Result{Stdout: []byte(strings.ReplaceAll(fixtureTree, "top.spin", "other.spin"))}}
		}, `has the file "top.spin"`},
	} {
		problems, _ := judge(answers(tc.edit))
		if !strings.Contains(strings.Join(problems, "\n"), tc.want) {
			t.Errorf("%s: problems %q, want one with %q", name, problems, tc.want)
		}
	}
}

// TestP1UnifiedLegCoversTheCorpus classifies every run of the P1 corpus for
// the unified leg, running no compiler: every run is compared or skipped, the
// two add up to the corpus's runs, and the count is logged.
func TestP1UnifiedLegCoversTheCorpus(t *testing.T) {
	root := filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root))
	c, err := countUnified(root, P1Suites)
	if err != nil {
		t.Fatal(err)
	}
	runs := 0
	for _, suite := range P1Suites {
		m, err := p1corpus.Load(filepath.Join(root, suite.Dir))
		if err != nil {
			t.Fatal(err)
		}
		runs += m.RunCount()
	}
	compared, skipped := c.sum()
	if compared+skipped != c.total || c.total != runs {
		t.Errorf("%d compared and %d skipped of %d runs; the corpus has %d", compared, skipped, c.total, runs)
	}
	t.Log("\n" + c.report())
}
