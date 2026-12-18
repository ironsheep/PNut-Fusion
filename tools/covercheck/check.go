package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// exitError carries the exit status a failure maps to.
type exitError struct {
	code int
	msg  string
}

func (e *exitError) Error() string { return e.msg }

// notEvaluable is the failure of a run the check cannot judge (exit 2).
func notEvaluable(format string, args ...any) error {
	return &exitError{code: exitNotEvaluable, msg: fmt.Sprintf(format, args...)}
}

// The exit statuses of the check.
const (
	exitReviewed      = 0 // every unexecuted block is reviewed
	exitUnreviewed    = 1 // a block is not
	exitNotEvaluable  = 2 // the run cannot be judged
	exitEntryNoReason = 3 // a reviewed entry has a bad class or no reason
)

// exitWorse is the exit status of a comparison that found a figure, a name or a
// form worse than at the last release.
const exitWorse = 1

// inputs names what one evaluation reads.
type inputs struct {
	root     string
	profile  string
	funcFile string // go tool cover -func output
	stamp    string
	// gcov is the folder of a make p1-refcover report. When it is set, the
	// run judged is that report's, and profile, funcFile and stamp are unused.
	gcov     string
	reviewed string
	// allowNoReview lets a missing reviewed file stand for an empty review,
	// which is how a first review begins.
	allowNoReview bool
}

// measurement is a coverage run read from its files, before its unexecuted
// units are keyed: the Go profile make coverage writes, or the gcov lines of
// OpenSpin make p1-refcover writes.
type measurement interface {
	// coverage is the run's figure, to one decimal place, with no percent sign.
	coverage() string
	regions() []region
	// unexecuted keys every unit the run never executed. Its errors are
	// *exitError values.
	unexecuted() ([]unit, error)
	wording() wording
}

// unit is one unexecuted piece of a run, a block or a line, keyed, and the
// line it starts on.
type unit struct {
	key  key
	line int
}

// wording is how the check's messages name a run's figure and its gaps.
type wording struct {
	headline string // the figure, as a passing check's line begins
	gaps     string // what the unexecuted units are, in the plural
	remedy   string // how an unreviewed gap is closed
}

// evaluation is the judged run.
type evaluation struct {
	coverage string // the run's figure, one decimal, no percent sign
	regions  []region
	gaps     []gap // every distinct unexecuted key, in key order
	review   reviewFile
	words    wording
}

func (ev *evaluation) unreviewed() []gap {
	var out []gap
	for _, g := range ev.gaps {
		if g.entry == nil {
			out = append(out, g)
		}
	}
	return out
}

// count returns how many unexecuted keys the review puts in class.
func (ev *evaluation) count(class string) int {
	n := 0
	for _, g := range ev.gaps {
		if g.entry != nil && g.entry.Class == class {
			n++
		}
	}
	return n
}

var totalLine = regexp.MustCompile(`(?m)^total:\s+\(statements\)\s+(\d+\.\d)%\s*$`)

// filterFlags are go test flags that select part of the certification set.
var filterFlags = map[string]bool{"run": true, "skip": true, "short": true}

// checkStamp reads the record make coverage wrote of the command it ran and
// returns the packages it covered. A run that was filtered, or that did not
// run the regression suites, is not evaluable.
func checkStamp(text string) ([]string, error) {
	cmd, ok := strings.CutPrefix(strings.TrimSpace(text), "cmd: ")
	if !ok {
		return nil, notEvaluable("the run stamp has no 'cmd:' line")
	}
	fields := strings.Fields(cmd)
	var pkgs []string
	regress, diff, mode := false, false, false
	for _, f := range fields {
		switch {
		case f == "PNUT_FUSION_REGRESS=1":
			regress = true
		case strings.HasPrefix(f, "PNUT_FUSION_DIFF=") && len(f) > len("PNUT_FUSION_DIFF="):
			diff = true
		case strings.HasPrefix(f, "-covermode="):
			mode = true
		case strings.HasPrefix(f, "-coverpkg="):
			pkgs = strings.Split(strings.TrimPrefix(f, "-coverpkg="), ",")
		}
		// GOFLAGS=-run=X is a flag too, written in its environment form.
		if name, flag := testFlagName(strings.TrimPrefix(f, "GOFLAGS=")); flag && filterFlags[name] {
			return nil, notEvaluable("the run was filtered (%s); coverage is judged only over the whole certification set", f)
		}
	}
	switch {
	case !regress || !diff:
		return nil, notEvaluable("the run did not enable the regression suites (PNUT_FUSION_REGRESS=1 and PNUT_FUSION_DIFF=<pnut-ts>)")
	case !mode || len(pkgs) == 0:
		return nil, notEvaluable("the run has no -covermode or -coverpkg")
	case fields[len(fields)-1] != "./...":
		return nil, notEvaluable("the run did not cover ./... (it ended with %q)", fields[len(fields)-1])
	}
	return pkgs, nil
}

