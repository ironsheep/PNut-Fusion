package mapfile_test

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// Eight named fixtures, each built once and checked against its expected.json,
// which holds only facts a person can check against the source. Every address
// in a check comes from the map itself, and the image bases are checked against
// the decoder's reading of the listing.

type fixture struct {
	dir, top string
	files    []string
}

var fixtures = map[string]fixture{
	"test1-simple":   {"test1-simple", "simple_top.spin2", []string{"simple_top.spin2", "simple_child.spin2"}},
	"test2-deep":     {"test2-deep", "deep_top.spin2", []string{"deep_top.spin2", "deep_mid.spin2", "deep_leaf.spin2"}},
	"test3-wide":     {"test3-wide", "wide_top.spin2", []string{"wide_top.spin2", "wide_a.spin2", "wide_b.spin2", "wide_c.spin2"}},
	"test4-override": {"test4-override", "override_top.spin2", []string{"override_top.spin2", "param_child.spin2"}},
	"test5-inline":   {"test5-inline", "inline_top.spin2", []string{"inline_top.spin2"}},
	"test6-hubexec":  {"test6-hubexec", "hubexec_top.spin2", []string{"hubexec_top.spin2"}},
	"test7-version":  {"test7-version", "version_top.spin2", []string{"version_top.spin2"}},
	"test8-struct":   {"test8-struct", "struct_map.spin2", []string{"struct_map.spin2"}},
}

// stageFixture stages a fixture's sources and builds them with a listing and a
// map.
func stageFixture(t testing.TB, name string) (dir string, f fixture) {
	t.Helper()
	f = fixtures[name]
	dir = testkit.StageFiles(t, corpus+"/"+f.dir, f.files...)
	build(t, dir, f.top, "-l", "-m")
	return dir, f
}

func readExpected(t testing.TB, f fixture) *mapcheck.Expected {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testkit.Corpus(t, corpus), f.dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	e, err := mapcheck.ParseExpected(data)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func verify(t testing.TB, dir string, f fixture, e *mapcheck.Expected) []mapcheck.Check {
	t.Helper()
	checks, err := mapcheck.Verify(e, readMap(t, dir, f.top), listingImage(t, dir, f.top))
	if err != nil {
		t.Fatal(err)
	}
	return checks
}

func TestFixtures(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(fixtures)) {
		t.Run(name, func(t *testing.T) {
			dir, f := stageFixture(t, name)
			e := readExpected(t, f)
			checks := verify(t, dir, f, e)
			t.Run("verifies against expected.json and the decoder", func(t *testing.T) {
				if failed := mapcheck.Failed(checks); len(failed) > 0 {
					t.Error(mapcheck.Format(name, checks))
				}
			})
			t.Run("has the expected instance and image counts", func(t *testing.T) {
				for _, c := range []struct {
					check string
					want  int
				}{{"instance count", e.Totals.Instances}, {"image count", e.Totals.Images}} {
					i := slices.IndexFunc(checks, func(k mapcheck.Check) bool { return k.Name == c.check })
					if i < 0 {
						t.Fatalf("no %q check", c.check)
					}
					if !checks[i].Passed || checks[i].Expected != strconv.Itoa(c.want) {
						t.Errorf("%s: %+v, want %d", c.check, checks[i], c.want)
					}
				}
			})
		})
	}
}

// test4-override forks one source file into three images. It is the case that
// exposed a symbol listed once at the first image's base, and method rows that
// held header-table slot numbers where an address belongs.
func TestOverrideIndexesDescribeEveryImage(t *testing.T) {
	dir, f := stageFixture(t, "test4-override")
	text := readMap(t, dir, f.top)

	// sectionRows returns the non-blank lines of a section's table.
	sectionRows := func(name string) []string {
		var rows []string
		lines := strings.Split(text, "\n")
		at := slices.Index(lines, "=== "+name+" ===")
		if at < 0 {
			t.Fatalf("no %s section", name)
		}
		for _, l := range lines[at+1:] {
			if strings.HasPrefix(l, "=== ") {
				break
			}
			if strings.TrimSpace(l) != "" {
				rows = append(rows, l)
			}
		}
		return rows
	}
	hexOf := func(s string) int {
		n, err := strconv.ParseInt(strings.TrimPrefix(s, "$"), 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		return int(n)
	}

	t.Run("SYMBOL INDEX carries one row per instance, each at its own address", func(t *testing.T) {
		var rows []string
		for _, l := range sectionRows("SYMBOL INDEX") {
			if regexp.MustCompile(`^\s+COMPUTE\s`).MatchString(l) {
				rows = append(rows, l)
			}
		}
		if len(rows) != 3 {
			t.Fatalf("%d COMPUTE rows, want 3", len(rows))
		}
		var owners, addresses []string
		for _, l := range rows {
			cells := strings.Fields(l)
			owners, addresses = append(owners, cells[2]), append(addresses, cells[3])
		}
		slices.Sort(owners)
		if !slices.Equal(owners, []string{"#2", "#3", "#4"}) {
			t.Errorf("owners %v", owners)
		}
		slices.Sort(addresses)
		if len(slices.Compact(addresses)) != 3 {
			t.Errorf("addresses %v are not distinct", addresses)
		}
	})

	t.Run("ADDRESS INDEX lists every image and stays in ascending address order", func(t *testing.T) {
		var addresses []int
		images := 0
		for _, l := range sectionRows("ADDRESS INDEX") {
			if !regexp.MustCompile(`^\s+\$[0-9A-F]+\s`).MatchString(l) {
				continue
			}
			addresses = append(addresses, hexOf(strings.Fields(l)[0]))
			if regexp.MustCompile(`\sIMAGE\s`).MatchString(l) {
				images++
			}
		}
		if !slices.IsSorted(addresses) {
			t.Error("addresses are not in ascending order")
		}
		if images != 4 {
			t.Errorf("%d IMAGE rows, want 4", images)
		}
	})

	t.Run("every METHOD address falls inside its own image, not at a slot index", func(t *testing.T) {
		type span struct{ start, end int }
		spans := make(map[string]span)
		layoutRow := regexp.MustCompile(`^\s*\$([0-9A-F]+)-\$([0-9A-F]+)\s+\d+\s+(#\d+)`)
		for _, l := range sectionRows("MEMORY LAYOUT") {
			// The Images table comes first, and its row for an image is the
			// image's; the VAR blocks table after it has rows of the same shape.
			if m := layoutRow.FindStringSubmatch(l); m != nil {
				if _, seen := spans[m[3]]; !seen {
					spans[m[3]] = span{hexOf("$" + m[1]), hexOf("$" + m[2])}
				}
			}
		}
		if len(spans) == 0 {
			t.Fatal("no images in MEMORY LAYOUT")
		}
		methods := 0
		for _, l := range sectionRows("ADDRESS INDEX") {
			if !regexp.MustCompile(`\sMETHOD\s`).MatchString(l) {
				continue
			}
			methods++
			cells := strings.Fields(l)
			sp, ok := spans[cells[2]]
			if !ok {
				t.Fatalf("no image %s", cells[2])
			}
			// A slot index would be a small number far below its image's base.
			if a := hexOf(cells[0]); a < sp.start || a > sp.end {
				t.Errorf("METHOD %s at $%X is outside image %s ($%X-$%X)", cells[3], a, cells[2], sp.start, sp.end)
			}
		}
		if methods == 0 {
			t.Error("no METHOD rows")
		}
	})
}
