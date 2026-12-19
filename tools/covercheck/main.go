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
// With -gcov DIR it judges the reference compiler's coverage instead: the
// report make p1-refcover writes of the lines of OpenSpin the P1 corpus
// executes, against coverage/openspin-reviewed.json (make p1-coverage-check).
// Each line that is unexecuted, or partial (executed, with a block that never
// ran), is keyed {file, enclosing function, normalized line text} and must be
// reviewed in the same three classes, with the same exit statuses. A report
// of a selection of the corpus is not evaluable. The percentage is the share
// of lines executed, partial ones included.
//
// Other modes:
//
//	-emit-unlisted         write the unreviewed blocks as entries to classify
//	-list-stale            write the reviewed entries whose block is no longer
//	                       unexecuted
//	-merge-reviewed FILE   merge a classified entries file into the review
//	-report DIR            write the report for -version to its folder under
//	                       DIR, as Markdown: the languages' names and forms
//	                       that are covered, and the compiler's own code. DIR's
//	                       README.md shows the figures of every release. A block
//	                       with no review is reported and stops nothing
//	-language-report DIR   write the languages' pages alone, of a run of the
//	                       suites that measured no code (make language-coverage)
//	-compare               hold the run to the last release before -version, as
//	                       it is at its tag: exit 1 when the coverage of our
//	                       code, of OpenSpin or of a language's names or forms
//	                       is lower, or when a name or form covered then is not
//	                       covered now (make coverage-compare)
//	-summary               print the release-gate summary line
//	-generate-review FILE  with -gcov, write the review of OpenSpin's lines
//	                       from the region review TSVs given as arguments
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
	in             inputs
	stats          string
	emitUnlisted   bool
	listStale      bool
	mergeReviewed  string
	report         string
	language       string // the language record the suites wrote
	notes          string // the elements no reference compiler can judge
	openspin       string // the folder of the make p1-refcover report
	languageReport string
	historyDir     string // the folder of the releases' reports
	compare        bool
	version        string
	summary        bool
	generateReview string   // the review file -generate-review writes
	corpus         string   // the P1 corpus the review TSVs' cases are found in
	tsvs           []string // the review TSVs -generate-review reads
}

