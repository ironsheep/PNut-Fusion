package cli_test

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/archive"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// --archive writes the project zip beside the source: every file the compile
// read, flat by base name, behind a README that is the object tree, the day and
// the tool. testkit's clock stands still at 2026-03-04 05:06:07 UTC.

const zipName = "top-Archive-Date-2026.03.04-Time-05.06.zip"

// archiveP2 is a P2 program of the kinds of file an archive holds: an include
// found in an include folder, a data file named by a FILE statement, and two
// children that share a third.
var archiveP2 = testkit.Files{
	"top.spin2": "' a project\n#include \"defs.spin2\"\nCON\n  _clkfreq = 10_000_000\nOBJ\n  a : \"a\"\n  b : \"b\"\n" +
		"PUB main() : r\n  a.go()\n  b.go()\n  return BYTE[@blob][0] + WIDTH\nDAT\nblob  file \"blob.dat\"\n",
	"a.spin2":        "OBJ\n  s : \"shared\"\nPUB go()\n  s.go()\n",
	"b.spin2":        "OBJ\n  s : \"shared\"\nPUB go()\n  s.go()\n  s.go()\n",
	"shared.spin2":   "PUB go()\n  return\n",
	"inc/defs.spin2": "CON\n  WIDTH = 8\n",
	"blob.dat":       "blobbytes\n",
}

// archiveP1 is the same program in Spin.
var archiveP1 = testkit.Files{
	"top.spin": "' a project\n#include \"defs.spin\"\nCON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\nOBJ\n  a : \"a\"\n  b : \"b\"\n" +
		"PUB main\n  a.go\n  b.go\n  result := byte[@blob][0] + WIDTH\nDAT\nblob  file \"blob.dat\"\n",
	"a.spin":        "OBJ\n  s : \"shared\"\nPUB go\n  s.go\n",
	"b.spin":        "OBJ\n  s : \"shared\"\nPUB go\n  s.go\n  s.go\n",
	"shared.spin":   "PUB go\n  return\n",
	"inc/defs.spin": "CON\n  WIDTH = 8\n",
	"blob.dat":      "blobbytes\n",
}

// archiveCase is a program, the command line that builds it, and what the
// archive of it holds.
type archiveCase struct {
	name    string
	files   testkit.Files
	options []string // before the source file
	source  string
	image   string // the file the build writes the program to
	entries []string
	readme  string // the reviewed README, under internal/archive/testdata
}

var archiveCases = []archiveCase{
	{
		name: "P2", files: archiveP2, options: []string{"-I", "inc", "--"}, source: "top.spin2", image: "top.bin",
		entries: []string{"_README_.txt", "top.spin2", "defs.spin2", "a.spin2", "shared.spin2", "b.spin2", "blob.dat"},
	},
	{
		name: "P1", files: archiveP1, options: []string{"-I", "inc", "--"}, source: "top.spin", image: "top.binary",
		entries: []string{"_README_.txt", "top.spin", "defs.spin", "a.spin", "shared.spin", "b.spin", "blob.dat"},
		readme:  "nested.README",
	},
}

// zipAt opens the archive at path and returns its entries in order, and what
// each holds.
func zipAt(t *testing.T, path string) ([]*zip.File, map[string][]byte) {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = zr.Close() })
	content := map[string][]byte{}
	for _, f := range zr.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		content[f.Name] = b
	}
	return zr.File, content
}

