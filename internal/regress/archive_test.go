package regress

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/archive"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The archive leg holds --archive to what it is for: the files of the zip,
// unpacked into an empty folder and compiled there, make the image of the
// program they came from. Each program is compiled with --archive in a staged
// copy of its folders, then compiled again from the unpacked files with the
// same options, less the include folders, which the archive makes unnecessary
// by storing each file where a build from the unpacked folder looks for it. The
// two program files must be equal. The README must come first, and every file
// name in its tree must be the base name of an entry of the zip.
//
// The leg is run by PNut-Fusion's compiler only: the reference compilers have no
// --archive.

// archiveProgram is a program the leg rebuilds from its archive.
type archiveProgram struct {
	name string
	// stage are the corpus folders, under testdata and slash-separated, copied
	// side by side into one root. The first holds the source, and the compile
	// runs in it.
	stage  []string
	source string
	// without is a line of the source that is made empty before the compile,
	// for a case written to hold an error; "" leaves the source as it is.
	without string
	// flags are options the rebuild keeps, and include the -I folders, relative
	// to dir, that it does without.
	flags, include []string
	// image is the extension of the file the compile writes the program to.
	image string
	// covers says what the program is there for.
	covers string
}

// archivePrograms are the programs each chip's leg rebuilds.
var archivePrograms = map[string][]archiveProgram{
	"P2": {
		{
			name: "sgl_app_top", stage: []string{"p2/CACHE-fixtures"}, source: "sgl_app_top.spin2", image: ".bin",
			covers: "a DAT FILE data file, an object two parents and a repeated declaration share",
		},
		{
			name: "inc_nest_top", stage: []string{"p2/CACHE-fixtures"}, source: "inc_nest_top.spin2", image: ".bin",
			covers: "an include inside an include, in an object three levels down",
		},
		{
			name: "ovr_deep_top", stage: []string{"p2/CACHE-fixtures"}, source: "ovr_deep_top.spin2", image: ".bin",
			covers: "constants overridden by an OBJ declaration, two levels down",
		},
		{
			name: "dbg_cache_parentA", stage: []string{"p2/CACHE-fixtures"}, source: "dbg_cache_parentA.spin2",
			flags: []string{"-d"}, image: ".bin", covers: "a DEBUG build, whose image holds the records of its objects",
		},
		{
			name: "inc_with_pub", stage: []string{"p2/INCLUDE-tests"}, source: "inc_with_pub.spin2",
			include: []string{"inc"}, image: ".bin", covers: "an #include found in an include folder",
		},
		{
			name: "inc_test_abs_path", stage: []string{"p2/INCLUDE-tests"}, source: "inc_test_abs_path.spin2",
			include: []string{"lib"}, image: ".bin", covers: "an object found in an include folder",
		},
		{
			name: "inc_diamond", stage: []string{"p2/INCLUDE-tests"}, source: "inc_diamond.spin2", image: ".bin",
			covers: "includes named with a folder, and a file that one of them includes by its base name, found in the includer's folder",
		},
		{
			name: "inc_nested", stage: []string{"p2/INCLUDE-tests"}, source: "inc_nested.spin2", image: ".bin",
			covers: "an include in a folder that includes a file in a folder below its own",
		},
		{
			name: "inc_same_name", stage: []string{"p2/INCLUDE-tests"}, source: "inc_same_name.spin2", image: ".bin",
			covers: "two included files of one base name in different folders",
		},
		{
			name: "inc_obj_vs_include", stage: []string{"p2/INCLUDE-tests"}, source: "inc_obj_vs_include.spin2", image: ".bin",
			covers: "an object and an included file of one base name, in different folders",
		},
	},
	"P1": {
		{
			name: "JET_demo", stage: []string{"p1/PROGRAMS/JET_Engine_Tile_Sprite_driver__JETENGN2", "p1/PROGRAMS/lib"}, source: "demo.spin",
			include: []string{"../lib"}, image: ".binary", covers: "objects found in an include folder",
		},
		{
			name: "JET_aaedit", stage: []string{"p1/PROGRAMS/JET_Engine_Tile_Sprite_driver__JETENGN2", "p1/PROGRAMS/lib"}, source: "aaedit.spin",
			include: []string{"../lib"}, image: ".binary", covers: "a second top over the same folders",
		},
		{
			name: "MethodPointer_test", stage: []string{"p1/PROGRAMS/MethodPointer"},
			source: "test.spin", image: ".binary", covers: "a file two objects share",
		},
		{
			name: "ExampleSidDumpPlay", stage: []string{"p1/PROGRAMS/SIDcog_v1.3__ExampleSidDumpPlay"},
			source: "ExampleSidDumpPlay.spin", image: ".binary", covers: "a binary DAT FILE data file and objects three levels deep",
		},
		{
			name: "txxdemo", stage: []string{"p1/PROGRAMS/Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin"},
			source: "txxdemo.spin", image: ".binary", covers: "a small program with one object",
		},
		{
			name: "include_basic", stage: []string{"p1/PREPROC-tests/include_basic"}, source: "top.spin", image: ".binary",
			without: "#include \"missing.spin\"", covers: "#include of a file and of an empty file",
		},
	},
}

