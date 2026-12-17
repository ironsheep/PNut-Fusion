package regress

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/tools/dcrprune/prunetree"
)

// The dead-code removal corpus: small programs, each written to show one rule of
// removal, in a folder of testdata/dcr/<chip>/. A case folder holds its sources,
// the pruned tree (pruned/: the program with every removal deleted, written by
// package prunetree) and two golds:
//
//	<top>.bin.GOLD     the image the reference compiler makes of pruned/
//	<top>.report.GOLD  PNut-Fusion's own report of the -u build
//
// The image gold is the reference's: it is written only by the update flag of the
// reference run (make regress-dcr-ref DCR_FLAGS=-update-golds), from a compile of
// the pruned tree, never from our binary and never by hand. The report gold is
// ours, since no reference reports removal; the same flag writes it from our
// compiler's output. make regress holds our binary to both: the -u build of the
// sources must make the image gold's bytes and the report gold's text, and the
// committed pruned tree must be the tree the tool writes now. A case whose -u
// build fails (a misplaced marker) has no image and no pruned tree: its report
// gold is the exit code and the error text.
//
// The area's MANIFEST is in the corpus format (package p1corpus), so its
// allow-list check holds: every file of the folder is named, apart from the golds.
// A DCR case has one run, whose top is in the case folder and whose options are
// unused (always), debug, define=NAME and include=DIR, a folder of the case. A
// P1 case whose run carries corrects= is one the defect ledger says the reference
// compiles other bytes of than PNut-Fusion does: its image gold is the
// reference's, and the expected file beside it (<top>.bin.EXPECT) holds ours.

// dcrArea is the folder of the cases of one chip.
type dcrArea struct {
	target Target
	dir    string
	chip   dcrChip
}

// dcrP2Area and dcrP1Area are the cases of each chip.
var (
	dcrP2Area = dcrArea{target: TargetP2, dir: filepath.Join(repoRoot, "testdata", "dcr", "p2"), chip: dcrP2}
	dcrP1Area = dcrArea{target: TargetP1, dir: filepath.Join(repoRoot, "testdata", "dcr", "p1"), chip: dcrP1}
)

const (
	dcrImageGold   = ".bin.GOLD"
	dcrImageExpect = ".bin.EXPECT"
	dcrReportGold  = ".report.GOLD"
	dcrPrunedDir   = "pruned"
	// dcrErrPrefix names the cases whose -u build fails, and no others: such a case
	// has no image and no pruned tree.
	dcrErrPrefix = "err_"
)

// dcrCautionPrefixes begin the names of the cases that show a pin, a join or a
// keep marker: their report must give the reason that keeps what it keeps.
var dcrCautionPrefixes = []string{"pin_", "keep_"}

// dcrCase is one case of the corpus.
type dcrCase struct {
	area dcrArea
	p1corpus.Case
	run p1corpus.Run
}

// sources are the files of the case that are not its pruned tree.
func (c dcrCase) sources() []string {
	return slices.DeleteFunc(slices.Clone(c.Files), isPrunedFile)
}

// pruned are the files of the case's committed pruned tree, relative to it.
func (c dcrCase) pruned() []string {
	var out []string
	for _, f := range c.Files {
		if isPrunedFile(f) {
			out = append(out, strings.TrimPrefix(f, dcrPrunedDir+"/"))
		}
	}
	return out
}

func isPrunedFile(f string) bool { return strings.HasPrefix(f, dcrPrunedDir+"/") }

// path is a file of the case.
func (c dcrCase) path(rel string) string {
	return filepath.Join(c.area.dir, c.Name, filepath.FromSlash(rel))
}

// imageGold and reportGold are the paths of the case's golds.
func (c dcrCase) imageGold() string  { return c.path(c.run.Top + dcrImageGold) }
func (c dcrCase) reportGold() string { return c.path(c.run.Top + dcrReportGold) }

// imageExpected is the image PNut-Fusion's -u build must make: the expected file
// beside the image gold when the case has one, else the gold itself.
func (c dcrCase) imageExpected() string {
	if expect := c.path(c.run.Top + dcrImageExpect); exists(expect) {
		return expect
	}
	return c.imageGold()
}

// name is how a failure and the census name the case.
func (c dcrCase) name() string { return c.area.target.Name + "/DCR/" + c.Name }

// options are the compiler options the run's terms stand for: the symbols it
// defines, and the words that change the program, such as -d.
func (c dcrCase) options() (defines, options []string) {
	for _, o := range c.run.Options {
		switch o.Term {
		case p1corpus.Debug:
			options = append(options, "-d")
		case p1corpus.Define:
			defines = append(defines, o.Value)
		}
	}
	return defines, options
}

