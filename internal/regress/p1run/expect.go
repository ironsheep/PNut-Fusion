package p1run

import (
	"fmt"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// The suffixes of the expected files beside a corrected run's goldens
// (package p1corpus, "Expected files"): ExpectSuffix in place of GoldSuffix
// for what PNut-Fusion's compiler must produce, AbsentSuffix for an artifact
// the golden has and the corrected run does not produce.
const (
	ExpectSuffix = p1corpus.ExpectSuffix
	AbsentSuffix = p1corpus.AbsentSuffix
)

// ExpectName returns the name of the expected file that stands for the
// golden gold.
func ExpectName(gold string) string { return strings.TrimSuffix(gold, GoldSuffix) + ExpectSuffix }

// AbsentName returns the name of the file that says the artifact of the
// golden gold is not produced by the corrected run.
func AbsentName(gold string) string { return strings.TrimSuffix(gold, GoldSuffix) + AbsentSuffix }

// Load reads the area directory area, a corpus of kind, as p1corpus.Load
// does, and also holds its expected files to its runs by their golden names
// (p1corpus.Manifest.VerifyExpected). The harness, which reads the expected
// files, loads an area this way. A golden area holds no multi-error step,
// stop or max-errors=: their cases are judged by their own test.
func Load(area string, kind Kind) (*p1corpus.Manifest, error) {
	m, err := p1corpus.Load(area)
	if err != nil {
		return nil, err
	}
	if m.UsesMultiError() {
		return nil, fmt.Errorf("%s: a golden area holds no step, stop or max-errors=", m.Name)
	}
	if err := m.VerifyExpected(area, goldenNamer(kind)); err != nil {
		return nil, err
	}
	return m, nil
}

// goldenNamer gives a run's golden names in a corpus of kind: every name
// NamesOf gives it, and as its outcome the image or errout of a plain run, or
// the exit of a report run.
func goldenNamer(kind Kind) p1corpus.Namer {
	return func(run p1corpus.Run) (p1corpus.GoldenNames, error) {
		n, err := NamesOf(run, kind)
		if err != nil {
			return p1corpus.GoldenNames{}, err
		}
		outcome := []string{n.Exit}
		if !n.Report() {
			outcome = []string{n.Errout}
			if n.Image != "" {
				outcome = append(outcome, n.Image)
			}
		}
		return p1corpus.GoldenNames{All: n.All(), Outcome: outcome}, nil
	}
}
