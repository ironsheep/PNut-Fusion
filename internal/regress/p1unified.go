package regress

import (
	"bytes"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// The unified leg carries out each P1 run a second time, on the unified
// command line (p1run.UnifiedArgs), and holds it to the run's goldens by
// what the run's class can be compared on. The goldens are OpenSpin's, so
// the leg compares what both command lines must agree on: the image, for a
// failing run the exit code and the error, and for a run that reports (-v,
// -v) the information of OpenSpin's report in the unified one (p1same.go). A
// run with no unified form, or whose outcome the unified command line rightly
// changes, is skipped by name, with its reason. A -u run is skipped: its goldens
// are OpenSpin's unused method elimination, which the unified -u does not follow.

// unifiedClass is how the unified leg compares a run.
type unifiedClass string

// The compared classes.
const (
	// unifiedImage is a run that writes an image: exit 0, and the image, the
	// .eeprom under -F or the .dat under --dat-only, equals the golden.
	unifiedImage unifiedClass = "image"
	// unifiedError is a run whose golden is a compile error: exit 1, and the
	// golden's error on stderr, with its file and line, line 1 when it has
	// none, as ownP1Error corrects it. A run
	// OpenSpin ends with "Too many files!" (exit 254), or with exit 0 and no
	// image, is in it with no message: only exit 1 is compared.
	unifiedError unifiedClass = "error"
	// unifiedPreprocessor is a run whose preprocessor reports an error, an
	// active #error among them, where OpenSpin goes on to its image: the unified
	// compile ends after the object that has it, exit 1 and no image, with the
	// preprocessor's errors and no other on stderr.
	unifiedPreprocessor unifiedClass = "preprocessor error"
	// unifiedTree is a -t run whose plain sibling has an image: --tree exits
	// 0 and writes the sibling's image. A -t run whose sibling fails is in
	// unifiedError, with the sibling's error.
	unifiedTree unifiedClass = "tree"
	// unifiedTreeAlone is a -t run with no plain sibling: --tree exits 0.
	unifiedTreeAlone unifiedClass = "tree, no sibling"
	// unifiedUsage is a run OpenSpin's command line rejects: exit 1.
	unifiedUsage unifiedClass = "usage error"
)

// unifiedClasses is every compared class, in the order the leg reports them.
var unifiedClasses = []unifiedClass{unifiedImage, unifiedError, unifiedPreprocessor, unifiedTree, unifiedTreeAlone, unifiedUsage}

// The reasons a run is skipped by the unified leg.
const (
	skipReferenceOnly = "-u: the goldens are OpenSpin's unused method elimination, which PNut-Fusion's -u does not follow"
	skipNoGolden      = "no golden: an entry of the ledger"
	skipHelp          = "raw -h: the unified help is its own transcript"
	skipOutputWhole   = "-o's value is taken whole: the unified -o takes the next word, a switch included"
	skipDefineValue   = "-D NAME=value: the unified command line refuses it"
	skipDefineAfterP  = "-p then -D: OpenSpin refuses the order; the unified command line has no order rule"
	skipAltRules      = "-a: OpenSpin's alternate preprocessor rules exist only under --openspin"
	skipSymbols       = "-s: no unified form"
	skipFiles         = "-f: no unified form; --archive is proved on its own"
	skipDocError      = "-d: the unified command line builds no documentation, so the error is the documentation's"
	skipUnplanned     = "no unified expectation is defined for the run's outcome"
)

// unifiedSkips is every reason, in the order the leg tests and reports them:
// a run with two reasons is skipped for the first.
var unifiedSkips = []string{skipReferenceOnly, skipNoGolden, skipHelp, skipOutputWhole, skipDefineValue, skipDefineAfterP, skipAltRules, skipSymbols, skipFiles, skipDocError, skipUnplanned}

// unifiedPlan is how the unified leg treats one run: skipped for a reason,
// or compared by its class on what the goldens say.
type unifiedPlan struct {
	skip  string // the reason the run is skipped; "" when it is compared
	class unifiedClass

	// err is the error the run must report, for unifiedError: the golden's, with
	// PNut-Fusion's own corrections of OpenSpin's text and place (ownP1Error),
	// its line 0 when it is of the object as a whole. item is the text of the
	// source it must blame. Either is empty when there is none to compare.
	err  listError
	item string
	// preErrors are the lines of stderr, for unifiedPreprocessor.
	preErrors []string
	// sibling is the plain run whose image a unifiedTree run must write.
	sibling p1corpus.Run
}

// openSpinError matches the first line of an error OpenSpin prints:
// "file(line:column) : error : message", or "file : error : message" for an
// error with no place (CompileSpin.cpp:159).
var openSpinError = regexp.MustCompile(`(?m)^(?:.*?\((\d+):\d+\)|.*?) : error : (.*)$`)

// unwritableOutput opens the message of PNut-Fusion's OpenSpin command line
// for an image it cannot write to its output file.
const unwritableOutput = "Unable to write output file "

// preprocessorErrors returns the errors in the stderr of an OpenSpin run that a
// unified compile reports before it ends: those up to an #error, which ends
// the reading of the file. An #error in a branch that is not taken is not
// reported. A run with errors in two objects has no case: the unified compile
// ends after the first object.
func preprocessorErrors(stderr []byte) []string {
	var lines []string
	for line := range strings.Lines(string(stderr)) {
		line = strings.TrimRight(line, "\r\n")
		m := preprocessorError.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		lines = append(lines, line)
		if strings.HasPrefix(m[3], "#error:") {
			break
		}
	}
	return lines
}

// unifiedPlan returns how the unified leg treats the leg's run, from the run
// and its goldens.
func (l p1Leg) unifiedPlan() unifiedPlan {
	skip := func(reason string) unifiedPlan { return unifiedPlan{skip: reason} }
	terms := l.terms()
	defines, definesAfterP := openSpinDefines(l.run)
	switch {
	case slices.Contains(terms, p1corpus.Unused):
		return skip(skipReferenceOnly)
	case l.run.NoGolden != 0:
		return skip(skipNoGolden)
	case l.run.Raw && slices.Equal(l.run.RawArgs, []string{"-h"}):
		return skip(skipHelp)
	case l.run.Raw && outputTakesSwitch(l.run.RawArgs):
		return skip(skipOutputWhole)
	case slices.ContainsFunc(defines, func(d string) bool { return strings.Contains(d, "=") }):
		return skip(skipDefineValue)
	case definesAfterP:
		return skip(skipDefineAfterP)
	case slices.Contains(terms, p1corpus.AltPreprocessor):
		return skip(skipAltRules)
	case slices.Contains(terms, p1corpus.Symbols):
		return skip(skipSymbols)
	case slices.Contains(terms, p1corpus.Files):
		return skip(skipFiles)
	}
	names, err := p1run.NamesOf(l.run, l.kind)
	if err != nil {
		return skip(skipUnplanned)
	}
	if slices.Contains(terms, p1corpus.Tree) {
		// --tree prints the tree and the build goes on, so the run ends as its
		// plain sibling does: with its image, or with its error.
		sibling, ok := l.treeSibling()
		if !ok {
			return unifiedPlan{class: unifiedTreeAlone}
		}
		leg := l
		leg.run = sibling
		switch plan := leg.unifiedPlan(); plan.class {
		case unifiedImage:
			return unifiedPlan{class: unifiedTree, sibling: sibling}
		case unifiedError, unifiedPreprocessor:
			return plan
		}
		return unifiedPlan{class: unifiedTreeAlone}
	}
	if stderr, ok := l.goldText(names.Stderr); ok {
		if errs := preprocessorErrors(stderr); len(errs) > 0 {
			return unifiedPlan{class: unifiedPreprocessor, preErrors: errs}
		}
	}
	_, hasImage := l.goldText(names.Image)
	exit := l.goldenExit(names, hasImage)
	text, ok := l.goldText(names.Errout)
	if !ok {
		text, _ = l.goldText(names.Stdout)
	}
	switch m := openSpinError.FindSubmatch(text); {
	case exit == 1 && m != nil && slices.Contains(terms, p1corpus.Doc) && !l.failsWithoutDoc():
		return skip(skipDocError)
	case exit == 1 && m != nil && l.topIsMissing():
		// The unified command line looks for the top file before it compiles,
		// and refuses one it does not find in the words of every other target.
		return unifiedPlan{class: unifiedError}
	case exit == 1 && m != nil && strings.HasPrefix(string(m[2]), unwritableOutput):
		// A compile whose image cannot be written: the unified command line
		// fails it as a P2 compile does, exit 1 with an error in its own words.
		return unifiedPlan{class: unifiedError}
	case exit == 1 && m != nil:
		e, ok := parseOpenSpinError(text)
		if !ok {
			return skip(skipUnplanned)
		}
		own, item := ownP1Error(l.area, l.c.Name, e)
		return unifiedPlan{class: unifiedError, err: own, item: item}
	case exit == 1 && bytes.HasPrefix(text, []byte(openSpinNoDatFile)):
		line, _, _ := strings.Cut(string(text), "\n")
		own, item := ownP1Error(l.area, l.c.Name, listError{Text: strings.TrimRight(line, " \r")})
		return unifiedPlan{class: unifiedError, err: own, item: item}
	case exit == 1 && !hasImage:
		return unifiedPlan{class: unifiedUsage}
	case exit == 0 && hasImage:
		return unifiedPlan{class: unifiedImage}
	case exit == p1run.ExitTooManyFiles, exit == 0 && !hasImage:
		// OpenSpin ends "Too many files!" with its own code, and ends a
		// compile whose image it cannot write with exit 0. The unified command
		// line fails both as a P2 compile does: exit 1 with an error, whose
		// text is its own, so it is not compared.
		return unifiedPlan{class: unifiedError}
	}
	return skip(skipUnplanned)
}

// outputTakesSwitch reports whether a raw run's -o is followed by a word that
// is itself a switch. OpenSpin takes that word as the output and reads it
// again as an option in its -D pass; the unified -o takes the next word
// whole, as pnut-ts does.
func outputTakesSwitch(args []string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-o" && strings.HasPrefix(args[i+1], "-") {
			return true
		}
	}
	return false
}

