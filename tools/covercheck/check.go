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

// inputs names what one evaluation reads.
type inputs struct {
	root     string
	profile  string
	funcFile string // go tool cover -func output
	stamp    string
	reviewed string
	// allowNoReview lets a missing reviewed file stand for an empty review,
	// which is how a first review begins.
	allowNoReview bool
}

// evaluation is the judged run.
type evaluation struct {
	coverage string // the go tool cover -func total, one decimal, no percent sign
	regions  []region
	gaps     []gap // every distinct unexecuted key, in key order
	review   reviewFile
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

// evaluate judges the run against the review. The errors it returns are
// *exitError values.
func evaluate(in inputs) (*evaluation, error) {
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

	review, exists, err := loadReview(in.reviewed)
	switch {
	case err != nil:
		return nil, notEvaluable("%v", err)
	case !exists && !in.allowNoReview:
		return nil, notEvaluable("%s does not exist; classify the unexecuted blocks first (-emit-unlisted, -merge-reviewed)", in.reviewed)
	}
	if problems := review.problems(); len(problems) > 0 {
		return nil, &exitError{code: exitEntryNoReason, msg: fmt.Sprintf("%s: %d reviewed entries are not properly reviewed:\n  %s", in.reviewed, len(problems), strings.Join(problems, "\n  "))}
	}

	gaps, err := unexecuted(in.root, blocks, review)
	if err != nil {
		return nil, notEvaluable("the profile does not match the tree: %v", err)
	}
	return &evaluation{coverage: m[1], regions: regions(blocks), gaps: gaps, review: review}, nil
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

// unexecuted keys the zero-count blocks and attaches the review's entries.
func unexecuted(root string, blocks []block, review reviewFile) ([]gap, error) {
	kr := newKeyer(root)
	idx := review.index()
	byKey := map[key]*gap{}
	var order []key
	for _, b := range blocks {
		if b.count != 0 {
			continue
		}
		k, err := kr.keyOf(b)
		if err != nil {
			return nil, err
		}
		g := byKey[k]
		if g == nil {
			g = &gap{key: k, line: b.startLine, entry: idx[k]}
			byKey[k] = g
			order = append(order, k)
		}
		g.blocks++
		if b.startLine < g.line {
			g.line = b.startLine
		}
	}
	sort.Slice(order, func(i, j int) bool { return order[i].less(order[j]) })
	gaps := make([]gap, 0, len(order))
	for _, k := range order {
		gaps = append(gaps, *byKey[k])
	}
	return gaps, nil
}

// stats is the record of a clean check that the report, the summary and
// tools/coverage-row.sh read.
type stats struct {
	coverage    string
	needsTest   int
	defensive   int
	hostFailure int
}

func (s stats) text() string {
	return fmt.Sprintf("coverage: %s\nneeds-test: %d\ndefensive: %d\nhost-failure: %d\n", s.coverage, s.needsTest, s.defensive, s.hostFailure)
}

func statsOf(ev *evaluation) stats {
	return stats{ev.coverage, ev.count(classNeedsTest), ev.count(classDefensive), ev.count(classHostFailure)}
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
		return stats{}, notEvaluable("no coverage-check record: %v (run make coverage-check first)", err)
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
		default:
			continue
		}
		if _, err := fmt.Sscanf(v, "%d", n); err != nil {
			return stats{}, notEvaluable("%s: %q is not a count", file, l)
		}
		seen++
	}
	if seen != 4 {
		return stats{}, notEvaluable("%s is incomplete", file)
	}
	return s, nil
}