// unpack writes the entries of the archive at path, but the README, into a new
// empty folder, and returns it.
func unpack(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := archive.Unpack(data, dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func entryNames(files []*zip.File) []string {
	var names []string
	for _, f := range files {
		names = append(names, f.Name)
	}
	return names
}

// zipsIn lists the archives in dir.
func zipsIn(t *testing.T, dir string) []string {
	t.Helper()
	zips, err := filepath.Glob(filepath.Join(dir, "*.zip"))
	if err != nil {
		t.Fatal(err)
	}
	return zips
}

var (
	archivedLine = regexp.MustCompile(`(?m)^(Archived :  )[^\r\n]*`)
	versionText  = regexp.MustCompile(`(?m)^(    Tool :  pnut-fusion v)[^\r\n]*`)
)

// maskedReadme is the README of an archive with the two things that change from
// run to run masked: the date and time it states are <DATE>, and the version of
// the tool <VERSION>. The reviewed README files, kept with LF line ends and
// without the blanks at the ends of lines, are compared to it by sameReadme.
func maskedReadme(readme []byte) string {
	text := archivedLine.ReplaceAllString(string(readme), "${1}<DATE>")
	return versionText.ReplaceAllString(text, "${1}<VERSION>")
}

// sameReadme fails the test unless the README, masked, is the reviewed file
// name of internal/archive/testdata, which is the same text with LF line ends
// and no blank before a line end.
func sameReadme(t *testing.T, readme []byte, name string) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join(testkit.Root(t), "internal", "archive", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(maskedReadme(readme), "\r\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	if got := strings.Join(lines, "\n"); got != string(want) {
		t.Errorf("the README is not the reviewed %s\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
	}
}

// The archive is named for the project and the minute, lies beside the source,
// holds the README and then each file the compile read once, in the order the
// compile reached them: the source and what it included, the objects, and the
// data files last. The README is the reviewed text.
func TestArchiveHoldsEveryFileTheBuildRead(t *testing.T) {
	for _, c := range archiveCases {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			r := testkit.Run(dir, append(append([]string{"-q", "--archive"}, c.options...), c.source)...)
			if r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			if !strings.Contains(r.Stdout, "Wrote "+zipName+"\r\n") {
				t.Errorf("the run does not announce %s:\n%s", zipName, r.Stdout)
			}
			files, content := zipAt(t, filepath.Join(dir, zipName))
			if got := entryNames(files); !slices.Equal(got, c.entries) {
				t.Errorf("entries %q, want %q", got, c.entries)
			}
			for name, data := range c.files {
				if got, ok := content[filepath.Base(name)]; !ok || !bytes.Equal(got, []byte(data)) {
					t.Errorf("%s: the entry holds %q, want %q", name, got, data)
				}
			}
			if c.readme != "" {
				sameReadme(t, content["_README_.txt"], c.readme)
			}
		})
	}
}

// A P2 program with objects that share a file has the reviewed README: the
// tree is the compile's, one node for each declaration.
func TestArchiveP2ReadmeIsTheReviewedTree(t *testing.T) {
	dir := testkit.StageFiles(t, "p2/CACHE-fixtures",
		"sgl_app_top.spin2", "sgl_shared_state.spin2", "sgl_tick_leaf.spin2", "sgl_svc_logger.spin2",
		"sgl_fmt_util.spin2", "sgl_svc_config.spin2", "sgl_cfg_defaults.dat")
	if r := testkit.Run(dir, "-q", "--archive", "sgl_app_top.spin2"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	_, content := zipAt(t, filepath.Join(dir, "sgl_app_top-Archive-Date-2026.03.04-Time-05.06.zip"))
	sameReadme(t, content["_README_.txt"], "shared.README")
}

// The README is CRLF whatever the host, and says when and by what the archive
// was made.
func TestArchiveReadmeStatesTheDayAndTheTool(t *testing.T) {
	for _, c := range archiveCases {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			r := testkit.Invocation{Dir: dir, Version: "9.8.7"}.Run(append(append([]string{"-q", "--archive"}, c.options...), c.source)...)
			if r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			_, content := zipAt(t, filepath.Join(dir, zipName))
			readme := string(content["_README_.txt"])
			for _, line := range []string{
				"Archived :  Wednesday, March 4, 2026 at 5:06:07 AM\r\n",
				"    Tool :  pnut-fusion v9.8.7\r\n",
				" Project :  \"top\"\r\n",
			} {
				if !strings.Contains(readme, line) {
					t.Errorf("the README lacks %q", line)
				}
			}
			if bare := strings.ReplaceAll(readme, "\r\n", ""); strings.ContainsAny(bare, "\r\n") {
				t.Error("the README has a line end that is not CRLF")
			}
		})
	}
}

// The files of the archive, unpacked into an empty folder and compiled there,
// make the image of the project they came from.
func TestArchiveRebuildsTheSameImage(t *testing.T) {
	for _, c := range archiveCases {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			if r := testkit.Run(dir, append(append([]string{"-q", "--archive"}, c.options...), c.source)...); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			rebuilt := unpack(t, filepath.Join(dir, zipName))
			if r := testkit.Run(rebuilt, "-q", c.source); r.Code != 0 {
				t.Fatalf("the unpacked project does not compile: exit %d\n%s", r.Code, output(r))
			}
			if got, want := readFile(t, rebuilt, c.image), readFile(t, dir, c.image); !bytes.Equal(got, want) {
				t.Errorf("the rebuilt %s is not the image of the project: %d bytes, want %d", c.image, len(got), len(want))
			}
		})
	}
}

// An entry's time is its file's own.
func TestArchiveEntriesKeepTheirFilesTimes(t *testing.T) {
	for _, c := range archiveCases {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			when := time.Date(2009, time.August, 7, 6, 5, 4, 0, time.UTC)
			for name := range c.files {
				when = when.Add(time.Hour)
				if err := os.Chtimes(filepath.Join(dir, filepath.FromSlash(name)), when, when); err != nil {
					t.Fatal(err)
				}
			}
			if r := testkit.Run(dir, append(append([]string{"-q", "--archive"}, c.options...), c.source)...); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			files, _ := zipAt(t, filepath.Join(dir, zipName))
			for _, f := range files {
				if f.Name == "_README_.txt" {
					if want := testkit.FixedTime; !f.Modified.Equal(want) {
						t.Errorf("the README has the time %v, want the archive's %v", f.Modified, want)
					}
					continue
				}
				var path string
				for name := range c.files {
					if filepath.Base(name) == f.Name {
						path = name
					}
				}
				info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path)))
				if err != nil {
					t.Fatal(err)
				}
				if !f.Modified.Equal(info.ModTime().Truncate(time.Second)) {
					t.Errorf("%s has the time %v, its file %v", f.Name, f.Modified, info.ModTime())
				}
			}
		})
	}
}