// terms are the neutral terms the leg's run names; a raw run's are read from
// its arguments.
func (l p1Leg) terms() []p1corpus.Term {
	if l.run.Raw {
		return p1run.ArgTerms(l.run.RawArgs)
	}
	terms := make([]p1corpus.Term, 0, len(l.run.Options))
	for _, o := range l.run.Options {
		terms = append(terms, o.Term)
	}
	return terms
}

// openSpinDefines returns the values of the run's defines, and whether one
// follows a no-preprocessor option, which OpenSpin refuses.
func openSpinDefines(run p1corpus.Run) (values []string, afterP bool) {
	noPreprocessor := false
	if !run.Raw {
		for _, o := range run.Options {
			switch o.Term {
			case p1corpus.NoPreprocessor:
				noPreprocessor = true
			case p1corpus.Define:
				values = append(values, o.Value)
				afterP = afterP || noPreprocessor
			}
		}
		return values, afterP
	}
	args := run.RawArgs
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case strings.HasPrefix(a, "-p"):
			noPreprocessor = true
		case strings.HasPrefix(a, "-D"):
			v := a[2:]
			if v == "" && i+1 < len(args) {
				i++
				v = args[i]
			}
			values = append(values, v)
			afterP = afterP || noPreprocessor
		}
	}
	return values, afterP
}

