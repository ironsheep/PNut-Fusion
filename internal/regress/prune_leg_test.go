package regress

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	dceprune "github.com/ironsheep/PNut-Fusion/internal/dce/prune"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/tools/dcrprune/prunetree"
)

// The pruned-program leg holds dead-code removal to the source a person would
// write. Every program of the corpus that makes an image is compiled by the
// binary under test with -u, and its pruned tree (the program with every removal
// deleted, written by package prunetree) is compiled by the same binary without
// it. The two images must be equal, and the removals the compile itemises under
// -v must be the ones the tree deleted. Three invariants hold for every program:
// a program nothing is removed from makes the image it makes by default; an image
// made with -u is never larger than the default one; and a program that compiles
// by default compiles with -u with no diagnostic the default compile lacks.
//
// The leg runs only for PNut-Fusion's own compiler: a reference has no -u.

// legAPinned names the programs whose pruned tree is allowed to be unwritable,
// each with the reason. A program in it is counted and named in the summary; a
// program whose tree cannot be written and is not in it fails the leg. It is
// empty: every tree of the corpus is written.
var legAPinned = map[string]string{}

// legARefused names the programs the compiler refuses by default, each with the
// reason: they make no image to remove from. A program that is refused and is not
// in it fails the leg.
var legARefused = map[string]string{
	"P1/EXCEPT/dir_errors/top.spin quiet":         refusedDirectives,
	"P1/EXCEPT/include_badquote/top.spin quiet":   refusedDirectives,
	"P1/EXCEPT/unterminated_cross/top.spin quiet": refusedDirectives,
	"P1/PREPROC/include_basic/top.spin quiet":     refusedDirectives,
	"P1/PREPROC/stray_endif/top.spin quiet":       refusedDirectives,
	"P1/PREPROC/unterm_ctl/top.spin quiet":        refusedDirectives,
}

const refusedDirectives = "the unified command line refuses the program's preprocessor errors, which only OpenSpin's command line lets through"

// legALarger names the programs whose -u image is larger than the default one,
// each with the reason. It is empty: removal keeps the variable whose removal
// would move a later long off its alignment, so no image grows. A program whose
// image grows and is not in it fails the leg, and so does an entry whose image
// does not grow.
var legALarger = map[string]string{}

// legAProgram is one program the leg compiles.
type legAProgram struct {
	// name names the program in a failure and in the pinned list: its chip, suite
	// and case.
	name string
	// dir is the folder the program is compiled in, and top the name of its top
	// source in it.
	dir, top string
	// includes are the include folders, as absolute paths; defines the symbols
	// defined; options further words that change the program, such as -d.
	includes, defines, options []string
	// corrects are the entries of the P1 defect ledger the program's run is held
	// to PNut-Fusion's corrected behaviour for: the reference compiler may not
	// compile the program as we do.
	corrects []int
}

// args is the command line that compiles the program to the file out, ahead of
// the words extra.
func (p legAProgram) args(out string, extra ...string) []string {
	args := slices.Concat(extra, []string{"-o", out})
	for _, dir := range p.includes {
		args = append(args, "-I", dir)
	}
	for _, sym := range p.defines {
		args = append(args, "-D", sym)
	}
	args = append(args, p.options...)
	return append(args, "--", p.top)
}

// config is what package prunetree is given for the program, writing to out.
func (p legAProgram) config(out string) prunetree.Config {
	return prunetree.Config{
		Top: filepath.Join(p.dir, p.top), Out: out,
		Includes: p.includes, Defines: p.defines, Options: p.options,
	}
}

