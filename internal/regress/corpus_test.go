package regress

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// TestCaseCountIsTheCasesTestP2Compiles pins CaseCount to the case list the
// golden tests build for themselves.
func TestCaseCountIsTheCasesTestP2Compiles(t *testing.T) {
	want := 0
	for _, suite := range P2Suites {
		want += len(suiteFiles(t, suite, filepath.Join(corpusRoot, suite.Dir)))
	}
	got, err := CaseCount(corpusRoot)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("CaseCount = %d, the suites select %d", got, want)
	}
}

// TestP1CaseCountIsTheCasesTestP1Judges pins P1CaseCount to the cases that
// hold a run without a no-golden marker, read from each area's manifest.
func TestP1CaseCountIsTheCasesTestP1Judges(t *testing.T) {
	root := filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root))
	want := 0
	for _, suite := range P1Suites {
		m, err := p1corpus.Load(filepath.Join(root, suite.Dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range m.Cases {
			if slices.ContainsFunc(c.Runs, func(r p1corpus.Run) bool { return r.NoGolden == 0 }) {
				want++
			}
		}
	}
	got, err := P1CaseCount(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("P1CaseCount = %d, the manifests hold %d judged cases", got, want)
	}
	t.Logf("P1 corpus: %d judged cases", got)
}

func TestP1CaseCountOfAMissingCorpusIsAnError(t *testing.T) {
	if n, err := P1CaseCount(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Errorf("P1CaseCount of a missing corpus = %d, nil; want an error", n)
	}
}

func TestCaseCountOfAMissingCorpusIsAnError(t *testing.T) {
	if n, err := CaseCount(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Errorf("CaseCount of a missing corpus = %d, nil; want an error", n)
	}
}
