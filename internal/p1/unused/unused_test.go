package unused

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// corpus is the folder of the P1 corpus's cases of unused method elimination.
const corpus = "../../../testdata/p1/UNUSED-tests"

// compileCase compiles top.spin of the case folder name as OpenSpin's -u does,
// with OpenSpin's preprocessor rules and defines.
func compileCase(t *testing.T, name string) (*program.Result, *Report, error) {
	t.Helper()
	return Compile(program.Config{
		Top:        "top.spin",
		Files:      source.Tree{Root: filepath.Join(corpus, name)},
		Preprocess: preproc.OpenSpin(false),
		Defines:    preproc.Defs{}.WithBuiltins(),
		EepromSize: program.DefaultEepromSize,
	})
}

// golden reads a golden or expected file of the case folder name.
func golden(t *testing.T, name, file string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(corpus, name, file))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// compiles checks that the case compiles to the golden image, and returns its
// report.
func compiles(t *testing.T, name, image string) *Report {
	t.Helper()
	res, rep, err := compileCase(t, name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if want := golden(t, name, image); !bytes.Equal(res.Image, want) {
		t.Errorf("%s: image of %d bytes, want the golden's %d\n got % X\nwant % X", name, len(res.Image), len(want), res.Image, want)
	}
	return rep
}

// The removal block of a run with -v is OpenSpin's: the objects and methods
// left out by name, the three counts and the bytes saved.
func TestReportMatchesGolden(t *testing.T) {
	rep := compiles(t, "ume_verbose", "top.loud.u.v.binary.GOLD")
	stdout := strings.ReplaceAll(string(golden(t, "ume_verbose", "top.loud.u.v.stdout.GOLD")), "\r\n", "\n")
	_, block, _ := strings.Cut(stdout, "Unused Method Elimination:\n")
	block, _, _ = strings.Cut(block, "Program size")
	want := "Unused Method Elimination:\n" + block
	if got := strings.Join(rep.Lines(true), "\n") + "\n"; got != want {
		t.Errorf("block\n%s\nwant\n%s", got, want)
	}
	// Without -v the names are left out and the counts remain.
	lines := rep.Lines(false)
	if len(lines) != 5 || lines[1] != "    2 methods removed" || lines[3] != "   32 bytes saved" {
		t.Errorf("block without names %q", lines)
	}
}

// A program with nothing to remove says so, and its image is the plain one.
func TestNothingRemoved(t *testing.T) {
	rep := compiles(t, "ume_nothing_removed", "top.loud.u.binary.GOLD")
	want := []string{"Unused Method Elimination:", "Nothing removed.", strings.Repeat("-", 26)}
	if got := rep.Lines(true); !slices.Equal(got, want) {
		t.Errorf("block %q, want %q", got, want)
	}
}

// A child a parent uses only for its constants is removed, and the constants
// stay: its OBJ line names the file without ".spin", so its interface is found.
// The report names the objects the top object removes, and here the top
// removes none: mid removes leaf, and its unused method is the one listed.
func TestChildUsedForConstants(t *testing.T) {
	rep := compiles(t, "u_const_suffix_ctl_nosuffix", "top.u.binary.GOLD")
	if len(rep.Objects) != 0 || !slices.Equal(rep.Methods, []string{"mid.ramp"}) {
		t.Errorf("objects removed %q, methods %q; want none, and mid.ramp", rep.Objects, rep.Methods)
	}
}

// A program that names its cognew targets in the other order is compiled, and
// compiled to the golden's image.
func TestCognewOrderControl(t *testing.T) {
	compiles(t, "cognew_order_ctl", "top.u.binary.GOLD")
}

// The preprocessor's messages are said once, as the first compile said them,
// with no warning that the second compile redefines what the first defined:
// the second compile begins from the defines the command line gave, and keeps
// the methods the first found used.
func TestSecondCompileSaysMessagesOnce(t *testing.T) {
	name := "define_second_pass"
	res, _, err := compileCase(t, name)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	for _, m := range res.Messages {
		got += m.String() + "\n"
	}
	if want := string(golden(t, name, "top.u.stderr.EXPECT")); got != want {
		t.Errorf("messages\n%swant\n%s", got, want)
	}
	if want := golden(t, name, "top.u.binary.GOLD"); !bytes.Equal(res.Image, want) {
		t.Errorf("image\n got % X\nwant % X", res.Image, want)
	}
}

// removalBlock returns the removal block of a -v stdout: from "Unused Method
// Elimination:" to its closing line of dashes.
func removalBlock(t *testing.T, stdout string) string {
	t.Helper()
	_, block, ok := strings.Cut(stdout, "Unused Method Elimination:\n")
	if !ok {
		t.Fatalf("no removal block in\n%s", stdout)
	}
	block, _, _ = strings.Cut(block, "Program size")
	return "Unused Method Elimination:\n" + block
}

// The programs OpenSpin's -u rejects, or reads outside its tables for, are
// compiled to the expected files of the corpus, which the ledger entry each
// names derives without PNut-Fusion: the image, and for a run with -v the
// removal block.
func TestCorrectedPrograms(t *testing.T) {
	for _, c := range []struct {
		name, why, image, stdout string
	}{
		{"cognew_order_fail", "a cognew target reached only through another object's cognew target is used",
			"top.u.binary.EXPECT", ""},
		{"u_const_suffix_fail", "a child named with .spin keeps the constants a parent reads",
			"top.u.binary.EXPECT", ""},
		{"u_string_callbytes_ctl_6", "the bytes of a string are not a call",
			"top.u.binary.EXPECT", ""},
		{"um_string_call", "the bytes of a string are not a call",
			"top.loud.u.v.binary.EXPECT", "top.loud.u.v.stdout.EXPECT"},
		{"um_twin_files", "two files of one image are two objects, each with its unused method",
			"top.loud.u.v.binary.EXPECT", "top.loud.u.v.stdout.EXPECT"},
		{"um_name_lead", "each object is named by the file it was compiled from",
			"top.loud.u.v.binary.EXPECT", "top.loud.u.v.stdout.EXPECT"},
		{"um_short_offset", "a child 32 KiB or more from its parent is found",
			"top.loud.u.v.binary.EXPECT", "top.loud.u.v.stdout.EXPECT"},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, rep, err := compileCase(t, c.name)
			if err != nil {
				t.Fatalf("%s: %v", c.why, err)
			}
			if want := golden(t, c.name, c.image); !bytes.Equal(res.Image, want) {
				t.Errorf("%s: image of %d bytes, want %d\n got % X\nwant % X", c.why, len(res.Image), len(want), res.Image, want)
			}
			if c.stdout == "" {
				return
			}
			want := removalBlock(t, string(golden(t, c.name, c.stdout)))
			if got := strings.Join(rep.Lines(true), "\n") + "\n"; got != want {
				t.Errorf("%s: block\n%s\nwant\n%s", c.why, got, want)
			}
		})
	}
}

