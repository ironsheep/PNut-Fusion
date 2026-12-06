package regress

import (
	"path/filepath"
	"testing"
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

func TestCaseCountOfAMissingCorpusIsAnError(t *testing.T) {
	if n, err := CaseCount(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Errorf("CaseCount of a missing corpus = %d, nil; want an error", n)
	}
}
