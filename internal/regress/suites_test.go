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

// TestLangSuites pins which sources of this project's own P2 suites are cases
// and the options each is built with.
func TestLangSuites(t *testing.T) {
	for _, tc := range []struct {
		suite string
		files []string
		want  [][]string // each case's command line, less its file's folder
	}{
		{"LANG", []string{"child_leaf", "debug_commands", "operators"}, [][]string{
			{"-d", "-v", "-l", "-O", "--", "debug_commands.spin2"},
			{"-v", "-l", "-O", "--", "operators.spin2"},
		}},
		{"LANG-EXCEPT", []string{"dat_file_missing", "debug_slow_clock"}, [][]string{
			{"--", "dat_file_missing.spin2"},
			{"-d", "--", "debug_slow_clock.spin2"},
		}},
	} {
		t.Run(tc.suite, func(t *testing.T) {
			i := slices.IndexFunc(P2Suites, func(s Suite) bool { return s.Name == tc.suite })
			if i < 0 {
				t.Fatalf("P2Suites has no %s", tc.suite)
			}
			suite, dir := P2Suites[i], t.TempDir()
			for _, name := range tc.files {
				if err := os.WriteFile(filepath.Join(dir, name+".spin2"), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var got [][]string
			for _, file := range suiteFiles(t, suite, dir) {
				args := suite.CommandLine(file)
				args[len(args)-1] = filepath.Base(file)
				got = append(got, args)
			}
			if !slices.EqualFunc(got, tc.want, slices.Equal) {
				t.Errorf("command lines %q, want %q", got, tc.want)
			}
		})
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
