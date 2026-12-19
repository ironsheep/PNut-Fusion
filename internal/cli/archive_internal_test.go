package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/archive"
	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// The tests here reach into the session, which an external test cannot:
// testkit imports this package.

// A declaration whose child was not compiled, as one taken as its interface
// only is not, is not a node of the archive's tree.
func TestP1ArchiveTreeLeavesOutAChildThatWasNotCompiled(t *testing.T) {
	kid := &program.Object{Name: "kid.spin"}
	top := &program.Object{
		Name:       "top.spin",
		Children:   []*program.Object{kid},
		ChildFiles: []string{"kid.spin", "left.spin"},
		Names:      compile.Names{Objects: []compile.ObjDecl{{Name: "K", File: 0}, {Name: "L", File: 1}, {Name: "M", File: 2}}},
	}
	got := p1ArchiveTree(top)
	if got.File != "top.spin" || len(got.Children) != 1 || got.Children[0].File != "kid.spin" {
		t.Errorf("tree %+v, want top.spin with kid.spin alone", got)
	}
}

// archiveEnv is the host of the runs in a folder, writing to buffers.
func archiveEnv(dir string, out, errs *bytes.Buffer) Env {
	return Env{
		Stdout: out, Stderr: errs, Version: "9.8.7", WorkDir: dir,
		Clock: func() time.Time { return time.Date(2026, time.March, 4, 5, 6, 7, 0, time.UTC) },
	}
}

// builtProject writes files into a new folder, compiles top there as the
// command does, and returns the folder and the session of a run of the same
// command line for the chip, which has written nothing, with the image the
// compile made. The command line is that of the compile less --archive.
func builtProject(t *testing.T, files map[string]string, chip cmdline.Target, top, image string) (dir string, s *session, built artifacts, errs *bytes.Buffer) {
	t.Helper()
	dir = t.TempDir()
	for name, data := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	errs = &bytes.Buffer{}
	args := []string{"-q", top}
	if code := Run(args, archiveEnv(dir, &out, errs)); code != 0 {
		t.Fatalf("the build: exit %d\n%s", code, errs)
	}
	img, err := os.ReadFile(filepath.Join(dir, image))
	if err != nil {
		t.Fatal(err)
	}
	opts, err := cmdline.Parse(args)
	if err != nil {
		t.Fatal(err)
	}
	errs.Reset()
	s = newSession(args, opts, archiveEnv(dir, &out, errs), &reporter{stdout: &out, stderr: errs})
	s.target, s.source = chip, top
	return dir, s, artifacts{binary: img}, errs
}

