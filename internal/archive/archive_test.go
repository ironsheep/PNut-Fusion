package archive

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// now is the instant the tests archive at: every field differs, and several are
// single digits.
var now = time.Date(2026, time.March, 4, 15, 6, 7, 0, time.UTC)

func leaf(name string) *Node { return &Node{File: name} }

func node(name string, children ...*Node) *Node { return &Node{File: name, Children: children} }

// The README is judged against reviewed files in testdata, written with LF
// line ends: the file's lines, ended with CRLF, are the README. The two values
// that change from one run to the next, the day it was archived and the version
// of the tool, are masked on both sides: the line "Archived :" keeps only its
// label, and the tool's version is read as <VERSION>.
var (
	archivedLine = regexp.MustCompile(`(?m)^(Archived :  )[^\r\n]*`)
	versionText  = regexp.MustCompile(`(?m)^(    Tool :  pnut-fusion v)[^\r\n]*`)
)

func mask(text string) string {
	text = archivedLine.ReplaceAllString(text, "${1}<DATE>")
	return versionText.ReplaceAllString(text, "${1}<VERSION>")
}

// untrailed is text with the blanks at the end of each line cut. The reviewed
// files are kept so, as an editor keeps them; the blanks themselves are judged
// by TestTreeSpacerLinesRunToTheLevelsOfTheTree.
func untrailed(text string) string {
	lines := strings.Split(text, "\r\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\r\n")
}

func TestReadmeIsTheReviewedText(t *testing.T) {
	shared := node("sgl_app_top.spin2",
		node("sgl_shared_state.spin2", leaf("sgl_tick_leaf.spin2")),
		node("sgl_svc_logger.spin2",
			node("sgl_shared_state.spin2", leaf("sgl_tick_leaf.spin2")),
			leaf("sgl_fmt_util.spin2")),
		node("sgl_svc_logger.spin2",
			node("sgl_shared_state.spin2", leaf("sgl_tick_leaf.spin2")),
			leaf("sgl_fmt_util.spin2")),
		node("sgl_svc_config.spin2",
			node("sgl_shared_state.spin2", leaf("sgl_tick_leaf.spin2"))))
	for _, tc := range []struct {
		name, file string
		tree       *Node
	}{
		{"blink", "single.README", leaf("blink.spin2")},
		{"demo", "flat.README", node("demo.spin", leaf("one.spin"), leaf("two.spin"), leaf("three.spin"))},
		{"sgl_app_top", "shared.README", shared},
	} {
		t.Run(tc.file, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			got := Readme(Project{Name: tc.name, Tree: tc.tree, Tool: "pnut-fusion v1.2.3", Now: now})
			if want := strings.ReplaceAll(string(want), "\n", "\r\n"); untrailed(mask(got)) != want {
				t.Errorf("the README is not the reviewed text\n--- got ---\n%s\n--- want ---\n%s", untrailed(mask(got)), want)
			}
		})
	}
}

