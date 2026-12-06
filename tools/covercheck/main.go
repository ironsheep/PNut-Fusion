// Command covercheck judges a coverage run of the whole certification set
// against the committed review of unexecuted blocks, coverage/reviewed.json.
// It is a developer tool run by make coverage-check, make coverage-report and
// make release-gate, and lives outside cmd/ so release builds never ship it.
//
// Every block with a zero count is keyed {file, enclosing function, normalized
// text}: the text is the block's source reduced to tokens, so edits elsewhere
// in the file, reformatting and comments do not disturb it. A key is reviewed
// when reviewed.json has an entry for it, in one of three classes:
//
//	needs-test    a test could reach it and none does yet
//	defensive     a guard no valid or invalid source can fire
//	host-failure  an operating-system or I/O failure
//
// Exit status of the check:
//
//	0  every unexecuted block is reviewed
//	1  a block is unexecuted and not reviewed
//	2  the run is not evaluable: no profile or stamp, a filtered run, a profile
//	   that does not match the tree, an unreadable review
//	3  a reviewed entry has an unknown class or no real reason
//
// Entries whose block no longer exists are stale and do not fail. There is no
// percentage threshold. The coverage percentage is the go tool cover -func
// total to one decimal place, taken from the file given with -func.
//
// Other modes:
//
//	-emit-unlisted         write the unreviewed blocks as entries to classify
//	-merge-reviewed FILE   merge a classified entries file into the review
//	-report DIR            write the HTML report for -version under DIR
//	-summary               print the release-gate summary line
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// options are the parsed command line.
type options struct {
	in            inputs
	stats         string
	emitUnlisted  bool
	mergeReviewed string
	report        string
	version       string
	summary       bool
}

func parseFlags(args []string, errw io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("covercheck", flag.ContinueOnError)
	fs.SetOutput(errw)
	fs.StringVar(&o.in.root, "root", ".", "repository root; profile files and the review are read relative to it")
	fs.StringVar(&o.in.profile, "profile", "dist/coverage/coverage.out", "merged coverage profile")
	fs.StringVar(&o.in.funcFile, "func", "dist/coverage/func.txt", "go tool cover -func output of the profile")
	fs.StringVar(&o.in.stamp, "stamp", "dist/coverage/run.stamp", "record of the command make coverage ran")
	fs.StringVar(&o.in.reviewed, "reviewed", "coverage/reviewed.json", "the review of unexecuted blocks")
	fs.StringVar(&o.stats, "stats", "dist/coverage/stats.txt", "record of a clean check: written by the check, read by the report and the summary")
	fs.BoolVar(&o.emitUnlisted, "emit-unlisted", false, "write the unreviewed blocks as entries to classify, and exit 0")
	fs.StringVar(&o.mergeReviewed, "merge-reviewed", "", "merge the classified entries in `file` into the review")
	fs.StringVar(&o.report, "report", "", "write the HTML report under `dir`; needs -version")
	fs.StringVar(&o.version, "version", "", "the release the report or summary is for")
	fs.BoolVar(&o.summary, "summary", false, "print the release-gate summary line; needs -version")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() != 0 {
		return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	return o, nil
}

// run executes one invocation and returns its exit status.
func run(args []string, out, errw io.Writer) int {
	o, err := parseFlags(args, errw)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintf(errw, "covercheck: %v\n", err)
		}
		return exitNotEvaluable
	}
	// Paths are relative to the root unless absolute.
	for _, p := range []*string{&o.in.profile, &o.in.funcFile, &o.in.stamp, &o.in.reviewed, &o.stats} {
		if !filepath.IsAbs(*p) {
			*p = filepath.Join(o.in.root, *p)
		}
	}
	if o.report != "" && !filepath.IsAbs(o.report) {
		o.report = filepath.Join(o.in.root, o.report)
	}
	var code int
	switch {
	case o.mergeReviewed != "":
		code = runMerge(o, out, errw)
	case o.summary:
		code = runSummary(o, out, errw)
	case o.report != "":
		code = runReport(o, out, errw)
	default:
		code = runCheck(o, out, errw)
	}
	return code
}

func fail(errw io.Writer, err error) int {
	_, _ = fmt.Fprintf(errw, "covercheck: %v\n", err)
	var e *exitError
	if errors.As(err, &e) {
		return e.code
	}
	return exitNotEvaluable
}

// runCheck is the check proper, and -emit-unlisted.
func runCheck(o options, out, errw io.Writer) int {
	// A stale record must never outlive a check that did not pass.
	if err := os.Remove(o.stats); err != nil && !os.IsNotExist(err) {
		return fail(errw, notEvaluable("%v", err))
	}
	o.in.allowNoReview = o.emitUnlisted
	ev, err := evaluate(o.in)
	if err != nil {
		return fail(errw, err)
	}
	unreviewed := ev.unreviewed()
	if o.emitUnlisted {
		entries := make([]entry, 0, len(unreviewed))
		for _, g := range unreviewed {
			entries = append(entries, entry{key: g.key, At: g.at()})
		}
		body, err := marshalEntries(entries, "  ")
		if err != nil {
			return fail(errw, err)
		}
		_, _ = fmt.Fprintf(out, "{\n \"entries\": [\n%s ]\n}\n", body)
		return exitReviewed
	}
	if len(unreviewed) > 0 {
		const show = 40
		_, _ = fmt.Fprintf(errw, "covercheck: %d unexecuted blocks are not reviewed in %s:\n", len(unreviewed), o.in.reviewed)
		for i, g := range unreviewed {
			if i == show {
				_, _ = fmt.Fprintf(errw, "  ... and %d more\n", len(unreviewed)-show)
				break
			}
			_, _ = fmt.Fprintf(errw, "  %s %s: %s\n", g.at(), g.key.Func, g.key.Text)
		}
		_, _ = fmt.Fprintln(errw, "covercheck: add a test that executes them, or classify them (-emit-unlisted, then -merge-reviewed)")
		return exitUnreviewed
	}
	s := statsOf(ev)
	if err := writeStats(o.stats, s); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	_, _ = fmt.Fprintf(out, "coverage %s%%; %d unexecuted blocks, all reviewed: %d needs-test, %d defensive, %d host-failure; %d reviewed entries, %d stale\n",
		s.coverage, len(ev.gaps), s.needsTest, s.defensive, s.hostFailure, len(ev.review.Entries), stale(ev))
	return exitReviewed
}

// stale counts the reviewed entries whose block is no longer unexecuted.
func stale(ev *evaluation) int {
	live := map[key]bool{}
	for _, g := range ev.gaps {
		live[g.key] = true
	}
	n := 0
	for _, e := range ev.review.Entries {
		if !live[e.key] {
			n++
		}
	}
	return n
}

func runMerge(o options, out, errw io.Writer) int {
	added, updated, problems, err := mergeReviewed(o.in.reviewed, o.mergeReviewed)
	switch {
	case err != nil:
		return fail(errw, notEvaluable("%v", err))
	case len(problems) > 0:
		_, _ = fmt.Fprintf(errw, "covercheck: %s is not merged: %d entries are not properly classified:\n  %s\n", o.mergeReviewed, len(problems), strings.Join(problems, "\n  "))
		return exitEntryNoReason
	}
	_, _ = fmt.Fprintf(out, "merged into %s: %d added, %d updated\n", o.in.reviewed, added, updated)
	return exitReviewed
}