// legAOutcome is what the leg found of one program.
type legAOutcome struct {
	// problems are what is wrong, each naming what was compared.
	problems []string
	// removed is how many removals the report itemised, and aligned how many
	// variables it lists as kept for the alignment of a later one.
	removed, aligned int
	// identical is set when nothing was removed and the image is the default one.
	identical bool
	// unwritable is set when the pruned tree could not be written, and pinned
	// when the program is in the pinned list.
	unwritable, pinned bool
	// larger is set when the -u image is larger than the default one, and the
	// program is in the list of those that are.
	larger bool
	// refused is set when the compiler refuses the program by default, and it is
	// in the list of those it refuses.
	refused bool
	// sites counts the exposure sites of the program by the class of the
	// farthest-reaching use at each, indexed by dce.Class.
	sites [dce.RunTime + 1]int
}

// legACheck carries out the leg for programs on one compiler.
type legACheck struct {
	runner Runner
	// prune writes the pruned tree; prunetree.Prune in the leg, and a tool made to
	// err in the tests of the leg.
	prune func(prunetree.Config) (*prunetree.Result, error)
	// pinned is the pinned list.
	pinned map[string]string
	// larger is the list of programs whose -u image is larger than the default
	// one, each with the reason.
	larger map[string]string
	// refused is the list of programs the compiler refuses by default, each with
	// the reason: they make no image to remove from.
	refused map[string]string
}

// compiled is one compile of the program: what it wrote and said.
type compiled struct {
	// image is what the compile wrote, and written says whether it wrote the
	// file at all: a program with no method makes an empty image.
	image   []byte
	written bool
	result  Result
}

// ok reports whether the compile succeeded and wrote its image.
func (c compiled) ok() bool { return c.result.ExitCode == 0 && c.written }

// compile runs the compiler in dir with args, and reads the image it wrote to
// out.
func (c legACheck) compile(dir string, args []string, out string) compiled {
	r := c.runner.Run(dir, args)
	image, err := os.ReadFile(out)
	return compiled{image: image, written: err == nil, result: r}
}

// check compiles the program and its pruned tree and holds them to the leg's
// rules.
func (c legACheck) check(t testing.TB, p legAProgram) legAOutcome {
	t.Helper()
	var o legAOutcome
	fail := func(format string, args ...any) { o.problems = append(o.problems, fmt.Sprintf(format, args...)) }
	scratch := t.TempDir()

	def := c.compile(p.dir, p.args(filepath.Join(scratch, "default.img"), "-q"), filepath.Join(scratch, "default.img"))
	if _, listed := c.refused[p.name]; listed {
		if def.ok() {
			fail("the program is in the list of those refused by default, and it compiles")
		}
		o.refused = !def.ok()
		return o
	}
	if !def.ok() {
		fail("the program does not compile by default (exit %d)\n%s", def.result.ExitCode, resultText(def.result))
		return o
	}
	used := c.compile(p.dir, p.args(filepath.Join(scratch, "unused.img"), "-v", "-u"), filepath.Join(scratch, "unused.img"))
	if !used.ok() {
		fail("the program does not compile with -u (exit %d)\n%s", used.result.ExitCode, resultText(used.result))
		return o
	}
	if !bytes.Equal(used.result.Stderr, def.result.Stderr) {
		fail("-u gives a diagnostic the default compile does not\n--- default stderr ---\n%s--- -u stderr ---\n%s", def.result.Stderr, used.result.Stderr)
	}
	reported := reportedRemovals(used.result.Stdout)
	o.removed = len(reported)
	o.aligned = bytes.Count(used.result.Stdout, []byte(": "+dce.Misaligned.String()+" at "))

	res, err := c.prune(p.config(filepath.Join(scratch, "pruned")))
	var unwritable *dceprune.UnwritableError
	switch {
	case errors.As(err, &unwritable):
		o.unwritable = true
		if _, ok := c.pinned[p.name]; ok {
			o.pinned = true
			return o
		}
		fail("the pruned tree cannot be written, and the program is not in the pinned list: %v", err)
		return o
	case err != nil:
		fail("the pruned tree is not written: %v", err)
		return o
	}
	for _, x := range res.Exposures {
		var worst dce.Class
		for _, pin := range x.Pins {
			worst = max(worst, pin.Class)
		}
		if worst >= dce.Inside && worst <= dce.RunTime {
			o.sites[worst]++
		}
	}

	deleted := deletedRemovals(res)
	if !slices.Equal(reported, deleted) {
		fail("the report itemises %d removals and the tree deletes %d\n--- report ---\n%s\n--- tree ---\n%s",
			len(reported), len(deleted), strings.Join(reported, "\n"), strings.Join(deleted, "\n"))
	}

	written := c.compile(filepath.Join(scratch, "pruned"), slices.Concat(res.Args, []string{"-q", "-o", filepath.Join(scratch, "pruned.img"), "--", p.top}), filepath.Join(scratch, "pruned.img"))
	switch {
	case !written.ok():
		fail("the pruned tree does not compile (exit %d)\n%s", written.result.ExitCode, resultText(written.result))
	case !bytes.Equal(used.image, written.image):
		fail("-u makes %d bytes and the pruned tree %d, and they differ at %s",
			len(used.image), len(written.image), firstDifference(used.image, written.image))
	}

	nothing := len(reported) == 0 || len(deleted) == 0
	if nothing && !bytes.Equal(used.image, def.image) {
		fail("nothing was removed (report %d, tree %d), and the -u image of %d bytes is not the default one of %d, which differs at %s",
			len(reported), len(deleted), len(used.image), len(def.image), firstDifference(used.image, def.image))
	}
	if nothing && bytes.Equal(used.image, def.image) {
		o.identical = true
	}
	_, pinnedLarger := c.larger[p.name]
	switch larger := len(used.image) > len(def.image); {
	case larger && pinnedLarger:
		o.larger = true
	case larger:
		fail("the -u image is %d bytes, larger than the default one of %d", len(used.image), len(def.image))
	case pinnedLarger:
		fail("the program is in the list of those whose -u image is larger, and it is not: %d bytes against the default %d", len(used.image), len(def.image))
	}
	return o
}