// The line under each file runs one bar for each level of the tree that has
// files to come, then blanks to the width of the deepest level drawn: five
// columns for each level.
func TestTreeSpacerLinesRunToTheLevelsOfTheTree(t *testing.T) {
	got := drawTree(node("top.spin2", node("a.spin2", leaf("b.spin2")), leaf("c.spin2")))
	want := []string{
		"            top.spin2",
		"          " + "    │",
		"          " + "    ├──a.spin2",
		"          " + "    │" + "    │",
		"          " + "    │" + "    └──b.spin2",
		"          " + "    │" + "     ",
		"          " + "    └──c.spin2",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestReadmeStatesTheDayAndTheTool(t *testing.T) {
	got := Readme(Project{Name: "x", Tree: leaf("x.spin2"), Tool: "pnut-fusion v1.2.3", Now: now})
	for _, line := range []string{
		"Archived :  Wednesday, March 4, 2026 at 3:06:07 PM\r\n",
		"    Tool :  pnut-fusion v1.2.3\r\n",
	} {
		if !strings.Contains(got, line) {
			t.Errorf("the README lacks the line %q", line)
		}
	}
}

// The README is the same bytes on every host: every line ends with CRLF and no
// line ends with LF alone.
func TestReadmeLinesEndWithCRLF(t *testing.T) {
	got := Readme(Project{Name: "x", Tree: node("x.spin2", leaf("a.spin2"), node("b.spin2", leaf("c.spin2"))), Tool: "t", Now: now})
	if !strings.HasSuffix(got, "\r\n") {
		t.Error("the README does not end with CRLF")
	}
	if bare := strings.ReplaceAll(got, "\r\n", ""); strings.ContainsAny(bare, "\r\n") {
		t.Errorf("the README has a line end that is not CRLF: %q", bare)
	}
}

func TestReadmeWithoutATreeSaysSo(t *testing.T) {
	if got := Readme(Project{Name: "x", Tool: "t", Now: now}); !strings.Contains(got, "NO Dependencies found!\r\n") {
		t.Errorf("a README with no tree does not say so:\n%s", got)
	}
}

func TestFileName(t *testing.T) {
	if got, want := FileName("top", now), "top-Archive-Date-2026.03.04-Time-15.06.zip"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// project writes files into a folder, each with the time given, and returns
// their paths in the order given.
func project(t *testing.T, files ...file) []string {
	t.Helper()
	_, paths := projectIn(t, files...)
	return paths
}

// projectIn is project, and returns the folder the files were written under.
func projectIn(t *testing.T, files ...file) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	var paths []string
	for _, f := range files {
		path := filepath.Join(dir, filepath.FromSlash(f.path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(f.data), 0o644); err != nil {
			t.Fatal(err)
		}
		if !f.mtime.IsZero() {
			if err := os.Chtimes(path, f.mtime, f.mtime); err != nil {
				t.Fatal(err)
			}
		}
		paths = append(paths, path)
	}
	return dir, paths
}

type file struct {
	path, data string
	mtime      time.Time
}

// entries reads the zip's entries: name and content, in order.
func entries(t *testing.T, data []byte) ([]*zip.File, map[string]string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	content := map[string]string{}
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
		content[f.Name] = string(b)
	}
	return zr.File, content
}

func names(files []*zip.File) []string {
	var out []string
	for _, f := range files {
		out = append(out, f.Name)
	}
	return out
}

// Each file is stored flat under its base name, behind the README, in the
// order the project lists them; a path listed twice, and a file of the same
// name and bytes in two folders, are stored once.
func TestBuildStoresEachFileOnceUnderItsBaseNameInOrder(t *testing.T) {
	paths := project(t,
		file{path: "top.spin2", data: "TOP"},
		file{path: "lib/child.spin2", data: "CHILD"},
		file{path: "data/blob.dat", data: "\x00\x01\xff"},
		file{path: "other/child.spin2", data: "CHILD"},
	)
	listed := append(slices.Clone(paths), paths[0], paths[1])
	data, err := Build(Project{Name: "top", Tree: leaf("top.spin2"), Files: flat(listed), Tool: "t", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	files, content := entries(t, data)
	if got, want := names(files), []string{ReadmeName, "top.spin2", "child.spin2", "blob.dat"}; !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
	if content["top.spin2"] != "TOP" || content["child.spin2"] != "CHILD" || content["blob.dat"] != "\x00\x01\xff" {
		t.Errorf("an entry does not hold its file's bytes: %q", content)
	}
	if !strings.HasPrefix(content[ReadmeName], "───") {
		t.Errorf("the first entry is not the README: %q", content[ReadmeName])
	}
}

// An entry's time is its file's own, to the second, and the README's is the
// time of the archive. Whatever the host's zone, the zip holds them as UTC.
func TestBuildEntryTimesAreTheFilesOwn(t *testing.T) {
	early := time.Date(2001, time.February, 3, 4, 5, 6, 0, time.UTC)
	late := time.Date(2019, time.November, 30, 23, 59, 58, 0, time.FixedZone("far east", 13*3600))
	paths := project(t,
		file{path: "a.spin2", data: "A", mtime: early},
		file{path: "b.spin2", data: "B", mtime: late},
	)
	data, err := Build(Project{Name: "a", Files: flat(paths), Tool: "t", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	files, _ := entries(t, data)
	want := map[string]time.Time{ReadmeName: now, "a.spin2": early, "b.spin2": late}
	for _, f := range files {
		if got := f.Modified; !got.Equal(want[f.Name]) {
			t.Errorf("%s: time %v, want %v", f.Name, got, want[f.Name])
		}
		// The day and time of the DOS fields are UTC's, not the zone the file's
		// time was given in.
		utc := want[f.Name].UTC()
		if day, hour := int(f.ModifiedDate&0x1f), int(f.ModifiedTime>>11); day != utc.Day() || hour != utc.Hour() {
			t.Errorf("%s: DOS day %d hour %d, want day %d hour %d", f.Name, day, hour, utc.Day(), utc.Hour())
		}
	}
}

// The archive does not take the mode or the maker of the host's files: every
// entry has one mode and says it was made on a Unix system.
func TestBuildEntriesCarryTheSameModeOnEveryHost(t *testing.T) {
	paths := project(t, file{path: "a.spin2", data: "A"}, file{path: "b.spin2", data: "B"})
	if err := os.Chmod(paths[1], 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := Build(Project{Name: "a", Files: flat(paths), Tool: "t", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	files, _ := entries(t, data)
	for _, f := range files {
		if f.Mode() != 0o644 || f.CreatorVersion>>8 != 3 {
			t.Errorf("%s: mode %v, creator %#x", f.Name, f.Mode(), f.CreatorVersion)
		}
	}
}

// The same project is the same bytes.
func TestBuildIsDeterministic(t *testing.T) {
	paths := project(t, file{path: "a.spin2", data: "A", mtime: now}, file{path: "b.dat", data: "B", mtime: now})
	p := Project{Name: "a", Tree: leaf("a.spin2"), Files: flat(paths), Tool: "t", Now: now}
	first, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Error("two builds of one project differ")
	}
}

// Two files of one base name and different bytes are refused, and the refusal
// names both of them; names that differ only in case are one name.
func TestBuildRefusesTwoFilesOfOneName(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files []file
	}{
		{"the same name in two folders", []file{{path: "a/x.spin2", data: "ONE"}, {path: "b/x.spin2", data: "TWO"}}},
		{"names that differ only in case", []file{{path: "a/x.spin2", data: "ONE"}, {path: "b/X.SPIN2", data: "TWO"}}},
		{"a name of mixed case", []file{{path: "a/Child.spin2", data: "ONE"}, {path: "b/cHILD.spin2", data: "TWO"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			paths := project(t, tc.files...)
			data, err := Build(Project{Name: "x", Files: flat(paths), Tool: "t", Now: now})
			clash, ok := errors.AsType[*ClashError](err)
			if !ok {
				t.Fatalf("error %v, want a *ClashError", err)
			}
			if data != nil {
				t.Error("an archive was made")
			}
			if clash.First != paths[0] || clash.Second != paths[1] {
				t.Errorf("the refusal names %q and %q, want %q and %q", clash.First, clash.Second, paths[0], paths[1])
			}
			for _, p := range paths {
				if !strings.Contains(err.Error(), p) {
					t.Errorf("the message does not name %s: %v", p, err)
				}
			}
		})
	}
}

// Names that differ only in case, with the same bytes, are one file: the first
// spelling is kept.
func TestBuildStoresOnceTheFilesOfOneNameInAnyCaseAndOneContent(t *testing.T) {
	paths := project(t, file{path: "a/x.spin2", data: "SAME"}, file{path: "b/X.SPIN2", data: "SAME"})
	data, err := Build(Project{Name: "x", Files: flat(paths), Tool: "t", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	files, _ := entries(t, data)
	if got, want := names(files), []string{ReadmeName, "x.spin2"}; !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
}

// A file that would be stored under the README's name, in any case, is refused:
// the README is not to be shadowed or shadow a file of the project.
func TestBuildRefusesAFileNamedLikeTheReadme(t *testing.T) {
	paths := project(t, file{path: "_readme_.TXT", data: "mine"})
	_, err := Build(Project{Name: "x", Files: flat(paths), Tool: "t", Now: now})
	if clash, ok := errors.AsType[*ClashError](err); !ok || clash.Second != paths[0] {
		t.Errorf("error %v, want a *ClashError naming %s", err, paths[0])
	}
}

func TestBuildFailsOnAFileThatIsGone(t *testing.T) {
	paths := project(t, file{path: "a.spin2", data: "A"})
	if err := os.Remove(paths[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(Project{Name: "a", Files: flat(paths), Tool: "t", Now: now}); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("error %v, want one that wraps ErrNotExist", err)
	}
}

// A file that carries the bytes and the time the build read is stored as that,
// whatever the file holds now, or whether it is still there: the archive is of
// what the build saw. Two reads of one path that differ are two files.
func TestBuildStoresTheBytesTheBuildRead(t *testing.T) {
	paths := project(t, file{path: "a.spin2", data: "CHANGED"})
	read := time.Date(2009, time.August, 7, 6, 5, 4, 0, time.UTC)
	data, err := Build(Project{Name: "a", Tool: "t", Now: now, Files: []File{
		{Path: paths[0], Name: "a.spin2", Data: []byte("SEEN"), Modified: read},
		{Path: paths[0], Name: "again.spin2", Data: []byte("SEEN LATER"), Modified: read},
		{Path: filepath.Join(filepath.Dir(paths[0]), "gone.spin2"), Name: "gone.spin2", Data: []byte{}, Modified: read},
	}})
	if err != nil {
		t.Fatal(err)
	}
	files, content := entries(t, data)
	if got, want := names(files), []string{ReadmeName, "a.spin2", "again.spin2", "gone.spin2"}; !slices.Equal(got, want) {
		t.Fatalf("entries %q, want %q", got, want)
	}
	if content["a.spin2"] != "SEEN" || content["again.spin2"] != "SEEN LATER" || content["gone.spin2"] != "" {
		t.Errorf("the entries hold %q", content)
	}
	if !files[1].Modified.Equal(read) {
		t.Errorf("a.spin2 has the time %v, want %v", files[1].Modified, read)
	}
}

// flat lists paths as files that carry no place of their own, so each is stored
// under its base name.
func flat(paths []string) []File {
	files := make([]File, len(paths))
	for i, p := range paths {
		files[i] = File{Path: p}
	}
	return files
}

// A file is stored at the Name it is given, cleaned, and every entry name is a
// path an unpacker may write: slash separated, relative, without "..".
func TestBuildStoresAFileAtItsName(t *testing.T) {
	paths := project(t,
		file{path: "top.spin2", data: "TOP"},
		file{path: "a/l.spin2", data: "L"},
		file{path: "b/common.spin2", data: "COMMON"},
		file{path: "c/x.dat", data: "X"},
	)
	files := []File{
		{Path: paths[0]},
		{Path: paths[1], Name: "inc/l.spin2"},
		{Path: paths[2], Name: "inc/./common.spin2"},
		{Path: paths[3], Name: "inc/deeper/../deeper/x.dat"},
	}
	data, err := Build(Project{Name: "top", Files: files, Tool: "t", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	got, content := entries(t, data)
	want := []string{ReadmeName, "top.spin2", "inc/l.spin2", "inc/common.spin2", "inc/deeper/x.dat"}
	if n := names(got); !slices.Equal(n, want) {
		t.Errorf("entries %q, want %q", n, want)
	}
	if content["inc/common.spin2"] != "COMMON" {
		t.Errorf("an entry does not hold its file's bytes: %q", content)
	}
	for _, f := range got {
		if !fs.ValidPath(f.Name) {
			t.Errorf("the entry name %q is not a path an unpacker may write", f.Name)
		}
	}
}

// A name that leaves the archive's root, or is absolute, cannot be where a
// rebuild looks, so the archive is refused, naming the file.
func TestBuildRefusesANameOutsideTheRoot(t *testing.T) {
	for _, name := range []string{"../x.spin2", "a/../../x.spin2", "/x.spin2", "..", "."} {
		t.Run(name, func(t *testing.T) {
			paths := project(t, file{path: "top.spin2", data: "TOP"}, file{path: "shared/x.spin2", data: "X"})
			data, err := Build(Project{Name: "top", Files: []File{{Path: paths[0]}, {Path: paths[1], Name: name}}, Tool: "t", Now: now})
			outside, ok := errors.AsType[*OutsideError](err)
			if !ok {
				t.Fatalf("error %v, want an *OutsideError", err)
			}
			if data != nil {
				t.Error("an archive was made")
			}
			if outside.Path != paths[1] || !strings.Contains(err.Error(), paths[1]) {
				t.Errorf("the refusal names %q: %v", outside.Path, err)
			}
		})
	}
}

// Two names that differ only in the letter case of a folder are one entry path:
// kept once when the bytes are equal, a clash when they are not.
func TestBuildClashesNamesThatDifferOnlyInAFoldersCase(t *testing.T) {
	paths := project(t, file{path: "a/x.spin2", data: "ONE"}, file{path: "b/x.spin2", data: "TWO"}, file{path: "c/x.spin2", data: "ONE"})
	p := Project{Name: "x", Files: []File{{Path: paths[0], Name: "Sub/x.spin2"}, {Path: paths[1], Name: "sub/x.spin2"}}, Tool: "t", Now: now}
	_, err := Build(p)
	clash, ok := errors.AsType[*ClashError](err)
	if !ok {
		t.Fatalf("error %v, want a *ClashError", err)
	}
	if clash.First != paths[0] || clash.Second != paths[1] {
		t.Errorf("the refusal names %q and %q, want %q and %q", clash.First, clash.Second, paths[0], paths[1])
	}

	p.Files = []File{{Path: paths[0], Name: "Sub/x.spin2"}, {Path: paths[2], Name: "sub/x.spin2"}}
	data, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	files, _ := entries(t, data)
	if got, want := names(files), []string{ReadmeName, "Sub/x.spin2"}; !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
}

// A file cannot share its name with a folder of another entry: no file system
// keeps both.
func TestBuildClashesAFileWithAFolderOfTheSameName(t *testing.T) {
	paths := project(t, file{path: "x", data: "FILE"}, file{path: "y.spin2", data: "INSIDE"})
	files := []File{{Path: paths[0], Name: "x"}, {Path: paths[1], Name: "x/y.spin2"}}
	_, err := Build(Project{Name: "x", Files: files, Tool: "t", Now: now})
	if _, ok := errors.AsType[*ClashError](err); !ok {
		t.Errorf("error %v, want a *ClashError", err)
	}
}

// One file stored at two places, as a rebuild looks for it in two folders, is
// two entries; at one place, once.
func TestBuildStoresAFileAtEveryPlaceItIsWanted(t *testing.T) {
	paths := project(t, file{path: "top.spin2", data: "TOP"}, file{path: "common.spin2", data: "COMMON"})
	files := []File{
		{Path: paths[0]},
		{Path: paths[1], Name: "l/common.spin2"},
		{Path: paths[1], Name: "r/common.spin2"},
		{Path: paths[1], Name: "r/common.spin2"},
	}
	data, err := Build(Project{Name: "top", Files: files, Tool: "t", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := entries(t, data)
	if n, want := names(got), []string{ReadmeName, "top.spin2", "l/common.spin2", "r/common.spin2"}; !slices.Equal(n, want) {
		t.Errorf("entries %q, want %q", n, want)
	}
}

// Unpack writes each entry but the README at its name, making the folders, and
// refuses a zip whose entry leaves the folder.
func TestUnpackWritesTheEntriesAndRefusesAnEscape(t *testing.T) {
	paths := project(t, file{path: "top.spin2", data: "TOP"}, file{path: "x.spin2", data: "X"})
	data, err := Build(Project{Name: "top", Files: []File{{Path: paths[0]}, {Path: paths[1], Name: "inc/x.spin2"}}, Tool: "t", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := Unpack(data, dir); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"top.spin2": "TOP", "inc/x.spin2": "X"} {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil || string(got) != want {
			t.Errorf("%s: %q, %v; want %q", name, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ReadmeName)); err == nil {
		t.Error("the README was unpacked")
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("../escape.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("x"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Unpack(buf.Bytes(), t.TempDir()); err == nil {
		t.Error("an entry that leaves the folder was unpacked")
	}
}

// Unpack fails on a zip Build does not write: one whose names cannot all be
// files, and one whose entry cannot be read.
func TestUnpackFailsOnAZipItCannotWriteOut(t *testing.T) {
	zipOf := func(add func(zw *zip.Writer) error) []byte {
		t.Helper()
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		if err := add(zw); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	named := func(names ...string) []byte {
		return zipOf(func(zw *zip.Writer) error {
			for _, name := range names {
				w, err := zw.Create(name)
				if err != nil {
					return err
				}
				if _, err := w.Write([]byte("x")); err != nil {
					return err
				}
			}
			return nil
		})
	}
	unknownMethod := zipOf(func(zw *zip.Writer) error {
		_, err := zw.CreateRaw(&zip.FileHeader{Name: "a", Method: 99})
		return err
	})
	damaged := zipOf(func(zw *zip.Writer) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "a", Method: zip.Store})
		if err != nil {
			return err
		}
		_, err = w.Write([]byte("payload"))
		return err
	})
	damaged[bytes.Index(damaged, []byte("payload"))] ^= 0xFF

	for _, tc := range []struct {
		name string
		data []byte
		// want is the error; nil stands for the file system's own.
		want error
	}{
		{"an entry below a file's name", named("a", "a/b.txt"), nil},
		{"a file at a folder's name", named("a/b.txt", "a"), nil},
		{"an entry compressed by an unknown method", unknownMethod, zip.ErrAlgorithm},
		{"an entry whose bytes are damaged", damaged, zip.ErrChecksum},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Unpack(tc.data, t.TempDir())
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Errorf("Unpack = %v, want %v", err, tc.want)
				}
				return
			}
			if _, ok := errors.AsType[*fs.PathError](err); !ok {
				t.Errorf("Unpack = %v, want the file system's error", err)
			}
		})
	}
}

// Unpack refuses data that is not a zip, and writes nothing.
func TestUnpackRefusesDataThatIsNotAZip(t *testing.T) {
	dir := t.TempDir()
	if err := Unpack([]byte("not a zip"), dir); !errors.Is(err, zip.ErrFormat) {
		t.Errorf("Unpack of text = %v, want zip.ErrFormat", err)
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("folder holds %v, %v after a refused unpack", left, err)
	}
}