// writeProgram writes the files of a program into a new folder and returns a
// configuration that compiles its top.spin as OpenSpin does.
func writeProgram(t *testing.T, files map[string]string) program.Config {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return program.Config{
		Top:        "top.spin",
		Files:      source.Tree{Root: dir},
		Preprocess: preproc.OpenSpin(false),
		Defines:    preproc.Defs{}.WithBuiltins(),
		EepromSize: program.DefaultEepromSize,

		ReloadParents: true,
	}
}

// A file compiled for each of two parents, under defines that differ, is
// reported with the methods each compile left out (measured on OpenSpin
// 1.00.81): b defines X before it names c, which a does not.
func TestFileCompiledUnderDifferentDefines(t *testing.T) {
	cfg := writeProgram(t, map[string]string{
		"top.spin": "OBJ\n  a : \"a\"\n  b : \"b\"\n\nPUB main\n  a.run\n  b.run\n",
		"a.spin":   "OBJ\n  c : \"c\"\n\nPUB run\n  c.go\n",
		"b.spin":   "' b\n#define X\nOBJ\n  c : \"c\"\n\nPUB run\n  c.go\n  c.go\n\nPRI bunused\n  return 9\n",
		"c.spin": "' child\n#ifdef X\nPUB go\n  return 1\n\nPRI unusedx\n  return 4\n#else\n" +
			"PUB go\n  return 2\n\nPRI extra\n  return 3\n#endif\n",
	})
	_, rep, err := Compile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"c.extra", "c.unusedx", "b.bunused"}; !slices.Equal(rep.Methods, want) {
		t.Errorf("methods %q, want %q", rep.Methods, want)
	}
}