// includes are the include folders of the run, slash paths relative to the case
// folder.
func (c dcrCase) includes() []string { return c.run.Values(p1corpus.Include) }

// dcrCases returns the cases of the manifest, each held to the shape of a DCR
// case: one run, its top in the case folder, the terms the corpus uses.
func (a dcrArea) cases(m *p1corpus.Manifest) ([]dcrCase, error) {
	var out []dcrCase
	var problems []string
	for _, c := range m.Cases {
		k := dcrCase{area: a, Case: c}
		switch {
		case len(c.Runs) != 1:
			problems = append(problems, fmt.Sprintf("case %s has %d runs; a DCR case has one", c.Name, len(c.Runs)))
			continue
		case len(c.Generated) > 0:
			problems = append(problems, fmt.Sprintf("case %s has a generated input; a DCR case has none", c.Name))
			continue
		}
		k.run = c.Runs[0]
		switch {
		case k.run.Raw, k.run.Dir != "", strings.Contains(k.run.Top, "/"):
			problems = append(problems, fmt.Sprintf("case %s: the run is raw or not at the top of the case folder", c.Name))
			continue
		case !k.run.Has(p1corpus.Unused):
			problems = append(problems, fmt.Sprintf("case %s: the run does not name unused", c.Name))
			continue
		}
		bad := false
		for _, o := range k.run.Options {
			switch o.Term {
			case p1corpus.Unused, p1corpus.Debug, p1corpus.Define, p1corpus.Include:
			default:
				problems = append(problems, fmt.Sprintf("case %s: the run names %s, which no DCR case uses", c.Name, o))
				bad = true
			}
		}
		if !bad {
			out = append(out, k)
		}
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("%s: %s", m.Name, strings.Join(problems, "; "))
	}
	return out, nil
}

// loadDCR reads the area's manifest and checks the folder against it.
func (a dcrArea) load() ([]dcrCase, error) {
	m, err := p1corpus.Load(a.dir)
	if err != nil {
		return nil, err
	}
	return a.cases(m)
}

