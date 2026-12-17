package regress

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// TestSuiteCommandLine pins the P2 argument builder: the suite's options for
// the file's base name and folder, then "--" and the file.
func TestSuiteCommandLine(t *testing.T) {
	var gotBase, gotDir string
	s := Suite{Args: func(base, dir string) []string {
		gotBase, gotDir = base, dir
		return []string{"-v", "-l"}
	}}
	file := filepath.Join("corpus", "SPIN-tests", "a.b.spin2")
	got := s.CommandLine(file)
	if want := []string{"-v", "-l", "--", file}; !slices.Equal(got, want) {
		t.Errorf("CommandLine = %q, want %q", got, want)
	}
	if gotBase != "a.b" || gotDir != filepath.Join("corpus", "SPIN-tests") {
		t.Errorf("Args got base %q, dir %q", gotBase, gotDir)
	}
}

// TestP1SuitesAreTheAreas requires P1Suites and the P1 multi-error area
// (MultiErrorSuites) to name every area directory of the P1 corpus that holds
// a manifest, and nothing else.
func TestP1SuitesAreTheAreas(t *testing.T) {
	root := filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root))
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var areas []string
	for _, e := range entries {
		if e.IsDir() && fileExists(filepath.Join(root, e.Name(), p1corpus.ManifestName)) {
			areas = append(areas, e.Name())
		}
	}
	var suites []string
	for _, s := range P1Suites {
		suites = append(suites, s.Dir)
	}
	for _, s := range MultiErrorSuites {
		if s.Target == TargetP1 {
			suites = append(suites, s.Dir)
		}
	}
	slices.Sort(areas)
	slices.Sort(suites)
	if !slices.Equal(areas, suites) {
		t.Errorf("P1Suites name %q; the corpus's areas are %q", suites, areas)
	}
}