// The files the first compile opens count against the limit of the second:
// a tree of 1534 opens a compile, which OpenSpin's compile accepts alone and
// its -u refuses with "Too many files!" in the second compile.
func TestOpenLimitSpansBothCompiles(t *testing.T) {
	const levels = 9
	files := map[string]string{"top.spin": "OBJ\n  a : \"p1\"\n  b : \"q1\"\n\nPUB main\n  a.go\n  b.go\n"}
	for k := 1; k <= levels; k++ {
		for i, side := range []string{"p", "q"} {
			text := fmt.Sprintf("PUB go\n  return %d\n", k+100*i)
			if k < levels {
				text = fmt.Sprintf("OBJ\n  a : \"p%d\"\n  b : \"q%d\"\n\nPUB go\n  a.go\n  b.go\n  return %d\n", k+1, k+1, k+100*i)
			}
			files[fmt.Sprintf("%s%d.spin", side, k)] = text
		}
	}
	cfg := writeProgram(t, files)
	one, err := program.Compile(cfg)
	if err != nil || len(one.Opened) >= source.MaxOpens {
		t.Fatalf("one compile: %d opens, error %v", len(one.Opened), err)
	}
	if _, _, err := Compile(cfg); !errors.Is(err, source.ErrTooManyFiles) {
		t.Errorf("-u: error %v, want too many files", err)
	}
}

// A cognew target reached only through a cognew target of an object marked
// later in OBJ order is marked: the marking repeats until it adds nothing.
// Without the repeat, iobj's worker is marked after jobj was passed over, and
// jobj's loop is left out though run calls cognew on it.
func TestCognewMarkingReachesAFixedPoint(t *testing.T) {
	cfg := writeProgram(t, map[string]string{
		"top.spin":  "OBJ\n  j : \"jobj\"\n  k : \"kobj\"\n  i : \"iobj\"\n\nPUB main\n  i.start\n",
		"iobj.spin": "OBJ\n  k : \"kobj\"\n\nVAR\n  long stack[32]\n\nPUB start\n  cognew(worker, @stack)\n\nPRI worker\n  k.run\n",
		"kobj.spin": "OBJ\n  j : \"jobj\"\n\nVAR\n  long stack[32]\n\nPUB run\n  cognew(middle, @stack)\n\nPRI middle\n  j.run\n",
		"jobj.spin": "VAR\n  long stack[32]\n\nPUB run\n  cognew(loop, @stack)\n\nPRI loop\n  repeat\n\nPRI spare\n  return 1\n",
	})
	plain, err := program.Compile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	res, rep, err := Compile(cfg)
	if err != nil {
		t.Fatalf("-u: %v", err)
	}
	// jobj is compiled for each of its three parents, and the report names
	// its unused method for each compile.
	if !slices.Equal(rep.Methods, []string{"jobj.spare", "jobj.spare", "jobj.spare"}) || len(rep.Objects) != 0 {
		t.Errorf("objects removed %q, methods %q; want none, and jobj.spare for each compile of jobj", rep.Objects, rep.Methods)
	}
	if len(res.Image) >= len(plain.Image) {
		t.Errorf("-u image of %d bytes, the plain one %d", len(res.Image), len(plain.Image))
	}
}