// Without --archive no archive is written.
func TestNoArchiveWithoutTheOption(t *testing.T) {
	for _, c := range archiveCases {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			if r := testkit.Run(dir, append(append([]string{"-q"}, c.options...), c.source)...); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			if zips := zipsIn(t, dir); len(zips) != 0 {
				t.Errorf("archives written: %q", zips)
			}
		})
	}
}

// Two files of one base name and different bytes refuse the archive, naming
// both. The refusal leaves the build's outputs written, writes no archive and
// exits 1; so does a pair of names that differ only in letter case.
func TestArchiveRefusesTwoFilesOfOneName(t *testing.T) {
	for _, c := range []struct {
		name    string
		files   testkit.Files
		options []string // before the source file
		source  string
		image   string
		clashes [2]string
	}{
		{
			"P2 same name", testkit.Files{
				"top.spin2":   "' x\n#include \"x.spin2\"\nOBJ\n  a : \"x\"\nPUB main()\n  a.go()\n",
				"x.spin2":     "PUB go()\n  return\n",
				"inc/x.spin2": "CON\n  WIDTH = 8\n",
			}, []string{"-I", "inc", "--"}, "top.spin2", "top.bin", [2]string{"x.spin2", "inc/x.spin2"},
		},
		{
			"P2 names that differ in case", testkit.Files{
				"top.spin2":   "' x\n#include \"X.SPIN2\"\nOBJ\n  a : \"x\"\nPUB main()\n  a.go()\n",
				"x.spin2":     "PUB go()\n  return\n",
				"inc/X.SPIN2": "CON\n  WIDTH = 8\n",
			}, []string{"-I", "inc", "--"}, "top.spin2", "top.bin", [2]string{"x.spin2", "inc/X.SPIN2"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			r := testkit.Run(dir, append(append([]string{"-q", "--archive"}, c.options...), c.source)...)
			if r.Code != 1 {
				t.Fatalf("exit %d, want 1\n%s", r.Code, output(r))
			}
			if zips := zipsIn(t, dir); len(zips) != 0 {
				t.Errorf("archives written: %q", zips)
			}
			if _, err := os.Stat(filepath.Join(dir, c.image)); err != nil {
				t.Errorf("the refusal took away the build's output: %v", err)
			}
			for _, name := range c.clashes {
				if !strings.Contains(r.Stderr, filepath.Join(dir, filepath.FromSlash(name))) {
					t.Errorf("the refusal does not name %s:\n%s", name, r.Stderr)
				}
			}
			if !strings.Contains(r.Stderr, "ERROR- --archive refused") {
				t.Errorf("the refusal is not reported as one:\n%s", r.Stderr)
			}
		})
	}
}

// A build that fails writes no archive, and leaves none of its outputs.
func TestArchiveWritesNothingForAFailedBuild(t *testing.T) {
	for _, c := range []struct {
		name  string
		files testkit.Files
		src   string
	}{
		{"P2", testkit.Files{"top.spin2": "PUB main()\n  nonsense here\n"}, "top.spin2"},
		{"P1", testkit.Files{"top.spin": "PUB main\n  nonsense here\n"}, "top.spin"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			if r := testkit.Run(dir, "-q", "--archive", c.src); r.Code != 1 {
				t.Fatalf("exit %d, want 1\n%s", r.Code, output(r))
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 {
				t.Errorf("the failed build left %d files, want only the source", len(entries))
			}
		})
	}
}

