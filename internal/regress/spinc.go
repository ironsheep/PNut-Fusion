package regress

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

// spincVersion is the Spin Tools release whose compiler the P1 disagreement
// baseline describes.
const spincVersion = "0.58.1"

// spincBaselineName is the baseline's file name in the P1 corpus root.
const spincBaselineName = "spinc-classes.txt"

// spincDiagnostic matches a line spinc prints for a source it rejects:
// "<file>: <line>:<col> : error : <text>".
var spincDiagnostic = regexp.MustCompile(`(?m)^.*: error : .*$`)

// checkSpincLevel requires r, the result of running spinc with no arguments,
// to be the usage screen of release spincVersion: its banner, and exit 1. A
// tool that fails to start, a stub, or another release is none of these.
func checkSpincLevel(r Result) error {
	out := string(r.Stdout) + string(r.Stderr)
	banner := "Spin Tools Compiler - Version " + spincVersion
	if r.ExitCode != 1 || !strings.Contains(out, banner) {
		return fmt.Errorf("spinc run with no arguments must exit 1 and print %q; it exited %d\n--- stdout ---\n%s--- stderr ---\n%s",
			banner, r.ExitCode, r.Stdout, r.Stderr)
	}
	return nil
}

// spincCase is the identity of the leg's top in the baseline.
func spincCase(l p1Leg) string {
	return p1run.SpincTop(filepath.Base(l.area), l.c.Name, l.run)
}

// observeSpinc compiles the leg with tool in a copy staged under dst and sets
// the result against OpenSpin's goldens. The observation has no kind when the
// two agree, that is, both reject the source, or both compile it to the same
// image. An error means the leg was not judged: the goldens are missing or
// unreadable, or the tool did not behave as a compiler that accepts or
// rejects a source does (spincOutcome).
func (l p1Leg) observeSpinc(tool Runner, dst string) (spinc.Observation, error) {
	obs := spinc.Observation{Case: spincCase(l), Leg: p1run.SpincLeg(l.run)}
	names, err := p1run.NamesOf(l.run, l.kind)
	if err != nil {
		return obs, err
	}
	args, err := p1run.SpincArgs(l.run)
	if err != nil {
		return obs, err
	}
	golden, goldenImage, err := l.openSpinOutcome(names)
	if err != nil {
		return obs, err
	}
	work, err := p1run.Stage(l.area, l.m, l.c, l.run, dst)
	if err != nil {
		return obs, err
	}
	r := tool.Run(work, args)
	image, compiled, err := spincOutcome(r, filepath.Join(work, filepath.FromSlash(names.Output)))
	if errors.Is(err, errSpincFailed) {
		obs.Kind, obs.Detail = spinc.SpincFails, failureLine(r)
		return obs, nil
	}
	if err != nil {
		return obs, fmt.Errorf("spinc %s: %w", strings.Join(args, " "), err)
	}
	switch {
	case !golden && !compiled:
	case !golden:
		obs.Kind, obs.Detail = spinc.OpenSpinRejects, fmt.Sprintf("spinc compiled it to %d bytes", len(image))
	case !compiled:
		obs.Kind, obs.Detail = spinc.SpincRejects, oneLine(spincDiagnostic.FindString(string(r.Stdout)+"\n"+string(r.Stderr)))
	case !bytes.Equal(image, goldenImage):
		obs.Detail = "spinc against OpenSpin: " + byteDifference(image, goldenImage)
		switch {
		case len(image) > len(goldenImage):
			obs.Kind = spinc.SpincLarger
		case len(image) < len(goldenImage):
			obs.Kind = spinc.SpincSmaller
		default:
			obs.Kind = spinc.ImageSameSize
		}
	}
	return obs, nil
}

// openSpinOutcome reads from the goldens whether OpenSpin compiled the leg,
// and the image it wrote when it did. A run with neither an Errout nor an
// Image golden has no outcome to compare with.
func (l p1Leg) openSpinOutcome(n p1run.Names) (compiled bool, image []byte, err error) {
	read := func(name string) ([]byte, bool, error) {
		if name == "" {
			return nil, false, nil
		}
		data, err := os.ReadFile(filepath.Join(l.area, l.c.Name, filepath.FromSlash(name)))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return data, err == nil, err
	}
	if _, ok, err := read(n.Errout); err != nil || ok {
		return false, nil, err
	}
	data, ok, err := read(n.Image)
	if err != nil || !ok {
		return false, nil, errors.Join(err, fmt.Errorf("the run has no golden: neither %s nor %s exists", n.Image, n.Errout))
	}
	return true, data, nil
}

// spincCompiling is the line spinc prints when it starts on a source, after
// its banner. A run that stops before it never compiled anything.
const spincCompiling = "Compiling..."

// errSpincFailed is spincOutcome's error for a run that started compiling,
// then exits 1 with no diagnostic and no image: spinc gave up on the source
// without saying why (an exception, or only warnings). Such a leg is its own kind of
// disagreement, spinc.SpincFails, which the baseline must list like any other;
// it is never read as a rejection.
var errSpincFailed = errors.New("exit 1 with no diagnostic line and no image")

// failureLine is the detail of a SpincFails observation: the first line of a
// Java exception spinc printed, or a note that it printed none.
func failureLine(r Result) string {
	for _, line := range strings.Split(string(r.Stdout)+"\n"+string(r.Stderr), "\n") {
		if strings.Contains(line, "Exception") {
			return oneLine(line)
		}
	}
	return "spinc exited 1 with no diagnostic and no exception"
}

// spincOutcome reads what one spinc run did. A source it accepts exits 0 and
// writes the image at out; a source it rejects exits 1, prints at least one
// diagnostic and writes no image. A run that started compiling and exits 1
// with neither a diagnostic nor an image is errSpincFailed. Anything else is a tool that did not work,
// whatever its exit code says, and is an error: it must never pass for a
// rejection, since "spinc rejects it" is a finding about a program.
func spincOutcome(r Result, out string) (image []byte, compiled bool, err error) {
	diagnostics := func() string {
		return fmt.Sprintf("exit %d\n--- stdout ---\n%s--- stderr ---\n%s", r.ExitCode, r.Stdout, r.Stderr)
	}
	switch r.ExitCode {
	case 0:
		image, err = os.ReadFile(out)
		if err != nil {
			return nil, false, fmt.Errorf("exit 0 but no image was written at %s: %w\n%s", filepath.Base(out), err, diagnostics())
		}
		return image, true, nil
	case 1:
		if !spincDiagnostic.Match(append(append([]byte(nil), r.Stdout...), r.Stderr...)) {
			if bytes.Contains(r.Stdout, []byte(spincCompiling)) && !fileExists(out) {
				return nil, false, errSpincFailed
			}
			return nil, false, fmt.Errorf("exit 1 with no diagnostic line, so not a rejected source\n%s", diagnostics())
		}
		if fileExists(out) {
			return nil, false, fmt.Errorf("rejected the source but wrote %s\n%s", filepath.Base(out), diagnostics())
		}
		return nil, false, nil
	}
	return nil, false, fmt.Errorf("the tool did not behave as a compiler\n%s", diagnostics())
}

// oneLine returns s as one line without tabs, for a field of the disagreement
// list.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