// testFlagName returns the name of a go test flag word such as -run=X,
// -test.short or --skip, and whether the word is a flag at all.
func testFlagName(word string) (string, bool) {
	rest := strings.TrimLeft(word, "-")
	if rest == word || rest == "" {
		return "", false
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(rest, "test."), "=")
	return name, true
}

// evaluate judges the run against the review: it reads the run, then the
// review, and keys the run's unexecuted units last, so a review that is not
// properly reviewed is reported before a run that does not match its source.
// The errors it returns are *exitError values.
func evaluate(in inputs) (*evaluation, error) {
	var m measurement
	var err error
	if in.gcov != "" {
		m, err = readGcovRun(in)
	} else {
		m, err = readGoRun(in)
	}
	if err != nil {
		return nil, err
	}
	review, err := loadCheckedReview(in, m.wording())
	if err != nil {
		return nil, err
	}
	units, err := m.unexecuted()
	if err != nil {
		return nil, err
	}
	return &evaluation{coverage: m.coverage(), regions: m.regions(), gaps: gapsOf(units, review.index()), review: review, words: m.wording()}, nil
}

// loadCheckedReview reads the review and requires every entry to be properly
// reviewed. words names the run's gaps in its messages.
func loadCheckedReview(in inputs, words wording) (reviewFile, error) {
	review, exists, err := loadReview(in.reviewed)
	switch {
	case err != nil:
		return reviewFile{}, notEvaluable("%v", err)
	case !exists && !in.allowNoReview:
		return reviewFile{}, notEvaluable("%s does not exist; classify the %s first (-emit-unlisted, -merge-reviewed)", in.reviewed, words.gaps)
	}
	if problems := review.problems(); len(problems) > 0 {
		return reviewFile{}, &exitError{code: exitEntryNoReason, msg: fmt.Sprintf("%s: %d reviewed entries are not properly reviewed:\n  %s", in.reviewed, len(problems), strings.Join(problems, "\n  "))}
	}
	return review, nil
}

// goRun is a Go coverage profile of the certification set.
type goRun struct {
	root   string
	figure string // the go tool cover -func total
	blocks []block
}

// readGoRun reads the profile, the go tool cover -func output and the stamp
// make coverage wrote, and refuses a run that is not evaluable.
func readGoRun(in inputs) (*goRun, error) {
	stamp, err := os.ReadFile(in.stamp)
	if err != nil {
		return nil, notEvaluable("no run stamp: %v (run make coverage first)", err)
	}
	pkgs, err := checkStamp(string(stamp))
	if err != nil {
		return nil, err
	}
	funcText, err := os.ReadFile(in.funcFile)
	if err != nil {
		return nil, notEvaluable("no go tool cover -func output: %v", err)
	}
	m := totalLine.FindStringSubmatch(string(funcText))
	if m == nil {
		return nil, notEvaluable("%s has no 'total: (statements) N.N%%' line", in.funcFile)
	}
	module, err := moduleOf(in.root)
	if err != nil {
		return nil, notEvaluable("%v", err)
	}
	f, err := os.Open(in.profile)
	if err != nil {
		return nil, notEvaluable("no coverage profile: %v", err)
	}
	defer func() { _ = f.Close() }()
	_, blocks, err := readProfile(f, module)
	if err != nil {
		return nil, notEvaluable("%s: %v", in.profile, err)
	}
	if missing := missingPackages(pkgs, blocks, module); len(missing) > 0 {
		return nil, notEvaluable("the profile has no block of %s, which the run covered: it is not this run's profile", strings.Join(missing, ", "))
	}
	return &goRun{root: in.root, figure: m[1], blocks: blocks}, nil
}