// archiveCacheCases are programs whose child, which the object cache holds,
// includes a file found in an include folder, reads a data file and has a child
// of its own.
var archiveCacheCases = []struct {
	name, source string
	files        testkit.Files
	entries      []string
}{
	{
		name: "P2", source: "top.spin2",
		files: testkit.Files{
			"top.spin2":       "CON\n  _clkfreq = 10_000_000\nOBJ\n  kid : \"kid\"\nPUB main()\n  kid.go()\n",
			"kid.spin2":       "#include \"kdefs.spin2\"\nOBJ\n  g : \"grand\"\nPUB go() : r\n  g.go()\n  return BYTE[@blob][0] + KW\nDAT\nblob  file \"blob.dat\"\n",
			"grand.spin2":     "#include \"gdefs.spin2\"\nPUB go() : r\n  return GW\n",
			"inc/kdefs.spin2": "CON\n  KW = 3\n",
			"inc/gdefs.spin2": "CON\n  GW = 1\n#include \"sub/more.spin2\"\n",
			// A file an include includes is searched for beside it, so it is
			// stored beside it in the archive.
			"inc/sub/more.spin2": "CON\n  MORE = 1\n#include \"last.spin2\"\n",
			"inc/sub/last.spin2": "CON\n  LAST = 2\n",
			"blob.dat":           "blobbytes\n",
		},
		entries: []string{"_README_.txt", "top.spin2", "kid.spin2", "kdefs.spin2", "grand.spin2", "gdefs.spin2", "sub/more.spin2", "sub/last.spin2", "blob.dat"},
	},
	{
		name: "P1", source: "top.spin",
		files: testkit.Files{
			"top.spin":       "CON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\nOBJ\n  kid : \"kid\"\nPUB main\n  kid.go\n",
			"kid.spin":       "' OpenSpin does not take a directive on the first line\n#include \"kdefs.spin\"\nOBJ\n  g : \"grand\"\nPUB go\n  g.go\n  result := byte[@blob][0] + KW\nDAT\nblob  file \"blob.dat\"\n",
			"grand.spin":     "PUB go\n  return\n",
			"inc/kdefs.spin": "CON\n  KW = 3\n",
			"blob.dat":       "blobbytes\n",
		},
		entries: []string{"_README_.txt", "top.spin", "kid.spin", "kdefs.spin", "grand.spin", "blob.dat"},
	},
}

// An archive lists the files the compile read. An object served from the
// object cache is not compiled, so the files it stands for are not read by a
// search; the entry tells the archive of each, found as the compile that
// stored it found it. A warm build's archive is the cold build's, entry for
// entry. Here a child, whose object the cache holds, includes a file found in
// an include folder, reads a data file and has a child of its own.
func TestArchiveOfAWarmBuildIsTheColdBuilds(t *testing.T) {
	for _, c := range archiveCacheCases {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			cacheDir := filepath.Join(t.TempDir(), "cache")
			args := []string{"-q", "--archive", "--cache", "--cache-dir", cacheDir, "-I", "inc", "--", c.source}
			build := func(want string) (names []string, content map[string][]byte) {
				t.Helper()
				r := testkit.Run(dir, args...)
				if r.Code != 0 {
					t.Fatalf("exit %d\n%s", r.Code, output(r))
				}
				if !strings.Contains(r.Stdout, want) {
					t.Fatalf("the build does not say %q:\n%s", want, r.Stdout)
				}
				path := filepath.Join(dir, zipName)
				files, content := zipAt(t, path)
				names = entryNames(files)
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				return names, content
			}
			coldNames, cold := build("Object cache: 0 hit(s), 2 miss(es)")
			warmNames, warm := build("Object cache: 1 hit(s), 0 miss(es)")
			if !slices.Equal(coldNames, c.entries) {
				t.Errorf("cold entries %q, want %q", coldNames, c.entries)
			}
			if !slices.Equal(warmNames, coldNames) {
				t.Errorf("warm entries %q, cold %q", warmNames, coldNames)
			}
			for _, name := range coldNames {
				if !bytes.Equal(warm[name], cold[name]) {
					t.Errorf("%s: the warm entry holds %q, the cold %q", name, warm[name], cold[name])
				}
			}
		})
	}
}

