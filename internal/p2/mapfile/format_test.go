package mapfile_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// These cases hold the writer to docs/internals/MAP-File-Format.md: the worked
// example, the Overrides rules, and the cases the format names: PASM alone, no
// VAR, no DAT, a hub-mode inline label, a 255-element array, instance paths
// wider than their column's heading, and a build that fails.

const floatChild = `CON
  RATE = 1.0
  GAIN = 1
  MAXV = 1
  TINY = 1.0

VAR
  long v
  long r
  long g

PUB get() : result
  v := RATE
  r := TINY
  g := GAIN
  result := g + MAXV
`

const floatTop = `{Spin2_v55}
OBJ
  kid : "child" | RATE = 2.5, GAIN = -1, MAXV = $FFFF_FFFF, TINY = 1.0e-6

PUB main()
  kid.get()
`

// An integer override is written in signed decimal, and a float as the
// shortest decimal that is the same single-precision value. float32(1.0e-6) is
// 9.99999997e-7, not exactly 0.000001, but 0.000001 already reads back as the
// same float, so it is the shortest.
func TestFloatOverrides(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"child.spin2": floatChild, "top.spin2": floatTop})
	build(t, dir, "top.spin2", "-m")
	m := parseMap(t, readMap(t, dir, "top.spin2"))
	if len(m.Tree) != 2 || m.Tree[1].Path != "KID" {
		t.Fatalf("tree: %+v", m.Tree)
	}
	const want = "RATE=2.5,GAIN=-1,MAXV=-1,TINY=0.000001"
	if got := m.Tree[1].Overrides; got != want {
		t.Errorf("Overrides cell %q, want %q", got, want)
	}
}

func TestPasmOnlyProgram(t *testing.T) {
	dir := stageShape(t, findShape(t, "S26_pasm_only"))
	build(t, dir, "S26_pasm_only.spin2", "-m")
	text := readMap(t, dir, "S26_pasm_only.spin2")
	if !strings.Contains(text, "=== OBJECT TREE ===\n\n  (none)\n") {
		t.Error("OBJECT TREE is not (none)")
	}
	if strings.Contains(text, "VAR blocks") {
		t.Error("a PASM-only map has a VAR blocks table")
	}
	if !strings.Contains(text, "This PASM-only program is 1 image with no objects") {
		t.Error("the PASM-only sentence is missing")
	}
}

func TestNoVarStillHasTheReservedLong(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"novar.spin2": "PUB main() : r\n  r := 1\n"})
	build(t, dir, "novar.spin2", "-m")
	text := readMap(t, dir, "novar.spin2")
	if !regexp.MustCompile(`VAR bytes\s+4\n`).MatchString(text) {
		t.Error("VAR bytes is not 4")
	}
	rows := regexp.MustCompile(`(?m)^\s+\$[0-9A-F]+-\$[0-9A-F]+\s+4\s+#1\s+\(top\)\s*$`).FindAllString(section(text, "MEMORY LAYOUT", "OBJECT DETAILS"), -1)
	if len(rows) != 1 {
		t.Errorf("%d VAR block rows for (top), want 1", len(rows))
	}
	// The only instance has no VAR symbols, so no VAR sub-table appears.
	if regexp.MustCompile(`  VAR\n`).MatchString(section(text, "OBJECT DETAILS", "")) {
		t.Error("OBJECT DETAILS has a VAR table for an instance with no VAR symbols")
	}
}

func TestNoDatOmitsTheDatTable(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"nodat.spin2": "VAR long v\n\nPUB main() : r\n  v := 1\n  r := v\n"})
	build(t, dir, "nodat.spin2", "-m")
	if regexp.MustCompile(`  DAT\n`).MatchString(section(readMap(t, dir, "nodat.spin2"), "OBJECT DETAILS", "")) {
		t.Error("OBJECT DETAILS has a DAT table for an object with no DAT")
	}
}

func TestOrghInlineLabelHasNoCog(t *testing.T) {
	src := "PUB main() : r\n  r := doStep()\n\nPUB doStep() : r\n  orgh\nlbl     mov     r, #1\n  end\n  r := 5\n"
	dir := testkit.Dir(t, testkit.Files{"orgh.spin2": src})
	build(t, dir, "orgh.spin2", "-m")
	text := readMap(t, dir, "orgh.spin2")
	details := section(text, "OBJECT DETAILS", "")
	if !strings.Contains(details, "  Inline PASM\n") {
		t.Error("no Inline PASM table")
	}
	if !regexp.MustCompile(`(?m)^ {2}LBL\s+-\s+\+\$[0-9A-F]{5}\s+\$[0-9A-F]{5}$`).MatchString(details) {
		t.Errorf("the ORGH label's Cog cell is not -:\n%s", details)
	}
	// The row still reaches both indexes, as an INLINE row.
	if !regexp.MustCompile(`\bINLINE\b.*\bLBL\b`).MatchString(section(text, "ADDRESS INDEX", "SYMBOL INDEX")) {
		t.Error("ADDRESS INDEX has no INLINE row for LBL")
	}
	if !regexp.MustCompile(`(?m)^ {2}LBL\s+INLINE\s+#1\s+\$[0-9A-F]+$`).MatchString(section(text, "SYMBOL INDEX", "")) {
		t.Error("SYMBOL INDEX has no INLINE row for LBL")
	}
}

