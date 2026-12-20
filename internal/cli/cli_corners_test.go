package cli_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CLI-tests/pnut-ts-cli-corners.test.ts: the
// command-line behaviour a corpus fixture cannot select. Each runs in its
// own temporary directory, which is the working directory.

// minimalSource is the corner cases' smallest program.
const minimalSource = "PUB main()\n  return\n"

// output is what a run wrote, stdout followed by stderr.
func output(r testkit.Result) string { return r.Stdout + r.Stderr }

// fileDataSource places a data file, which a test finds only through -I.
const fileDataSource = "PUB main()\n  return\nDAT\n  orgh\n  file \"incdata.bin\"\n"

// fileDataBytes are the data file's bytes.
const fileDataBytes = "\xde\xad\xbe\xef\x12\x34\x56\x78"

// binaryHolds requires the file name to exist and to hold data.
func binaryHolds(t *testing.T, name, data string) {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), data) {
		t.Errorf("%s does not hold % x", name, data)
	}
}

// FILE data held only in a -I folder is found and placed in the binary.
func TestCornersIncludeFolderFindsFileData(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"withdata.spin2": fileDataSource, "inc/incdata.bin": fileDataBytes})
	r := testkit.Run(dir, "-I", "inc", "--", "withdata.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	binaryHolds(t, filepath.Join(dir, "withdata.bin"), fileDataBytes)
}

// The same source without -I does not find the data file.
func TestCornersFileDataNotFoundWithoutIncludeFolder(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"withdata.spin2": fileDataSource, "inc/incdata.bin": fileDataBytes})
	r := testkit.Run(dir, "--", "withdata.spin2")
	if r.Code != 1 || !strings.Contains(output(r), "DAT file not found [incdata.bin]") {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(filepath.Join(dir, "withdata.bin")); err == nil {
		t.Error("withdata.bin was written")
	}
}

// A relative -I folder is taken from the working directory even when the
// source is in another folder.
func TestCornersRelativeIncludeFolderIsFromTheWorkingDirectory(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"src/withdata.spin2": fileDataSource, "src/inc/incdata.bin": fileDataBytes})
	r := testkit.Run(dir, "-I", "src/inc", "--", "src/withdata.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	binaryHolds(t, filepath.Join(dir, "src", "withdata.bin"), fileDataBytes)
}

// -v reports the Go version the command runs on.
func TestCornersVerboseReportsTheGoVersion(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"bare.spin2": minimalSource})
	r := testkit.Run(dir, "-v", "bare.spin2")
	if r.Code != 0 || !strings.Contains(output(r), "Go version: "+runtime.Version()) {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
}

// A file name given without its extension resolves to the .spin2 file.
func TestCornersNameWithoutExtensionCompiles(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"bare.spin2": minimalSource})
	r := testkit.Run(dir, "-v", "--", "bare")
	if r.Code != 0 || !strings.Contains(output(r), "Resolved [bare] to [bare.spin2]") {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(filepath.Join(dir, "bare.bin")); err != nil {
		t.Error(err)
	}
}

// --log all names every logging area it switches on, and the compile
// still succeeds; --log preproc switches on the preprocessor's only.
func TestCornersLogAreas(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"logged.spin2": minimalSource})
	r := testkit.Run(dir, "-v", "logged.spin2", "--log", "all")
	if r.Code != 0 || !strings.Contains(output(r), "MODE: Logging:") {
		t.Errorf("--log all: exit %d\n%s", r.Code, output(r))
	}
	for _, area := range []string{" Outline", " Distiller", " Elementizer", " Parser", " Compile", " Resolver"} {
		if !strings.Contains(output(r), area) {
			t.Errorf("--log all: output lacks %q", area)
		}
	}
	if strings.Contains(output(r), " PreProcessor") {
		t.Error("--log all named the preprocessor")
	}
	if _, err := os.Stat(filepath.Join(dir, "logged.bin")); err != nil {
		t.Error(err)
	}

	r = testkit.Run(dir, "-v", "logged.spin2", "--log", "preproc")
	if r.Code != 0 || !strings.Contains(output(r), " PreProcessor") || strings.Contains(output(r), " Resolver") {
		t.Errorf("--log preproc: exit %d\n%s", r.Code, output(r))
	}
}