// An archive is made only when its files rebuild the image: one whose files
// make a build that fails, or another image, is refused with the reason, and
// no zip is written. A rebuild fails here for an archive made short of the file
// the program includes, as a misplaced file makes it, and differs for a source
// that was changed after the build.
func TestArchiveIsRefusedWhenItsRebuildFailsOrDiffers(t *testing.T) {
	for _, c := range []struct {
		name    string
		files   map[string]string
		chip    cmdline.Target
		source  string
		changed string // the source after the build; "" when it stays
		image   string
		message string
	}{
		{
			"P2 rebuild fails",
			map[string]string{
				"top.spin2":  "#include \"defs\"\nCON\n  _clkfreq = 10_000_000\nPUB main() : r\n  r := WIDTH\n",
				"defs.spin2": "CON\n  WIDTH = 8\n",
			},
			cmdline.P2, "top.spin2", "", "top.bin",
			"--archive refused, no archive written: a build from the files archived fails: ",
		},
		{
			"P1 rebuild fails",
			map[string]string{
				"top.spin":  "' x\n#include \"defs.spin\"\nPUB main\n  return\n",
				"defs.spin": "PUB extra\n  return\n",
			},
			cmdline.P1, "top.spin", "", "top.binary",
			"--archive refused, no archive written: a build from the files archived fails: ",
		},
		{
			"P1 rebuild differs",
			map[string]string{"top.spin": "PUB main\n  return\n"},
			cmdline.P1, "top.spin", "PUB main\n  return 5\n", "top.binary",
			"--archive refused, no archive written: a build from the files archived builds a different image (top.binary)",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, s, built, errs := builtProject(t, c.files, c.chip, c.source, c.image)
			top := []archive.File{{Path: filepath.Join(dir, c.source), Name: c.source}}
			if c.changed != "" {
				if err := os.WriteFile(top[0].Path, []byte(c.changed), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if code := s.writeArchive(&archive.Node{File: c.source}, top, built); code != 1 {
				t.Fatalf("exit %d, want 1\n%s", code, errs)
			}
			if !strings.Contains(errs.String(), c.message) {
				t.Errorf("stderr lacks %q:\n%s", c.message, errs)
			}
			if zips, _ := filepath.Glob(filepath.Join(dir, "*.zip")); len(zips) != 0 {
				t.Errorf("archives written: %q", zips)
			}
			if !s.keepOutputs {
				t.Error("the refusal does not keep the build's outputs")
			}
			if _, err := os.Stat(filepath.Join(dir, c.image)); err != nil {
				t.Errorf("the refusal took away the build's output: %v", err)
			}
		})
	}
}

// The rebuild's image is compared with the one the build made, so a rebuild of
// all the files proves the archive.
func TestProveArchiveAcceptsTheFilesOfTheBuild(t *testing.T) {
	files := map[string]string{
		"top.spin2":  "#include \"defs\"\nCON\n  _clkfreq = 10_000_000\nPUB main() : r\n  r := WIDTH\n",
		"defs.spin2": "CON\n  WIDTH = 8\n",
	}
	dir, s, built, _ := builtProject(t, files, cmdline.P2, "top.spin2", "top.bin")
	all := []archive.File{
		{Path: filepath.Join(dir, "top.spin2"), Name: "top.spin2"},
		{Path: filepath.Join(dir, "defs.spin2"), Name: "defs.spin2"},
	}
	data, err := archive.Build(archive.Project{Name: "top", Tree: &archive.Node{File: "top.spin2"}, Files: all})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.proveArchive(data, "top.spin2", built); err != nil {
		t.Errorf("the archive of every file is refused: %v", err)
	}
	built.binary = append([]byte{0}, built.binary...)
	if err := s.proveArchive(data, "top.spin2", built); err == nil {
		t.Error("an image that is not the rebuild's is accepted")
	}
}

// The archive's files are placed by the names the compile read them by: the
// data files last, a name searched beside a file below that file's own place.
func TestArchiveFilesPlaceEachFileBesideTheOneItWasSearchedBeside(t *testing.T) {
	reads := []source.Read{
		{Path: "/p/top.spin2", Rel: "top.spin2", Beside: -1},
		{Path: "/p/blob.dat", Rel: "blob.dat", Beside: -1, Kind: source.Data},
		{Path: "/p/inc/a.spin2", Rel: "inc/a.spin2", Beside: 0},
		{Path: "/p/inc/x.spin2", Rel: "x.spin2", Beside: 2},
		{Path: "/lib/obj.spin2", Rel: "obj.spin2", Beside: -1, Kind: source.Object},
	}
	var got []string
	for _, f := range archiveFiles(reads) {
		got = append(got, f.Name)
	}
	if want := []string{"top.spin2", "inc/a.spin2", "inc/x.spin2", "obj.spin2", "blob.dat"}; !slices.Equal(got, want) {
		t.Errorf("names %q, want %q", got, want)
	}
}

// Each option of the command line is copied to the build that proves an
// archive, set by it, or left out, and a new option is none of these until the
// lists here say which.
var (
	// copiedOptions decide the image.
	copiedOptions = []string{"Debug", "FlashFile", "EepromSize", "DatOnly", "NoPreprocess", "Unused"}
	// setOptions are given by compileOptions its own values.
	setOptions = []string{"Define", "Undefine", "Operands", "Quiet"}
	// leftOutOptions do not change the image: they name or add outputs, report,
	// use the cache, or are searched for beside the files the archive holds.
	leftOutOptions = []string{
		"List", "ListVerbose", "Map", "Tree", "Verbose", "AltBin", "Output", "Intermediate", "Diagnostics", "MaxErrors",
		"Obj", "Doc", "Archive", "Include", "Cache", "CacheDir", "CacheClear", "CacheVerify",
		"Log", "Regression", "Pass",
	}
)

func TestCompileOptionsClassifiesEveryOption(t *testing.T) {
	typ := reflect.TypeFor[cmdline.Options]()
	for i := range typ.NumField() {
		name := typ.Field(i).Name
		n := 0
		for _, list := range [][]string{copiedOptions, setOptions, leftOutOptions} {
			if slices.Contains(list, name) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("cmdline.Options.%s is in %d of the lists of compileOptions's test, want one", name, n)
		}
	}
	for _, list := range [][]string{copiedOptions, setOptions, leftOutOptions} {
		for _, name := range list {
			if _, ok := typ.FieldByName(name); !ok {
				t.Errorf("%s is listed, and is not an option", name)
			}
		}
	}

	var in cmdline.Options
	v := reflect.ValueOf(&in).Elem()
	for i := range v.NumField() {
		switch f := v.Field(i); f.Kind() {
		case reflect.Bool:
			f.SetBool(true)
		case reflect.String:
			f.SetString("x")
		case reflect.Slice:
			f.Set(reflect.ValueOf([]string{"x"}))
		default:
			t.Fatalf("cmdline.Options.%s is a %s, which this test does not fill", typ.Field(i).Name, f.Kind())
		}
	}
	out := reflect.ValueOf(compileOptions(in, "top", []string{"D"}, []string{"U"}))
	for i := range typ.NumField() {
		name := typ.Field(i).Name
		got, given := out.Field(i), v.Field(i)
		switch {
		case slices.Contains(copiedOptions, name):
			if !reflect.DeepEqual(got.Interface(), given.Interface()) {
				t.Errorf("%s is not copied: %v", name, got)
			}
		case slices.Contains(leftOutOptions, name):
			if !got.IsZero() {
				t.Errorf("%s is not left out: %v", name, got)
			}
		}
	}
	opts := compileOptions(in, "top", []string{"D"}, []string{"U"})
	if !slices.Equal(opts.Define, []string{"D"}) || !slices.Equal(opts.Undefine, []string{"U"}) ||
		!slices.Equal(opts.Operands, []string{"top"}) || !opts.Quiet {
		t.Errorf("the options set are %q %q %q quiet %v", opts.Define, opts.Undefine, opts.Operands, opts.Quiet)
	}
}

// The reason a rebuild failed is its first line that reports an error, in the
// spelling of the compile's diagnostics or of the driver's own errors.
func TestFirstErrorIsTheFirstErrorLineInAnyCase(t *testing.T) {
	for _, c := range []struct{ name, messages, want string }{
		{"a diagnostic", "note\r\ntop.spin2(3:1): error: no\r\nERROR- later\r\n", "top.spin2(3:1): error: no"},
		{"the driver's own", "noise\nERROR- File [x] does not exist\n", "ERROR- File [x] does not exist"},
		{"none", "  first  \nsecond\n", "first"},
	} {
		if got := firstError(c.messages); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
