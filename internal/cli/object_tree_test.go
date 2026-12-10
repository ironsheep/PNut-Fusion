package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// -t / --tree prints the OBJECT TREE section of the map, on either chip, once the
// build has written its files; -m writes the map. The tree is the map's section
// byte for byte, and a build that fails makes neither.

const (
	p1Tree = "=== OBJECT TREE ===\n\n" +
		"  Instance  Image  Source\n" +
		"  --------  -----  ---------\n" +
		"  (top)     #1     top.spin\n" +
		"    A[0]    #2     leaf.spin\n" +
		"    A[1]    #2     leaf.spin\n" +
		"    TWIN    #2     Leaf.spin\n\n"
	p1Top  = "OBJ\n  a[2] : \"leaf\"\n  twin : \"Leaf\"\nPUB main\n  a[0].go\n"
	p1Leaf = "VAR\n  long x\nPUB go\n  x++\n"
)

func mapSection(t *testing.T, text string) string {
	t.Helper()
	start := strings.Index(text, "=== OBJECT TREE ===")
	end := strings.Index(text, "=== MEMORY LAYOUT ===")
	if start < 0 || end < start {
		t.Fatalf("no OBJECT TREE section in\n%s", text)
	}
	return text[start:end]
}

func TestTreePrintsTheMapsSectionForP1(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": p1Top, "leaf.spin": p1Leaf})
	r := testkit.Run(dir, "-q", "-m", "-t", "top.spin")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	if !strings.Contains(r.Stdout, p1Tree) {
		t.Errorf("stdout\n%s\nlacks the tree\n%s", r.Stdout, p1Tree)
	}
	data, err := os.ReadFile(filepath.Join(dir, "top.map"))
	if err != nil {
		t.Fatal(err)
	}
	if got := mapSection(t, string(data)); got != p1Tree {
		t.Errorf("the map's tree\n%s\nwant\n%s", got, p1Tree)
	}
	if !strings.Contains(string(data), "\nSpin1\n") || strings.Contains(string(data), "Overrides") {
		t.Errorf("not a P1 map:\n%s", data)
	}
	// The files are written before the tree is printed, and the build ends as usual.
	wrote := strings.Index(r.Stdout, "Wrote top.binary")
	if wrote < 0 || wrote > strings.Index(r.Stdout, "=== OBJECT TREE ===") {
		t.Errorf("the tree is not after the files:\n%s", r.Stdout)
	}
	if got := existing(dir, "top.binary", "top.map"); len(got) != 2 {
		t.Errorf("wrote only %q", got)
	}
}

// -t alone prints the tree and writes no map; the image is written as usual.
func TestTreeAloneWritesNoMap(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": p1Top, "leaf.spin": p1Leaf})
	r := testkit.Run(dir, "-q", "--tree", "top.spin")
	if r.Code != 0 || !strings.Contains(r.Stdout, p1Tree) {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	if got := existing(dir, "top.binary", "top.map"); len(got) != 1 || got[0] != "top.binary" {
		t.Errorf("wrote %q, want the image alone", got)
	}
}

// A build that fails prints no tree and writes no map, and removes the map an
// earlier build left.
func TestAFailedBuildPrintsNoTreeAndWritesNoMap(t *testing.T) {
	for name, tc := range map[string]struct {
		files testkit.Files
		top   string
		stale string
	}{
		"P1": {testkit.Files{"top.spin": "PUB main\n  x := foo(1 2\n"}, "top.spin", "top.map"},
		"P2": {testkit.Files{"top.spin2": "PUB main()\n  x := foo(1 2\n"}, "top.spin2", "top.map"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := testkit.Dir(t, tc.files)
			if err := os.WriteFile(filepath.Join(dir, tc.stale), []byte("an earlier map\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			r := testkit.Run(dir, "-q", "-m", "-t", tc.top)
			if r.Code != 1 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			if strings.Contains(r.Stdout, "OBJECT TREE") {
				t.Errorf("a failed build printed a tree:\n%s", r.Stdout)
			}
			if got := existing(dir, tc.stale); len(got) != 0 {
				t.Errorf("a failed build left %q", got)
			}
		})
	}
}

// A compile of DAT blocks alone is not a program: -m and -t each say so, and
// the build goes on and writes its image.
func TestDatOnlyHasNoMapAndNoTree(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\nDAT\nx long 1\n"})
	r := testkit.Run(dir, "-q", "--dat-only", "-m", "-t", "top.spin")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	for _, say := range []string{"WARNING: memory map not written: --dat-only", "WARNING: object tree not printed: --dat-only"} {
		if !strings.Contains(r.Stdout, say) {
			t.Errorf("stdout lacks %q:\n%s", say, r.Stdout)
		}
	}
	if got := existing(dir, "top.dat", "top.map"); len(got) != 1 || got[0] != "top.dat" {
		t.Errorf("wrote %q, want the .dat alone", got)
	}
}

// On P2, -t prints the same section, and a PASM-only program has none: its
// tree is the section's "(none)".
func TestTreeForP2(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":  "OBJ\n  a : \"leaf\"\nPUB main()\n  a.go()\n",
		"leaf.spin2": "VAR long x\nPUB go()\n  x++\n",
		"pasm.spin2": "DAT\n  org 0\n  nop\n",
	})
	r := testkit.Run(dir, "-q", "-m", "-t", "top.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	data, err := os.ReadFile(filepath.Join(dir, "top.map"))
	if err != nil {
		t.Fatal(err)
	}
	want := mapSection(t, string(data))
	if !strings.Contains(r.Stdout, want) || !strings.Contains(want, "Overrides") {
		t.Errorf("stdout\n%s\nlacks the map's tree\n%s", r.Stdout, want)
	}
	r = testkit.Run(dir, "-q", "-t", "pasm.spin2")
	if r.Code != 0 || !strings.Contains(r.Stdout, "=== OBJECT TREE ===\n\n  (none)\n\n") {
		t.Errorf("a PASM-only program: exit %d\n%s", r.Code, output(r))
	}
}

// Under --openspin, -t is OpenSpin's: it prints the files it reaches, writes no
// image and exits with 1.
func TestOpenSpinTreeIsNotTheObjectTree(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": p1Top, "leaf.spin": p1Leaf})
	r := testkit.Run(dir, "--openspin", "-t", "top.spin")
	if r.Code != 1 || strings.Contains(r.Stdout, "OBJECT TREE") || !strings.Contains(r.Stdout, "|-leaf.spin") {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
	if got := existing(dir, "top.binary", "top.map"); len(got) != 0 {
		t.Errorf("wrote %q", got)
	}
}