// archiveLeg counts the programs the leg rebuilt, and holds the wall time the
// leg took, in nanoseconds: its programs run in parallel and alone.
type archiveLeg struct {
	rebuilt atomic.Int64
	elapsed atomic.Int64
	// unused counts the -u builds of the dead-code removal cases that were rebuilt
	// from their archive.
	unused atomic.Int64
}

func (l *archiveLeg) report(target string) string {
	if n := l.rebuilt.Load(); n > 0 || l.unused.Load() > 0 {
		unused := ""
		if u := l.unused.Load(); u > 0 {
			unused = fmt.Sprintf(" (%d of them -u builds of the DCR cases)", u)
		}
		return fmt.Sprintf("%s archives: %d programs compiled from the files of their archive, each to the image of the original%s, in %s\n",
			target, n+l.unused.Load(), unused, seconds(time.Duration(l.elapsed.Load())))
	}
	return ""
}

// runArchiveLeg rebuilds each program of programs from its archive, as a
// subtest of its own. A runner that is not PNut-Fusion's has no leg.
func runArchiveLeg(t *testing.T, runner Runner, programs []archiveProgram, leg *archiveLeg) {
	t.Helper()
	if !isOwn(runner) {
		return
	}
	start := time.Now()
	defer func() { leg.elapsed.Store(int64(time.Since(start))) }()
	t.Run("ARCHIVE", func(t *testing.T) {
		for _, p := range programs {
			t.Run(p.name, func(t *testing.T) {
				t.Parallel()
				p.check(t, runner)
				leg.rebuilt.Add(1)
			})
		}
	})
}

// stageFolders copies each corpus folder of p.stage into a new root, under its
// own name, and returns the first, the folder the source is in.
func (p archiveProgram) stageFolders(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, rel := range p.stage {
		if err := os.CopyFS(filepath.Join(root, path.Base(rel)), os.DirFS(testkit.Corpus(t, rel))); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, path.Base(p.stage[0]))
}

