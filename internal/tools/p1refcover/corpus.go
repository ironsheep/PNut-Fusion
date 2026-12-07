package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// area is one area directory of the corpus, read.
type area struct {
	p1run.Area
	dir string // its path
	m   *p1corpus.Manifest
}

// caseRef is one case of an area.
type caseRef struct {
	a *area
	c p1corpus.Case
}

func (r caseRef) label() string { return r.a.Dir + "/" + r.c.Name }

// selection is the part of the corpus a measurement runs. The zero value is
// the whole corpus.
type selection struct {
	areas, cases, exclude []string
	runs                  []string // run IDs (p1corpus.Run.ID)
	modes                 map[string]bool
}

// newSelection checks a selection. A mode that is another with eeprom added
// needs that other mode too: the eeprom compile derived from a default compile
// runs only after it.
func newSelection(areas, cases, exclude, runs, modes []string) (selection, error) {
	s := selection{areas: areas, cases: cases, exclude: exclude, runs: runs}
	if len(modes) > 0 {
		s.modes = map[string]bool{}
		for _, m := range modes {
			s.modes[m] = true
		}
		for _, m := range modes {
			if base, ok := strings.CutSuffix(m, "+"+string(p1corpus.Eeprom)); ok && !s.modes[base] {
				return s, fmt.Errorf("-mode %s needs %s, the compile its eeprom compile follows", m, base)
			}
		}
	}
	return s, nil
}

// whole reports whether the selection is the whole corpus.
func (s selection) whole() bool {
	return len(s.areas)+len(s.cases)+len(s.exclude)+len(s.runs)+len(s.modes) == 0
}

func (s selection) hasArea(a p1run.Area) bool {
	return len(s.areas) == 0 || slices.Contains(s.areas, a.Name) || slices.Contains(s.areas, a.Dir)
}

func (s selection) hasCase(r caseRef) bool {
	return (len(s.cases) == 0 || names(s.cases, r)) && !names(s.exclude, r)
}

// names reports whether list names the case r, by its label or its name.
func names(list []string, r caseRef) bool {
	return slices.Contains(list, r.c.Name) || slices.Contains(list, r.label())
}

// hasRun reports whether a run is selected. The eeprom compile derived from a
// default compile is selected by its mode, and by the run ID of the compile it
// follows.
func (s selection) hasRun(run p1corpus.Run, of p1corpus.Run) bool {
	return (len(s.runs) == 0 || slices.Contains(s.runs, of.ID())) && (len(s.modes) == 0 || s.modes[modeOf(run)])
}

// modeOf is a run's terms in manifest order, joined by +, with include and
// every value left out; "raw" for a raw run.
func modeOf(run p1corpus.Run) string {
	if run.Raw {
		return "raw"
	}
	var terms []string
	for _, o := range run.Options {
		if o.Term != p1corpus.Include {
			terms = append(terms, string(o.Term))
		}
	}
	return strings.Join(terms, "+")
}

// loadAreas reads the selected areas of the corpus and returns their selected
// cases, programs and focused apart. A -case or -exclude entry that names no
// case of a selected area, or a -run entry that names no run of a selected
// case, is an error, so a misspelt name cannot leave a case in or out
// unnoticed.
func loadAreas(corpus string, sel selection) (programs, focused []caseRef, err error) {
	seen, seenRuns := map[string]bool{}, map[string]bool{}
	for _, pa := range p1run.Areas {
		if !sel.hasArea(pa) {
			continue
		}
		dir := filepath.Join(corpus, pa.Dir)
		m, err := p1corpus.Load(dir)
		if err != nil {
			return nil, nil, err
		}
		a := &area{Area: pa, dir: dir, m: m}
		for _, c := range m.Cases {
			r := caseRef{a, c}
			seen[r.c.Name], seen[r.label()] = true, true
			if !sel.hasCase(r) {
				continue
			}
			for _, run := range c.Runs {
				seenRuns[run.ID()] = true
			}
			if pa.Kind == p1run.Programs {
				programs = append(programs, r)
			} else {
				focused = append(focused, r)
			}
		}
	}
	for _, n := range append(slices.Clone(sel.cases), sel.exclude...) {
		if !seen[n] {
			return nil, nil, fmt.Errorf("no selected area has a case %q", n)
		}
	}
	for _, id := range sel.runs {
		if !seenRuns[id] {
			return nil, nil, fmt.Errorf("no selected case has a run %q", id)
		}
	}
	if len(programs)+len(focused) == 0 {
		return nil, nil, errors.New("no case is selected")
	}
	return programs, focused, nil
}

// runTimeout bounds one OpenSpin process. A run that outlasts it is killed
// before it writes its counters, so it fails the measurement.
const runTimeout = 2 * time.Minute

// runner runs the coverage build of OpenSpin.
type runner struct{ path string }

// outcome is how one OpenSpin process ended.
type outcome struct {
	exit     int  // its exit code; 128 plus the signal's number when a signal ended it
	signaled bool // a signal ended it
}

