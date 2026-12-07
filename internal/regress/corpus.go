package regress

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// SuiteFiles returns the source files of suite that are cases, in dir (the
// suite's directory, or a copy of it): the files its glob matches, less those
// its selection and its CaseGold rule leave out, sorted. It is an error for a
// suite to select nothing.
func SuiteFiles(suite Suite, dir string) ([]string, error) {
	glob := suite.Glob
	if glob == "" {
		glob = "*.spin2"
	}
	matches, err := filepath.Glob(filepath.Join(dir, glob))
	if err != nil {
		return nil, err
	}
	var files []string
	for _, m := range matches {
		stem := strings.TrimSuffix(m, ".spin2")
		if suite.Select != nil && !suite.Select(filepath.Base(stem)) {
			continue
		}
		if suite.CaseGold != "" && !fileExists(stem+suite.CaseGold+".GOLD") {
			continue
		}
		files = append(files, m)
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("suite %s selected no files in %s", suite.Name, filepath.Join(dir, glob))
	}
	return files, nil
}

// CaseCount returns how many cases the P2 golden corpus has: the files every
// suite selects under corpusRoot (the testdata/p2 directory), which is what
// TestP2 compiles and what the corpus's 893/893 pass tally counts. The three
// fixed cases of TestP2Include are not part of it.
func CaseCount(corpusRoot string) (int, error) {
	if _, err := os.Stat(corpusRoot); err != nil {
		return 0, err
	}
	total := 0
	for _, suite := range P2Suites {
		files, err := SuiteFiles(suite, filepath.Join(corpusRoot, suite.Dir))
		if err != nil {
			return 0, err
		}
		total += len(files)
	}
	if total == 0 {
		return 0, errors.New("the corpus selects no cases")
	}
	return total, nil
}

// P1CaseCount returns how many cases the P1 golden corpus has: over every
// suite of P1Suites under corpusRoot (the testdata/p1 directory), the cases
// with at least one judged leg, which are the cases TestP1 makes a subtest
// for. A case whose every run is a no-golden leg is not counted.
func P1CaseCount(corpusRoot string) (int, error) {
	total := 0
	for _, suite := range P1Suites {
		area := filepath.Join(corpusRoot, suite.Dir)
		m, err := p1corpus.Load(area)
		if err != nil {
			return 0, err
		}
		judged, _, _ := p1Legs(area, m, suite.Kind, p1Full)
		cases := map[string]bool{}
		for _, leg := range judged {
			cases[leg.c.Name] = true
		}
		total += len(cases)
	}
	if total == 0 {
		return 0, errors.New("the P1 corpus has no judged case")
	}
	return total, nil
}

// p1Mode is how much of a P1 run the harness compares with its goldens.
type p1Mode int

const (
	// p1Full compares every golden of every run, and the eeprom image a
	// default compile writes, derived from its binary golden.
	p1Full p1Mode = iota
	// p1OutcomeAndBinary compares only whether a default or quiet unused
	// compile succeeds, and its binary image when it does: no text, for a
	// compiler whose messages are its own. Every other run is outside the
	// mode.
	p1OutcomeAndBinary
)

func (m p1Mode) String() string {
	if m == p1OutcomeAndBinary {
		return "outcome-and-binary"
	}
	return "full"
}

// p1Leg is one run of one case of an area: the unit TestP1 judges.
type p1Leg struct {
	area string // the area directory in the corpus, read only; goldens are read here
	kind p1run.Kind
	m    *p1corpus.Manifest
	c    p1corpus.Case
	run  p1corpus.Run
	mode p1Mode
}

// p1Legs returns the runs of m, the manifest of the area directory area, in
// manifest order, split into the legs judged against their goldens under
// mode, those whose run names a no-golden ledger entry, and those the mode
// does not compare.
func p1Legs(area string, m *p1corpus.Manifest, kind p1run.Kind, mode p1Mode) (judged, noGolden, outsideMode []p1Leg) {
	for _, c := range m.Cases {
		for _, run := range c.Runs {
			leg := p1Leg{area: area, kind: kind, m: m, c: c, run: run, mode: mode}
			switch {
			case run.NoGolden != 0:
				noGolden = append(noGolden, leg)
			case mode == p1OutcomeAndBinary && !compilesOnly(run, p1corpus.Unused):
				outsideMode = append(outsideMode, leg)
			default:
				judged = append(judged, leg)
			}
		}
	}
	return judged, noGolden, outsideMode
}

// defaultCompileTerms are the terms a default compile may name: those that
// choose its inputs and how they are read, and quiet and binary, which leave
// the compile as it is.
var defaultCompileTerms = map[p1corpus.Term]bool{
	p1corpus.Quiet:           true,
	p1corpus.Binary:          true,
	p1corpus.EepromSize:      true,
	p1corpus.Define:          true,
	p1corpus.Include:         true,
	p1corpus.NoPreprocessor:  true,
	p1corpus.AltPreprocessor: true,
}

// compilesOnly reports whether run is a default compile, or one that also
// names the terms in extra: a quiet run, not raw, that writes the binary image
// and names no term but those of defaultCompileTerms and extra.
func compilesOnly(run p1corpus.Run, extra ...p1corpus.Term) bool {
	if run.Raw || !run.Has(p1corpus.Quiet) {
		return false
	}
	for _, o := range run.Options {
		if !defaultCompileTerms[o.Term] && !slices.Contains(extra, o.Term) {
			return false
		}
	}
	return true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