// check compiles the program with --archive, unpacks the archive into an empty
// folder, compiles the files there, and compares the program files.
func (p archiveProgram) check(t *testing.T, runner Runner) {
	t.Helper()
	dir := p.stageFolders(t)
	if p.without != "" {
		source := filepath.Join(dir, p.source)
		text, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if n := bytes.Count(text, []byte(p.without)); n != 1 {
			t.Fatalf("%s holds %q %d times, want once", p.source, p.without, n)
		}
		if err := os.WriteFile(source, bytes.Replace(text, []byte(p.without), nil, 1), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	args := slices.Concat([]string{"-q", "--archive"}, p.flags)
	if len(p.include) > 0 {
		args = append(append(args, "-I"), p.include...)
	}
	args = append(args, "--", p.source)
	if r := runner.Run(dir, args); r.ExitCode != 0 {
		t.Fatalf("the build with --archive fails\n%s", resultText(r))
	}
	zips, err := filepath.Glob(filepath.Join(dir, "*.zip"))
	if err != nil || len(zips) != 1 {
		t.Fatalf("the build wrote %d archives, want one: %q %v", len(zips), zips, err)
	}
	stem := strings.TrimSuffix(p.source, path.Ext(p.source))
	want, err := os.ReadFile(filepath.Join(dir, stem+p.image))
	if err != nil {
		t.Fatal(err)
	}

	rebuilt, names, readme := unpackArchive(t, zips[0])
	for _, problem := range readmeProblems(readme, names, p.source) {
		t.Error(problem)
	}

	r := runner.Run(rebuilt, slices.Concat([]string{"-q"}, p.flags, []string{"--", p.source}))
	if r.ExitCode != 0 {
		t.Fatalf("the unpacked files do not compile: %q\n%s", names, resultText(r))
	}
	got, err := os.ReadFile(filepath.Join(rebuilt, stem+p.image))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("the program built from the archive is %d bytes and differs from the original's %d", len(got), len(want))
	}
}

// resultText is a run's exit code and output, for a failure.
func resultText(r Result) string {
	return fmt.Sprintf("exit %d\n--- stdout ---\n%s--- stderr ---\n%s", r.ExitCode, r.Stdout, r.Stderr)
}

// readmeName is the first entry of an archive.
const readmeName = "_README_.txt"

// unpackArchive writes every entry of the archive at zipPath, but the README,
// into a new empty folder. It returns the folder, the names of all the entries
// in order, and the README's text.
func unpackArchive(t *testing.T, zipPath string) (dir string, names []string, readme string) {
	t.Helper()
	data, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	if err := archive.Unpack(data, dir); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		names = append(names, f.Name)
		if f.Name != readmeName {
			continue
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		readme = string(body)
	}
	return dir, names, readme
}

// readmeProblems returns what is wrong with an archive's README and entries:
// the README is not the first entry, the top source is not the second, an entry
// is listed twice, a line does not end with CRLF, or a file the README's tree
// names is not an entry.
func readmeProblems(readme string, entries []string, top string) []string {
	var problems []string
	if len(entries) == 0 || entries[0] != readmeName {
		problems = append(problems, fmt.Sprintf("the first entry is not %s: %q", readmeName, entries))
	}
	if len(entries) < 2 || entries[1] != top {
		problems = append(problems, fmt.Sprintf("the second entry is not the top source %s: %q", top, entries))
	}
	seen := map[string]bool{}
	for _, e := range entries {
		if key := strings.ToLower(e); seen[key] {
			problems = append(problems, fmt.Sprintf("the entry %s is in the archive twice", e))
		} else {
			seen[key] = true
		}
	}
	if bare := strings.ReplaceAll(readme, "\r\n", ""); strings.ContainsAny(bare, "\r\n") {
		problems = append(problems, "the README has a line that does not end with CRLF")
	}
	tree := readmeTreeFiles(readme)
	if len(tree) == 0 {
		problems = append(problems, "the README's tree names no file")
	}
	// The tree names a file by its base name; an entry may lie in a folder.
	bases := make([]string, len(entries))
	for i, e := range entries {
		bases[i] = path.Base(e)
	}
	for _, name := range tree {
		if !slices.Contains(bases, name) {
			problems = append(problems, fmt.Sprintf("the README's tree names %s, which is not an entry", name))
		}
	}
	return problems
}

// readmeTreeFiles returns the file names the README's tree draws: the text of
// each line after the title block that is left when its leading blanks and
// drawing characters are cut, up to the line of rules that ends the tree.
func readmeTreeFiles(readme string) []string {
	lines := strings.Split(readme, "\r\n")
	start := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "    Tool :") })
	if start < 0 {
		return nil
	}
	var names []string
	for _, l := range lines[start+1:] {
		if strings.HasPrefix(l, "─") {
			break
		}
		if name := strings.TrimLeft(l, " │├└─"); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// The leg's checks can fail: a README that is not first, an entry twice, a bare
// line end, a name in the tree that the archive lacks.
func TestReadmeProblemsFindWhatIsWrong(t *testing.T) {
	readme := "───\r\nTitle\r\n───\r\n\r\n    Tool :  x\r\n\r\n            top.spin\r\n              │\r\n              └──a.spin\r\n\r\n────\r\nsig\r\n"
	good := []string{readmeName, "top.spin", "a.spin"}
	if got := readmeProblems(readme, good, "top.spin"); len(got) != 0 {
		t.Errorf("a right archive: %q", got)
	}
	if got := readmeTreeFiles(readme); !slices.Equal(got, []string{"top.spin", "a.spin"}) {
		t.Errorf("tree files %q", got)
	}
	for name, tc := range map[string]struct {
		readme  string
		entries []string
	}{
		"README not first":      {readme, []string{"top.spin", readmeName, "a.spin"}},
		"top not second":        {readme, []string{readmeName, "a.spin", "top.spin"}},
		"an entry twice":        {readme, []string{readmeName, "top.spin", "a.spin", "A.SPIN"}},
		"a tree name not there": {readme, []string{readmeName, "top.spin"}},
		"a bare line end":       {strings.Replace(readme, "\r\n\r\n────", "\n\r\n────", 1), good},
		"no tree":               {"───\r\n    Tool :  x\r\n────\r\n", good},
	} {
		if got := readmeProblems(tc.readme, tc.entries, "top.spin"); len(got) == 0 {
			t.Errorf("%s: no problem found", name)
		}
	}
}

// Each program of the leg is a real folder and file of the corpus, each chip has
// at least five, and between them they cover the files an archive holds that a
// build reads in more than one way: a FILE data file, an include folder, and a
// file two objects share.
func TestArchiveProgramsAreRealCases(t *testing.T) {
	for chip, programs := range archivePrograms {
		if len(programs) < 5 {
			t.Errorf("%s has %d programs, want at least 5", chip, len(programs))
		}
		var data, includes, shared bool
		for _, p := range programs {
			for _, rel := range p.stage {
				if _, err := os.Stat(testkit.Corpus(t, rel)); err != nil {
					t.Errorf("%s %s: %v", chip, p.name, err)
				}
			}
			if _, err := os.Stat(filepath.Join(testkit.Corpus(t, p.stage[0]), p.source)); err != nil {
				t.Errorf("%s %s: %v", chip, p.name, err)
			}
			data = data || strings.Contains(p.covers, "FILE data")
			includes = includes || len(p.include) > 0
			shared = shared || strings.Contains(p.covers, "share")
		}
		if !data || !includes || !shared {
			t.Errorf("%s misses a kind of program: FILE data %v, include folder %v, shared file %v", chip, data, includes, shared)
		}
	}
}
