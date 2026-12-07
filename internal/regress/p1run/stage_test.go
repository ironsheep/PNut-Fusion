package p1run

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// stageArea writes an area directory: its MANIFEST and the files listed, each
// holding its own path. It returns the folder and the parsed manifest.
func stageArea(t *testing.T, manifest string, files ...string) (string, *p1corpus.Manifest) {
	t.Helper()
	area := filepath.Join(t.TempDir(), "AREA-tests")
	for _, f := range append([]string{p1corpus.ManifestName}, files...) {
		p := filepath.Join(area, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		content := f
		if f == p1corpus.ManifestName {
			content = manifest
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	return area, m
}

// listFiles returns the slash paths of the files under dir.
func listFiles(t *testing.T, dir string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		files = append(files, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	return files
}

const stageManifest = `case c1
	file top.spin
	file sub/child.spin
	run top.spin quiet include=../_shared/kids
	run dir=sub child.spin quiet
	run raw: -q top.spin
case c2
	file top.spin
	run top.spin quiet
shared _shared/kids
	file k.spin
shared _shared/other
	file o.spin
`

func TestStage(t *testing.T) {
	area, m := stageArea(t, stageManifest,
		"c1/top.spin", "c1/sub/child.spin", "c1/top.binary.GOLD", "c2/top.spin",
		"_shared/kids/k.spin", "_shared/other/o.spin")
	c1, _ := m.Case("c1")
	for i, tc := range []struct {
		work  string
		files []string
	}{
		{"c1", []string{"_shared/kids/k.spin", "c1/sub/child.spin", "c1/top.spin"}},
		{"c1/sub", []string{"c1/sub/child.spin", "c1/top.spin"}},
		{"c1", []string{"c1/sub/child.spin", "c1/top.spin"}},
	} {
		dst := t.TempDir()
		work, err := Stage(area, m, c1, c1.Runs[i], dst)
		if err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
		if want := filepath.Join(dst, filepath.FromSlash(tc.work)); work != want {
			t.Errorf("run %d: working folder %s, want %s", i, work, want)
		}
		if got := listFiles(t, dst); !reflect.DeepEqual(got, tc.files) {
			t.Errorf("run %d: staged %v, want %v", i, got, tc.files)
		}
		data, err := os.ReadFile(filepath.Join(dst, "c1", "top.spin"))
		if err != nil || string(data) != "c1/top.spin" {
			t.Errorf("run %d: staged c1/top.spin holds %q, %v", i, data, err)
		}
	}
}

// TestStageMakesGeneratedInputs stages every case of the P1 corpus that has
// a generated input, and finds each input made in the staging copy.
func TestStageMakesGeneratedInputs(t *testing.T) {
	areas, err := filepath.Glob(filepath.Join(corpusRoot, "*-tests"))
	if err != nil {
		t.Fatal(err)
	}
	staged := 0
	for _, area := range areas {
		m, err := p1corpus.ReadFile(filepath.Join(area, p1corpus.ManifestName))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range m.Cases {
			if len(c.Generated) == 0 {
				continue
			}
			dst := t.TempDir()
			if _, err := Stage(area, m, c, c.Runs[0], dst); err != nil {
				t.Errorf("%s: %v", c.Name, err)
				continue
			}
			for _, g := range c.Generated {
				if !fileExists(filepath.Join(dst, c.Name, filepath.FromSlash(g.Path))) {
					t.Errorf("%s: generated input %s was not made", c.Name, g.Path)
				}
			}
			staged++
		}
	}
	if staged == 0 {
		t.Fatal("the corpus has no case with a generated input")
	}
	t.Logf("%d cases with generated inputs staged", staged)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

const aliasManifest = `case pkg
	file Demo.spin
	run Demo.spin quiet include=../lib2 include=../lib
	run Demo.spin quiet
shared lib
	file ALIASES
	file FullDuplexSerial.spin
	file TV_Text.spin
shared lib2
	file Simple_Serial.spin
`

// aliasArea writes a PROGRAMS-shaped area whose lib/ALIASES holds aliases.
func aliasArea(t *testing.T, aliases string) (string, *p1corpus.Manifest) {
	t.Helper()
	area, m := stageArea(t, aliasManifest, "pkg/Demo.spin", "lib/ALIASES", "lib/FullDuplexSerial.spin",
		"lib/TV_Text.spin", "lib2/Simple_Serial.spin")
	if err := os.WriteFile(filepath.Join(area, "lib", "ALIASES"), []byte(aliases), 0o644); err != nil {
		t.Fatal(err)
	}
	return area, m
}

const goodAliases = "# spellings the programs use, beside the committed ones\n" +
	"fullduplexserial.spin\tFullDuplexSerial.spin\n\n" +
	"FULLDUPLEXSERIAL.SPIN\tFullDuplexSerial.spin\n" +
	"tv_text.spin\tTV_Text.spin\n"

func TestStageCreatesTheAliasSpellings(t *testing.T) {
	area, m := aliasArea(t, goodAliases)
	c, _ := m.Case("pkg")
	dst := t.TempDir()
	if folds, err := probeFoldsCase(dst); err != nil || folds {
		t.Skipf("the temp folder folds case (%v), so it cannot hold the spellings apart", err)
	}
	work, err := Stage(area, m, c, c.Runs[0], dst)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"lib/ALIASES", "lib/FULLDUPLEXSERIAL.SPIN", "lib/FullDuplexSerial.spin", "lib/TV_Text.spin",
		"lib/fullduplexserial.spin", "lib/tv_text.spin", "lib2/Simple_Serial.spin", "pkg/Demo.spin"}
	if got := listFiles(t, dst); !reflect.DeepEqual(got, want) {
		t.Errorf("staged %v, want %v", got, want)
	}
	// From the working folder, as the compiler resolves it.
	data, err := os.ReadFile(filepath.Join(work, "..", "lib", "fullduplexserial.spin"))
	if err != nil || string(data) != "lib/FullDuplexSerial.spin" {
		t.Errorf("the spelling holds %q, %v; want the canonical file", data, err)
	}
	// A run whose includes reach no shared folder stages no library.
	dst = t.TempDir()
	if _, err := Stage(area, m, c, c.Runs[1], dst); err != nil {
		t.Fatal(err)
	}
	if got := listFiles(t, dst); !reflect.DeepEqual(got, []string{"pkg/Demo.spin"}) {
		t.Errorf("a run without includes staged %v", got)
	}
}

func TestStageCreatesNoSpellingInACaseInsensitiveFolder(t *testing.T) {
	area, m := aliasArea(t, goodAliases)
	c, _ := m.Case("pkg")
	saved := foldsCase
	t.Cleanup(func() { foldsCase = saved })
	foldsCase = func(string) (bool, error) { return true, nil }
	dst := t.TempDir()
	if _, err := Stage(area, m, c, c.Runs[0], dst); err != nil {
		t.Fatal(err)
	}
	want := []string{"lib/ALIASES", "lib/FullDuplexSerial.spin", "lib/TV_Text.spin", "lib2/Simple_Serial.spin", "pkg/Demo.spin"}
	if got := listFiles(t, dst); !reflect.DeepEqual(got, want) {
		t.Errorf("staged %v, want only the committed files %v", got, want)
	}
}

// TestStageStopsAtABadAliasLine holds each kind of bad ALIASES line: staging
// stops, naming the file and the line.
func TestStageStopsAtABadAliasLine(t *testing.T) {
	for _, tc := range []struct{ name, aliases, want string }{
		{"canonical file missing", "# one good line first\nfds.spin\tFullDuplexSerial.spin\ntv.spin\tTV.spin\n",
			`lib/ALIASES:3: canonical file "TV.spin" is not a file of lib`},
		{"spelling is committed", "TV_Text.spin\tFullDuplexSerial.spin\n",
			`lib/ALIASES:1: spelling "TV_Text.spin" is itself a committed file of lib`},
		{"no tab", "fds.spin FullDuplexSerial.spin\n", `lib/ALIASES:1: "fds.spin FullDuplexSerial.spin" is not <spelling> TAB <canonical name>`},
		{"a path for a spelling", "sub/fds.spin\tFullDuplexSerial.spin\n", `lib/ALIASES:1: spelling "sub/fds.spin" is not a name in the folder`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			area, m := aliasArea(t, tc.aliases)
			c, _ := m.Case("pkg")
			dst := t.TempDir()
			_, err := Stage(area, m, c, c.Runs[0], dst)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("Stage: %v\nwant: %s", err, tc.want)
			}
			if fileExists(filepath.Join(dst, "lib", "fds.spin")) {
				t.Error("a spelling was created before the bad line stopped staging")
			}
		})
	}
}

// TestProbeFoldsCase holds the probe to a direct look at the same folder.
func TestProbeFoldsCase(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	want := fileExists(filepath.Join(dir, "A"))
	got, err := probeFoldsCase(dir)
	if err != nil || got != want {
		t.Errorf("probeFoldsCase = %v, %v; the folder folds case: %v", got, err, want)
	}
	if got := listFiles(t, dir); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("the probe left %v", got)
	}
}

func TestStageNamesAMissingFile(t *testing.T) {
	area, m := stageArea(t, stageManifest,
		"c1/top.spin", "c1/sub/child.spin", "c2/top.spin", "_shared/kids/k.spin", "_shared/other/o.spin")
	if err := os.Remove(filepath.Join(area, "c1", "sub", "child.spin")); err != nil {
		t.Fatal(err)
	}
	c1, _ := m.Case("c1")
	_, err := Stage(area, m, c1, c1.Runs[0], t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "c1/sub/child.spin") {
		t.Errorf("Stage with a missing file: %v; want an error naming c1/sub/child.spin", err)
	}
}