// run runs OpenSpin with args in dir, its counters written under prefix,
// and its stdout copied to stdout when that is not nil. A process that cannot
// start or outlasts runTimeout is an error; one a signal ends is not, since
// the coverage build writes its counters on a fatal signal.
func (r runner) run(ctx context.Context, dir string, args []string, prefix string, stdout io.Writer) (outcome, error) {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, r.path, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GCOV_PREFIX="+prefix, "GCOV_PREFIX_STRIP=0")
	cmd.Stdout = stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return outcome{}, nil
	}
	if ctx.Err() != nil {
		return outcome{}, fmt.Errorf("openspin %s in %s: %w", strings.Join(args, " "), dir, ctx.Err())
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return outcome{}, fmt.Errorf("openspin %s in %s: %w", strings.Join(args, " "), dir, err)
	}
	if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return outcome{exit: 128 + int(ws.Signal()), signaled: true}, nil
	}
	return outcome{exit: exitErr.ExitCode()}, nil
}

// checkLevel requires the compiler to report the level the corpus's REFERENCE
// names. Its counters go to a prefix of their own, never the measurement's.
func checkLevel(ctx context.Context, corpus, work string, r runner) error {
	level, err := p1run.ReadReference(filepath.Join(corpus, "REFERENCE"))
	if err != nil {
		return err
	}
	dir := filepath.Join(work, "level")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, p1run.LevelTop), []byte(p1run.LevelProgram), 0o644); err != nil {
		return err
	}
	var stdout bytes.Buffer
	o, err := r.run(ctx, dir, []string{p1run.LevelTop}, filepath.Join(work, "level-counters"), &stdout)
	if err != nil {
		return err
	}
	if err := p1run.CheckLevel(level, o.exit, stdout.Bytes(), nil); err != nil {
		return fmt.Errorf("the compiler is not the corpus's reference: %w", err)
	}
	return nil
}

// tally counts the runs of a pass.
type tally struct {
	runs     int      // manifest runs
	derived  int      // eeprom compiles derived from a default compile
	signaled []string // the runs a signal ended, each with its case and exit code
}

func (t *tally) add(o tally) {
	t.runs += o.runs
	t.derived += o.derived
	t.signaled = append(t.signaled, o.signaled...)
}

// pass runs cases with their counters under one prefix.
type pass struct {
	r    runner
	work string // staging root
	sel  selection
}

// runCase carries out every selected run of r, each in a staging copy of its
// own as the harness stages it, with the counters written under prefix. After
// a default compile that succeeds, the eeprom compile derived from it runs in
// the same folder, as the harness runs it, when the binary is one the eeprom
// rule can judge.
func (p pass) runCase(ctx context.Context, r caseRef, prefix string) (tally, error) {
	var t tally
	for _, run := range r.c.Runs {
		if !p.sel.hasRun(run, run) {
			continue
		}
		if err := p.runOne(ctx, r, run, prefix, &t); err != nil {
			return t, fmt.Errorf("%s [%s]: %w", r.label(), run.ID(), err)
		}
	}
	return t, nil
}

func (p pass) runOne(ctx context.Context, r caseRef, run p1corpus.Run, prefix string, t *tally) error {
	args, err := p1run.OpenSpinArgs(run)
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp(p.work, "run-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	dir, err := p1run.Stage(r.a.dir, r.a.m, r.c, run, stage)
	if err != nil {
		return err
	}
	o, err := p.r.run(ctx, dir, args, prefix, nil)
	if err != nil {
		return err
	}
	t.runs++
	if o.signaled {
		t.signaled = append(t.signaled, fmt.Sprintf("%s [%s]: exit %d", r.label(), run.ID(), o.exit))
	}
	eeprom, ok := p1run.DerivedEepromRun(run)
	if !ok || o.exit != 0 || !p.sel.hasRun(eeprom, run) {
		return nil
	}
	names, err := p1run.NamesOf(run, r.a.Kind)
	if err != nil {
		return err
	}
	if names.Output == "" {
		return nil // a top whose image is not judged
	}
	binary, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(names.Output)))
	if err != nil || !p1run.EepromDerivable(binary) {
		return nil // no image, or one the eeprom rule cannot judge: the harness compiles no eeprom for it
	}
	if args, err = p1run.OpenSpinArgs(eeprom); err != nil {
		return err
	}
	if o, err = p.r.run(ctx, dir, args, prefix, nil); err != nil {
		return err
	}
	t.derived++
	if o.signaled {
		t.signaled = append(t.signaled, fmt.Sprintf("%s [%s] (derived eeprom compile): exit %d", r.label(), eeprom.ID(), o.exit))
	}
	return nil
}

// forEach calls fn for every item, jobs at a time, and returns the first
// error, after which no further item is started.
func forEach[T any](ctx context.Context, jobs int, items []T, fn func(context.Context, T) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg    sync.WaitGroup
		once  sync.Once
		first error
	)
	slots := make(chan struct{}, jobs)
	for _, it := range items {
		select {
		case <-ctx.Done():
		case slots <- struct{}{}:
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-slots }()
				if err := fn(ctx, it); err != nil {
					once.Do(func() { first = err; cancel() })
				}
			}()
			continue
		}
		break
	}
	wg.Wait()
	if first == nil && ctx.Err() != nil {
		first = context.Cause(ctx)
	}
	return first
}