// verboseRemoval is a line of the report that names one removal.
var verboseRemoval = regexp.MustCompile(`(?m)^[^\r\n]*: Verbose- (Removed [^\r\n]*)\r?$`)

// reportedRemovals are the removals the compile itemised under -v.
func reportedRemovals(stdout []byte) []string {
	var lines []string
	for _, m := range verboseRemoval.FindAllSubmatch(stdout, -1) {
		lines = append(lines, string(m[1]))
	}
	return lines
}

// deletedRemovals are the removals the tool deleted, as the report words them.
// A VAR statement is not a removal of its own: its variables are.
func deletedRemovals(res *prunetree.Result) []string {
	var lines []string
	for _, it := range res.Removed {
		switch it.Node.Kind {
		case dce.VarStatement:
			continue
		case dce.DatRegion:
			lines = append(lines, "Removed "+it.Node.Kind.String()+" at "+it.At.Pos().String())
		default:
			lines = append(lines, "Removed "+it.Node.Kind.String()+" "+it.Node.Name+" at "+it.At.Pos().String())
		}
	}
	return lines
}

// firstDifference says where two images first differ.
func firstDifference(a, b []byte) string {
	for i := 0; i < min(len(a), len(b)); i++ {
		if a[i] != b[i] {
			return fmt.Sprintf("byte %d (%#02x, %#02x)", i, a[i], b[i])
		}
	}
	return fmt.Sprintf("byte %d (the shorter ends)", min(len(a), len(b)))
}

// legATotals sums what the leg found over the programs of one chip.
type legATotals struct {
	programs, removedSome, removedItems, identical atomic.Int64
	unwritable, pinned, larger, refused            atomic.Int64
	alignedPrograms, alignedItems                  atomic.Int64
	sites                                          [dce.RunTime + 1]atomic.Int64

	mu                                         sync.Mutex
	unwritableNames, largerNames, refusedNames []string
}

