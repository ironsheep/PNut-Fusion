package p1run

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// ErrNoSpincEquivalent is the error of a run that Spin Tools' spinc cannot
// carry out as the neutral manifest states it: a term it has no option for, a
// raw run, or a top whose output file it would not name as OpenSpin does. The
// run is not compared with spinc.
var ErrNoSpincEquivalent = errors.New("no spinc equivalent")

// SpincArgs returns the arguments that make spinc carry out run, a default
// compile or an unused compile, in the run's working folder: -b, then each
// option in manifest order, then -o and the stem of the binary image's name,
// then the top file. spinc writes the image to the stem with ".binary" added,
// which is the file OpenSpin writes (Names.Output), so the two compiles'
// images are found in the same place.
//
// The terms map as follows. Include is -L, which names a library folder as
// OpenSpin's -I does; define is -D; unused is -u; binary is the -b that is
// always given. Quiet is not passed: spinc prints its errors only when it is
// not quiet, and the harness tells a rejected source from a tool that failed
// by those words. An eeprom size is not passed either; it changes nothing in
// a binary image. Every other term, and a raw run, has no spinc equivalent and
// returns an error wrapping ErrNoSpincEquivalent.
func SpincArgs(run p1corpus.Run) ([]string, error) {
	if run.Raw {
		return nil, fmt.Errorf("%w: a raw run is OpenSpin's own command line", ErrNoSpincEquivalent)
	}
	stem, ok := spincStem(run.Top)
	if !ok {
		return nil, fmt.Errorf("%w: the top %q has no .spin to cut the output name at", ErrNoSpincEquivalent, run.Top)
	}
	args := []string{"-b"}
	for _, o := range run.Options {
		switch o.Term {
		case p1corpus.Quiet, p1corpus.Binary, p1corpus.EepromSize:
			// not passed
		case p1corpus.Unused:
			args = append(args, "-u")
		case p1corpus.Include:
			args = append(args, "-L", o.Value)
		case p1corpus.Define:
			args = append(args, "-D", o.Value)
		default:
			return nil, fmt.Errorf("%w: the term %q", ErrNoSpincEquivalent, o.Term)
		}
	}
	return append(args, "-o", stem, run.Top), nil
}

// SpincComparable reports whether SpincArgs can carry out run.
func SpincComparable(run p1corpus.Run) bool {
	_, err := SpincArgs(run)
	return err == nil
}

// SpincTop is the identity of the top a run compiles in the disagreement
// baseline: the area directory, the case folder, and the top as the run
// reaches it (its working folder, then its name), as slash paths.
func SpincTop(area, caseName string, run p1corpus.Run) string {
	return path.Join(area, caseName, run.Dir, run.Top)
}

// SpincLeg labels a run within its top: "default" or "unused", then the
// options that change what is compiled, then the working folder when the run
// names one. Quiet and binary change nothing, and the include folders name
// where files are found, not what the compile is, so neither is part of the
// label.
func SpincLeg(run p1corpus.Run) string {
	label := "default"
	if run.Has(p1corpus.Unused) {
		label = "unused"
	}
	for _, o := range run.Options {
		switch o.Term {
		case p1corpus.Quiet, p1corpus.Binary, p1corpus.Unused, p1corpus.Include:
		default:
			label += " " + o.String()
		}
	}
	if run.Dir != "" {
		label += " dir=" + run.Dir
	}
	return label
}

// spincStem is the output name stem for top: the name OpenSpin writes the
// binary image to (outputOf), less its extension.
func spincStem(top string) (string, bool) {
	out := outputOf(top, FormatBinary)
	if out == "" {
		return "", false
	}
	return strings.TrimSuffix(out, "."+string(FormatBinary)), true
}
