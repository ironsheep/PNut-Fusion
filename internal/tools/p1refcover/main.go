// Command p1refcover measures which lines of OpenSpin the P1 corpus executes.
//
// It runs the coverage build of OpenSpin (make p1-tools) over every run the
// corpus's manifests name, program and focused, no-golden legs and raw runs
// included, and over the eeprom compile the harness derives from each default
// compile (package p1run). Every run writes its counters into one
// GCOV_PREFIX, where libgcov adds them to the .gcda files already there, so
// the counters are the exact union of the runs. gcov -j then reports each
// object of the build, and the reports are merged by source line. gcov names
// a source relative to the folder its object was compiled in, so each name is
// resolved against that folder and made relative to the OpenSpin source tree:
// a header has one name whichever object included it.
//
// It is run from the repository root, after make p1-tools:
//
//	go run ./internal/tools/p1refcover [-out dist/p1-refcover] [-jobs n] [-timeout 90m]
//
// It writes, in -out:
//
//	lines.tsv    one row per line of PropellerCompiler/ and SpinSource/ that
//	             holds code: file, line, function, count, state and key text
//	summary.txt  the totals by file, the runs that ended on a signal, and the
//	             focused cases that execute no line the rest of the corpus misses
//	run.stamp    the command, from which covercheck tells a whole run from a
//	             selection
//
// A line is executed when a run executed it, and unexecuted when none did. It
// is partial when it was executed but every object that counted it reports a
// block on it that never ran; make p1-coverage-check holds a partial line to
// the review as it does an unexecuted one.
//
// The key text of a line is its source text at the pinned commit with comments
// dropped and white space made single spaces. A text the line's function holds
// more than once is followed by " #n", its place among them, so every line
// has a key of its own.
//
// The selections -area, -case, -exclude, -run and -mode, and -counters, which
// reports the counters an earlier run left instead of running anything, make
// a report that covercheck does not judge.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run carries out one invocation and returns its exit status: 0 when the
// report is written, 1 when the measurement fails, 2 for a bad command line.
func run(args []string, out, errw io.Writer) int {
	cfg, err := parseFlags(args, errw)
	if err != nil {
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.timeout)
	defer cancel()
	if err := measureCorpus(ctx, cfg, out); err != nil {
		_, _ = fmt.Fprintf(errw, "p1refcover: %v\n", err)
		return 1
	}
	return 0
}

// config is what one measurement is asked for. Every path is absolute.
type config struct {
	corpus   string // the P1 corpus, whose manifests say what to run
	openspin string // the coverage build of OpenSpin
	objects  string // the build's object folder, holding its .gcno files
	src      string // the OpenSpin source tree the build compiled
	out      string // where the report is written
	work     string // where runs are staged and counters kept; "" for a new temporary folder
	gcov     string // the gcov command
	counters string // a GCOV_PREFIX an earlier run filled, reported instead of running
	jobs     int
	timeout  time.Duration
	sel      selection
	args     []string // the command line, recorded in the stamp
}

func parseFlags(args []string, errw io.Writer) (config, error) {
	cfg := config{args: args}
	var areas, cases, exclude, runs, modes string
	openspin := os.Getenv("OPENSPIN_GCOV")
	if openspin == "" {
		openspin = "dist/ref/openspin-gcov"
	}
	fs := flag.NewFlagSet("p1refcover", flag.ContinueOnError)
	fs.SetOutput(errw)
	fs.StringVar(&cfg.corpus, "corpus", "testdata/p1", "the P1 corpus, whose manifests say what to run")
	fs.StringVar(&cfg.openspin, "openspin", openspin, "the coverage build of OpenSpin; default $OPENSPIN_GCOV, else dist/ref/openspin-gcov")
	fs.StringVar(&cfg.objects, "objects", "dist/ref/build/gcov", "the object folder of the coverage build, holding its .gcno files")
	fs.StringVar(&cfg.src, "src", "dist/ref/openspin-src", "the OpenSpin source tree the coverage build compiled")
	fs.StringVar(&cfg.out, "out", "dist/p1-refcover", "where the report is written")
	fs.StringVar(&cfg.work, "work", "", "an existing folder on a case-sensitive file system for staging and counters (default: a new temporary folder, removed after)")
	fs.StringVar(&cfg.gcov, "gcov", "gcov", "the gcov of the compiler that made the coverage build")
	fs.StringVar(&cfg.counters, "counters", "", "report the counters an earlier run wrote under this GCOV_PREFIX, and run nothing")
	fs.IntVar(&cfg.jobs, "jobs", runtime.NumCPU(), "cases run at once")
	fs.DurationVar(&cfg.timeout, "timeout", 90*time.Minute, "the longest the whole measurement may take")
	fs.StringVar(&areas, "area", "", "run only these areas, by name or directory, comma separated")
	fs.StringVar(&cases, "case", "", "run only these cases, as <area directory>/<case> or <case>, comma separated")
	fs.StringVar(&exclude, "exclude", "", "leave out these cases, as <area directory>/<case> or <case>, comma separated")
	fs.StringVar(&runs, "run", "", "run only these runs of the selected cases, each as the manifest writes it less its no-golden marker (\"top.spin quiet unused\"), comma separated")
	fs.StringVar(&modes, "mode", "", "run only the runs whose terms, include and values left out, are one of these, each written as terms joined by +, comma separated (quiet,quiet+unused,...)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if fs.NArg() != 0 || cfg.jobs < 1 || cfg.timeout <= 0 {
		_, _ = fmt.Fprintln(errw, "usage: p1refcover [-corpus dir] [-openspin path] [-objects dir] [-src dir] [-out dir] [-work dir] [-jobs n] [-timeout d] [-area a,b] [-case c,d] [-exclude c,d] [-run r,s] [-mode m,n] [-counters dir]")
		return cfg, fmt.Errorf("bad usage")
	}
	var err error
	if cfg.sel, err = newSelection(splitList(areas), splitList(cases), splitList(exclude), splitList(runs), splitList(modes)); err != nil {
		_, _ = fmt.Fprintf(errw, "p1refcover: %v\n", err)
		return cfg, err
	}
	for _, p := range []*string{&cfg.corpus, &cfg.openspin, &cfg.objects, &cfg.src, &cfg.out, &cfg.work, &cfg.counters} {
		if *p == "" {
			continue
		}
		abs, err := filepath.Abs(*p)
		if err != nil {
			_, _ = fmt.Fprintf(errw, "p1refcover: %v\n", err)
			return cfg, err
		}
		*p = abs
	}
	return cfg, nil
}

func splitList(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}