// treeSibling returns the plain run of the leg's -t run: the run of its case
// without -t (siblingWithout).
func (l p1Leg) treeSibling() (p1corpus.Run, bool) { return l.siblingWithout(p1corpus.Tree) }

// failsWithoutDoc reports whether the run's plain sibling, the run without -d,
// is a run whose compile fails: an error of the run is then one the unified
// compile finds without documentation.
func (l p1Leg) failsWithoutDoc() bool {
	sibling, ok := l.siblingWithout(p1corpus.Doc)
	if !ok {
		return false
	}
	leg := l
	leg.run = sibling
	plan := leg.unifiedPlan()
	return plan.skip == "" && plan.class == unifiedError
}

// siblingWithout returns the run of the leg's case that compiles the same top
// in the same folder with the same other options less term, and has a golden.
// -q is not one of them, since -t implies it.
func (l p1Leg) siblingWithout(term p1corpus.Term) (p1corpus.Run, bool) {
	others := func(run p1corpus.Run) []p1corpus.Option {
		var kept []p1corpus.Option
		for _, o := range run.Options {
			if o.Term != term && o.Term != p1corpus.Quiet {
				kept = append(kept, o)
			}
		}
		return kept
	}
	want := others(l.run)
	for _, r := range l.c.Runs {
		if r.Raw || r.NoGolden != 0 || r.Dir != l.run.Dir || r.Top != l.run.Top ||
			r.Has(term) || !slices.Equal(others(r), want) {
			continue
		}
		return r, true
	}
	return p1corpus.Run{}, false
}

