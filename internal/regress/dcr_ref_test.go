package regress

import (
	"bytes"
	"cmp"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	dceprune "github.com/ironsheep/PNut-Fusion/internal/dce/prune"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/tools/dcrprune/prunetree"
)

// The references judge removal. No reference compiler removes dead code, so each
// is given the source a person would write who kept only what removal keeps (the
// pruned tree, as the pruned-program leg writes it) and is asked two questions.
//
// Leg B: does it accept the tree, and does it make the bytes PNut-Fusion makes of
// the same tree by default? pnut-ts must make the same bytes for a P2 program.
// OpenSpin must make the same bytes for a P1 program, except where a defect of
// its in the ledger is why they differ.
//
// Leg C: is the tree minimal? Each item it keeps, but the root method and the
// items a pin, a join or a marker keeps, is deleted in turn with the tool's own
// deletion, and the reference must refuse what is left: an item it can do
// without is one removal keeps and should not.
//
// The exposure census is taken from the same prunings: every site where a pin
// keeps a unit whole beside something removed, by the class of its farthest
// reaching use. The run-time sites are listed in testdata/dcr/CENSUS, and the
// leg fails when the list it finds is not the file's.
//
// A reference is never sent -u: it compiles the pruned source by default.

// The variables that run the legs, which the make target regress-dcr-ref sets.
const (
	// dcrRefEnv, set to 1, runs the legs. Unset, they skip: they judge nothing
	// without the references.
	dcrRefEnv = "PNUT_FUSION_DCR_REF"
	// dcrP2CompilerEnv and dcrP1CompilerEnv name the references, pnut-ts and
	// OpenSpin. With the legs on, a variable that is unset or names no file fails
	// them.
	dcrP2CompilerEnv = "PNUT_FUSION_DCR_P2_COMPILER"
	dcrP1CompilerEnv = "PNUT_FUSION_DCR_P1_COMPILER"
)

// censusPath is the file that lists the run-time exposure sites.
var censusPath = filepath.Join(repoRoot, "testdata", "dcr", "CENSUS")

// updateCensus makes a run that has found every site write the census file in
// place of comparing against it.
var updateCensus = flag.Bool("update-census", false, "write testdata/dcr/CENSUS from the run-time sites the legs found")

// dcrChip is how a reference is asked to compile a pruned tree.
type dcrChip struct {
	name string
	// args is the command line that compiles the top source of a pruned tree to
	// out, from the arguments the tool gives for the tree.
	args func(treeArgs []string, out, top string) []string
}

// dcrP2 sends pnut-ts the tree's arguments, which are its own options.
var dcrP2 = dcrChip{name: TargetP2.Name, args: func(treeArgs []string, out, top string) []string {
	return slices.Concat(treeArgs, []string{"-q", "-o", out, "--", top})
}}

// dcrP1 spells the tree's arguments as OpenSpin's: -p for the unified line's
// --no-preprocess, which goes last because OpenSpin refuses -D after it, and no
// -- before the file.
var dcrP1 = dcrChip{name: TargetP1.Name, args: func(treeArgs []string, out, top string) []string {
	var args []string
	noPreprocess := false
	for i := 0; i < len(treeArgs); i++ {
		switch a := treeArgs[i]; {
		case a == "--no-preprocess":
			noPreprocess = true
		case (a == "-I" || a == "-D" || a == "-M") && i+1 < len(treeArgs):
			args = append(args, a, treeArgs[i+1])
			i++
		default:
			args = append(args, a)
		}
	}
	args = append(args, "-q", "-o", out)
	if noPreprocess {
		args = append(args, "-p")
	}
	return append(args, top)
}}

// dcrTree is a program's pruned tree.
type dcrTree struct {
	dir string
	res *prunetree.Result
}

// program is the pruned program as the compiler is given it: p with the tree's
// folder and the tree's copies of its include folders.
func (t *dcrTree) program(p legAProgram) legAProgram {
	var includes []string
	for i := 0; i+1 < len(t.res.Args); i++ {
		if t.res.Args[i] == "-I" {
			includes = append(includes, t.res.Args[i+1])
		}
	}
	return legAProgram{name: p.name, dir: t.dir, top: p.top, includes: includes, defines: p.defines, options: p.options}
}

