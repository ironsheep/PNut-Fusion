package p1run

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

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

// DefaultCompile reports whether run is a default compile, or one that also
// names the terms in extra: a quiet run, not raw, that writes the binary image
// and names no term but those of the default compile and extra.
func DefaultCompile(run p1corpus.Run, extra ...p1corpus.Term) bool {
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

// DerivedEepromRun returns, for a default compile run, the run that makes
// OpenSpin write the eeprom image of the same program: run with eeprom added
// last. Its image follows from run's binary by DeriveEeprom at its
// Names.EepromSize. It reports false for a run that is not a default compile.
func DerivedEepromRun(run p1corpus.Run) (p1corpus.Run, bool) {
	if !DefaultCompile(run) {
		return p1corpus.Run{}, false
	}
	run.Options = append(slices.Clone(run.Options), p1corpus.Option{Term: p1corpus.Eeprom})
	return run, true
}

// CheckDerivedEepromCompile requires o, the outcome of a DerivedEepromRun, to
// be the quiet success its derivation needs: exit code 0, nothing on stdout,
// and on stderr what the default compile it derives from wrote, plainStderr,
// since both compiles read the same inputs and so print the same preprocessor
// messages.
func CheckDerivedEepromCompile(plainStderr []byte, o Outcome) error {
	if o.ExitCode != 0 || len(o.Stdout) > 0 || !bytes.Equal(o.Stderr, plainStderr) {
		return fmt.Errorf("the eeprom compile must succeed, print nothing on stdout and write the same stderr as the default compile (%q): exit %d\n--- stdout ---\n%s--- stderr ---\n%s",
			plainStderr, o.ExitCode, o.Stdout, o.Stderr)
	}
	return nil
}

// ExitTooManyFiles is the exit code of OpenSpin's "Too many files!" stop
// (exit(-2), SpinSource/openspin.cpp:108), the one code besides 0 and 1 it
// returns.
const ExitTooManyFiles = 254

// exitGolden is the content of an Exit golden: the code in decimal and a line
// feed.
func exitGolden(code int) []byte { return []byte(strconv.Itoa(code) + "\n") }

// Outcome is what one OpenSpin invocation did: its exit code and streams, and
// the output image it wrote, if any.
type Outcome struct {
	ExitCode int
	Stdout   []byte
	Stderr   []byte
	// Wrote reports that the run's output file (Names.Output) exists after
	// the run; Image holds its bytes then.
	Wrote bool
	Image []byte
}

// Goldens returns the golden files an outcome of the run n names makes: the
// bytes of each, by name, as the harness reads them back. It is the capture's
// side of the rules Names states. A name the run has no golden for is not in
// the result, which also holds nothing for a golden kind the outcome does not
// make (no Errout for a compile that succeeds).
//
// A plain run's exit code is kept only when it breaks the plain pattern, 0
// with an image or 1 with Errout: any other known code (ExitTooManyFiles) is
// kept in Exit beside Errout.
//
// It refuses an outcome those rules cannot hold: an exit code other than 0, 1
// and ExitTooManyFiles, so a signal, a timeout or a failure to start (all -1)
// is never a golden; a plain run that fails and writes its
// output file, or one that succeeds and prints on stdout or writes no output;
// a removal leg that succeeds and prints no removal
// block, or whose block is malformed (RemovalBlock); an eeprom image that is
// not its program part composed by the eeprom rule, or whose size is not the
// run's.
func (n Names) Goldens(o Outcome) (map[string][]byte, error) {
	if o.ExitCode != 0 && o.ExitCode != 1 && o.ExitCode != ExitTooManyFiles {
		return nil, fmt.Errorf("OpenSpin returns exit code 0, 1 or %d; the run exited %d", ExitTooManyFiles, o.ExitCode)
	}
	golds := map[string][]byte{}
	if len(o.Stderr) > 0 {
		golds[n.Stderr] = o.Stderr
	}
	if !n.Report() {
		if err := n.plainGoldens(o, golds); err != nil {
			return nil, err
		}
		return golds, nil
	}
	golds[n.Exit] = exitGolden(o.ExitCode)
	if n.Removed != "" {
		block, err := RemovalBlock(o.Stdout)
		switch {
		case err == nil:
			golds[n.Removed] = block
		case errors.Is(err, ErrNoRemovalBlock) && o.ExitCode != 0:
			// a compile that fails prints no removal block
		case errors.Is(err, ErrNoRemovalBlock):
			return nil, errors.New("a removal leg that succeeds must print a removal block, and stdout holds none")
		default:
			return nil, err
		}
	} else if stdout := StripBanner(o.Stdout); len(stdout) > 0 {
		golds[n.Stdout] = stdout
	}
	if n.Output != "" && o.Wrote {
		image, err := n.imageGolden(o.Image)
		if err != nil {
			return nil, err
		}
		golds[n.Image] = image
	}
	return golds, nil
}

// plainGoldens adds a plain run's outcome to golds: its stdout as Errout when
// it fails, and its image when it compiles.
func (n Names) plainGoldens(o Outcome, golds map[string][]byte) error {
	if o.ExitCode != 0 {
		if o.Wrote {
			return fmt.Errorf("a failing compile wrote its output file %s", n.Output)
		}
		golds[n.Errout] = o.Stdout
		if o.ExitCode != 1 {
			golds[n.Exit] = exitGolden(o.ExitCode)
		}
		return nil
	}
	if len(o.Stdout) > 0 {
		return fmt.Errorf("a plain compile that succeeds must print nothing on stdout; it printed %q", o.Stdout)
	}
	if n.Output == "" || !o.Wrote {
		return errors.New("a plain compile that succeeds must write its output image, and none is written or judged")
	}
	image, err := n.imageGolden(o.Image)
	if err != nil {
		return err
	}
	golds[n.Image] = image
	return nil
}

// imageGolden is what the golden of an output image holds: the image, or for
// an eeprom image its program part, checked to be one the run's eeprom size
// derives again.
func (n Names) imageGolden(image []byte) ([]byte, error) {
	if n.Format != FormatEeprom {
		return image, nil
	}
	if len(image) != n.EepromSize {
		return nil, fmt.Errorf("the eeprom image is %d bytes; the run's eeprom size is %d", len(image), n.EepromSize)
	}
	return ProgramPart(image)
}
