package p1corpus

import (
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// stemNamer names a run's goldens after its top, as a plain run's are named:
// <stem>.binary.GOLD and <stem>.errout.GOLD, either of which tells how the
// run ends.
func stemNamer(r Run) (GoldenNames, error) {
	stem := strings.TrimSuffix(path.Join(r.Dir, r.Top), ".spin")
	all := []string{stem + ".binary.GOLD", stem + ".errout.GOLD"}
	return GoldenNames{All: all, Outcome: all}, nil
}

const expectManifest = `case fixed
	file top.spin
	file other.spin
	run corrects=1 top.spin quiet
	run other.spin quiet

case undefined
	file top.spin
	run no-golden=3 corrects=3 top.spin quiet
`

// expectArea returns an area directory, with a ledger beside it, whose
// expected files VerifyExpected accepts.
func expectArea(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "AREA-tests")
	writeTree(t, dir, map[string]string{
		ManifestName:                         expectManifest,
		ProvenanceName:                       "# how the expected files were made\n",
		"fixed/top.spin":                     "PUB main\n",
		"fixed/other.spin":                   "PUB main\n",
		"fixed/top.binary.GOLD":              "wrong",
		"fixed/top.binary.EXPECT":            "right",
		"fixed/other.binary.GOLD":            "kept",
		"undefined/top.spin":                 "PUB main\n",
		"undefined/top.errout.EXPECT":        "top.spin(1:1) : error : defined\n",
		"undefined/top.binary.EXPECT-ABSENT": "",
	})
	writeTree(t, filepath.Dir(dir), map[string]string{LedgerName: goodLedger})
	return dir
}

func loadExpected(dir string) error {
	m, err := Load(dir)
	if err != nil {
		return err
	}
	return m.VerifyExpected(dir, stemNamer)
}

func TestVerifyExpectedAcceptsAConformingArea(t *testing.T) {
	if err := loadExpected(expectArea(t)); err != nil {
		t.Fatal(err)
	}
}

// Expected gives the expected file beside a golden, says when an artifact is
// not produced, and gives the golden itself where nothing stands in its
// place.
func TestExpected(t *testing.T) {
	dir := expectArea(t)
	for _, tc := range []struct {
		golden, want string
		absent       bool
	}{
		{"fixed/top.binary.GOLD", "fixed/top.binary.EXPECT", false},
		{"fixed/other.binary.GOLD", "fixed/other.binary.GOLD", false},
		{"undefined/top.errout.GOLD", "undefined/top.errout.EXPECT", false},
		{"undefined/top.binary.GOLD", "", true},
	} {
		path, absent := Expected(filepath.Join(dir, filepath.FromSlash(tc.golden)))
		want := ""
		if tc.want != "" {
			want = filepath.Join(dir, filepath.FromSlash(tc.want))
		}
		if path != want || absent != tc.absent {
			t.Errorf("%s: %q, absent %v; want %q, absent %v", tc.golden, path, absent, want, tc.absent)
		}
	}
}

// TestVerifyExpectedRejects mutates a conforming area once per rule; each
// mutation must fail with a message holding the given text.
func TestVerifyExpectedRejects(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(t *testing.T, dir string)
		want   string
	}{
		{"a correction with no expected file", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "fixed", "top.binary.EXPECT"))
		}, "AREA-tests/fixed: the run on line 4 carries corrects=1 and has no expected file"},
		{"an expected file of a run without corrects=", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"fixed/other.binary.EXPECT": "x"})
		}, "AREA-tests/fixed/other.binary.EXPECT: expected file of the run on line 5, which carries no corrects="},
		{"an expected file that stands for no golden", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"fixed/top.stdout.EXPECT": "x"})
		}, "AREA-tests/fixed/top.stdout.EXPECT: expected file stands for no golden of a run of case fixed"},
		{"an absent file that stands for no golden", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"fixed/gone.binary.EXPECT-ABSENT": ""})
		}, "AREA-tests/fixed/gone.binary.EXPECT-ABSENT: expected file stands for no golden"},
		{"both an expected and an absent file", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"fixed/top.binary.EXPECT-ABSENT": ""})
		}, "AREA-tests/fixed/top.binary.EXPECT-ABSENT: the golden has both an .EXPECT and an .EXPECT-ABSENT file"},
		{"an absent file that is not empty", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"undefined/top.binary.EXPECT-ABSENT": "x"})
		}, "AREA-tests/undefined/top.binary.EXPECT-ABSENT: an .EXPECT-ABSENT file is empty; this one holds 1 bytes"},
		{"a corrected run with no golden and nothing that tells how it ends", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "undefined", "top.errout.EXPECT"))
		}, "AREA-tests/undefined: the run on line 9 carries no-golden=3 and corrects=3, and has no .EXPECT file for how it ends"},
		{"an expected file outside a case", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"top.binary.EXPECT": "x"})
		}, "AREA-tests/top.binary.EXPECT: file is not named by the manifest"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := expectArea(t)
			tc.mutate(t, dir)
			err := loadExpected(dir)
			if err == nil {
				t.Fatal("the mutated area was accepted")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not hold %q", err, tc.want)
			}
		})
	}
}
