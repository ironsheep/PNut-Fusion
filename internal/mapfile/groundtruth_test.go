package mapfile_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// The .map against the image, for every shape. The shape tests of
// shapes_test.go check the image against how the shape was built; these check
// the map states the same facts, against the same independent decode and, for
// symbols and DAT, against the shape's construction record.

type built struct {
	raw mapcheck.RawImage
	p   *mapcheck.Program
	m   *mapcheck.Map
}

// buildShape builds a shape's top with a listing, a map and an object file.
func buildShape(t testing.TB, dir, top string) built {
	t.Helper()
	build(t, dir, top, "-l", "-m", "-O")
	raw := listingImage(t, dir, top)
	return built{raw: raw, p: mapcheck.Decode(raw), m: parseMap(t, readMap(t, dir, top))}
}

func TestMapFactsMatchTheDecodedImage(t *testing.T) {
	for _, s := range shapesWhere(t, spin) {
		t.Run(s.Name, func(t *testing.T) {
			b := buildShape(t, stageShape(t, s), s.Top)
			if len(b.p.Problems) > 0 {
				t.Fatalf("decode inconsistent:\n%s", b.p.Describe())
			}
			if problems := mapcheck.CheckShape(s, b.m, b.raw, b.p); len(problems) > 0 {
				t.Errorf("%s:\n%s", s.Name, strings.Join(problems, "\n"))
			}
		})
	}
}

// A PASM image has no object header, so the decoder finds no images or
// instances; the map shows the whole program as image #1.
func TestPasmMapStructureMatchesTheImage(t *testing.T) {
	for _, s := range shapesWhere(t, pasm) {
		t.Run(s.Name, func(t *testing.T) {
			b := buildShape(t, stageShape(t, s), s.Top)
			if len(b.p.Images) != 0 || len(b.p.Instances) != 0 {
				t.Errorf("the decoder found %d images and %d instances in a PASM image", len(b.p.Images), len(b.p.Instances))
			}
			if len(b.m.Images) != 1 || b.m.Images[0].Image != 1 || b.m.Images[0].Start != 0 || b.m.Images[0].Size != len(b.raw.Image) {
				t.Errorf("Images %+v, want #1 at 0 of %d bytes", b.m.Images, len(b.raw.Image))
			}
			if len(b.m.VarBlocks) != 0 || len(b.m.Tree) != 0 {
				t.Errorf("%d VAR blocks and %d tree rows, want none", len(b.m.VarBlocks), len(b.m.Tree))
			}
			if b.m.Totals.CodeData != len(b.raw.Image) || b.m.Totals.Var != 0 {
				t.Errorf("totals %+v for an image of %d bytes", b.m.Totals, len(b.raw.Image))
			}
			for _, mk := range s.Dat {
				if len(b.m.Details) == 0 {
					t.Fatal("the map has no detail block, so no DAT symbol can be located")
				}
				i := slices.IndexFunc(b.m.Details[0].Dat, func(d mapcheck.DatRow) bool { return strings.EqualFold(d.Name, mk.Name) })
				if i < 0 {
					t.Fatalf("the detail block has no DAT symbol %s", mk.Name)
				}
				if hits := mapcheck.FindLong(b.raw.Image, mk.Bits()); !slices.Contains(hits, b.m.Details[0].Dat[i].Address) {
					t.Errorf("%s at %#x is not among the byte-search hits %v", mk.Name, b.m.Details[0].Dat[i].Address, hits)
				}
			}
		})
	}
}

// A written map with one address altered, in a copy on disk, is rejected by the
// decode of the same build's listing, and the rejection names the address.
func TestOracleRejectsAMapWithAnAlteredAddress(t *testing.T) {
	dir := stageSpec(t)
	b := buildShape(t, dir, specTop)
	if problems := mapcheck.CheckStructure(b.m, b.p); len(problems) != 0 {
		t.Fatalf("the unaltered map is rejected: %v", problems)
	}

	original := readMap(t, dir, specTop)
	altered := strings.Replace(original, "$00094-$000B0", "$00098-$000B0", 1)
	if altered == original {
		t.Fatal("the address to alter is not in the map")
	}
	copyDir := t.TempDir()
	path := filepath.Join(copyDir, "altered.map")
	if err := os.WriteFile(path, []byte(altered), 0o644); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	problems := mapcheck.CheckStructure(parseMap(t, string(text)), b.p)
	if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, "image #3 base: map $00098, decoded $00094") }) {
		t.Errorf("problems %v do not name the altered image base", problems)
	}
}

// The checkers above can fail, and fail naming the one thing that is wrong.
func TestGroundTruthCheckersCanFail(t *testing.T) {
	s01 := findShape(t, "S01_two_identical")
	b := buildShape(t, stageShape(t, s01), s01.Top)

	t.Run("control: the true map and expectation pass every checker", func(t *testing.T) {
		if problems := mapcheck.CheckShape(s01, b.m, b.raw, b.p); len(problems) != 0 {
			t.Errorf("problems: %v", problems)
		}
	})

	t.Run("a copied map with one VAR base altered reports exactly one failure naming it", func(t *testing.T) {
		c := b.m.Clone()
		i := slices.IndexFunc(c.VarBlocks, func(v mapcheck.VarBlockRow) bool { return strings.EqualFold(v.Instance, "A") })
		if i < 0 {
			t.Fatal("no VAR block for A")
		}
		c.VarBlocks[i].Start += 4
		problems := mapcheck.CheckStructure(&c, b.p)
		if len(problems) != 1 || !strings.Contains(problems[0], "VAR block row") || !strings.Contains(problems[0], "(A)") {
			t.Errorf("problems %v, want exactly one for VAR block row (A)", problems)
		}
	})

	t.Run("a shape with a deliberately wrong expected VAR offset fails", func(t *testing.T) {
		c := s01.Clone()
		c.Tree.Objs[0].Node.Var[0].Offset += 4
		problems := mapcheck.CheckVarSymbols(c, b.m, b.p)
		if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, "A.V1") }) {
			t.Errorf("problems %v name no A.V1", problems)
		}
	})

	t.Run("a DAT marker value absent from the image is reported", func(t *testing.T) {
		c := s01.Clone()
		c.Tree.Objs[0].Node.Dat[0].Value = "0x0BADF00D"
		problems := mapcheck.CheckDatMarkers(c, b.m, b.raw)
		if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, "not among byte-search hits") }) {
			t.Errorf("problems %v", problems)
		}
	})
}
