package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/regress"
)

// writeP2Corpus writes a P2 corpus of one case per suite under root and
// returns the number of cases the suites select in it. Each suite gets the
// first of the names its selection accepts; a suite whose cases are the files
// of a subfolder (LARGE) gets the .lst golden that makes the file a case.
func writeP2Corpus(t *testing.T, root string) int {
	t.Helper()
	write := func(path string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("PUB main()\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, suite := range regress.P2Suites {
		dir := filepath.Join(root, filepath.FromSlash(suite.Dir))
		if suite.Glob == "*/*.spin2" {
			dir = filepath.Join(dir, "demo")
		}
		picked := ""
		for _, name := range []string{"x", "field_x", "debug_x"} {
			if suite.Select == nil || suite.Select(name) {
				picked = name
				break
			}
		}
		if picked == "" {
			t.Fatalf("suite %s selects none of the fixture names", suite.Name)
		}
		write(filepath.Join(dir, picked+".spin2"))
		if suite.CaseGold != "" {
			write(filepath.Join(dir, picked+suite.CaseGold+".GOLD"))
		}
	}
	return len(regress.P2Suites)
}

// writeP1Corpus writes a P1 corpus under root: every area has one more case
// than the one before, in the manifest's form, and the cases hold a top. It
// returns the number of cases written.
func writeP1Corpus(t *testing.T, root string) int {
	t.Helper()
	total := 0
	for i, suite := range regress.P1Suites {
		area := filepath.Join(root, filepath.FromSlash(suite.Dir))
		var manifest strings.Builder
		for n := 0; n < i%3+1; n++ {
			name := fmt.Sprintf("case%d", n)
			fmt.Fprintf(&manifest, "case %s\n  file top.spin\n  run top.spin quiet\n", name)
			if err := os.MkdirAll(filepath.Join(area, name), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(area, name, "top.spin"), []byte("PUB main\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			total++
		}
		if err := os.WriteFile(filepath.Join(area, "MANIFEST"), []byte(manifest.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return total
}

func summaryRoot(t *testing.T) (root string, p2, p1 int) {
	t.Helper()
	root = t.TempDir()
	p2 = writeP2Corpus(t, filepath.Join(root, filepath.FromSlash(regress.TargetP2.Root)))
	p1 = writeP1Corpus(t, filepath.Join(root, filepath.FromSlash(regress.TargetP1.Root)))
	return root, p2, p1
}

func TestSummaryLine(t *testing.T) {
	root, p2, p1 := summaryRoot(t)
	stats := filepath.Join(root, "stats.txt")
	if err := os.WriteFile(stats, []byte("coverage: 92.6\nneeds-test: 333\ndefensive: 34\nhost-failure: 16\nnot-classified: 2\nnames: 12 of 15\nforms: 3 of 9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errw strings.Builder
	code := run([]string{"-root", root, "-summary", "-version", "0.2.0", "-stats", stats}, &out, &errw)
	if code != exitReviewed || errw.String() != "" {
		t.Fatalf("exit %d, stderr %q", code, errw.String())
	}
	want := fmt.Sprintf("release-gate 0.2.0: all 13 steps passed; %d P2 golden cases (%d declared in internal/regress/declared.go); %d P1 golden cases; coverage 92.6%%; language names 12 of 15, forms 3 of 9; unexecuted blocks: 333 needs-test, 34 defensive, 16 host-failure, 2 not classified\n",
		p2, len(regress.Declared), p1)
	if out.String() != want {
		t.Errorf("summary line\n got %q\nwant %q", out.String(), want)
	}
	if p2 != len(regress.P2Suites) || p1 != 1+2+3+1+2+3+1+2+3+1 {
		t.Errorf("fixture corpora hold %d P2 and %d P1 cases, not the intended counts", p2, p1)
	}
}

func TestSummaryStopsWhenAnInputIsMissing(t *testing.T) {
	good := func(t *testing.T) (root, stats string) {
		root, _, _ = summaryRoot(t)
		stats = filepath.Join(root, "stats.txt")
		if err := os.WriteFile(stats, []byte("coverage: 92.6\nneeds-test: 1\ndefensive: 0\nhost-failure: 0\nnot-classified: 0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return root, stats
	}
	tests := []struct {
		name    string
		version string
		spoil   func(root, stats string)
		stderr  string
	}{
		{"no P1 corpus", "0.2.0", func(root, _ string) {
			if err := os.RemoveAll(filepath.Join(root, "testdata", "p1")); err != nil {
				t.Fatal(err)
			}
		}, "MANIFEST"},
		{"no P2 corpus", "0.2.0", func(root, _ string) {
			if err := os.RemoveAll(filepath.Join(root, "testdata", "p2")); err != nil {
				t.Fatal(err)
			}
		}, "testdata"},
		{"no record of the run", "0.2.0", func(_, stats string) {
			if err := os.Remove(stats); err != nil {
				t.Fatal(err)
			}
		}, "no record of the run's figures"},
		{"not a release version", "0.2", func(string, string) {}, "not a release version"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, stats := good(t)
			tt.spoil(root, stats)
			var out, errw strings.Builder
			code := run([]string{"-root", root, "-summary", "-version", tt.version, "-stats", stats}, &out, &errw)
			if code != exitNotEvaluable || out.String() != "" || !strings.Contains(errw.String(), tt.stderr) {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit %d, no stdout and %q", code, out.String(), errw.String(), exitNotEvaluable, tt.stderr)
			}
		})
	}
}

// TestGateStepsIsTheMakefilesCount requires gateSteps to be the n/N of every
// label of the release-gate recipe, and the labels to number the steps 1 to N.
func TestGateStepsIsTheMakefilesCount(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	label := regexp.MustCompile(`release-gate \$\(VERSION\): (\d+)/(\d+) `)
	var got []int
	for _, m := range label.FindAllStringSubmatch(string(data), -1) {
		if n, _ := strconv.Atoi(m[2]); n != gateSteps {
			t.Errorf("label %s says %s steps; gateSteps is %d", m[1], m[2], gateSteps)
		}
		n, _ := strconv.Atoi(m[1])
		got = append(got, n)
	}
	want := make([]int, gateSteps)
	for i := range want {
		want[i] = i + 1
	}
	if !slices.Equal(got, want) {
		t.Errorf("the release-gate labels number the steps %v, want %v", got, want)
	}
}
