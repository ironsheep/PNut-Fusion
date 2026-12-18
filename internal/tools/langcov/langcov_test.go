package langcov

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

var (
	add  = langform.Key{Chip: langform.P1, Kind: langform.Instruction, Name: "ADD"}
	nop  = langform.Key{Chip: langform.P1, Kind: langform.Instruction, Name: "NOP"}
	plus = langform.Key{Chip: langform.P1, Kind: langform.Operator, Name: "+"}
	fold = langform.Key{Chip: langform.P2, Kind: langform.Operator, Name: "add", Form: "folded integer"}
)

// The items do not depend on the order the cases were added in. A case counts
// once, and the one named is the first of those judged on a golden, if any was.
func TestItems(t *testing.T) {
	type call struct {
		name  string
		basis Basis
		keys  []langform.Key
	}
	calls := []call{
		{"SPIN/b", Golden, []langform.Key{add, plus, add}},
		{"SPIN/b", Golden, []langform.Key{add}},
		{"SPIN/a", Reviewed, []langform.Key{add, fold}},
		{"SPIN/c", Golden, []langform.Key{add, nop}},
		{"SPIN/c", Reviewed, []langform.Key{add, nop}},
		{"SPIN/d", Reviewed, []langform.Key{fold}},
	}
	want := []Item{{add, 3, "SPIN/b", Golden}, {nop, 1, "SPIN/c", Golden}, {plus, 1, "SPIN/b", Golden}, {fold, 2, "SPIN/a", Reviewed}}
	for range 2 {
		var c Collector
		for _, a := range calls {
			c.Add(a.name, a.basis, a.keys)
		}
		if got := c.Items(); !slices.Equal(got, want) {
			t.Errorf("got  %v\nwant %v", got, want)
		}
		slices.Reverse(calls)
	}
}

func TestWriteAndRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "language.tsv")
	items := []Item{{add, 3, "SPIN/b", Golden}, {fold, 2, "SPIN/a", Reviewed}}
	if err := Write(path, items); err != nil {
		t.Fatal(err)
	}
	if got, err := Read(path); err != nil || !slices.Equal(got, items) {
		t.Errorf("read %v, %v; want %v", got, err, items)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*")); len(left) != 1 {
		t.Errorf("files left: %v", left)
	}
}

func TestReadRefuses(t *testing.T) {
	const good = "p1 instruction ADD\t3\tSPIN/b\tgolden"
	for _, tc := range []struct{ name, text, want string }{
		{"an empty file", "", "first line"},
		{"another file", "mode: set\n", "first line"},
		{"a short line", header + "\n" + good + "\np1 instruction ADD\t3\n", ":3: 2 columns"},
		{"an unknown kind", header + "\np1 thing ADD\t3\ta\tgolden\n", "no key"},
		{"a count that is no number", header + "\np1 operator +\tx\ta\tgolden\n", "invalid syntax"},
		{"no case", header + "\np1 operator +\t0\ta\tgolden\n", "no judged case"},
		{"an unknown basis", header + "\np1 operator +\t1\ta\tguess\n", "no judged case"},
	} {
		path := filepath.Join(t.TempDir(), "language.tsv")
		if err := os.WriteFile(path, []byte(tc.text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(path); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want one with %q", tc.name, err, tc.want)
		}
	}
	if _, err := Read(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("a missing file is read")
	}
}
