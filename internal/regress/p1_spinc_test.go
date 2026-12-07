package regress

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

// The variables that configure TestP1Spinc.
const (
	// p1SpincEnv names the spinc executable TestP1Spinc runs. Unset, the test
	// skips, unless p1RequireRefsEnv is 1.
	p1SpincEnv = "PNUT_FUSION_P1_SPINC"
	// p1SpincOutEnv names the folder TestP1Spinc writes the disagreement list
	// to, as p1-spinc-disagreements.txt. Unset, no list is written.
	p1SpincOutEnv = "PNUT_FUSION_P1_SPINC_OUT"
)

// spincListName is the disagreement list's file name in the folder
// p1SpincOutEnv names.
const spincListName = "p1-spinc-disagreements.txt"

// TestP1Spinc compiles every default and unused compile of the P1 corpus with
// spinc, sets each result against OpenSpin's goldens, and requires the legs
// where they disagree to be the legs of the committed baseline, each of a
// class that admits the kind of disagreement it shows. The complete list of
// disagreements is written whole to the folder p1SpincOutEnv names. A tool
// that does not behave as a compiler fails the test; it never reads as a
// list with no disagreement.
func TestP1Spinc(t *testing.T) {
	tool, skip, err := p1SpincFromEnv(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	if skip != "" {
		t.Skip(skip)
	}
	root := p1CorpusRoot(t)
	requireSpincLevel(t, tool)
	baselineFile := filepath.Join(root, spincBaselineName)
	f, err := os.Open(baselineFile)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := spinc.ParseBaseline(baselineFile, f)
	_ = f.Close()
	if err != nil {
		t.Fatal(err)
	}

	var run spincRun
	t.Run("legs", func(t *testing.T) { runP1Spinc(t, tool, root, P1Suites, &run, os.Stdout) })
	obs, notes, notCompared := run.results()
	if len(obs) == 0 {
		t.Fatalf("no leg was judged: %d faulted, %d were not compared", len(run.faults), len(notCompared))
	}
	disagreements := spinc.FormatObserved(obs, notes, notCompared)
	if dir := os.Getenv(p1SpincOutEnv); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, spincListName), []byte(disagreements), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, problem := range spinc.Compare(baseline, obs) {
		t.Error(problem)
	}
	if len(run.faults) > 0 {
		t.Errorf("%d legs were not judged because spinc did not work as a compiler or a golden is missing; every one is reported above", len(run.faults))
	}
	disagree := 0
	for _, o := range obs {
		if o.Disagrees() {
			disagree++
		}
	}
	t.Logf("%d legs judged, %d disagree, %d not judged, %d not compared", len(obs), disagree, len(run.faults), len(notCompared))
}

// p1SpincFromEnv returns the spinc the variables getenv reads name, as an
// absolute path; see externalFromEnv.
func p1SpincFromEnv(getenv func(string) string) (External, string, error) {
	return externalFromEnv(getenv, p1SpincEnv, "spinc, the second P1 compiler",
		p1SpincEnv+" is not set: TestP1Spinc runs Spin Tools' spinc against the P1 goldens")
}

// requireSpincLevel stops t unless tool is spinc at the release the baseline
// describes.
func requireSpincLevel(t *testing.T, tool Runner) {
	t.Helper()
	if err := checkSpincLevel(tool.Run(t.TempDir(), nil)); err != nil {
		t.Fatalf("%s: %v", tool.Name(), err)
	}
	t.Logf("%s reports spinc %s", tool.Name(), spincVersion)
}

// spincRun collects what the legs of a run found: the observations, the legs
// that could not be judged with the reason, and the legs the mode leaves out.
// The legs of a run are judged in parallel subtests, so every method may be
// called concurrently.
type spincRun struct {
	mu          sync.Mutex
	obs         []spinc.Observation
	faults      []string
	notCompared []string // a leg and why the mode leaves it out
}

func (r *spincRun) leftOut(legs []p1Leg, why string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, leg := range legs {
		r.notCompared = append(r.notCompared, fmt.Sprintf("not compared (%s): %s [%s]", why, spincCase(leg), leg.run.ID()))
	}
}

func (r *spincRun) observed(o spinc.Observation) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.obs = append(r.obs, o)
}

func (r *spincRun) faulted(leg string, err error) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	msg := fmt.Sprintf("%s: %v", leg, err)
	r.faults = append(r.faults, msg)
	return msg
}

// results returns the observations, the comment lines that count the legs the
// list does not cover, and, in order, one line for each of those legs.
func (r *spincRun) results() (obs []spinc.Observation, notes, notCompared []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	notes = []string{
		fmt.Sprintf("legs not judged because spinc or a golden failed: %d", len(r.faults)),
		fmt.Sprintf("legs not compared with spinc: %d", len(r.notCompared)),
	}
	notCompared = append([]string(nil), r.notCompared...)
	sort.Strings(notCompared)
	return append([]spinc.Observation(nil), r.obs...), notes, notCompared
}

// runP1Spinc compiles every leg of every case of suites under root with tool,
// one parallel subtest per leg named like runP1's, and records what each found
// in run: its observation, or why it could not be judged, which also fails
// the subtest. A leg whose run is not a default or unused compile spinc can
// carry out, a no-golden leg among them, is not compiled; each suite writes to
// w a line that counts such legs, and run lists each one. The legs are judged
// when the subtests have finished, which is when the enclosing t.Run returns.
func runP1Spinc(t *testing.T, tool Runner, root string, suites []P1Suite, run *spincRun, w io.Writer) {
	t.Helper()
	for _, suite := range suites {
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			area := filepath.Join(root, suite.Dir)
			m, err := p1corpus.Load(area)
			if err != nil {
				t.Fatal(err)
			}
			judged, noGolden, outsideMode := p1Legs(area, m, suite.Kind, p1SpincOutcome)
			if n := len(noGolden) + len(outsideMode); n > 0 {
				_, _ = fmt.Fprintf(w, "%s %s: %d %s %s not compared with spinc: %d with no golden, %d outside the %s mode\n",
					TargetP1.Name, suite.Name, n, legNoun(n), isAre(n), len(noGolden), len(outsideMode), p1SpincOutcome)
			}
			run.leftOut(noGolden, "no golden")
			run.leftOut(outsideMode, "outside the mode")
			byCase := map[string][]p1Leg{}
			for _, leg := range judged {
				byCase[leg.c.Name] = append(byCase[leg.c.Name], leg)
			}
			for _, c := range m.Cases {
				legs := byCase[c.Name]
				if len(legs) == 0 {
					continue
				}
				t.Run(c.Name, func(t *testing.T) {
					for _, leg := range legs {
						t.Run(leg.run.ID(), func(t *testing.T) {
							t.Parallel()
							o, err := leg.observeSpinc(tool, t.TempDir())
							if err != nil {
								t.Error(run.faulted(o.Case+" ["+o.Leg+"]", err))
								return
							}
							run.observed(o)
						})
					}
				})
			}
		})
	}
}
