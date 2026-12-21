// Command p1gold captures the P1 golden files from the pinned OpenSpin: for
// every run a case's manifest names, it stages the case, runs OpenSpin as the
// harness does and writes what the run made beside the case's top, under the
// names package p1run gives them (<top>.<mode>.binary.GOLD, .errout.GOLD,
// .stdout.GOLD, .exit.GOLD, .stderr.GOLD and, for the removal leg of a PROGRAMS
// top, .u.removed.GOLD).
//
// It is run from the repository root, after make p1-tools:
//
//	go run ./internal/tools/p1gold -work <case-sensitive folder> [-corpus testdata/p1] [-out dir]
//
// The runs are the manifest's and nothing else, less each leg that carries a
// no-golden marker, an entry of the committed ledger
// (testdata/p1/OPENSPIN-DEFECTS.md). Every run, those legs included, is also
// put through the sanitizer build of OpenSpin ($OPENSPIN_SAN, -sanitizer), and
// the findings are classified (sanitizer.go). The tool refuses to:
//
//   - run when the OpenSpin it is given, or the sanitizer build, does not
//     report the level the corpus's REFERENCE names, when the sanitizer build
//     is missing, or when -work resolves names without regard to case;
//   - write a golden for a run whose sanitizer report holds host-varying
//     undefined behaviour and which carries no no-golden marker, naming the
//     case, the run and the location;
//   - write a golden where one already exists (nothing is ever overwritten),
//     or for a leg that carries a no-golden marker;
//   - write a case whose outcome the capture rules cannot hold: a removal block
//     that does not parse, an exit code other than 0 and 1, or an eeprom image
//     that is not the one the eeprom rule derives from the binary. It writes
//     nothing for that case and prints the raw output; the other cases go on.
//
// A case is written whole or not at all. No eeprom golden is made: the eeprom
// image a default compile writes is checked against its derivation, and an
// eeprom-format run's golden holds only its program part.
//
// With -check it writes nothing. It runs the corpus with the OpenSpin
// -openspin names, of any level, makes each run's goldens by the same rules,
// and compares them with the stored ones; a run that carries corrects= is
// also compared with its expected files, and a leg with no golden is run on
// the sanitizer build where -sanitizer names one that exists. It prints each
// run that changed, then a line for each ledger entry the corpus marks (not
// judged, still shown, corrected, or changed), and exits 1 when a run with no
// marker changed: a fix to one entry must leave every other run as it was.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var cfg config
	var areas, cases string
	openspin := os.Getenv("OPENSPIN")
	if openspin == "" {
		openspin = "dist/ref/openspin"
	}
	sanitizer := os.Getenv("OPENSPIN_SAN")
	if sanitizer == "" {
		sanitizer = "dist/ref/openspin-san"
	}
	flag.StringVar(&cfg.corpus, "corpus", "testdata/p1", "the P1 corpus, whose manifests say what to run")
	flag.StringVar(&cfg.out, "out", "", "where the goldens are written, laid out as the corpus (default: the corpus itself)")
	flag.StringVar(&cfg.work, "work", "", "an existing folder on a case-sensitive file system, where each run is staged (required)")
	flag.StringVar(&openspin, "openspin", openspin, "the pinned OpenSpin (make p1-tools); default $OPENSPIN, else dist/ref/openspin")
	flag.StringVar(&sanitizer, "sanitizer", sanitizer, "the sanitizer build of OpenSpin (make p1-tools); default $OPENSPIN_SAN, else dist/ref/openspin-san")
	flag.StringVar(&areas, "area", "", "capture only these area directories, comma separated (default: every area)")
	flag.StringVar(&cases, "case", "", "capture only these cases, comma separated (default: every case)")
	flag.IntVar(&cfg.every, "every", 0, "in the PROGRAMS area, capture only every Nth case, the first, the (N+1)th and so on (default: every case)")
	flag.IntVar(&cfg.jobs, "jobs", 1, "cases captured at once; a sanitizer run of a large program can take gigabytes, so raise it only where memory allows")
	checkMode := flag.Bool("check", false, "write nothing: check the OpenSpin -openspin names, of any level, against the goldens and expected files, by ledger entry; the sanitizer build is used where it exists")
	flag.Parse()
	if cfg.work == "" || flag.NArg() != 0 || cfg.jobs < 1 || cfg.every < 0 || (*checkMode && cfg.out != "") {
		fmt.Fprintln(os.Stderr, "usage: p1gold -work <case-sensitive folder> [-corpus dir] [-out dir] [-openspin path] [-sanitizer path] [-area a,b] [-case c,d] [-every n] [-jobs n]")
		fmt.Fprintln(os.Stderr, "       p1gold -check -work <case-sensitive folder> -openspin <candidate> [-corpus dir] [-sanitizer path] [-area a,b] [-case c,d] [-every n] [-jobs n]")
		os.Exit(2)
	}
	cfg.areas, cfg.cases = splitList(areas), splitList(cases)
	for _, p := range []*string{&cfg.corpus, &cfg.out, &cfg.work, &openspin, &sanitizer} {
		if *p == "" {
			continue
		}
		abs, err := filepath.Abs(*p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "p1gold: %v\n", err)
			os.Exit(1)
		}
		*p = abs
	}
	if *checkMode {
		if _, err := os.Stat(sanitizer); err == nil {
			cfg.san = execRunner{path: sanitizer, env: sanitizerEnv}
		}
		if err := check(cfg, execRunner{path: openspin}, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "p1gold: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if cfg.out == "" {
		cfg.out = cfg.corpus
	}
	if _, err := os.Stat(sanitizer); err != nil {
		fmt.Fprintf(os.Stderr, "p1gold: the sanitizer OpenSpin %s is not usable (%v); make p1-tools builds it, and OPENSPIN_SAN or -sanitizer names it\n", sanitizer, err)
		os.Exit(1)
	}
	cfg.san = execRunner{path: sanitizer, env: sanitizerEnv}
	if err := capture(cfg, execRunner{path: openspin}, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "p1gold: %v\n", err)
		os.Exit(1)
	}
}

func splitList(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// sanitizerEnv keeps each sanitizer report to one line and leaves out the
// checks that stop a run at its first error or that fire on every compile.
var sanitizerEnv = []string{
	"UBSAN_OPTIONS=print_stacktrace=0",
	"ASAN_OPTIONS=detect_leaks=0:new_delete_type_mismatch=0",
}

// config is what a capture is asked for.
type config struct {
	corpus string   // the corpus, read only
	out    string   // the corpus the goldens are written into
	work   string   // the staging root
	areas  []string // area directories to capture; none means all
	cases  []string // cases to capture; none means all
	every  int      // PROGRAMS keeps every Nth case; 0 and 1 keep all
	jobs   int      // cases captured at once
	san    runner   // the sanitizer build every run is put through; nil scans nothing
}
