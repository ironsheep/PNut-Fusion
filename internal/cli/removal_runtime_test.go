package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

const (
	runTimeCount = "Kept whole, reached at run time: 1 place (listed with -v and in the map)"
	runTimeP2    = "Reached at run time: VAR statement at top.spin2:1, run-time index at top.spin2:9"
	runTimeP1    = "Reached at run time: VAR statement at top.spin:1, address taken at top.spin:8"
)

var (
	runTimeP2Files = testkit.Files{"top.spin2": "VAR\n  long buf[8]\n\nVAR\n  long spare\n\nPUB main() | i\n  i := getct()\n  buf[i] := 1\n  repeat\n"}
	runTimeP1Files = testkit.Files{"top.spin": "VAR\n  long table[4], neighbour\nVAR\n  long gone\n\nPUB main | i\n  i := cnt\n  longfill(@table, 0, i)\n"}
	// noRunTimeFiles keeps a variable whose address is taken with a constant
	// length that fits it, and removes the one beside it.
	noRunTimeFiles = testkit.Files{"top.spin2": "VAR\n  long buf[8]\n\nVAR\n  long spare\n\nPUB main()\n  buf[3] := 1\n  repeat\n"}
)

// TestRunTimeSitesAreReported checks that a program with a run-time exposure
// site gets the count line without -v and the itemised line with it, that -q
// leaves both out, and that a program with none gets neither, on both chips and
// under --openspin.
func TestRunTimeSitesAreReported(t *testing.T) {
	tests := []struct {
		name  string
		files testkit.Files
		args  []string
		line  string // the itemised line, under -v
		count string // the count line
	}{
		{"P2", runTimeP2Files, []string{"-u", "top.spin2"}, runTimeP2, "pnuts: " + runTimeCount},
		{"P1", runTimeP1Files, []string{"-u", "top.spin"}, runTimeP1, "pnuts: " + runTimeCount},
		{"openspin", runTimeP1Files, []string{"--openspin", "-u", "top.spin"}, runTimeP1, runTimeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.Dir(t, tc.files)
			plain := testkit.Run(dir, tc.args...)
			if plain.Code != 0 || !strings.Contains(plain.Stdout, tc.count) {
				t.Errorf("no count line %q (exit %d):\n%s%s", tc.count, plain.Code, plain.Stdout, plain.Stderr)
			}
			if strings.Contains(plain.Stdout, "Reached at run time") {
				t.Errorf("the itemised line is printed without -v:\n%s", plain.Stdout)
			}
			verbose := testkit.Run(dir, append([]string{"-v"}, tc.args...)...)
			if !strings.Contains(verbose.Stdout, tc.line) {
				t.Errorf("no itemised line %q under -v:\n%s", tc.line, verbose.Stdout)
			}
			quiet := testkit.Run(dir, append([]string{"-q"}, tc.args...)...)
			if strings.Contains(quiet.Stdout, "run time") {
				t.Errorf("-q printed the report:\n%s", quiet.Stdout)
			}
		})
	}
}

// TestNoRunTimeSiteNoLine checks that a program whose address uses are all
// settled at compile time has no run-time line, with or without -v.
func TestNoRunTimeSiteNoLine(t *testing.T) {
	dir := testkit.Dir(t, noRunTimeFiles)
	for _, extra := range [][]string{nil, {"-v"}} {
		r := testkit.Run(dir, append(extra, "-u", "top.spin2")...)
		if r.Code != 0 || strings.Contains(r.Stdout, "run time") {
			t.Errorf("exit %d, a run-time line for a program with no run-time site:\n%s", r.Code, r.Stdout)
		}
	}
}

// TestRunTimeSitesAreInTheMap checks that the REMOVED section of the map has a
// REACHED row for each run-time access.
func TestRunTimeSitesAreInTheMap(t *testing.T) {
	dir := testkit.Dir(t, runTimeP2Files)
	if r := testkit.Run(dir, "-q", "-u", "-m", "top.spin2"); r.Code != 0 {
		t.Fatalf("exit %d: %q", r.Code, r.Stderr)
	}
	m, err := os.ReadFile(filepath.Join(dir, "top.map"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "REACHED  run-time index of VAR statement at top.spin2:1"; !strings.Contains(string(m), want) {
		t.Errorf("the map has no row %q:\n%s", want, m)
	}
}