func parseFlags(args []string, errw io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("covercheck", flag.ContinueOnError)
	fs.SetOutput(errw)
	fs.StringVar(&o.in.root, "root", ".", "repository root; profile files and the review are read relative to it")
	fs.StringVar(&o.in.profile, "profile", "dist/coverage/coverage.out", "merged coverage profile")
	fs.StringVar(&o.in.funcFile, "func", "dist/coverage/func.txt", "go tool cover -func output of the profile")
	fs.StringVar(&o.in.stamp, "stamp", "dist/coverage/run.stamp", "record of the command make coverage ran")
	fs.StringVar(&o.in.gcov, "gcov", "", "judge the make p1-refcover report in `dir` instead of the Go profile")
	fs.StringVar(&o.in.reviewed, "reviewed", "coverage/reviewed.json", "the review of unexecuted blocks")
	fs.StringVar(&o.stats, "stats", "dist/coverage/stats.txt", "record of the run's figures: written by a clean check and by the report, read by the summary (with -gcov, default <dir>/stats.txt)")
	fs.StringVar(&o.language, "language", "dist/coverage/language.tsv", "the language record the regression suites wrote")
	fs.StringVar(&o.notes, "language-notes", "coverage/language-notes.json", "the names and forms no reference compiler can judge, each with the reason")
	fs.StringVar(&o.openspin, "openspin", "dist/p1-refcover", "the make p1-refcover report in `dir`, for the report's OpenSpin figure")
	fs.StringVar(&o.languageReport, "language-report", "", "write the pages of the language record alone under `dir`, and print their summary")
	fs.BoolVar(&o.compare, "compare", false, "compare the run with the last release before -version, and exit 1 when anything is worse")
	fs.StringVar(&o.historyDir, "history", "docs/coverage", "with -language-report and -compare, the releases' reports in `dir`")
	fs.BoolVar(&o.emitUnlisted, "emit-unlisted", false, "write the unreviewed blocks as entries to classify, and exit 0")
	fs.BoolVar(&o.listStale, "list-stale", false, "write the reviewed entries whose block no longer goes unexecuted, and exit 0")
	fs.StringVar(&o.mergeReviewed, "merge-reviewed", "", "merge the classified entries in `file` into the review")
	fs.StringVar(&o.report, "report", "", "write the release's report under `dir`; needs -version")
	fs.StringVar(&o.version, "version", "", "the release the report or summary is for")
	fs.BoolVar(&o.summary, "summary", false, "print the release-gate summary line; needs -version")
	fs.StringVar(&o.generateReview, "generate-review", "", "with -gcov, write to `file` the review of the report's unexecuted and partial lines, from the review TSVs given as arguments")
	fs.StringVar(&o.corpus, "corpus", "testdata/p1", "the P1 corpus, where -generate-review finds the cases the TSVs name")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.generateReview != "" {
		o.tsvs = fs.Args()
	} else if fs.NArg() != 0 {
		return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if o.in.gcov != "" && !set["stats"] {
		// The Go profile's record must not be touched by a check of another run.
		o.stats = filepath.Join(o.in.gcov, "stats.txt")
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
	for _, p := range []*string{&o.in.profile, &o.in.funcFile, &o.in.stamp, &o.in.reviewed, &o.stats, &o.language, &o.notes, &o.openspin, &o.historyDir} {
		if !filepath.IsAbs(*p) {
			*p = filepath.Join(o.in.root, *p)
		}
	}
	for _, p := range []*string{&o.report, &o.languageReport, &o.generateReview, &o.in.gcov, &o.corpus} {
		if *p != "" && !filepath.IsAbs(*p) {
			*p = filepath.Join(o.in.root, *p)
		}
	}
	for i, t := range o.tsvs {
		if !filepath.IsAbs(t) {
			o.tsvs[i] = filepath.Join(o.in.root, t)
		}
	}
	if o.in.gcov != "" && (o.report != "" || o.languageReport != "" || o.compare || o.summary) {
		return fail(errw, notEvaluable("-report, -language-report, -compare and -summary are not for a -gcov report"))
	}
	var code int
	switch {
	case o.generateReview != "":
		code = runGenerate(o, out, errw)
	case o.mergeReviewed != "":
		code = runMerge(o, out, errw)
	case o.summary:
		code = runSummary(o, out, errw)
	case o.compare:
		code = runCompare(o, out, errw)
	case o.report != "":
		code = runReport(o, out, errw)
	case o.languageReport != "":
		code = runLanguage(o, out, errw)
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
	if o.listStale {
		body, err := marshalEntries(staleEntries(ev), "  ")
		if err != nil {
			return fail(errw, err)
		}
		_, _ = fmt.Fprintf(out, "{\n \"entries\": [\n%s ]\n}\n", body)
		return exitReviewed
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
		_, _ = fmt.Fprintf(errw, "covercheck: %d %s are not reviewed in %s:\n", len(unreviewed), ev.words.gaps, o.in.reviewed)
		for i, g := range unreviewed {
			if i == show {
				_, _ = fmt.Fprintf(errw, "  ... and %d more\n", len(unreviewed)-show)
				break
			}
			_, _ = fmt.Fprintf(errw, "  %s %s: %s\n", g.at(), g.key.Func, g.key.Text)
		}
		_, _ = fmt.Fprintln(errw, "covercheck: "+ev.words.remedy)
		return exitUnreviewed
	}
	s := statsOf(ev)
	if err := writeStats(o.stats, s); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	_, _ = fmt.Fprintf(out, "%s; %d %s, all reviewed: %d needs-test, %d defensive, %d host-failure; %d reviewed entries, %d stale\n",
		ev.words.headline, len(ev.gaps), ev.words.gaps, s.needsTest, s.defensive, s.hostFailure, len(ev.review.Entries), stale(ev))
	return exitReviewed
}

// staleEntries are the reviewed entries whose block is no longer unexecuted.
func staleEntries(ev *evaluation) []entry {
	live := map[key]bool{}
	for _, g := range ev.gaps {
		live[g.key] = true
	}
	var out []entry
	for _, e := range ev.review.Entries {
		if !live[e.key] {
			out = append(out, e)
		}
	}
	return out
}

// stale counts the reviewed entries whose block is no longer unexecuted.
func stale(ev *evaluation) int { return len(staleEntries(ev)) }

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