// stage copies the sources of the case to a new folder and returns the program
// the cases' legs compile there.
func (c dcrCase) stage(t testing.TB) legAProgram {
	t.Helper()
	dir := t.TempDir()
	for _, f := range c.sources() {
		data, err := os.ReadFile(c.path(f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(path.Dir(f))), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(f)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	defines, options := c.options()
	var includes []string
	for _, inc := range c.includes() {
		includes = append(includes, filepath.Join(dir, filepath.FromSlash(inc)))
	}
	return legAProgram{name: c.name(), dir: dir, top: c.run.Top, includes: includes, defines: defines, options: options, corrects: c.run.Corrects}
}

// reportLine is a line of the compiler's output that tells what removal did.
var reportLine = regexp.MustCompile(`^(Removed |Hub bytes freed|Nothing removed|Kept |Reached at run time|Removal not applied)`)

// programPrefix is how the compiler's lines begin, by the name it runs as.
var programPrefix = regexp.MustCompile(`^pnut[a-z-]*: `)

// dcrReport is the text the report gold holds for a -u -v build made in dir: the
// exit code, the lines that tell what removal did, and what the build said on
// standard error, with the folder left out of every place.
func dcrReport(res Result, dir string) string {
	folders := []string{dir}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil && resolved != dir {
		folders = append(folders, resolved)
	}
	lines := func(b []byte) []string {
		text := strings.ReplaceAll(string(b), "\r\n", "\n")
		for _, f := range folders {
			text = strings.ReplaceAll(text, f+string(filepath.Separator), "")
		}
		return strings.Split(strings.TrimRight(text, "\n"), "\n")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "exit %d\n", res.ExitCode)
	if res.ExitCode == 0 {
		for _, l := range lines(res.Stdout) {
			l = strings.TrimPrefix(programPrefix.ReplaceAllString(l, ""), "Verbose- ")
			if reportLine.MatchString(l) {
				out.WriteString(l + "\n")
			}
		}
	}
	if len(bytes.TrimSpace(res.Stderr)) > 0 {
		for _, l := range lines(res.Stderr) {
			out.WriteString(l + "\n")
		}
	}
	return out.String()
}

// dcrCheck is the rules make regress holds a case to, on the compiler under test.
type dcrCaseCheck struct {
	runner Runner
	// prune writes a pruned tree; prunetree.Prune, or a tool made to err in the
	// tests.
	prune func(prunetree.Config) (*prunetree.Result, error)
}

// check compiles the case with -u and holds it to its golds, its committed pruned
// tree and the invariants of removal. It returns what is wrong.
func (k dcrCaseCheck) check(t testing.TB, c dcrCase) (problems []string) {
	t.Helper()
	fail := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	p := c.stage(t)
	scratch := t.TempDir()
	usedOut := filepath.Join(scratch, "unused.img")
	used := compiled{result: k.runner.Run(p.dir, p.args(usedOut, "-u", "-v"))}
	used.image, used.written = readImage(usedOut)
	report := dcrReport(used.result, p.dir)

	want, err := os.ReadFile(c.reportGold())
	switch {
	case err != nil:
		fail("the report gold is not read: %v", err)
	case string(want) != report:
		fail("the report differs from %s\n--- gold ---\n%s--- report ---\n%s", filepath.Base(c.reportGold()), want, report)
	}
	if slices.ContainsFunc(dcrCautionPrefixes, func(p string) bool { return strings.HasPrefix(c.Name, p) }) && !strings.Contains(report, " out of caution: ") {
		fail("a pin or keep case, and the report gives no reason for what it keeps:\n%s", report)
	}

	if wantFail, failed := strings.HasPrefix(c.Name, dcrErrPrefix), used.result.ExitCode != 0; wantFail != failed {
		fail("the -u build %s, and the name of the case says it %s", map[bool]string{true: "fails", false: "succeeds"}[failed],
			map[bool]string{true: "fails", false: "succeeds"}[wantFail])
		return problems
	}
	if used.result.ExitCode != 0 {
		if exists(c.imageGold()) {
			fail("the -u build fails and the case has an image gold")
		}
		if len(c.pruned()) > 0 {
			fail("the -u build fails and the case has a pruned tree")
		}
		return problems
	}
	if !used.written {
		fail("the -u build writes no image")
		return problems
	}
	if !exists(c.imageGold()) {
		fail("the image gold is not read: %s", filepath.Base(c.imageGold()))
	}
	switch want, err := os.ReadFile(c.imageExpected()); {
	case err != nil:
		fail("the image gold is not read: %v", err)
	case !bytes.Equal(want, used.image):
		fail("-u makes %d bytes and %s holds %d, and they differ at %s", len(used.image), filepath.Base(c.imageExpected()), len(want), firstDifference(want, used.image))
	}
	if len(c.run.Corrects) > 0 && c.imageExpected() == c.imageGold() {
		fail("the run carries corrects=, and the case has no %s beside its image gold", c.run.Top+dcrImageExpect)
	}
	if len(c.run.Corrects) == 0 && c.imageExpected() != c.imageGold() {
		fail("the case has an expected image and its run carries no corrects=")
	}

	res, err := k.prune(p.config(filepath.Join(scratch, "pruned")))
	if err != nil {
		fail("the pruned tree is not written: %v", err)
		return problems
	}
	problems = append(problems, c.treeProblems(filepath.Join(scratch, "pruned"))...)
	treeOut := filepath.Join(scratch, "tree.img")
	tree := compileWith(k.runner, filepath.Join(scratch, "pruned"), slices.Concat(res.Args, []string{"-q", "-o", treeOut, "--", p.top}), treeOut)
	switch {
	case !tree.ok():
		fail("the pruned tree does not compile (exit %d)\n%s", tree.result.ExitCode, resultText(tree.result))
	case !bytes.Equal(tree.image, used.image):
		fail("-u makes %d bytes and the pruned tree %d, and they differ at %s", len(used.image), len(tree.image), firstDifference(used.image, tree.image))
	}

	defOut := filepath.Join(scratch, "default.img")
	def := compileWith(k.runner, p.dir, p.args(defOut, "-q"), defOut)
	if len(res.Removed) == 0 {
		switch {
		case !def.ok():
			fail("nothing is removed and the default build fails (exit %d)\n%s", def.result.ExitCode, resultText(def.result))
		case !bytes.Equal(def.image, used.image):
			fail("nothing is removed and the -u image is not the default one: they differ at %s", firstDifference(def.image, used.image))
		}
	}
	if def.ok() && len(used.image) > len(def.image) {
		fail("the -u image is %d bytes, larger than the default one of %d", len(used.image), len(def.image))
	}
	return problems
}

// readImage reads the image a compile wrote.
func readImage(path string) ([]byte, bool) {
	data, err := os.ReadFile(path)
	return data, err == nil
}

// treeFiles reads every file under dir, by slash path relative to it.
func treeFiles(dir string) (map[string][]byte, error) {
	files := make(map[string][]byte)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	return files, err
}

// treeProblems say how the tree the tool wrote in dir differs from the case's
// committed pruned tree.
func (c dcrCase) treeProblems(dir string) []string {
	written, err := treeFiles(dir)
	if err != nil {
		return []string{fmt.Sprintf("the written tree is not read: %v", err)}
	}
	var problems []string
	committed := c.pruned()
	for _, rel := range committed {
		data, err := os.ReadFile(c.path(dcrPrunedDir + "/" + rel))
		switch {
		case err != nil:
			problems = append(problems, fmt.Sprintf("the committed pruned file %s is not read: %v", rel, err))
		case written[rel] == nil:
			problems = append(problems, fmt.Sprintf("pruned/%s is committed and the tool no longer writes it", rel))
		case !bytes.Equal(data, written[rel]):
			problems = append(problems, fmt.Sprintf("pruned/%s is not what the tool writes now\n--- committed ---\n%s--- written ---\n%s", rel, data, written[rel]))
		}
	}
	for rel := range written {
		if !slices.Contains(committed, rel) {
			problems = append(problems, fmt.Sprintf("the tool writes %s, which pruned/ does not hold", rel))
		}
	}
	slices.Sort(problems)
	return problems
}

// TestDCRCases is the dead-code removal corpus of each chip, run on
// PNut-Fusion's compiler: each case's -u build is held to its golds, its
// committed pruned tree and the invariants of removal.
//
//	PNUT_FUSION_REGRESS=1 go -C internal/regress test -run '^TestDCRCases$'
func TestDCRCases(t *testing.T) {
	if os.Getenv("PNUT_FUSION_REGRESS") == "" {
		t.Skip("regression suite is opt-in: set PNUT_FUSION_REGRESS=1 (see make regress)")
	}
	var p2 Runner = InProcess{Bare: true}
	if p := os.Getenv("PNUT_FUSION_COMPILER"); p != "" {
		p2 = External{Path: p}
	}
	p2, skip := legARunner(t, p2)
	if skip != "" {
		t.Skip(skip)
	}
	p1, skip, err := p1Compiler(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	if skip == "" {
		p1, skip = legARunner(t, p1)
	}
	t.Run("P2", func(t *testing.T) { runDCRCases(t, dcrP2Area, p2) })
	t.Run("P1", func(t *testing.T) {
		if skip != "" {
			t.Skip(skip)
		}
		runDCRCases(t, dcrP1Area, p1)
	})
}

// runDCRCases holds each case of the area to its checks on runner.
func runDCRCases(t *testing.T, area dcrArea, runner Runner) {
	t.Helper()
	cases, err := area.load()
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	var removedSome, failedBuilds, nothing atomic.Int64
	t.Cleanup(func() {
		fmt.Printf("%s DCR cases: %d cases, -u image and report equal their golds and the pruned tree is the tool's in each; %d removed something, %d removed nothing, %d refused by -u, in %s\n",
			area.target.Name, len(cases), removedSome.Load(), nothing.Load(), failedBuilds.Load(), seconds(time.Since(start)))
	})
	check := dcrCaseCheck{runner: runner, prune: prunetree.Prune}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			for _, problem := range check.check(t, c) {
				t.Errorf("%s: %s", c.name(), problem)
			}
			switch gold, _ := os.ReadFile(c.reportGold()); {
			case !strings.HasPrefix(string(gold), "exit 0\n"):
				failedBuilds.Add(1)
			case strings.Contains(string(gold), "Nothing removed.") || strings.Contains(string(gold), "Removal not applied"):
				nothing.Add(1)
			default:
				removedSome.Add(1)
			}
		})
	}
}