// An entry is the same whichever copy of a project stored it: the cache folder
// goes with the project, and the paths the entry keeps are relative to the
// folder that holds it. A copy of a project, with its cache, built under
// --archive is served the entries the first copy stored, and its archive is
// the archive a cold build of the copy makes: the files the entries stand for
// are the copy's own, found as the copy's own compile finds them.
func TestArchiveOfACopyServedFromTheCachesOfItsOriginalIsTheColdBuilds(t *testing.T) {
	for _, c := range archiveCacheCases {
		t.Run(c.name, func(t *testing.T) {
			original := testkit.Dir(t, c.files)
			home := t.TempDir()
			plain, moved := filepath.Join(home, "plain"), filepath.Join(home, "moved")
			if err := os.CopyFS(plain, os.DirFS(original)); err != nil {
				t.Fatal(err)
			}
			cached := []string{"-q", "--archive", "--cache", "--cache-dir", ".cache", "-I", "inc", "--", c.source}
			if r := testkit.Run(original, cached...); r.Code != 0 || !strings.Contains(r.Stdout, "Object cache: 0 hit(s), 2 miss(es)") {
				t.Fatalf("filling the cache: exit %d\n%s", r.Code, output(r))
			}
			if err := os.Remove(filepath.Join(original, zipName)); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(moved, os.DirFS(original)); err != nil {
				t.Fatal(err)
			}
			// The two copies' files are not told apart by their bytes, so their
			// times tell which a build read.
			for _, at := range []struct {
				dir  string
				hour int
			}{{original, 1}, {moved, 2}, {plain, 2}} {
				when := time.Date(2009, time.August, 7, at.hour, 0, 0, 0, time.UTC)
				for name := range c.files {
					if err := os.Chtimes(filepath.Join(at.dir, filepath.FromSlash(name)), when, when); err != nil {
						t.Fatal(err)
					}
				}
			}
			build := func(dir, want string, args ...string) ([]*zip.File, map[string][]byte) {
				t.Helper()
				r := testkit.Run(dir, args...)
				if r.Code != 0 || !strings.Contains(r.Stdout, want) {
					t.Fatalf("exit %d, no %q\n%s", r.Code, want, output(r))
				}
				return zipAt(t, filepath.Join(dir, zipName))
			}
			warmFiles, warm := build(moved, "Object cache: 1 hit(s), 0 miss(es)", cached...)
			coldFiles, cold := build(plain, "", "-q", "--archive", "-I", "inc", "--", c.source)
			if !slices.Equal(entryNames(warmFiles), c.entries) || !slices.Equal(entryNames(coldFiles), c.entries) {
				t.Errorf("warm entries %q, cold %q, want %q", entryNames(warmFiles), entryNames(coldFiles), c.entries)
			}
			for i, f := range warmFiles {
				if !bytes.Equal(warm[f.Name], cold[f.Name]) || !f.Modified.Equal(coldFiles[i].Modified) {
					t.Errorf("%s: the warm entry has %q at %v, the cold %q at %v",
						f.Name, warm[f.Name], f.Modified, cold[f.Name], coldFiles[i].Modified)
				}
			}
		})
	}
}

// With --cache-verify the reference build does not archive: one archive is
// written, by the build that is verified.
func TestArchiveWithCacheVerifyWritesOneArchive(t *testing.T) {
	dir := testkit.Dir(t, archiveP2)
	cacheDir := filepath.Join(t.TempDir(), "cache")
	r := testkit.Run(dir, "--archive", "--cache-verify", "--cache-dir", cacheDir, "-I", "inc", "--", "top.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	if got := strings.Count(r.Stdout, "Wrote "+zipName); got != 1 {
		t.Errorf("the run announces the archive %d times:\n%s", got, r.Stdout)
	}
}

// The archive of a P1 build that removes unused code holds the files of the
// whole program, those of the objects it left out among them.
func TestArchiveP1WithUnusedRemovalHoldsEveryFile(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin":  "CON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\nOBJ\n  used : \"used\"\n  idle : \"idle\"\nPUB main\n  used.go\n",
		"used.spin": "PUB go\n  return\n",
		"idle.spin": "PUB go\n  return\n",
	})
	if r := testkit.Run(dir, "-q", "-u", "--archive", "top.spin"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	files, _ := zipAt(t, filepath.Join(dir, zipName))
	if got, want := entryNames(files), []string{"_README_.txt", "top.spin", "used.spin", "idle.spin"}; !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
}

// An object asked for in one letter case and found in another is archived, and
// named in the tree, as the folder spells it.
func TestArchiveNamesAnObjectAsItsFolderSpellsIt(t *testing.T) {
	for _, c := range []struct {
		name   string
		files  testkit.Files
		source string
		file   string
	}{
		{"P2", testkit.Files{"top.spin2": "OBJ\n  a : \"SHARED\"\nPUB main()\n  a.go()\n", "Shared.spin2": "PUB go()\n  return\n"}, "top.spin2", "Shared.spin2"},
		{"P1", testkit.Files{"top.spin": "OBJ\n  a : \"SHARED\"\nPUB main\n  a.go\n", "Shared.spin": "PUB go\n  return\n"}, "top.spin", "Shared.spin"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			if r := testkit.Run(dir, "-q", "--archive", c.source); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			files, content := zipAt(t, filepath.Join(dir, zipName))
			if got, want := entryNames(files), []string{"_README_.txt", c.source, c.file}; !slices.Equal(got, want) {
				t.Errorf("entries %q, want %q", got, want)
			}
			if readme := string(content["_README_.txt"]); !strings.Contains(readme, "└──"+c.file+"\r\n") || strings.Contains(readme, "SHARED") {
				t.Errorf("the tree does not name the file as its folder spells it:\n%s", readme)
			}
		})
	}
}

