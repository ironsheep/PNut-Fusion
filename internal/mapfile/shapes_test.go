package mapfile_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// The shape matrix against the image decoder. Each shape of the corpus is
// staged, built with a listing and an object file, and its image checked
// against the tree it was built to have. The map is not read here.

func TestShapeMatrixIsPresent(t *testing.T) {
	if n := len(loadShapes(t)); n < 26 {
		t.Errorf("%d shapes, want at least 26", n)
	}
}

func TestShapeVarOffsetsFollowThePackingRule(t *testing.T) {
	for _, s := range shapesWhere(t, func(s *mapcheck.Shape) bool { return s.Tree != nil }) {
		t.Run(s.Name, func(t *testing.T) {
			if problems := s.CheckArithmetic(); len(problems) > 0 {
				t.Error(strings.Join(problems, "\n"))
			}
		})
	}
}

func TestShapesListOnlyFilesThatExist(t *testing.T) {
	for _, s := range loadShapes(t) {
		t.Run(s.Name, func(t *testing.T) {
			for _, f := range s.Files {
				if _, err := os.Stat(filepath.Join(testkit.Corpus(t, shapesRel), f)); err != nil {
					t.Errorf("lists %s: %v", f, err)
				}
			}
		})
	}
}

// compiled is a shape's image from its two containers.
type compiled struct {
	listing, obj mapcheck.RawImage
	p            *mapcheck.Program
}

func compileShape(t testing.TB, s *mapcheck.Shape, dir string) compiled {
	t.Helper()
	build(t, dir, s.Top, "-l", "-O")
	data, err := os.ReadFile(filepath.Join(dir, baseName(s.Top)+".obj"))
	if err != nil {
		t.Fatal(err)
	}
	kind := mapcheck.Spin
	if s.Pasm() {
		kind = mapcheck.Pasm
	}
	obj, err := mapcheck.ParseObjFile(data, kind)
	if err != nil {
		t.Fatalf("%s.obj: %v", s.Name, err)
	}
	listing := listingImage(t, dir, s.Top)
	return compiled{listing: listing, obj: obj, p: mapcheck.Decode(listing)}
}

func TestCompiledImageMatchesConstruction(t *testing.T) {
	for _, s := range loadShapes(t) {
		t.Run(s.Name, func(t *testing.T) {
			dir := stageShape(t, s)
			if s.CompileError != nil {
				r := testkit.Run(dir, "-q", "-l", "-O", s.Top)
				if r.Code == 0 || !strings.Contains(r.Stderr, *s.CompileError) {
					t.Fatalf("exit %d, stderr %q, want a failure containing %q", r.Code, r.Stderr, *s.CompileError)
				}
				return
			}
			c := compileShape(t, s, dir)
			// Two containers from one build must carry the same image.
			if c.listing.Kind.String() != s.Kind {
				t.Errorf("listing kind %s, want %s", c.listing.Kind, s.Kind)
			}
			if !bytes.Equal(c.listing.Image, c.obj.Image) {
				t.Error("the listing's image and the .obj's differ")
			}
			if c.listing.VarSize != c.obj.VarSize {
				t.Errorf("VAR size %d in the listing, %d in the .obj", c.listing.VarSize, c.obj.VarSize)
			}
			if s.Pasm() {
				if problems := s.CheckPasm(c.listing); len(problems) > 0 {
					t.Error(strings.Join(problems, "\n"))
				}
				return
			}
			problems := append(slices.Clone(c.p.Problems), s.CheckImage(c.listing, c.p)...)
			if len(problems) > 0 {
				t.Errorf("%s:\n%s\n%s", s.Name, strings.Join(problems, "\n"), c.p.Describe())
			}
		})
	}
}

// The checker can fail.
func TestShapeCheckerCanFail(t *testing.T) {
	s01 := findShape(t, "S01_two_identical")
	c := compileShape(t, s01, stageShape(t, s01))
	mutated := func(edit func(*mapcheck.Shape)) string {
		clone := s01.Clone()
		edit(clone)
		return strings.Join(clone.CheckImage(c.listing, c.p), "\n")
	}

	t.Run("control: the true expectation passes", func(t *testing.T) {
		if problems := s01.CheckImage(c.listing, c.p); len(problems) != 0 {
			t.Errorf("problems: %v", problems)
		}
	})
	t.Run("claiming identical copies are distinct images is reported", func(t *testing.T) {
		got := mutated(func(s *mapcheck.Shape) { s.Tree.Objs[1].Node.Image = "drvv#other" })
		if !strings.Contains(got, "expected distinct") {
			t.Errorf("reported %q", got)
		}
	})
	t.Run("a wrong VAR size is reported", func(t *testing.T) {
		got := mutated(func(s *mapcheck.Shape) { s.Tree.Objs[1].Node.VarOwnSize = 16 })
		if !strings.Contains(got, "own VAR size decoded 12, expected 16") {
			t.Errorf("reported %q", got)
		}
	})
	t.Run("a DAT marker absent from the image is reported MISSING", func(t *testing.T) {
		got := mutated(func(s *mapcheck.Shape) { s.Tree.Objs[0].Node.Dat[0].Value = "0x0BADF00D" })
		if !regexp.MustCompile(`0x0BADF00D: MISSING`).MatchString(got) {
			t.Errorf("reported %q", got)
		}
	})
	t.Run("a corrupted image (marker bytes overwritten) is reported", func(t *testing.T) {
		img := slices.Clone(c.listing.Image)
		at := bytes.Index(img, []byte{0x01, 0x00, 0x50, 0xb0})
		if at <= 0 {
			t.Fatal("the marker is not in the image")
		}
		binary.LittleEndian.PutUint32(img[at:], 0)
		raw := c.listing
		raw.Image = img
		if got := strings.Join(s01.CheckImage(raw, mapcheck.Decode(raw)), "\n"); !strings.Contains(got, "MISSING") {
			t.Errorf("reported %q", got)
		}
	})
}