// updateGolds makes a run of the reference legs write the golds, the pruned trees
// and the manifest of the DCR cases in place of comparing against them.
var updateGolds = flag.Bool("update-golds", false, "write the DCR cases' golds, pruned trees and manifest from a run with the reference")

// updateDCRCase writes the golds and the pruned tree of one case: the report gold
// from our compiler's -u build, and for a build that makes an image the pruned
// tree and the image gold from the reference's compile of that tree. It writes
// nothing for a case whose reference refuses the tree.
func updateDCRCase(t testing.TB, c dcrCase, ours Runner, ref Runner, prune func(prunetree.Config) (*prunetree.Result, error)) {
	t.Helper()
	p := c.stage(t)
	scratch := t.TempDir()
	usedOut := filepath.Join(scratch, "unused.img")
	used := compiled{result: ours.Run(p.dir, p.args(usedOut, "-u", "-v"))}
	used.image, used.written = readImage(usedOut)
	report := dcrReport(used.result, p.dir)

	if wantFail := strings.HasPrefix(c.Name, dcrErrPrefix); wantFail != (used.result.ExitCode != 0) {
		t.Errorf("%s: the -u build exits %d, and the name of the case says it %s; nothing is written\n%s", c.name(), used.result.ExitCode,
			map[bool]string{true: "fails", false: "succeeds"}[wantFail], report)
		return
	}
	var tree map[string][]byte
	var image []byte
	if used.result.ExitCode == 0 {
		if !used.written {
			t.Errorf("%s: the -u build writes no image", c.name())
			return
		}
		pruned := filepath.Join(scratch, "pruned")
		res, err := prune(p.config(pruned))
		if err != nil {
			t.Errorf("%s: the pruned tree is not written: %v", c.name(), err)
			return
		}
		refOut := filepath.Join(scratch, "reference.img")
		r := compileWith(ref, pruned, c.area.chip.args(res.Args, refOut, p.top), refOut)
		if !r.ok() {
			t.Errorf("%s: the reference refuses the pruned tree (exit %d), and no gold is written\n%s", c.name(), r.result.ExitCode, resultText(r.result))
			return
		}
		if !bytes.Equal(r.image, used.image) && len(c.run.Corrects) == 0 {
			t.Errorf("%s: the reference makes %d bytes of the pruned tree and -u makes %d, and they differ at %s; the gold is the reference's",
				c.name(), len(r.image), len(used.image), firstDifference(r.image, used.image))
		}
		image = r.image
		if tree, err = treeFiles(pruned); err != nil {
			t.Fatal(err)
		}
	}

	dir := filepath.Join(c.area.dir, c.Name)
	for _, rel := range []string{dcrPrunedDir, c.run.Top + dcrImageGold} {
		if err := os.RemoveAll(filepath.Join(dir, rel)); err != nil {
			t.Fatal(err)
		}
	}
	write := func(rel string, data []byte) {
		name := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(c.run.Top+dcrReportGold, []byte(report))
	if image != nil {
		write(c.run.Top+dcrImageGold, image)
		for rel, data := range tree {
			write(dcrPrunedDir+"/"+rel, data)
		}
	}
}

// manifestHeader opens the manifest the update writes.
func manifestHeader(a dcrArea) string {
	return fmt.Sprintf(`# The dead-code removal cases for %s: one folder each, with its sources, its
# pruned tree (pruned/) and its golds. The case lines and the run are written by
# hand; the pruned/ lines are written by the update of the reference run
# (make regress-dcr-ref DCR_FLAGS=-update-golds).
`, a.target.Name)
}

// quoted is a file name as the manifest writes it: in double quotes when it holds
// a space or a #.
func quoted(name string) string {
	if strings.ContainsAny(name, " #\t") {
		return `"` + name + `"`
	}
	return name
}

// manifestRun is a run as the manifest writes it: its ledger entries, then its
// top and options.
func manifestRun(r p1corpus.Run) string {
	if len(r.Corrects) == 0 {
		return r.ID()
	}
	entries := make([]string, len(r.Corrects))
	for i, n := range r.Corrects {
		entries[i] = strconv.Itoa(n)
	}
	return "corrects=" + strings.Join(entries, ",") + " " + r.ID()
}

// writeDCRManifest writes the area's manifest for the cases: each case's sources
// as it lists them, then the files of its pruned tree as they are on disk.
func writeDCRManifest(a dcrArea, m *p1corpus.Manifest) error {
	var b strings.Builder
	b.WriteString(manifestHeader(a))
	for _, c := range m.Cases {
		fmt.Fprintf(&b, "\ncase %s\n", c.Name)
		k := dcrCase{area: a, Case: c}
		for _, f := range k.sources() {
			fmt.Fprintf(&b, "\tfile %s\n", quoted(f))
		}
		tree, err := treeFiles(filepath.Join(a.dir, c.Name, dcrPrunedDir))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		for _, rel := range slices.Sorted(mapKeys(tree)) {
			fmt.Fprintf(&b, "\tfile %s\n", quoted(dcrPrunedDir+"/"+rel))
		}
		for _, r := range c.Runs {
			fmt.Fprintf(&b, "\trun %s\n", manifestRun(r))
		}
	}
	return os.WriteFile(filepath.Join(a.dir, p1corpus.ManifestName), []byte(b.String()), 0o644)
}

// mapKeys is the keys of m.
func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}