// A file the program names with a folder is stored at its path under the folder
// it was found from, so that the files unpacked into an empty folder rebuild the
// image: a file under the source's folder at its path there, and one found in
// an include folder at its path under that folder.
func TestArchiveStoresFilesNamedWithAFolderWhereARebuildFindsThem(t *testing.T) {
	for _, c := range []archiveCase{
		{
			name: "P2 under the source's folder",
			files: testkit.Files{
				"top.spin2":        "' top\n#include \"inc/a\"\nCON\n  _clkfreq = 10_000_000\nPUB main() : r\n  r := A\n",
				"inc/a.spin2":      "#include \"common\"\nCON\n  A = COMMON\n",
				"inc/common.spin2": "CON\n  COMMON = 4\n",
			},
			source: "top.spin2", image: "top.bin",
			entries: []string{"_README_.txt", "top.spin2", "inc/a.spin2", "inc/common.spin2"},
		},
		{
			name: "P2 in an include folder",
			files: testkit.Files{
				"top.spin2":         "' top\n#include \"deep/d\"\n#include \"e\"\nCON\n  _clkfreq = 10_000_000\nPUB main() : r\n  r := D + E\n",
				"libs/deep/d.spin2": "CON\n  D = 3\n",
				"libs/e.spin2":      "CON\n  E = 5\n",
			},
			options: []string{"-I", "libs", "--"}, source: "top.spin2", image: "top.bin",
			entries: []string{"_README_.txt", "top.spin2", "deep/d.spin2", "e.spin2"},
		},
		{
			// An object found in an include folder, with an include of its own named
			// with a folder, and a child of its own named by its base name.
			name: "P2 object in an include folder",
			files: testkit.Files{
				"top.spin2":       "CON\n  _clkfreq = 10_000_000\nOBJ\n  x : \"x\"\nPUB main() : r\n  r := x.go()\n",
				"sub/x.spin2":     "#include \"inc/z\"\nOBJ\n  y : \"y\"\nPUB go() : r\n  r := y.go() + Z\n",
				"sub/y.spin2":     "PUB go() : r\n  return 7\n",
				"sub/inc/z.spin2": "CON\n  Z = 1\n",
			},
			options: []string{"-I", "sub", "--"}, source: "top.spin2", image: "top.bin",
			entries: []string{"_README_.txt", "top.spin2", "x.spin2", "inc/z.spin2", "y.spin2"},
		},
		{
			// The include folder is searched first, and holds no inc/x.spin2; the
			// name is found from the includer's folder, so that is where it is kept,
			// though inc is also an include folder.
			name: "P2 a name with the folder of an include folder",
			files: testkit.Files{
				"top.spin2":   "' top\n#include \"inc/x\"\nCON\n  _clkfreq = 10_000_000\nPUB main() : r\n  r := XV\n",
				"inc/x.spin2": "CON\n  XV = 7\n",
			},
			options: []string{"-I", "inc", "--"}, source: "top.spin2", image: "top.bin",
			entries: []string{"_README_.txt", "top.spin2", "inc/x.spin2"},
		},
		{
			// An include found in an include folder by a file that lies in a folder:
			// a build from the archive has no include folder, and looks beside the
			// includer.
			name: "P2 found in an include folder by a file in a folder",
			files: testkit.Files{
				"top.spin2":    "' top\n#include \"inc/a\"\nCON\n  _clkfreq = 10_000_000\nPUB main() : r\n  r := A\n",
				"inc/a.spin2":  "#include \"x\"\nCON\n  A = XV + 1\n",
				"libs/x.spin2": "CON\n  XV = 7\n",
			},
			options: []string{"-I", "libs", "--"}, source: "top.spin2", image: "top.bin",
			entries: []string{"_README_.txt", "top.spin2", "inc/a.spin2", "inc/x.spin2"},
		},
		{
			// Two includers in a folder include one file by its base name.
			name: "P2 a file two includers share",
			files: testkit.Files{
				"top.spin2":            "' top\n#include \"diamond/l\"\n#include \"diamond/r\"\nCON\n  _clkfreq = 10_000_000\nPUB main() : x\n  x := L + R + COMMON\n",
				"diamond/l.spin2":      "#include \"common\"\nCON L = 1\n",
				"diamond/r.spin2":      "#include \"common\"\nCON R = 2\n",
				"diamond/common.spin2": "#ifndef COMMON_INC\n#define COMMON_INC\nCON COMMON = 4\n#endif\n",
			},
			source: "top.spin2", image: "top.bin",
			entries: []string{"_README_.txt", "top.spin2", "diamond/l.spin2", "diamond/common.spin2", "diamond/r.spin2"},
		},
		{
			name: "P1 under the source's folder",
			files: testkit.Files{
				"top.spin":      "' top\n#include \"sub/defs.spin\"\nCON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\nPUB main\n  result := WIDTH\n",
				"sub/defs.spin": "CON\n  WIDTH = 8\n",
			},
			source: "top.spin", image: "top.binary",
			entries: []string{"_README_.txt", "top.spin", "sub/defs.spin"},
		},
		{
			name: "P1 in an include folder",
			files: testkit.Files{
				"top.spin":         "' top\n#include \"deep/d.spin\"\nCON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\nPUB main\n  result := D\n",
				"libs/deep/d.spin": "CON\n  D = 3\n",
			},
			options: []string{"-I", "libs", "--"}, source: "top.spin", image: "top.binary",
			entries: []string{"_README_.txt", "top.spin", "deep/d.spin"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			if r := testkit.Run(dir, append(append([]string{"-q", "--archive"}, c.options...), c.source)...); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			files, _ := zipAt(t, filepath.Join(dir, zipName))
			if got := entryNames(files); !slices.Equal(got, c.entries) {
				t.Errorf("entries %q, want %q", got, c.entries)
			}
			rebuilt := unpack(t, filepath.Join(dir, zipName))
			if r := testkit.Run(rebuilt, "-q", c.source); r.Code != 0 {
				t.Fatalf("the unpacked project does not compile: exit %d\n%s", r.Code, output(r))
			}
			if got, want := readFile(t, rebuilt, c.image), readFile(t, dir, c.image); !bytes.Equal(got, want) {
				t.Errorf("the rebuilt %s is not the image of the project: %d bytes, want %d", c.image, len(got), len(want))
			}
		})
	}
}