// dcrCheck carries out Legs B and C, and takes the census, for programs of one
// chip.
type dcrCheck struct {
	chip dcrChip
	// ours is PNut-Fusion's compiler and ref the reference.
	ours, ref Runner
	// prune writes a pruned tree; prunetree.Prune in the legs, and a tool made to
	// err in the tests of the legs.
	prune func(prunetree.Config) (*prunetree.Result, error)
	// pinned and refused are the pruned-program leg's lists: a program in either
	// has no pruned tree to judge.
	pinned, refused map[string]string
	// minimal says whether Leg C runs for a program.
	minimal func(name string) bool
}

// legCOutcome is what Leg C found of one program.
type legCOutcome struct {
	// items are the items it deleted one at a time; compiles of them the
	// reference was asked to compile; refused of them it refused.
	items, compiles, refused int
	// excused counts the items a pin, a join or a marker keeps, which are not
	// deleted. retained counts those whose deletion the tool did not make because
	// another record keeps them, and undeletable those the tool has no source
	// form for.
	excused, retained, undeletable  int
	unpinned                        int // the items deleted only with their object's pins left out
	retainedNames, undeletableNames []string
	elapsed                         time.Duration
}

// dcrOutcome is what the legs found of one program.
type dcrOutcome struct {
	// problems are what is wrong, each naming what was compared.
	problems []string
	// skipped is set when the program has no pruned tree to judge: it is refused
	// by default, or its tree is pinned unwritable.
	skipped bool
	// explained says how the reference's answer differs from ours, for a program
	// whose run carries ledger entries that correct the reference: it refuses the
	// tree, or makes other bytes. It is empty when they agree.
	explained string
	// sites counts the exposure sites by class; runTime lists the run-time ones
	// as lines of the census.
	sites   [dce.RunTime + 1]int
	runTime []string
	// minimal is Leg C's count, and ranMinimal is set when the leg ran.
	minimal    legCOutcome
	ranMinimal bool
}

// compileWith runs r in dir with args, and reads the image it wrote to out.
func compileWith(r Runner, dir string, args []string, out string) compiled {
	res := r.Run(dir, args)
	image, err := os.ReadFile(out)
	return compiled{image: image, written: err == nil, result: res}
}

// check runs Leg B and, for the programs that Leg C is asked of, Leg C.
func (c dcrCheck) check(t testing.TB, p legAProgram) dcrOutcome {
	t.Helper()
	o, tree := c.legB(t, p)
	if tree != nil && c.minimal != nil && c.minimal(p.name) {
		o.minimal = c.legC(t, p, tree, &o.problems)
		o.ranMinimal = true
	}
	return o
}

// legB prunes the program, compiles its tree with PNut-Fusion and with the
// reference, and holds the two images to each other. It returns the tree, or nil
// when the program has none to judge.
func (c dcrCheck) legB(t testing.TB, p legAProgram) (dcrOutcome, *dcrTree) {
	t.Helper()
	var o dcrOutcome
	fail := func(format string, args ...any) { o.problems = append(o.problems, fmt.Sprintf(format, args...)) }
	if _, listed := c.refused[p.name]; listed {
		o.skipped = true
		return o, nil
	}
	out := filepath.Join(t.TempDir(), "pruned")
	res, err := c.prune(p.config(out))
	var unwritable *dceprune.UnwritableError
	switch {
	case errors.As(err, &unwritable):
		o.skipped = true
		if _, ok := c.pinned[p.name]; !ok {
			fail("the pruned tree cannot be written, and the program is not in the pinned list: %v", err)
		}
		return o, nil
	case err != nil:
		fail("the pruned tree is not written: %v", err)
		return o, nil
	}
	o.sites, o.runTime = exposureSites(p, res)
	tree := &dcrTree{dir: out, res: res}

	scratch := t.TempDir()
	oursOut, refOut := filepath.Join(scratch, "ours.img"), filepath.Join(scratch, "reference.img")
	ours := compileWith(c.ours, out, slices.Concat(res.Args, []string{"-q", "-o", oursOut, "--", p.top}), oursOut)
	if !ours.ok() {
		fail("PNut-Fusion does not compile the pruned tree (exit %d)\n%s", ours.result.ExitCode, resultText(ours.result))
		return o, tree
	}
	ref := compileWith(c.ref, out, c.chip.args(res.Args, refOut, p.top), refOut)
	explained := len(p.corrects) > 0
	switch {
	case !ref.ok() && explained:
		o.explained = fmt.Sprintf("the reference refuses the tree (ledger %v)", p.corrects)
		return o, nil
	case !ref.ok():
		fail("the reference refuses the pruned tree (exit %d)\n%s", ref.result.ExitCode, resultText(ref.result))
		return o, nil
	case string(ours.image) == string(ref.image):
	case explained:
		o.explained = fmt.Sprintf("the reference's bytes differ from ours at %s (ledger %v)", firstDifference(ref.image, ours.image), p.corrects)
	default:
		fail("the reference makes %d bytes and PNut-Fusion %d, and they differ at %s",
			len(ref.image), len(ours.image), firstDifference(ref.image, ours.image))
	}
	return o, tree
}

