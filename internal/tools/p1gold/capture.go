package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// area is one area directory of the corpus, read.
type area struct {
	name string // the folder's name
	dir  string // its path
	kind p1run.Kind
	m    *p1corpus.Manifest
}

// capturer carries out the runs of a case and holds what they did to the
// rules p1run states for a run's goldens.
type capturer struct {
	runner runner
	san    runner // the sanitizer build every run is also put through; nil scans nothing
	work   string // a case-sensitive folder the runs are staged in

	sanGate sync.RWMutex // sanitizer runs hold it shared; the rerun of a killed one holds it alone
}

// leg is one run of a case that has goldens: the goldens its outcome makes,
// and whether its compile succeeded.
type leg struct {
	run     p1corpus.Run
	names   p1run.Names
	golds   map[string][]byte
	success bool
}

// caseGoldens is what capturing one case made: the golden files, by slash
// path relative to the case folder, and how many runs have none.
type caseGoldens struct {
	files    map[string][]byte
	runs     int
	noGolden int
	scan     scanTally // what the sanitizer pass found in the case's runs
}

// captureCase runs every run of c that has goldens and writes the goldens
// into outDir, the case's folder, or writes nothing: a case that cannot be
// captured whole is not captured. It refuses to write where any golden of the
// case already exists, checked before anything runs.
func (p *capturer) captureCase(a area, c p1corpus.Case, outDir string) (caseGoldens, error) {
	result := caseGoldens{runs: len(c.Runs)}
	for _, run := range c.Runs {
		if run.NoGolden != 0 {
			result.noGolden++
			continue
		}
		names, err := p1run.NamesOf(run, a.kind)
		if err != nil {
			return result, fmt.Errorf("run [%s]: %w", run.ID(), err)
		}
		for _, name := range names.All() {
			if _, err := os.Lstat(filepath.Join(outDir, filepath.FromSlash(name))); err == nil {
				return result, fmt.Errorf("%s exists: a golden is never overwritten", filepath.Join(outDir, filepath.FromSlash(name)))
			} else if !errors.Is(err, fs.ErrNotExist) {
				return result, err
			}
		}
	}
	if p.san != nil {
		// Every run is scanned, so that a case that is stopped names each run
		// that stopped it.
		var refused []error
		for _, run := range c.Runs {
			if err := p.scanRun(a, c, run, &result.scan); err != nil {
				refused = append(refused, fmt.Errorf("run [%s]: %w", run.ID(), err))
			}
		}
		if err := errors.Join(refused...); err != nil {
			return result, err
		}
	}
	var legs []leg
	for _, run := range c.Runs {
		if run.NoGolden != 0 {
			continue
		}
		l, err := p.captureRun(a, c, run)
		if err != nil {
			return result, fmt.Errorf("run [%s]: %w", run.ID(), err)
		}
		legs = append(legs, l)
	}
	if err := checkRemovalLegs(legs); err != nil {
		return result, err
	}
	result.files = map[string][]byte{}
	for _, l := range legs {
		for name, data := range l.golds {
			if _, dup := result.files[name]; dup {
				return result, fmt.Errorf("run [%s]: the golden %s is also another run's", l.run.ID(), name)
			}
			result.files[name] = data
		}
	}
	return result, writeGoldens(outDir, result.files)
}

// sanitize runs the sanitizer build with args in work. A sanitized run can need
// gigabytes (several for a large -u compile), so when the cases run in
// parallel the system may kill one from outside. Such a run says nothing about
// the program: it is run again alone, with every other sanitizer run held back
// until it ends, and only a run that is killed alone is returned with an exit
// code below zero.
func (p *capturer) sanitize(work string, args []string) result {
	p.sanGate.RLock()
	res := p.san.run(work, args)
	p.sanGate.RUnlock()
	if res.exit >= 0 {
		return res
	}
	p.sanGate.Lock()
	defer p.sanGate.Unlock()
	return p.san.run(work, args)
}