// --pass stops cleanly after the pass it names: exit 0, no error and no
// output files.
func TestCornersPassStopsCleanly(t *testing.T) {
	for _, pass := range []string{"preprocess", "elementize", "con-block"} {
		t.Run(pass, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{"passed.spin2": minimalSource})
			r := testkit.Run(dir, "-q", "-l", "passed.spin2", "--pass", pass)
			if r.Code != 0 || strings.Contains(output(r), "error") {
				t.Errorf("exit %d\n%s", r.Code, output(r))
			}
			for _, name := range []string{"passed.bin", "passed.lst"} {
				if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
					t.Errorf("%s was written", name)
				}
			}
		})
	}
}

// --pass con-block compiles as far as the CON blocks: an error in them is
// reported, one in a method is not reached; --pass elementize reaches
// neither. Measured on pnut-ts 1.55.13 with "-q -l x.spin2 --pass ...":
// "CON / X = 1 / PUB main() / y :=" exits 0 with no output under
// con-block; "CON / X = Y / PUB main()" gives "x.spin2:2:error:Undefined
// symbol" under con-block, and exits 0 with no output under elementize.
func TestCornersPassEndsTheCompile(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"method.spin2": "CON\n  X = 1\nPUB main()\n  y :=\n",
		"con.spin2":    "CON\n  X = Y\nPUB main()\n",
	})
	for _, tc := range []struct {
		pass, file, stderr string
		code               int
	}{
		{"con-block", "method.spin2", "", 0},
		{"con-block", "con.spin2", "con.spin2:2:error:Undefined symbol\r\n", 1},
		{"elementize", "con.spin2", "", 0},
	} {
		r := testkit.Run(dir, "-q", "-l", tc.file, "--pass", tc.pass)
		if r.Code != tc.code || r.Stderr != tc.stderr || r.Stdout != "" {
			t.Errorf("--pass %s %s: exit %d, stdout %q, stderr %q; want exit %d, stderr %q",
				tc.pass, tc.file, r.Code, r.Stdout, r.Stderr, tc.code, tc.stderr)
		}
	}
}

// -o with a relative name writes the binary beside the source, and with an
// absolute name at exactly that path.
func TestCornersOutputName(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"named.spin2": minimalSource})
	if r := testkit.Run(dir, "-o", "relative.bin", "--", "named.spin2"); r.Code != 0 {
		t.Errorf("relative: exit %d\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(filepath.Join(dir, "relative.bin")); err != nil {
		t.Error(err)
	}
	absolute := filepath.Join(dir, "absolute.bin")
	if r := testkit.Run(dir, "-o", absolute, "--", "named.spin2"); r.Code != 0 {
		t.Errorf("absolute: exit %d\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(absolute); err != nil {
		t.Error(err)
	}
}

// -o naming a binary in another folder takes every output there, on both
// chips: each file keeps its name from the source, nothing is written beside
// the source, and a failed rebuild removes them from that folder.
func TestCornersOutputFolderTakesEveryOutput(t *testing.T) {
	for _, tc := range []struct {
		chip, source, good, bad string
		flags, outputs          []string
	}{
		{"P2", "top.spin2", minimalSource, "CON\n  X = \nPUB main()\n  return\n",
			[]string{"-l", "-m", "-O", "-F"},
			[]string{"x.img", "top.lst", "top.map", "top.obj", "top.flash"}},
		{"P1", "top.spin", "PUB main\n  return\n", "CON\n  X = \nPUB main\n  return\n",
			[]string{"-l", "-m", "-F"},
			[]string{"x.img", "top.lst", "top.map", "top.eeprom"}},
	} {
		t.Run(tc.chip, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{"src/" + tc.source: tc.good})
			if err := os.Mkdir(filepath.Join(dir, "out"), 0o755); err != nil {
				t.Fatal(err)
			}
			args := append(append([]string{"-q"}, tc.flags...), "-o", "../out/x.img", "--", "src/"+tc.source)
			if r := testkit.Run(dir, args...); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			for _, name := range tc.outputs {
				if _, err := os.Stat(filepath.Join(dir, "out", name)); err != nil {
					t.Error(err)
				}
			}
			if entries, _ := os.ReadDir(filepath.Join(dir, "src")); len(entries) != 1 {
				t.Errorf("src holds %d files, want the source alone", len(entries))
			}
			testkit.Write(t, dir, testkit.Files{"src/" + tc.source: tc.bad})
			if r := testkit.Run(dir, args...); r.Code != 1 {
				t.Errorf("failed rebuild: exit %d, want 1\n%s", r.Code, output(r))
			}
			if entries, _ := os.ReadDir(filepath.Join(dir, "out")); len(entries) != 0 {
				t.Errorf("after the failed rebuild out holds %d files, want none", len(entries))
			}
		})
	}
}