// legC deletes, one at a time, each item the tree keeps that no pin, join or
// marker keeps and that is not the root, and holds the reference to refusing the
// tree that is left. Each item it accepts the tree without is a problem.
func (c dcrCheck) legC(t testing.TB, p legAProgram, tree *dcrTree, problems *[]string) (o legCOutcome) {
	t.Helper()
	start := time.Now()
	defer func() { o.elapsed = time.Since(start) }()
	fail := func(format string, args ...any) { *problems = append(*problems, fmt.Sprintf(format, args...)) }

	pruned := tree.program(p)
	scratch := t.TempDir()
	base, err := c.prune(pruned.config(filepath.Join(scratch, "base")))
	if err != nil {
		fail("the pruned tree is not analysed: %v", err)
		return o
	}
	for _, k := range base.Kept {
		if k.Node == base.Root {
			continue
		}
		if len(k.By) > 0 {
			o.excused++
			continue
		}
		o.items++
		node := k.Node
		name := fmt.Sprintf("%s at %s:%d", describeNode(node), programFile(pruned, k.At.File), k.At.Line)
		// The tree without the item is written by the tool's own deletion. Where a
		// pin that keeps the item's unit whole keeps it too, the pins of its object
		// are left out, and what they kept beside it may go with it: the item is
		// still named by the code that uses it, so the reference must refuse the
		// tree all the same.
		without := filepath.Join(scratch, fmt.Sprintf("without%d", o.items))
		var res *prunetree.Result
		for _, unpinned := range []bool{false, true} {
			cfg := pruned.config(without)
			cfg.Without, cfg.Unpinned = &node, unpinned
			if res, err = c.prune(cfg); err != nil || !slices.ContainsFunc(res.Kept, func(k prunetree.Kept) bool { return k.Node == node }) {
				break
			}
			if err = os.RemoveAll(without); err != nil {
				break
			}
			if unpinned {
				res = nil
			} else {
				o.unpinned++
			}
		}
		var unwritable *dceprune.UnwritableError
		switch {
		case errors.As(err, &unwritable):
			o.undeletable++
			o.undeletableNames = append(o.undeletableNames, name+": "+unwritable.Construct)
			continue
		case err != nil:
			fail("the tree without %s is not written: %v", name, err)
			continue
		case res == nil:
			o.retained++
			o.retainedNames = append(o.retainedNames, name)
			continue
		}
		refOut := filepath.Join(scratch, "without.img")
		ref := compileWith(c.ref, without, c.chip.args(res.Args, refOut, p.top), refOut)
		_ = os.RemoveAll(without)
		o.compiles++
		if ref.ok() {
			fail("the reference accepts the pruned tree without %s: removal keeps what the program does not need", name)
			continue
		}
		o.refused++
	}
	return o
}

// describeNode says what a node is, as the report names it.
func describeNode(n dce.Node) string {
	switch n.Kind {
	case dce.DatRegion, dce.VarStatement:
		return fmt.Sprintf("%s %d", n.Kind, n.Ordinal)
	}
	return n.Kind.String() + " " + n.Name
}