// A P1 source run from above its folder finds a name as given from the working
// folder, or beside the source; each is kept where a rebuild, run on the source
// in the archive's root, finds it by the same name. The archive is not written
// short of a file whatever the way the file was found.
func TestArchiveStoresP1FilesWhereTheRebuildFindsThemByTheirName(t *testing.T) {
	for _, c := range []struct {
		name    string
		files   testkit.Files
		entries []string
	}{
		{
			"found by the name as given from the working folder",
			testkit.Files{
				"sub/top.spin":  "' top\n#include \"sub/defs.spin\"\nCON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\nPUB main\n  result := WIDTH\n",
				"sub/defs.spin": "CON\n  WIDTH = 8\n",
			},
			[]string{"_README_.txt", "top.spin", "sub/defs.spin"},
		},
		{
			"found beside the source",
			testkit.Files{
				"sub/top.spin":  "' top\n#include \"defs.spin\"\nCON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\nPUB main\n  result := WIDTH\n",
				"sub/defs.spin": "CON\n  WIDTH = 8\n",
			},
			[]string{"_README_.txt", "top.spin", "defs.spin"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			if r := testkit.Run(dir, "-q", "--archive", "sub/top.spin"); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			zip := filepath.Join(dir, "sub", zipName)
			files, _ := zipAt(t, zip)
			if got := entryNames(files); !slices.Equal(got, c.entries) {
				t.Errorf("entries %q, want %q", got, c.entries)
			}
			rebuilt := unpack(t, zip)
			if r := testkit.Run(rebuilt, "-q", "top.spin"); r.Code != 0 {
				t.Fatalf("the unpacked project does not compile: exit %d\n%s", r.Code, output(r))
			}
			if got, want := readFile(t, rebuilt, "top.binary"), readFile(t, filepath.Join(dir, "sub"), "top.binary"); !bytes.Equal(got, want) {
				t.Errorf("the rebuilt image is %d bytes, want the project's %d", len(got), len(want))
			}
		})
	}
}

// A file the compile found under neither the source's folder nor an include
// folder refuses the archive, naming the file, and says why. The build's
// outputs stay and no archive is written; the exit code is 1.
func TestArchiveRefusesAFileOutsideTheSourceAndIncludeFolders(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"proj/top.spin": "' top\n#include \"../shared/x.spin\"\nPUB main\n  result := WIDTH\n",
		"shared/x.spin": "CON\n  WIDTH = 8\n",
	})
	proj := filepath.Join(dir, "proj")
	r := testkit.Run(proj, "-q", "--archive", "top.spin")
	if r.Code != 1 {
		t.Fatalf("exit %d, want 1\n%s", r.Code, output(r))
	}
	if zips := zipsIn(t, proj); len(zips) != 0 {
		t.Errorf("archives written: %q", zips)
	}
	if _, err := os.Stat(filepath.Join(proj, "top.binary")); err != nil {
		t.Errorf("the refusal took away the build's output: %v", err)
	}
	for _, want := range []string{"ERROR- --archive refused, no archive written", filepath.Join(dir, "shared", "x.spin"), "not under the source's folder or an include folder"} {
		if !strings.Contains(r.Stderr, want) {
			t.Errorf("the refusal lacks %q:\n%s", want, r.Stderr)
		}
	}
}