func (l *legATotals) add(name string, o legAOutcome) {
	l.programs.Add(1)
	l.removedItems.Add(int64(o.removed))
	if o.removed > 0 {
		l.removedSome.Add(1)
	}
	if o.identical {
		l.identical.Add(1)
	}
	if o.aligned > 0 {
		l.alignedPrograms.Add(1)
		l.alignedItems.Add(int64(o.aligned))
	}
	if o.unwritable {
		l.unwritable.Add(1)
		l.mu.Lock()
		l.unwritableNames = append(l.unwritableNames, name)
		l.mu.Unlock()
	}
	if o.pinned {
		l.pinned.Add(1)
	}
	if o.larger {
		l.larger.Add(1)
		l.mu.Lock()
		l.largerNames = append(l.largerNames, name)
		l.mu.Unlock()
	}
	if o.refused {
		l.refused.Add(1)
		l.mu.Lock()
		l.refusedNames = append(l.refusedNames, name)
		l.mu.Unlock()
	}
	for class, n := range o.sites {
		l.sites[class].Add(int64(n))
	}
}

// report is the summary of the leg on one chip: how many programs were
// checked, in how many something was removed and in how many nothing was and the
// image is the default one; what could not be written; and the exposure sites by
// class.
func (l *legATotals) report(target string, elapsed time.Duration) string {
	if l.programs.Load() == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s pruned programs: %d programs, -u image equal to the pruned tree's default image in each; %d removed something (%d removals), %d removed nothing and equal the default image, %d trees unwritable (%d pinned), %d larger than default (pinned), %d refused by default (pinned), %d keep %d variables for the alignment of a later one, in %s\n",
		target, l.programs.Load(), l.removedSome.Load(), l.removedItems.Load(), l.identical.Load(), l.unwritable.Load(), l.pinned.Load(), l.larger.Load(), l.refused.Load(),
		l.alignedPrograms.Load(), l.alignedItems.Load(), seconds(elapsed))
	slices.Sort(l.refusedNames)
	for _, name := range l.refusedNames {
		fmt.Fprintf(&b, "  refused by default: %s\n", name)
	}
	slices.Sort(l.unwritableNames)
	for _, name := range l.unwritableNames {
		fmt.Fprintf(&b, "  unwritable: %s\n", name)
	}
	slices.Sort(l.largerNames)
	for _, name := range l.largerNames {
		fmt.Fprintf(&b, "  larger than default: %s\n", name)
	}
	var total int64
	for class := dce.Inside; class <= dce.RunTime; class++ {
		total += l.sites[class].Load()
	}
	fmt.Fprintf(&b, "%s exposure sites: %d (%s %d, %s %d, %s %d)\n", target, total,
		dce.Inside, l.sites[dce.Inside].Load(), dce.Crossing, l.sites[dce.Crossing].Load(), dce.RunTime, l.sites[dce.RunTime].Load())
	return b.String()
}

// committedLegA is the leg on runner with the real tool and the committed lists.
func committedLegA(runner Runner) legACheck {
	return legACheck{runner: runner, prune: prunetree.Prune, pinned: legAPinned, larger: legALarger, refused: legARefused}
}

// legARunner is the compiler the leg runs for chip, from the path the variable
// says: the in-process compiler when it is unset. It is nil, with the reason,
// when the compiler is not PNut-Fusion's own.
func legARunner(t *testing.T, runner Runner) (Runner, string) {
	t.Helper()
	runner = Identify(runner)
	if !isOwn(runner) {
		return nil, runner.Name() + " does not report PNut-Fusion's own name: the pruned-program leg runs only for it"
	}
	if _, external := runner.(Identified); external {
		requireOwnVersion(t, runner)
	}
	return runner, ""
}