// programFile names a file of the program as the census does: relative to the
// program's folder, or to the include folder it is in, which -I and its number
// name.
func programFile(p legAProgram, file string) string {
	if !filepath.IsAbs(file) {
		return filepath.ToSlash(file)
	}
	for i, dir := range slices.Concat([]string{p.dir}, p.includes) {
		rel, err := filepath.Rel(dir, file)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		if i == 0 {
			return filepath.ToSlash(rel)
		}
		return fmt.Sprintf("-I%d/%s", i-1, filepath.ToSlash(rel))
	}
	return filepath.ToSlash(file)
}

// exposureSites counts the exposure sites of the pruning by the class of the
// farthest-reaching use at each, and lists the run-time ones as lines of the
// census: the program, the place, and what is there.
func exposureSites(p legAProgram, res *prunetree.Result) (counts [dce.RunTime + 1]int, runTime []string) {
	for _, x := range res.Exposures {
		var worst dce.Class
		type use struct {
			reason dce.Reason
			class  dce.Class
		}
		uses := make(map[use]int)
		for _, pin := range x.Pins {
			worst = max(worst, pin.Class)
			uses[use{pin.Reason, pin.Class}]++
		}
		if worst < dce.Inside || worst > dce.RunTime {
			continue
		}
		counts[worst]++
		if worst != dce.RunTime {
			continue
		}
		keys := slices.SortedFunc(maps.Keys(uses), func(a, b use) int {
			return cmp.Or(cmp.Compare(a.class, b.class), cmp.Compare(a.reason, b.reason))
		})
		var kept []string
		for _, k := range keys {
			kept = append(kept, fmt.Sprintf("%s (%s) x%d", k.reason, k.class, uses[k]))
		}
		runTime = append(runTime, fmt.Sprintf("%s\t%s:%d\t%s: %s", p.name, programFile(p, x.At.File), x.At.Line,
			describeNode(x.Unit), strings.Join(kept, ", ")))
	}
	return counts, runTime
}

// censusHeader opens the census file.
const censusHeader = `# The run-time exposure sites of the corpus: each place where a pin of kept code
# keeps a VAR statement or DAT region whole beside something removal removed, and
# the length or index of its use is known only at run time, so a program that
# walks past the unit would walk into what the removal moved.
#
# One site a line: the program, the place of the unit, what is there and the pins
# that keep it, counted by reason and class. Written by
# "make regress-dcr-ref DCR_FLAGS=-update-census", and read by every run of that
# target, which fails when the sites it finds are not these.
`

// censusLines is the census file's body for the sites: sorted, one to a line.
func censusLines(sites []string) []string {
	out := slices.Clone(sites)
	slices.Sort(out)
	return slices.Compact(out)
}

// readCensus returns the sites the census file lists.
func readCensus(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sites []string
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			sites = append(sites, line)
		}
	}
	return censusLines(sites), nil
}

// compareCensus returns the sites found that the file does not list, and the
// sites it lists that were not found.
func compareCensus(listed, found []string) (added, missing []string) {
	for _, s := range found {
		if _, ok := slices.BinarySearch(listed, s); !ok {
			added = append(added, s)
		}
	}
	for _, s := range listed {
		if _, ok := slices.BinarySearch(found, s); !ok {
			missing = append(missing, s)
		}
	}
	return added, missing
}

// checkCensus fails t, naming the sites, unless the census file at path lists
// the sites found and no other. With update set it writes the file instead.
func checkCensus(t *testing.T, path string, found []string, update bool) {
	t.Helper()
	if update {
		if err := writeCensus(path, found); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s: %d run-time sites", path, len(censusLines(found)))
		return
	}
	for _, problem := range censusProblems(path, found) {
		t.Error(problem)
	}
}

// censusProblems says, naming the sites, how the census file at path differs
// from the sites found; none when it lists them and no other.
func censusProblems(path string, found []string) []string {
	listed, err := readCensus(path)
	if err != nil {
		return []string{fmt.Sprintf("the census file is not read: %v", err)}
	}
	found = censusLines(found)
	added, missing := compareCensus(listed, found)
	var problems []string
	if len(added) > 0 {
		problems = append(problems, fmt.Sprintf("the run-time exposure sites found are not all in %s: %d not listed\n  %s", path, len(added), strings.Join(added, "\n  ")))
	}
	if len(missing) > 0 {
		problems = append(problems, fmt.Sprintf("the run-time exposure sites %s lists are not all found: %d not found\n  %s", path, len(missing), strings.Join(missing, "\n  ")))
	}
	return problems
}