// An archive whose proof cannot make its folder is not written: the run says
// what failed, and that it was not a refusal, and exits 1.
func TestArchiveProofThatHasNoFolderToWorkIn(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\n  return 1\n"})
	t.Setenv("TMPDIR", filepath.Join(dir, "no", "such", "folder"))
	r := testkit.Run(dir, "-q", "--archive", "top.spin")
	if r.Code != 1 || !strings.Contains(r.Stderr, "ERROR- --archive: ") || strings.Contains(r.Stderr, "refused") {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
	if zips := zipsIn(t, dir); len(zips) != 0 {
		t.Errorf("archives written: %q", zips)
	}
}

// An archive that cannot be written, as a folder holds the name it would have,
// says so as any output that cannot be written is said, exits 1, and leaves the
// build's outputs.
func TestArchiveThatCannotBeWritten(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\n  return 1\n"})
	name := zipName
	if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
		t.Fatal(err)
	}
	r := testkit.Run(dir, "-q", "--archive", "top.spin")
	if r.Code != 1 || !strings.Contains(r.Stderr, name) {
		t.Errorf("exit %d, want 1 and an error naming %s\n%s", r.Code, name, output(r))
	}
	if _, err := os.Stat(filepath.Join(dir, "top.binary")); err != nil {
		t.Errorf("the failure took away the build's output: %v", err)
	}
}

// The proof writes nothing outside a folder of its own, which it removes, and
// says nothing: an archived run reports what the same run without --archive
// reports, plus the archive.
func TestArchiveProofLeavesNoTrace(t *testing.T) {
	files := testkit.Files{
		"top.spin2":  "#include \"defs\"\nCON\n  _clkfreq = 10_000_000\nPUB main() : r\n  r := WIDTH\n",
		"defs.spin2": "CON\n  WIDTH = 8\n",
	}
	plain, archived := testkit.Dir(t, files), testkit.Dir(t, files)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	p := testkit.Invocation{Dir: plain, Version: "9.8.7"}.Run("-q", "top.spin2")
	a := testkit.Invocation{Dir: archived, Version: "9.8.7"}.Run("-q", "--archive", "top.spin2")
	if p.Code != 0 || a.Code != 0 {
		t.Fatalf("exits %d and %d\n%s%s", p.Code, a.Code, output(p), output(a))
	}
	if p.Stderr != a.Stderr {
		t.Errorf("stderr differs:\n%q\n%q", p.Stderr, a.Stderr)
	}
	if want := p.Stdout + "pnut-fusion: Wrote " + zipName + "\r\n"; a.Stdout != want {
		t.Errorf("stdout of the archived run:\n%q\nwant\n%q", a.Stdout, want)
	}
	if left, err := os.ReadDir(tmp); err != nil || len(left) != 0 {
		t.Errorf("the proof left %d entries in the temporary folder: %v", len(left), err)
	}
	beside, err := os.ReadDir(archived)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(beside); got != 4 {
		t.Errorf("%d files beside the source, want the two sources, the image and the archive", got)
	}
}

// A source that is the value of a -D list option, with no operand, is archived
// and proved as any other: the symbols the rebuild defines are those the build
// did, the file name not among them.
func TestArchiveOfASourceGivenAsADefineValue(t *testing.T) {
	for _, c := range []struct {
		name   string
		files  testkit.Files
		source string
		image  string
	}{
		{
			"P2", testkit.Files{
				"sub/top.spin2": "CON\n  _clkfreq = 10_000_000\n#ifdef SYM\n  A = 1\n#else\n  A = 2\n#endif\nPUB main() : r\n  r := A\n",
			}, "sub/top.spin2", "top.bin",
		},
		{
			"P1", testkit.Files{
				"sub/top.spin": "CON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\n#ifdef SYM\n  A = 1\n#else\n  A = 2\n#endif\nPUB main\n  result := A\n",
			}, "sub/top.spin", "top.binary",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			if r := testkit.Run(dir, "-q", "--archive", "-D", "SYM", c.source); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			folder := filepath.Join(dir, "sub")
			rebuilt := unpack(t, filepath.Join(folder, zipName))
			if r := testkit.Run(rebuilt, "-q", "-D", "SYM", filepath.Base(c.source)); r.Code != 0 {
				t.Fatalf("the unpacked project does not compile: exit %d\n%s", r.Code, output(r))
			}
			if got, want := readFile(t, rebuilt, c.image), readFile(t, folder, c.image); !bytes.Equal(got, want) {
				t.Errorf("the rebuilt %s is not the image of the project", c.image)
			}
		})
	}
}

// A project name and the minute come from the source and the clock: a source in
// a folder is archived in that folder.
func TestArchiveIsWrittenBesideTheSource(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"sub/prog.spin2": "PUB main()\n  return\n"})
	if r := testkit.Run(dir, "-q", "--archive", "sub/prog.spin2"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(filepath.Join(dir, "sub", "prog-Archive-Date-2026.03.04-Time-05.06.zip")); err != nil {
		t.Error(err)
	}
	if zips := zipsIn(t, dir); len(zips) != 0 {
		t.Errorf("archives beside the working folder: %q", zips)
	}
}