func TestArrayOf255(t *testing.T) {
	dir := stageShape(t, findShape(t, "S25_array_255"))
	build(t, dir, "S25_array_255.spin2", "-m")
	text := readMap(t, dir, "S25_array_255.spin2")
	element := regexp.MustCompile(`\[\d+\]`)
	treeRows := 0
	for _, l := range strings.Split(section(text, "OBJECT TREE", "MEMORY LAYOUT"), "\n") {
		if element.MatchString(l) {
			treeRows++
		}
	}
	if treeRows != 255 {
		t.Errorf("%d OBJECT TREE rows for the array, want 255", treeRows)
	}
	layout := section(text, "MEMORY LAYOUT", "OBJECT DETAILS")
	varRows := 0
	row := regexp.MustCompile(`^\s+\$[0-9A-F]+-\$[0-9A-F]+\s`)
	for _, l := range strings.Split(layout, "\n") {
		if row.MatchString(l) && element.MatchString(l) {
			varRows++
		}
	}
	if varRows != 255 {
		t.Errorf("%d VAR block rows for the array, want 255", varRows)
	}
	if !strings.Contains(layout, "[0..254]") {
		t.Error("the Images row does not write the run [0..254]")
	}
}

// LEFT.LOG and RIGHT.LOG sit at depth 2, four spaces in, and are nine
// characters wide: wider than the Instance heading, so every row must be
// padded to the width they make.
func TestWidePathsAlign(t *testing.T) {
	dir := stageSpec(t)
	build(t, dir, specTop, "-m")
	text := readMap(t, dir, specTop)
	var lines []string
	for _, l := range strings.Split(section(text, "OBJECT TREE", "MEMORY LAYOUT"), "\n") {
		// Every table line has a fixed two-space indent that is no column's.
		if regexp.MustCompile(`^\s+\S`).MatchString(l) {
			lines = append(lines, l[2:])
		}
	}
	rule := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "-") {
			rule = strings.Fields(l)[0]
			break
		}
	}
	if rule == "" {
		t.Fatal("no rule line in OBJECT TREE")
	}
	width := len(rule)
	if width != len("    RIGHT.LOG") {
		t.Errorf("Instance column is %d wide, want %d", width, len("    RIGHT.LOG"))
	}
	widest := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "-") || strings.HasPrefix(l, "Instance") {
			continue
		}
		if l[width:width+2] != "  " {
			t.Errorf("row %q: the Instance column is not followed by two spaces", l)
		}
		if strings.HasPrefix(strings.TrimLeft(l, " "), "RIGHT.LOG") {
			widest = strings.TrimRight(l[:width], " ")
		}
	}
	if widest != "    RIGHT.LOG" {
		t.Errorf("RIGHT.LOG row's Instance cell %q", widest)
	}
}

func TestFailedCompileWritesNoMap(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"broken.spin2": "PUB main()\n  this is not valid spin2 !!!\n"})
	if r := testkit.Run(dir, "-q", "-m", "broken.spin2"); r.Code == 0 {
		t.Fatalf("the build succeeded: %s", r.Stdout)
	}
	if _, err := os.Stat(filepath.Join(dir, "broken.map")); err == nil {
		t.Error("a failed compile left a .map")
	}
}

// The map's image and VAR block starts, read from its text, are what the
// decoder finds in the listing's image.
func TestMapMatchesTheDecoder(t *testing.T) {
	for _, name := range []string{"S01_two_identical", "S04_three_forks", "S17_three_levels", "S25_array_255"} {
		t.Run(name, func(t *testing.T) {
			s := findShape(t, name)
			dir := stageShape(t, s)
			build(t, dir, s.Top, "-m", "-l")
			m := parseMap(t, readMap(t, dir, s.Top))
			p := mapcheck.Decode(listingImage(t, dir, s.Top))
			if len(p.Problems) > 0 {
				t.Fatalf("decode: %v", p.Problems)
			}
			var imageStarts, varStarts []int
			for _, r := range m.AddressIndex {
				if r.Name != "(start)" {
					continue
				}
				switch r.Type {
				case "IMAGE":
					imageStarts = append(imageStarts, r.Address)
				case "VAR":
					varStarts = append(varStarts, r.Address)
				}
			}
			var wantImages, wantVars []int
			for _, img := range p.Images {
				wantImages = append(wantImages, img.Base)
			}
			for _, in := range p.Instances {
				wantVars = append(wantVars, in.VarBase)
			}
			slices.Sort(imageStarts)
			slices.Sort(varStarts)
			slices.Sort(wantVars)
			if !slices.Equal(imageStarts, wantImages) {
				t.Errorf("IMAGE starts %v, decoded %v", imageStarts, wantImages)
			}
			if !slices.Equal(varStarts, wantVars) {
				t.Errorf("VAR starts %v, decoded %v", varStarts, wantVars)
			}
		})
	}
}

// The comparison above is able to fail: a start that is not the decoder's
// differs from it.
func TestMapDecoderComparisonCanFail(t *testing.T) {
	decoded := []int{0, 100, 200}
	if slices.Equal([]int{0, 100, 999}, decoded) {
		t.Error("different starts compare equal")
	}
}