// writeCensus writes the census file at path for the sites found.
func writeCensus(path string, found []string) error {
	found = censusLines(found)
	text := censusHeader + strings.Join(found, "\n")
	if len(found) > 0 {
		text += "\n"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// dcrTotals sums what the legs found over the programs of one chip.
type dcrTotals struct {
	programs, skipped, explained      atomic.Int64
	sites                             [dce.RunTime + 1]atomic.Int64
	minimalPrograms                   atomic.Int64
	items, compiles, refused, excused atomic.Int64
	retained, undeletable, accepted   atomic.Int64
	unpinned                          atomic.Int64
	minimalNanos                      atomic.Int64

	mu                                                       sync.Mutex
	runTime, retainedNames, undeletableNames, explainedNames []string
}

func (l *dcrTotals) add(name string, o dcrOutcome) {
	l.programs.Add(1)
	if o.skipped {
		l.skipped.Add(1)
	}
	if o.explained != "" {
		l.explained.Add(1)
	}
	for class, n := range o.sites {
		l.sites[class].Add(int64(n))
	}
	l.mu.Lock()
	l.runTime = append(l.runTime, o.runTime...)
	if o.explained != "" {
		l.explainedNames = append(l.explainedNames, name+": "+o.explained)
	}
	if o.ranMinimal {
		for _, n := range o.minimal.retainedNames {
			l.retainedNames = append(l.retainedNames, name+": "+n)
		}
		for _, n := range o.minimal.undeletableNames {
			l.undeletableNames = append(l.undeletableNames, name+": "+n)
		}
	}
	l.mu.Unlock()
	if !o.ranMinimal {
		return
	}
	m := o.minimal
	l.minimalPrograms.Add(1)
	l.items.Add(int64(m.items))
	l.compiles.Add(int64(m.compiles))
	l.refused.Add(int64(m.refused))
	l.excused.Add(int64(m.excused))
	l.retained.Add(int64(m.retained))
	l.undeletable.Add(int64(m.undeletable))
	l.unpinned.Add(int64(m.unpinned))
	l.accepted.Add(int64(m.compiles - m.refused))
	l.minimalNanos.Add(int64(m.elapsed))
}

// report is the summary of the legs on one chip.
func (l *dcrTotals) report(chip string, elapsed time.Duration) string {
	if l.programs.Load() == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s reference leg B: %d programs, the reference accepts each pruned tree and makes the bytes PNut-Fusion makes of it, except %d that the defect ledger explains; %d have no tree to judge, in %s\n",
		chip, l.programs.Load(), l.explained.Load(), l.skipped.Load(), seconds(elapsed))
	slices.Sort(l.explainedNames)
	for _, name := range l.explainedNames {
		fmt.Fprintf(&b, "  explained by the ledger: %s\n", name)
	}
	if n := l.minimalPrograms.Load(); n > 0 {
		fmt.Fprintf(&b, "%s reference leg C: %d programs, %d items deleted one at a time (%d with their object's pins left out), %d compiled by the reference and %d refused, %d accepted; %d kept by a pin, a join or a marker and not deleted, %d kept by another record when deleted, %d the tool cannot write; deletions took %s\n",
			chip, n, l.items.Load(), l.unpinned.Load(), l.compiles.Load(), l.refused.Load(), l.accepted.Load(), l.excused.Load(), l.retained.Load(), l.undeletable.Load(),
			seconds(time.Duration(l.minimalNanos.Load())))
		slices.Sort(l.retainedNames)
		for _, name := range l.retainedNames {
			fmt.Fprintf(&b, "  kept by another record: %s\n", name)
		}
		slices.Sort(l.undeletableNames)
		for _, name := range l.undeletableNames {
			fmt.Fprintf(&b, "  not writable: %s\n", name)
		}
	}
	var total int64
	for class := dce.Inside; class <= dce.RunTime; class++ {
		total += l.sites[class].Load()
	}
	fmt.Fprintf(&b, "%s exposure sites: %d (%s %d, %s %d, %s %d)\n", chip, total,
		dce.Inside, l.sites[dce.Inside].Load(), dce.Crossing, l.sites[dce.Crossing].Load(), dce.RunTime, l.sites[dce.RunTime].Load())
	return b.String()
}

// dcrReferenceFromEnv returns the reference the variable name names: with the
// legs on, one that is unset, or names no file, is an error, never a skip.
func dcrReferenceFromEnv(getenv func(string) string, name, what string) (External, error) {
	tool, _, err := externalFromEnv(func(key string) string {
		if key == p1RequireRefsEnv {
			return "1"
		}
		return getenv(key)
	}, name, what, "")
	return tool, err
}

// committedDCR is the check on the references with the real tool and the lists of
// the pruned-program leg.
func committedDCR(chip dcrChip, ours, ref Runner) dcrCheck {
	c := dcrCheck{chip: chip, ours: ours, ref: ref, prune: prunetree.Prune, pinned: legAPinned, refused: legARefused}
	if chip.name == TargetP1.Name {
		c.minimal = func(name string) bool { return strings.HasPrefix(name, TargetP1.Name+"/PROGRAMS/") }
	}
	return c
}

// settleDCR checks one program, adds what it found to totals, and fails t with
// each problem.
func settleDCR(t *testing.T, c dcrCheck, p legAProgram, totals *dcrTotals) {
	t.Helper()
	o := c.check(t, p)
	totals.add(p.name, o)
	for _, problem := range o.problems {
		t.Errorf("%s: %s", p.name, problem)
	}
}

// TestDCRReferenceLegs is Legs B and C and the exposure census over the corpora:
// pnut-ts judges the P2 programs and OpenSpin the P1 ones.
//
//	make regress-dcr-ref
func TestDCRReferenceLegs(t *testing.T) {
	if os.Getenv(dcrRefEnv) != "1" {
		t.Skip("the reference legs are opt-in: set " + dcrRefEnv + "=1 (see make regress-dcr-ref)")
	}
	p2Ref, err := dcrReferenceFromEnv(os.Getenv, dcrP2CompilerEnv, "the P2 reference, pnut-ts")
	if err != nil {
		t.Fatal(err)
	}
	p1Ref, err := dcrReferenceFromEnv(os.Getenv, dcrP1CompilerEnv, "the P1 reference, OpenSpin")
	if err != nil {
		t.Fatal(err)
	}
	if requireReferenceLevel(t, p2Ref); t.Failed() {
		t.FailNow()
	}
	requireP1ReferenceLevel(t, p1Ref, filepath.Join(p1CorpusRoot(t), "REFERENCE"))

	ours := InProcess{Bare: true}
	var p2, p1, p2Cases, p1Cases dcrTotals
	var p2Time, p1Time, p2CasesTime, p1CasesTime atomic.Int64
	t.Cleanup(func() {
		fmt.Print(p2.report(TargetP2.Name, time.Duration(p2Time.Load())))
		fmt.Print(p1.report(TargetP1.Name, time.Duration(p1Time.Load())))
		fmt.Print(p2Cases.report(TargetP2.Name+" DCR cases", time.Duration(p2CasesTime.Load())))
		fmt.Print(p1Cases.report(TargetP1.Name+" DCR cases", time.Duration(p1CasesTime.Load())))
	})
	t.Run("legs", func(t *testing.T) {
		t.Run("P2", func(t *testing.T) {
			start := time.Now()
			t.Cleanup(func() { p2Time.Store(int64(time.Since(start))) })
			c := committedDCR(dcrP2, ours, p2Ref)
			forP2Programs(t, func(t *testing.T, p legAProgram) { settleDCR(t, c, p, &p2) })
		})
		t.Run("P1", func(t *testing.T) {
			start := time.Now()
			t.Cleanup(func() { p1Time.Store(int64(time.Since(start))) })
			c := committedDCR(dcrP1, ours, p1Ref)
			forP1Programs(t, func(t *testing.T, p legAProgram) { settleDCR(t, c, p, &p1) })
		})
		t.Run("DCR-P2", func(t *testing.T) {
			start := time.Now()
			t.Cleanup(func() { p2CasesTime.Store(int64(time.Since(start))) })
			legsOfDCRCases(t, dcrP2Area, ours, p2Ref, &p2Cases)
		})
		t.Run("DCR-P1", func(t *testing.T) {
			start := time.Now()
			t.Cleanup(func() { p1CasesTime.Store(int64(time.Since(start))) })
			legsOfDCRCases(t, dcrP1Area, ours, p1Ref, &p1Cases)
		})
	})
	if strings.Contains(flagValue("test.run"), "/") {
		t.Log("the census is not compared: a subtest is selected, so not every program ran")
		return
	}
	checkCensus(t, censusPath, slices.Concat(p2.runTime, p1.runTime, p2Cases.runTime, p1Cases.runTime), *updateCensus)
}

// legsOfDCRCases writes the cases' golds first when the update flag is set, then
// holds every case that makes an image to the reference's judgement: Leg B and Leg
// C on its pruned tree, and the image gold it holds, which the reference must make
// again from the committed pruned tree. A case whose -u build fails has no image
// and no tree, so the legs have nothing to judge in it.
func legsOfDCRCases(t *testing.T, area dcrArea, ours, ref Runner, totals *dcrTotals) {
	t.Helper()
	if *updateGolds {
		updateDCRArea(t, area, ours, ref)
		if t.Failed() {
			return
		}
	}
	cases, err := area.load()
	if err != nil {
		t.Fatal(err)
	}
	c := committedDCR(area.chip, ours, ref)
	c.minimal = func(name string) bool { return strings.HasPrefix(name, area.target.Name+"/DCR/") }
	for _, k := range cases {
		if len(k.pruned()) == 0 {
			continue
		}
		t.Run(k.Name, func(t *testing.T) {
			t.Parallel()
			settleDCR(t, c, k.stage(t), totals)
			for _, problem := range k.regoldProblems(t, ref) {
				t.Errorf("%s: %s", k.name(), problem)
			}
		})
	}
}

// updateDCRArea writes the golds and pruned trees of every case of the area, then
// its manifest, from the manifest as it is written by hand.
func updateDCRArea(t *testing.T, area dcrArea, ours, ref Runner) {
	t.Helper()
	m, err := p1corpus.ReadFile(filepath.Join(area.dir, p1corpus.ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	cases, err := area.cases(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		updateDCRCase(t, c, ours, ref, prunetree.Prune)
	}
	if err := writeDCRManifest(area, m); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote the golds, the pruned trees and the manifest of %d cases in %s", len(cases), area.dir)
}

// regoldProblems say whether the reference makes the case's image gold again from
// its committed pruned tree.
func (c dcrCase) regoldProblems(t testing.TB, ref Runner) []string {
	t.Helper()
	dir := t.TempDir()
	for _, rel := range c.pruned() {
		data, err := os.ReadFile(c.path(dcrPrunedDir + "/" + rel))
		if err != nil {
			return []string{fmt.Sprintf("the committed pruned file %s is not read: %v", rel, err)}
		}
		name := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gold, err := os.ReadFile(c.imageGold())
	if err != nil {
		return []string{fmt.Sprintf("the image gold is not read: %v", err)}
	}
	defines, options := c.options()
	var args []string
	for i := range c.includes() {
		args = append(args, "-I", filepath.Join(dir, fmt.Sprintf("include%d", i)))
	}
	for _, sym := range defines {
		args = append(args, "-D", sym)
	}
	out := filepath.Join(t.TempDir(), "reference.img")
	r := compileWith(ref, dir, c.area.chip.args(slices.Concat(args, options), out, c.run.Top), out)
	switch {
	case !r.ok():
		return []string{fmt.Sprintf("the reference refuses the committed pruned tree (exit %d)\n%s", r.result.ExitCode, resultText(r.result))}
	case !bytes.Equal(r.image, gold):
		return []string{fmt.Sprintf("the reference makes %d bytes of the committed pruned tree and %s holds %d, and they differ at %s",
			len(r.image), filepath.Base(c.imageGold()), len(gold), firstDifference(r.image, gold))}
	}
	return nil
}

// flagValue is the value of the test binary's flag name, or "".
func flagValue(name string) string {
	if f := flag.Lookup(name); f != nil {
		return f.Value.String()
	}
	return ""
}
