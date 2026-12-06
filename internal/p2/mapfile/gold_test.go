package mapfile_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// The golden corpora against the image decoder and the map.
//
// For every program of a corpus whose Windows .obj.GOLD has child objects:
//
//  1. the golden decodes with no inconsistency, as PNut's own bytes;
//  2. a fresh build, staged in a folder of its own, has the same image in its
//     listing and in its .obj;
//  3. that image equals the golden's, byte for byte;
//  4. the fresh build's map agrees structurally (image regions, slot counts,
//     VAR bases, method addresses) with the same decode.
//
// The goldens are read in place and never written.

type goldCorpus struct {
	dir string
	// only limits the programs to these base names; empty means every program.
	only []string
	// debug says which programs the golden was built with -d.
	debug func(base string) bool
	// blobs are the corpus's non-source inputs, such as DAT FILE data.
	blobs []string
}

func never(string) bool { return false }

func startsWith(prefix string) func(string) bool {
	return func(b string) bool { return strings.HasPrefix(b, prefix) }
}

var goldCorpora = []goldCorpus{
	{dir: "p2/OBJ-tests", debug: never},
	{dir: "p2/COV-tests", only: []string{"coverage_001", "debug_test_002", "debug_test_002_c1", "debug_test_002_c2"}, debug: startsWith("debug_test")},
	{dir: "p2/LARGE-tests/HUB75", debug: never},
	{dir: "p2/LARGE-tests/PnlLtMeas", debug: never},
	{dir: "p2/LARGE-tests/eInk", debug: never},
	{dir: "p2/LARGE-tests/Flash-FS", debug: startsWith("flash_fs_demo")},
	{dir: "p2/LARGE-tests/MultSrvo", debug: startsWith("demo_quad")},
	{dir: "p2/LARGE-tests/OctoSerial", debug: startsWith("demo_octo")},
	{dir: "p2/LARGE-tests/TOF", debug: startsWith("demo_180"), blobs: []string{"vl53l5cx_mm1_1_fw.dat", "p2font16"}},
	// A local-only corpus: it is in a checkout only where it was placed by hand.
	{dir: "p2/WUMMI-tests", debug: func(string) bool { return true }},
}

// withChildren lists the programs of a corpus whose golden .obj has child
// slots, by base name.
func (c goldCorpus) withChildren(t testing.TB, dir string) []string {
	t.Helper()
	golds, err := filepath.Glob(filepath.Join(dir, "*.obj.GOLD"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(golds)
	var out []string
	for _, g := range golds {
		base := strings.TrimSuffix(filepath.Base(g), ".obj.GOLD")
		if len(c.only) > 0 && !slices.Contains(c.only, base) {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, base+".spin2")); err != nil {
			continue
		}
		data, err := os.ReadFile(g)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := mapcheck.ParseObjFile(data, mapcheck.Spin)
		if err != nil {
			continue // a PASM-only or header-less golden has no object tree
		}
		if p := mapcheck.Decode(raw); len(p.Images) > 0 && len(p.Images[0].Slots) > 0 {
			out = append(out, base)
		}
	}
	return out
}

// topology is a decode without the bytes a numeric difference could move.
func topology(p *mapcheck.Program) string {
	type image struct {
		Base, Methods, Padded int
		Slots                 []mapcheck.SlotPair
	}
	v := struct {
		Length, Var int
		Instances   []mapcheck.Instance
		Images      []image
	}{Length: p.ImageLength, Var: p.VarSize, Instances: p.Instances}
	for _, o := range p.Images {
		v.Images = append(v.Images, image{Base: o.Base, Methods: len(o.Methods), Padded: mapcheck.AlignLong(o.Size), Slots: o.Slots})
	}
	data, _ := json.Marshal(v)
	return string(data)
}

func TestGoldCorpora(t *testing.T) {
	for _, c := range goldCorpora {
		t.Run(c.dir, func(t *testing.T) {
			src := testkit.Corpus(t, c.dir)
			if _, err := os.Stat(src); err != nil {
				t.Skipf("%s is not in this checkout", c.dir)
			}
			fixtures := c.withChildren(t, src)
			if len(fixtures) == 0 {
				t.Fatal("the corpus has no programs with child objects")
			}
			names, err := filepath.Glob(filepath.Join(src, "*.spin2"))
			if err != nil {
				t.Fatal(err)
			}
			for i, n := range names {
				names[i] = filepath.Base(n)
			}
			dir := testkit.StageFiles(t, c.dir, append(names, c.blobs...)...)

			for _, base := range fixtures {
				t.Run(base, func(t *testing.T) {
					goldData, err := os.ReadFile(filepath.Join(src, base+".obj.GOLD"))
					if err != nil {
						t.Fatal(err)
					}
					gold, err := mapcheck.ParseObjFile(goldData, mapcheck.Spin)
					if err != nil {
						t.Fatal(err)
					}
					goldProgram := mapcheck.Decode(gold)
					if len(goldProgram.Problems) > 0 {
						t.Fatalf("the golden decodes with problems: %v", goldProgram.Problems)
					}

					flags := []string{"-l", "-m", "-O"}
					if c.debug(base) {
						flags = append([]string{"-d"}, flags...)
					}
					build(t, dir, base+".spin2", flags...)
					listing := listingImage(t, dir, base+".spin2")
					objData, err := os.ReadFile(filepath.Join(dir, base+".obj"))
					if err != nil {
						t.Fatal(err)
					}
					obj, err := mapcheck.ParseObjFile(objData, mapcheck.Spin)
					if err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(listing.Image, obj.Image) || listing.VarSize != obj.VarSize {
						t.Fatal("the listing's image and the .obj's differ")
					}
					fresh := mapcheck.Decode(listing)
					if len(fresh.Problems) > 0 {
						t.Fatalf("the fresh decode is inconsistent:\n%s", fresh.Describe())
					}

					m := parseMap(t, readMap(t, dir, base+".spin2"))
					if problems := mapcheck.CheckStructure(m, fresh); len(problems) > 0 {
						t.Errorf("the map's structure disagrees with the decode:\n%s", strings.Join(problems, "\n"))
					}
					if !bytes.Equal(listing.Image, gold.Image) || listing.VarSize != gold.VarSize {
						first := 0
						for first < min(len(listing.Image), len(gold.Image)) && listing.Image[first] == gold.Image[first] {
							first++
						}
						t.Errorf("the image differs from the golden: length %d vs %d, VAR %d vs %d, first difference at $%x",
							len(listing.Image), len(gold.Image), listing.VarSize, gold.VarSize, first)
					}
					if a, b := topology(fresh), topology(goldProgram); a != b {
						t.Errorf("the decoded tree differs from the golden's:\n%s\n%s", a, b)
					}
				})
			}
		})
	}
}