// topIsMissing reports whether the run's top file is not one of the case's
// files.
func (l p1Leg) topIsMissing() bool {
	args, err := p1run.UnifiedArgs(l.run)
	if err != nil || len(args) == 0 {
		return false
	}
	top := path.Join(l.run.Dir, args[0])
	own := func(name string) bool { return path.Clean(name) == top }
	return !slices.ContainsFunc(l.c.Files, own) &&
		!slices.ContainsFunc(l.c.Generated, func(g p1corpus.Generated) bool { return own(g.Path) })
}

// goldenExit is the exit code the run's goldens record: its Exit golden, or
// 1 for a plain run with an Errout golden and 0 for one with an image; -1
// when they record none.
func (l p1Leg) goldenExit(names p1run.Names, hasImage bool) int {
	if text, ok := l.goldText(names.Exit); ok {
		if n, err := strconv.Atoi(string(bytes.TrimSpace(text))); err == nil {
			return n
		}
		return -1
	}
	if _, ok := l.goldText(names.Errout); ok {
		return 1
	}
	if hasImage {
		return 0
	}
	return -1
}

// goldText reads what the golden name of the leg's case says PNut-Fusion's
// compiler must produce, the only compiler the unified leg runs: the golden,
// or the expected file in its place (expectPath). It reports false when the
// run has no such golden, or when an .EXPECT-ABSENT file says the artifact is
// not produced.
func (l p1Leg) goldText(name string) ([]byte, bool) {
	data, ok, err := l.read(name, true)
	return data, ok && err == nil
}

// unifiedCount is how the unified leg treats the runs of a corpus: how many
// each class compares and each reason skips. Every run is in one of them.
type unifiedCount struct {
	compared map[unifiedClass]int
	skipped  map[string]int
	total    int
	// named are the runs the report names one by one, as "area/case [run]":
	// those with no unified expectation, and the -t runs with no sibling.
	named map[string][]string
}

// add counts the plan of the run id ("area/case [run]").
func (c *unifiedCount) add(id string, p unifiedPlan) {
	if c.compared == nil {
		c.compared, c.skipped, c.named = map[unifiedClass]int{}, map[string]int{}, map[string][]string{}
	}
	c.total++
	switch {
	case p.skip == skipUnplanned:
		c.named[p.skip] = append(c.named[p.skip], id)
	case p.class == unifiedTreeAlone:
		c.named[string(p.class)] = append(c.named[string(p.class)], id)
	}
	if p.skip != "" {
		c.skipped[p.skip]++
		return
	}
	c.compared[p.class]++
}

// sum returns the runs compared and the runs skipped.
func (c *unifiedCount) sum() (compared, skipped int) {
	for _, n := range c.compared {
		compared += n
	}
	for _, n := range c.skipped {
		skipped += n
	}
	return compared, skipped
}

// report is the leg's count, one line per class and per reason.
func (c *unifiedCount) report() string {
	compared, skipped := c.sum()
	var b strings.Builder
	fmt.Fprintf(&b, "%s unified leg: %d runs: %d compared, %d skipped\n", TargetP1.Name, c.total, compared, skipped)
	for _, class := range unifiedClasses {
		fmt.Fprintf(&b, "  compared, %s: %d\n", class, c.compared[class])
		for _, id := range c.named[string(class)] {
			fmt.Fprintf(&b, "    %s\n", id)
		}
	}
	for _, reason := range unifiedSkips {
		fmt.Fprintf(&b, "  skipped, %s: %d\n", reason, c.skipped[reason])
		for _, id := range c.named[reason] {
			fmt.Fprintf(&b, "    %s\n", id)
		}
	}
	return b.String()
}

// unifiedID names a run in the leg's report: "area/case [run]".
func unifiedID(area string, c p1corpus.Case, run p1corpus.Run) string {
	return area + "/" + c.Name + " [" + run.ID() + "]"
}

// countUnified classifies every run of every suite under root for the
// unified leg. It runs no compiler.
func countUnified(root string, suites []P1Suite) (unifiedCount, error) {
	var c unifiedCount
	for _, suite := range suites {
		area := filepath.Join(root, suite.Dir)
		m, err := p1run.Load(area, suite.Kind)
		if err != nil {
			return unifiedCount{}, err
		}
		for _, cs := range m.Cases {
			for _, run := range cs.Runs {
				c.add(unifiedID(suite.Name, cs, run), p1Leg{area: area, kind: suite.Kind, m: m, c: cs, run: run}.unifiedPlan())
			}
		}
	}
	return c, nil
}