func (r *goRun) coverage() string  { return r.figure }
func (r *goRun) regions() []region { return regions(r.blocks) }

func (r *goRun) wording() wording {
	return wording{
		headline: "coverage " + r.figure + "%",
		gaps:     "unexecuted blocks",
		remedy:   "add a test that executes them, or classify them (-emit-unlisted, then -merge-reviewed)",
	}
}

// unexecuted keys the zero-count blocks from the source tree.
func (r *goRun) unexecuted() ([]unit, error) {
	kr := newKeyer(r.root)
	var units []unit
	for _, b := range r.blocks {
		if b.count != 0 {
			continue
		}
		k, err := kr.keyOf(b)
		if err != nil {
			return nil, notEvaluable("the profile does not match the tree: %v", err)
		}
		units = append(units, unit{key: k, line: b.startLine})
	}
	return units, nil
}

// missingPackages names the covered packages that have no block in the profile.
func missingPackages(pkgs []string, blocks []block, module string) []string {
	have := map[string]bool{}
	for _, b := range blocks {
		have[module+"/"+path.Dir(b.file)] = true
	}
	var missing []string
	for _, p := range pkgs {
		if !have[p] {
			missing = append(missing, p)
		}
	}
	return missing
}

// gapsOf groups the unexecuted units by key, in key order, and attaches the
// review's entries from idx.
func gapsOf(units []unit, idx map[key]*entry) []gap {
	byKey := map[key]*gap{}
	var order []key
	for _, u := range units {
		g := byKey[u.key]
		if g == nil {
			g = &gap{key: u.key, line: u.line, entry: idx[u.key]}
			byKey[u.key] = g
			order = append(order, u.key)
		}
		g.blocks++
		if u.line < g.line {
			g.line = u.line
		}
	}
	sort.Slice(order, func(i, j int) bool { return order[i].less(order[j]) })
	gaps := make([]gap, 0, len(order))
	for _, k := range order {
		gaps = append(gaps, *byKey[k])
	}
	return gaps
}

// stats is the record of a run's figures that the summary line and
// tools/coverage-row.sh read. A clean check writes it, and the report writes it
// with the language's names and forms, of both chips together.
type stats struct {
	coverage      string
	needsTest     int
	defensive     int
	hostFailure   int
	notClassified int
	names, forms  count
}

func (s stats) text() string {
	text := fmt.Sprintf("coverage: %s\nneeds-test: %d\ndefensive: %d\nhost-failure: %d\nnot-classified: %d\n", s.coverage, s.needsTest, s.defensive, s.hostFailure, s.notClassified)
	if s.names.all > 0 {
		text += fmt.Sprintf("names: %v\nforms: %v\n", s.names, s.forms)
	}
	return text
}

func statsOf(ev *evaluation) stats {
	return stats{coverage: ev.coverage, needsTest: ev.count(classNeedsTest), defensive: ev.count(classDefensive),
		hostFailure: ev.count(classHostFailure), notClassified: len(ev.unreviewed())}
}

func writeStats(file string, s stats) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(s.text()), 0o644)
}

// readStats parses the file writeStats made.
func readStats(file string) (stats, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return stats{}, notEvaluable("no record of the run's figures: %v (run make coverage-report first)", err)
	}
	var s stats
	seen := 0
	for _, l := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(l, ": ")
		if !ok {
			continue
		}
		var n *int
		switch k {
		case "coverage":
			s.coverage = v
			seen++
			continue
		case "needs-test":
			n = &s.needsTest
		case "defensive":
			n = &s.defensive
		case "host-failure":
			n = &s.hostFailure
		case "not-classified":
			n = &s.notClassified
		case "names", "forms":
			c := &s.names
			if k == "forms" {
				c = &s.forms
			}
			if err := c.UnmarshalText([]byte(strings.Replace(v, " of ", "/", 1))); err != nil {
				return stats{}, notEvaluable("%s: %v", file, err)
			}
			continue
		default:
			continue
		}
		if _, err := fmt.Sscanf(v, "%d", n); err != nil {
			return stats{}, notEvaluable("%s: %q is not a count", file, l)
		}
		seen++
	}
	if seen != 5 {
		return stats{}, notEvaluable("%s is incomplete", file)
	}
	return s, nil
}