// TestPrunedProgramsOfTheCorpus is the pruned-program leg over every program of
// both corpora that makes an image.
//
//	PNUT_FUSION_REGRESS=1 go -C internal/regress test -run '^TestPrunedProgramsOfTheCorpus$'
func TestPrunedProgramsOfTheCorpus(t *testing.T) {
	if os.Getenv("PNUT_FUSION_REGRESS") == "" {
		t.Skip("regression suite is opt-in: set PNUT_FUSION_REGRESS=1 (see make regress)")
	}
	var p2Runner Runner = InProcess{Bare: true}
	if path := os.Getenv("PNUT_FUSION_COMPILER"); path != "" {
		p2Runner = External{Path: path}
	}
	p2Runner, skip := legARunner(t, p2Runner)
	if skip != "" {
		t.Skip(skip)
	}
	p1Runner, p1Skip, err := p1Compiler(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	if p1Skip == "" {
		if p1Runner, p1Skip = legARunner(t, p1Runner); p1Skip != "" {
			t.Skip(p1Skip)
		}
	}
	var p2, p1 legATotals
	var p2Time, p1Time atomic.Int64
	t.Cleanup(func() {
		fmt.Print(p2.report(TargetP2.Name, time.Duration(p2Time.Load())))
		fmt.Print(p1.report(TargetP1.Name, time.Duration(p1Time.Load())))
	})
	t.Run("P2", func(t *testing.T) {
		start := time.Now()
		t.Cleanup(func() { p2Time.Store(int64(time.Since(start))) })
		checkP2Programs(t, committedLegA(p2Runner), &p2)
	})
	t.Run("P1", func(t *testing.T) {
		start := time.Now()
		t.Cleanup(func() { p1Time.Store(int64(time.Since(start))) })
		checkP1Programs(t, committedLegA(p1Runner), &p1)
	})
}

// legAP2Options are the options of a P2 suite's command line that change the
// program the compile makes: -d and the defines and undefines. The others
// choose reports and extra outputs.
func legAP2Options(args []string, dir string) (includes, defines, options []string) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-d":
			options = append(options, "-d")
		case "-D", "-U", "-I":
			if i+1 >= len(args) {
				continue
			}
			i++
			switch args[i-1] {
			case "-D":
				defines = append(defines, args[i])
			case "-U":
				options = append(options, "-U", args[i])
			default:
				includes = append(includes, args[i])
			}
		}
	}
	for i, inc := range includes {
		if !filepath.IsAbs(inc) {
			includes[i] = filepath.Join(dir, inc)
		}
	}
	return includes, defines, options
}

// checkP2Programs checks every image-producing program of the P2 corpus, the
// ones TestP2Analysis marks, with the leg's check.
func checkP2Programs(t *testing.T, c legACheck, totals *legATotals) {
	t.Helper()
	forP2Programs(t, func(t *testing.T, p legAProgram) { settleLegA(t, c, p, totals) })
}

// forP2Programs calls visit for every image-producing program of the P2 corpus,
// each in a parallel subtest of its own, staged in a folder of its own.
func forP2Programs(t *testing.T, visit func(*testing.T, legAProgram)) {
	seen := make(map[string]bool)
	for _, suite := range append(slices.Clone(P2Suites), analysisSuites...) {
		var cases []string
		src := filepath.Join(corpusRoot, suite.Dir)
		for _, file := range suiteFiles(t, suite, src) {
			gold := strings.TrimSuffix(file, ".spin2") + ".bin.GOLD"
			if exists(gold) && !seen[gold] {
				seen[gold] = true
				cases = append(cases, caseName(src, file))
			}
		}
		if len(cases) == 0 {
			continue
		}
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			dir := stageCorpus(t, suite.Dir)
			for _, file := range suiteFiles(t, suite, dir) {
				name := caseName(dir, file)
				if !slices.Contains(cases, name) {
					continue
				}
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					base := strings.TrimSuffix(filepath.Base(file), ".spin2")
					includes, defines, options := legAP2Options(suite.Args(base, filepath.Dir(file)), filepath.Dir(file))
					p := legAProgram{
						name: TargetP2.Name + "/" + suite.Name + "/" + name,
						dir:  filepath.Dir(file), top: filepath.Base(file),
						includes: includes, defines: defines, options: options,
					}
					visit(t, p)
				})
			}
		})
	}
}