// 40 nested IF blocks compile. (PNut-TS also compiles them with its
// environment's developer mode, which checks every reused block; that check
// is the compiler's tests' here, and no environment reaches it.)
func TestCornersFortyNestedIfs(t *testing.T) {
	var src strings.Builder
	src.WriteString("PUB main() : r\n")
	for depth := range 40 {
		src.WriteString(strings.Repeat(" ", depth+2) + "if r\n")
	}
	src.WriteString(strings.Repeat(" ", 42) + "r := 1\n")
	dir := testkit.Dir(t, testkit.Files{"deep.spin2": src.String()})
	if r := testkit.Run(dir, "-q", "--", "deep.spin2"); r.Code != 0 {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(filepath.Join(dir, "deep.bin")); err != nil {
		t.Error(err)
	}
}

// A single source file name compiles.
func TestCornersSingleSourceCompiles(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"only.spin2": minimalSource})
	if r := testkit.Run(dir, "-q", "only.spin2"); r.Code != 0 {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(filepath.Join(dir, "only.bin")); err != nil {
		t.Error(err)
	}
}

func TestCornersPassConBlockNamesThePass(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"passed.spin2": minimalSource})
	r := testkit.Run(dir, "-v", "passed.spin2", "--pass", "con-block")
	if !strings.Contains(output(r), " ConBlocks") {
		t.Errorf("output lacks %q:\n%s", " ConBlocks", output(r))
	}
}

func TestCornersPassElementizeNamesThePass(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"passed.spin2": minimalSource})
	r := testkit.Run(dir, "-v", "passed.spin2", "--pass", "elementize")
	if !strings.Contains(output(r), " Elementizer") {
		t.Errorf("output lacks %q:\n%s", " Elementizer", output(r))
	}
}

func TestCornersTwoSourceFilenamesAreRefused(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"first.spin2": minimalSource, "second.spin2": minimalSource})
	r := testkit.Run(dir, "-q", "first.spin2", "second.spin2")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	if want := "Compiling more than one .spin2 files at a time, not supported!"; !strings.Contains(output(r), want) {
		t.Errorf("output lacks %q:\n%s", want, output(r))
	}
	for _, name := range []string{"first.bin", "second.bin"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s was written", name)
		}
	}
}

func TestCornersJSONFileIsNotASource(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"settings.json": "{}\n"})
	r := testkit.Run(dir, "-q", "settings.json")
	if r.Code != 1 || !strings.Contains(output(r), "Missing filename argument") {
		t.Errorf("exit %d, output:\n%s", r.Code, output(r))
	}
}

func TestCornersNoFilenameHasNoArgumentDump(t *testing.T) {
	r := testkit.Run(t.TempDir())
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	if strings.Contains(output(r), "combArguments:") || !strings.Contains(output(r), "Missing filename argument") {
		t.Errorf("output:\n%s", output(r))
	}
}

func TestCornersNoFilenameWithVerboseDumpsArguments(t *testing.T) {
	r := testkit.Run(t.TempDir(), "-v")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	if !strings.Contains(output(r), "combArguments:") || !strings.Contains(output(r), "Missing filename argument") {
		t.Errorf("output:\n%s", output(r))
	}
}