// scanRun puts run through the sanitizer build, in a staging copy of its own,
// and adds what it found to tally. A run that has a golden and a host-varying
// finding is refused, naming the location; a run with a no-golden marker is
// expected to have one, and is listed for review when it does not.
func (p *capturer) scanRun(a area, c p1corpus.Case, run p1corpus.Run, tally *scanTally) error {
	s, found, args, err := p.scanLeg(a, c, run)
	if err != nil {
		return err
	}
	noGolden := run.NoGolden != 0
	if s.varying && !noGolden {
		var locs []string
		for _, f := range s.hostVarying {
			locs = append(locs, f.location())
		}
		return fmt.Errorf("the sanitizer build reports host-varying undefined behaviour in openspin %s and the run has no no-golden marker, so no golden is made: %s",
			strings.Join(args, " "), strings.Join(locs, "; "))
	}
	label := fmt.Sprintf("%s/%s [%s] no-golden=%d", a.name, c.Name, run.ID(), run.NoGolden)
	tally.add(label, noGolden, s, found)
	return nil
}

// scanLeg puts run through the sanitizer build, in a staging copy of its own,
// and returns what its report comes to, the findings, and the command line.
func (p *capturer) scanLeg(a area, c p1corpus.Case, run p1corpus.Run) (legScan, []finding, []string, error) {
	args, err := p1run.OpenSpinArgs(run)
	if err != nil {
		return legScan{}, nil, nil, err
	}
	stage, err := os.MkdirTemp(p.work, "san-")
	if err != nil {
		return legScan{}, nil, nil, err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	work, err := p1run.Stage(a.dir, a.m, c, run, stage)
	if err != nil {
		return legScan{}, nil, nil, err
	}
	res := p.sanitize(work, args)
	if res.exit < 0 {
		return legScan{}, nil, nil, fmt.Errorf("the sanitizer run of openspin %s did not end normally (exit %d) even run alone, so it has no report\n%s",
			strings.Join(args, " "), res.exit, res.diagnostics(args))
	}
	found := parseReport(res.stdout, res.stderr)
	return summarize(found), found, args, nil
}

// captureRun carries out run, which must have goldens, in a staging copy of
// its own, and returns its outcome as its goldens. A default compile that
// succeeds is also compiled for its eeprom image, which must be the one
// p1run.DeriveEeprom derives from the binary. An error names the raw output
// of the run it concerns.
func (p *capturer) captureRun(a area, c p1corpus.Case, run p1corpus.Run) (leg, error) {
	if run.NoGolden != 0 {
		return leg{}, fmt.Errorf("the run names entry %d of the committed ledger, so it has no golden and none is made", run.NoGolden)
	}
	return p.runLeg(a, c, run)
}

// runLeg carries out run as captureRun does, whether or not it has goldens,
// and returns what its outcome makes by the capture rules.
func (p *capturer) runLeg(a area, c p1corpus.Case, run p1corpus.Run) (leg, error) {
	names, err := p1run.NamesOf(run, a.kind)
	if err != nil {
		return leg{}, err
	}
	args, err := p1run.OpenSpinArgs(run)
	if err != nil {
		return leg{}, err
	}
	stage, err := os.MkdirTemp(p.work, "run-")
	if err != nil {
		return leg{}, err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	work, err := p1run.Stage(a.dir, a.m, c, run, stage)
	if err != nil {
		return leg{}, err
	}
	res := p.runner.run(work, args)
	outcome := p1run.Outcome{ExitCode: res.exit, Stdout: res.stdout, Stderr: res.stderr}
	if names.Output != "" {
		image, err := os.ReadFile(filepath.Join(work, filepath.FromSlash(names.Output)))
		switch {
		case err == nil:
			outcome.Wrote, outcome.Image = true, image
		case !errors.Is(err, fs.ErrNotExist):
			return leg{}, err
		}
	}
	golds, err := names.Goldens(outcome)
	if err != nil {
		return leg{}, fmt.Errorf("%w\n%s", err, res.diagnostics(args))
	}
	l := leg{run: run, names: names, golds: golds, success: res.exit == 0}
	if eepromRun, ok := p1run.DerivedEepromRun(run); ok && l.success && p1run.EepromDerivable(golds[names.Image]) {
		if err := p.checkDerivedEeprom(a, eepromRun, work, golds[names.Image], res.stderr); err != nil {
			return leg{}, err
		}
	}
	return l, nil
}

// checkDerivedEeprom compiles eepromRun in work, where its default compile has
// run, and requires the eeprom image it writes to be the one derived from
// binary. An image that cannot be derived, as one whose dbase is 65,536 or
// more cannot, is refused; one that differs breaks the rule.
func (p *capturer) checkDerivedEeprom(a area, eepromRun p1corpus.Run, work string, binary, plainStderr []byte) error {
	names, err := p1run.NamesOf(eepromRun, a.kind)
	if err != nil {
		return err
	}
	args, err := p1run.OpenSpinArgs(eepromRun)
	if err != nil {
		return err
	}
	res := p.runner.run(work, args)
	if err := p1run.CheckDerivedEepromCompile(plainStderr, p1run.Outcome{ExitCode: res.exit, Stdout: res.stdout, Stderr: res.stderr}); err != nil {
		return fmt.Errorf("openspin %s: %w", strings.Join(args, " "), err)
	}
	got, err := os.ReadFile(filepath.Join(work, filepath.FromSlash(names.Output)))
	if err != nil {
		return fmt.Errorf("the eeprom compile wrote no image: %w", err)
	}
	want, err := p1run.DeriveEeprom(binary, names.EepromSize)
	if err != nil {
		return fmt.Errorf("refused: no eeprom image can be derived from the binary: %w", err)
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("the eeprom derivation rule is broken: the eeprom image %s is not the one derived from the binary (%s); "+
			"nothing is written for the case; compare the two images by hand against the rule p1run.DeriveEeprom states: "+
			"if the image breaks it there too, the rule is disproved and deriving eeprom images instead of committing "+
			"them must be reconsidered with this case, and if it holds, this tool is wrong",
			names.Output, firstDifference(got, want))
	}
	return nil
}

// firstDifference describes where got first differs from want.
func firstDifference(got, want []byte) string {
	n := min(len(got), len(want))
	for i := range n {
		if got[i] != want[i] {
			return fmt.Sprintf("%d bytes against %d, first difference at byte %d: $%02X <=> $%02X", len(got), len(want), i, got[i], want[i])
		}
	}
	return fmt.Sprintf("%d bytes against %d, equal as far as the shorter goes", len(got), len(want))
}

// checkRemovalLegs requires each PROGRAMS removal leg to succeed exactly when
// its top's quiet unused run does, which makes no removal golden for a top
// whose quiet unused compile fails.
func checkRemovalLegs(legs []leg) error {
	for _, l := range legs {
		if l.names.Removed == "" {
			continue
		}
		for _, q := range legs {
			if !sameTop(l.run, q.run) || !p1run.DefaultCompile(q.run, p1corpus.Unused) || !q.run.Has(p1corpus.Unused) {
				continue
			}
			_, hasBlock := l.golds[l.names.Removed]
			if q.success != hasBlock || q.success != l.success {
				return fmt.Errorf("run [%s] and run [%s] disagree: the removal leg compile succeeded %t and made a removal golden %t; the quiet unused compile succeeded %t",
					l.run.ID(), q.run.ID(), l.success, hasBlock, q.success)
			}
		}
	}
	return nil
}

// sameTop reports whether a and b compile the same top, in the same working
// folder, with the same include folders.
func sameTop(a, b p1corpus.Run) bool {
	return a.Dir == b.Dir && a.Top == b.Top && slices.Equal(a.Values(p1corpus.Include), b.Values(p1corpus.Include))
}

// writeGoldens creates each golden of files, by slash path, in dir. It
// replaces nothing: a file that exists stops it, and the files it had created
// are removed again, so a case is written whole or not at all.
func writeGoldens(dir string, files map[string][]byte) (err error) {
	var created []string
	defer func() {
		if err != nil {
			for _, path := range created {
				_ = os.Remove(path)
			}
		}
	}()
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		created = append(created, path)
		_, werr := f.Write(files[name])
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			return fmt.Errorf("%s: %w", path, werr)
		}
	}
	return nil
}

// diagnostics is the run's raw output, for a message.
func (r result) diagnostics(args []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "openspin %s: exit %d\n--- stdout ---\n%s", strings.Join(args, " "), r.exit, r.stdout)
	if !bytes.HasSuffix(r.stdout, []byte("\n")) && len(r.stdout) > 0 {
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "--- stderr ---\n%s", r.stderr)
	return b.String()
}