// settleLegA checks one program, adds what it found to totals, and fails t with
// each problem.
func settleLegA(t *testing.T, c legACheck, p legAProgram, totals *legATotals) {
	t.Helper()
	o := c.check(t, p)
	totals.add(p.name, o)
	for _, failure := range o.failures(p.name) {
		t.Error(failure)
	}
}

// failures are the problems, each naming the program.
func (o legAOutcome) failures(name string) []string {
	out := make([]string, len(o.problems))
	for i, problem := range o.problems {
		out[i] = name + ": " + problem
	}
	return out
}

// checkP1Programs checks every image-producing program of the P1 corpus with the
// leg's check.
func checkP1Programs(t *testing.T, c legACheck, totals *legATotals) {
	t.Helper()
	forP1Programs(t, func(t *testing.T, p legAProgram) { settleLegA(t, c, p, totals) })
}

// forP1Programs calls visit for every image-producing program of the P1 corpus:
// the runs TestP1Analysis marks, each program once however many runs compile it,
// in a parallel subtest of its own. A run asking for the alternative
// preprocessor has no form on the command line the leg uses, and is skipped when
// no other run compiles its program.
func forP1Programs(t *testing.T, visit func(*testing.T, legAProgram)) {
	root := p1CorpusRoot(t)
	for _, suite := range P1Suites {
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			area := filepath.Join(root, suite.Dir)
			m, err := p1run.Load(area, suite.Kind)
			if err != nil {
				t.Fatal(err)
			}
			seen := make(map[string]bool)
			var noForm []string
			for _, cs := range m.Cases {
				for _, run := range cs.Runs {
					names, err := p1run.NamesOf(run, suite.Kind)
					if err != nil {
						t.Fatal(err)
					}
					leg := p1Leg{area: area, kind: suite.Kind, m: m, c: cs, run: run}
					if _, ok, err := leg.read(names.Image, true); err != nil {
						t.Fatal(err)
					} else if run.Raw || !run.Has(p1corpus.Quiet) || run.Has(p1corpus.Unused) || names.Format != p1run.FormatBinary || !ok {
						continue
					}
					if run.Has(p1corpus.AltPreprocessor) {
						noForm = append(noForm, cs.Name+"/"+run.ID())
						continue
					}
					var options []string
					if run.Has(p1corpus.NoPreprocessor) {
						options = []string{"--no-preprocess"}
					}
					for _, size := range run.Values(p1corpus.EepromSize) {
						options = append(options, "-M", size)
					}
					key := strings.Join(slices.Concat([]string{cs.Name, run.Dir, run.Top}, run.Values(p1corpus.Include), []string{"|"}, run.Values(p1corpus.Define), options), "\x00")
					if seen[key] {
						continue
					}
					seen[key] = true
					t.Run(cs.Name+"/"+run.ID(), func(t *testing.T) {
						t.Parallel()
						work, err := p1run.Stage(area, m, cs, run, t.TempDir())
						if err != nil {
							t.Fatal(err)
						}
						var includes []string
						for _, inc := range run.Values(p1corpus.Include) {
							includes = append(includes, filepath.Join(work, filepath.FromSlash(inc)))
						}
						top := filepath.Join(work, filepath.FromSlash(run.Top))
						p := legAProgram{
							name: TargetP1.Name + "/" + suite.Name + "/" + cs.Name + "/" + run.ID(),
							dir:  filepath.Dir(top), top: filepath.Base(top),
							includes: includes, defines: run.Values(p1corpus.Define), options: options,
							corrects: run.Corrects,
						}
						visit(t, p)
					})
				}
			}
			for _, name := range noForm {
				t.Logf("%s: %s: asks for the alternative preprocessor, which the leg's command line has no form for", suite.Name, name)
			}
		})
	}
}
