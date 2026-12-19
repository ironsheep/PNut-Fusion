package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Sources for the target tests: one that compiles as Spin2, and one that is
// a Spin (P1) program.
const (
	spin2Source = "PUB main()\n  repeat\n"
	spinSource  = "PUB main\n  repeat\n"
)

// spinImageSize is the size of the image spinSource compiles to.
const spinImageSize = 28

// echo is the banner and the command line a run without -q prints first.
func echo(args string) string { return bannerOut + "pnuts: * pnuts " + args + "\r\n" }

// p1Compiled is a run without -q, args, that compiles spinSource for P1 to
// the image bin.
func p1Compiled(args, bin string) outcome {
	return outcome{code: 0, stdout: echo(args) + "pnuts: Wrote " + bin + " (" + strconv.Itoa(spinImageSize) + " bytes)\r\n" +
		"pnuts: Done\r\n"}
}

// TestTargetChoice checks which chip a command line compiles for and which
// file it compiles: the target words, then the extension, then the files a
// name with no extension can be, then P2.
func TestTargetChoice(t *testing.T) {
	p2Compiled := func(bin string) outcome {
		return outcome{code: 0, stdout: "pnuts: Wrote " + bin + " (", prefix: true}
	}
	both := testkit.Files{"t.spin": spinSource, "t.spin2": spin2Source}
	for _, tc := range []struct {
		name  string
		files testkit.Files
		args  []string
		want  outcome
		wrote string // a file the run must leave, "" for none
	}{
		{name: "a .spin file is P1", files: testkit.Files{"top.spin": spinSource},
			args: []string{"top.spin"}, want: p1Compiled("top.spin", "top.binary"), wrote: "top.binary"},
		{name: "a .SPIN file is P1", files: testkit.Files{"TOP.SPIN": spinSource},
			args: []string{"TOP.SPIN"}, want: p1Compiled("TOP.SPIN", "TOP.binary"), wrote: "TOP.binary"},
		{name: "a .spin2 file is P2", files: testkit.Files{"t.spin2": spin2Source},
			args: []string{"-q", "t.spin2"}, want: p2Compiled("t.bin"), wrote: "t.bin"},
		{name: "a name with only its .spin2 file is P2", files: testkit.Files{"t.spin2": spin2Source},
			args: []string{"-q", "t"}, want: p2Compiled("t.bin"), wrote: "t.bin"},
		{name: "a name with only its .spin file is P1", files: testkit.Files{"u.spin": spinSource},
			args: []string{"u"}, want: p1Compiled("u", "u.binary"), wrote: "u.binary"},
		{name: "a name with both files is refused", files: both, args: []string{"t"},
			want: rejected("[t] could be [t.spin] or [t.spin2]; give -p1 to compile [t.spin] or -p2 to compile [t.spin2]", "")},
		{name: "-p1 picks the .spin file", files: both, args: []string{"-p1", "t"},
			want: p1Compiled("-p1 t", "t.binary"), wrote: "t.binary"},
		{name: "-p2 picks the .spin2 file", files: both, args: []string{"-q", "t", "-p2"},
			want: p2Compiled("t.bin"), wrote: "t.bin"},
		{name: "-p2 compiles a .spin file as Spin2", files: testkit.Files{"x.spin": spin2Source},
			args: []string{"-p2", "-q", "x.spin"}, want: p2Compiled("x.bin"), wrote: "x.bin"},
		{name: "-p1 is never a define's value", files: testkit.Files{"t.spin2": spinSource},
			args: []string{"-D", "X", "-p1", "t.spin2"}, want: p1Compiled("-D X -p1 t.spin2", "t.binary"), wrote: "t.binary"},
		{name: "a P1 file taken as a define's value is still the source", files: testkit.Files{"top.spin": spinSource},
			args: []string{"-D", "X", "top.spin"}, want: p1Compiled("-D X top.spin", "top.binary"), wrote: "top.binary"},
		{name: "-p1 -p2 is an error", files: both, args: []string{"-p1", "-p2", "t"},
			want: rejected("option '-p1' cannot be used with option '-p2'", "")},
		{name: "--openspin -p2 is an error", files: both, args: []string{"--openspin", "t", "-p2"},
			want: rejected("option '--openspin' cannot be used with option '-p2'", "")},
		{name: "an unknown extension is P2, as before", files: testkit.Files{"top.txt": spinSource},
			args: []string{"top.txt"}, want: outcome{code: 1, stdout: echo("top.txt") + "pnuts: Aborted!\r\n",
				stderr: "pnuts: ERROR- File [top.txt] does not exist or is not a .spin2 file!\r\n"}},
		{name: "a missing P1 file", files: testkit.Files{}, args: []string{"-p1", "gone"},
			want: outcome{code: 1, stdout: echo("-p1 gone") + "pnuts: Aborted!\r\n",
				stderr: "pnuts: ERROR- File [gone] does not exist or is not a .spin file!\r\n"}},
		{name: "a P1 output that is the source is refused", files: testkit.Files{"top.spin": spinSource},
			args: []string{"-o", "top.spin", "top.spin"}, want: outcome{code: 1,
				stdout: echo("-o top.spin top.spin") + "pnuts: Aborted!\r\n",
				stderr: "pnuts: ERROR- Output file [top.spin] would overwrite the source\r\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.Dir(t, tc.files)
			r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run(tc.args...)
			want := tc.want
			if r.Code != want.code || r.Stderr != want.stderr ||
				want.prefix && !strings.HasPrefix(r.Stdout, want.stdout) || !want.prefix && r.Stdout != want.stdout {
				t.Errorf("Run(%q): exit %d\nstdout %q\nstderr %q\nwant exit %d\nstdout %q (prefix only: %v)\nstderr %q",
					tc.args, r.Code, r.Stdout, r.Stderr, want.code, want.stdout, want.prefix, want.stderr)
			}
			if tc.wrote != "" {
				if _, err := os.Stat(filepath.Join(dir, tc.wrote)); err != nil {
					t.Errorf("Run(%q) left no %s: %v", tc.args, tc.wrote, err)
				}
			}
		})
	}
}

// TestRefusalsNameTheChip checks that an option one chip cannot honour is
// refused on that chip, naming the chip it belongs to, before anything else
// is printed.
func TestRefusalsNameTheChip(t *testing.T) {
	files := testkit.Files{"top.spin": spinSource, "ok.spin2": spin2Source}
	for _, tc := range []struct {
		args []string
		msg  string
	}{
		{[]string{"-d", "top.spin"}, "option '-d, --debug' is for P2 only: P1 has no DEBUG"},
		{[]string{"-O", "top.spin"}, "option '-O, --obj' is for P2 only: no P1 object file format is defined"},
		{[]string{"-U", "X", "top.spin"}, "option '-U, --Undefine <symbol...>' is for P2 only: P1 has no #pragma exportdef for it to block"},
		{[]string{"top.spin", "--log", "all"}, "option '--log <objectName...>' is for P2 only: it traces the P2 compiler"},
		{[]string{"top.spin", "--pass", "preprocess"}, "option '--pass <passName...>' is for P2 only: it stops the P2 compiler"},
		{[]string{"top.spin", "--regression", "preproc"}, "option '--regression <testName...>' is for P2 only: it reports on the P2 compiler"},
		{[]string{"-M", "65536", "ok.spin2"}, "option '-M, --eeprom-size <bytes>' is for P1 only: a P2 image has no EEPROM size"},
		{[]string{"--dat-only", "ok.spin2"}, "option '--dat-only' is for P1 only: a P2 image has no DAT-only form"},
		{[]string{"-M", "16777217", "top.spin"}, "option '-M, --eeprom-size <bytes>' argument '16777217' is invalid. Allowed sizes are 0 to 16777216 bytes."},
		{[]string{"-M", "0x100", "top.spin"}, "option '-M, --eeprom-size <bytes>' argument '0x100' is invalid. Allowed sizes are 0 to 16777216 bytes."},
	} {
		dir := testkit.Dir(t, files)
		r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run(tc.args...)
		if want := "pnuts: error: " + tc.msg + "\n"; r.Code != 1 || r.Stderr != want || r.Stdout != usageHint {
			t.Errorf("Run(%q): exit %d, stdout %q, stderr %q; want exit 1 and %q", tc.args, r.Code, r.Stdout, r.Stderr, want)
		}
	}
}

// TestP1TakesTheSharedOptions checks that the options both chips take reach
// a P1 compile: -a, -F with -M, --no-preprocess, -D, -I and the cache options
// are accepted, and -F -M writes an EEPROM image of -M bytes beside the binary.
// -D NAME=value is refused as on P2.
func TestP1TakesTheSharedOptions(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": spinSource})
	args := []string{"-q", "-a", "-F", "-M", "65536", "--no-preprocess", "-C", "-I", ".", "-D", "X", "--", "top.spin"}
	want := "pnuts: Wrote top.binary (28 bytes)\r\npnuts: Wrote top.eeprom (65536 bytes)\r\n"
	if r := (testkit.Invocation{Dir: dir}).Run(args...); r.Code != 0 || r.Stdout != want || r.Stderr != "" {
		t.Errorf("Run(%q): exit %d, stdout %q, stderr %q; want exit 0 and %q", args, r.Code, r.Stdout, r.Stderr, want)
	}
	if info, err := os.Stat(filepath.Join(dir, "top.eeprom")); err != nil || info.Size() != 65536 {
		t.Errorf("top.eeprom: %v; want 65536 bytes", err)
	}
	r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run("-D", "FOO=1", "--", "top.spin")
	refused := outcome{code: 1, stdout: echo("-D FOO=1 -- top.spin") + "pnuts: Aborted!\r\n",
		stderr: "pnuts: ERROR- -D FOO=1 is not supported; -D takes a presence-only symbol name (use -D FOO)\r\n"}
	if r.Code != refused.code || r.Stdout != refused.stdout || r.Stderr != refused.stderr {
		t.Errorf("-D FOO=1 on P1: exit %d\nstdout %q\nstderr %q\nwant %+v", r.Code, r.Stdout, r.Stderr, refused)
	}
}

// TestP1Listing checks that -l writes the listing of a P1 program in the shape
// of a P2 listing, that --dat-only writes none, and that a compile that fails
// leaves none, not even one an earlier compile wrote.
func TestP1Listing(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": spinSource})
	if r := (testkit.Invocation{Dir: dir}).Run("-q", "-l", "top.spin"); r.Code != 0 || r.Stderr != "" {
		t.Fatalf("-l: exit %d, stderr %q; want exit 0", r.Code, r.Stderr)
	}
	lst, err := os.ReadFile(filepath.Join(dir, "top.lst"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"TYPE: METHOD            VALUE: ",
		"\nSpin1\n\nCLKMODE:   $00000000\nCLKFREQ:  12_000_000\n\n\nOBJ bytes: ",
		"VAR bytes:           0\n\n0000",
	} {
		if !strings.Contains(string(lst), want) {
			t.Errorf("top.lst lacks %q:\n%s", want, lst)
		}
	}

	if err := os.Remove(filepath.Join(dir, "top.lst")); err != nil {
		t.Fatal(err)
	}
	r := (testkit.Invocation{Dir: dir}).Run("-q", "-l", "--dat-only", "top.spin")
	if want := "WARNING: no listing written: --dat-only compiles the DAT blocks alone"; r.Code != 0 || !strings.Contains(r.Stdout, want) {
		t.Errorf("-l --dat-only: exit %d, stdout %q, stderr %q; want exit 0 and %q", r.Code, r.Stdout, r.Stderr, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "top.lst")); !os.IsNotExist(err) {
		t.Errorf("top.lst after -l --dat-only: %v; want none", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "top.lst"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "top.spin"), []byte("PUB main\n  x := foo(1 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := (testkit.Invocation{Dir: dir}).Run("-q", "-l", "top.spin"); r.Code != 1 {
		t.Errorf("-l of a source that fails: exit %d; want exit 1", r.Code)
	}
	if _, err := os.Stat(filepath.Join(dir, "top.lst")); !os.IsNotExist(err) {
		t.Errorf("top.lst after a compile that fails: %v; want it removed", err)
	}
}

// TestP1AltBinChangesNothing checks that -a, which names a P2 binary
// .binary, changes nothing a P1 compile prints or writes: the P1 image is
// always .binary.
func TestP1AltBinChangesNothing(t *testing.T) {
	run := func(args ...string) (testkit.Result, []byte) {
		t.Helper()
		dir := testkit.Dir(t, testkit.Files{"top.spin": spinSource})
		r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run(args...)
		image, err := os.ReadFile(filepath.Join(dir, "top.binary"))
		if err != nil {
			t.Fatalf("Run(%q): %v", args, err)
		}
		return r, image
	}
	plain, plainImage := run("-q", "top.spin")
	alt, altImage := run("-q", "-a", "top.spin")
	if plain.Code != 0 || alt != plain || !bytes.Equal(altImage, plainImage) {
		t.Errorf("with -a: %+v and % X\nwithout: %+v and % X", alt, altImage, plain, plainImage)
	}
}

// TestP1DatOnly checks that --dat-only writes the DAT blocks alone, as
// name.dat, in place of the binary.
func TestP1DatOnly(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\nDAT\n  long 5, 6\n"})
	r := testkit.Invocation{Dir: dir}.Run("-q", "--dat-only", "top.spin")
	if want := "pnuts: Wrote top.dat (8 bytes)\r\n"; r.Code != 0 || r.Stdout != want {
		t.Fatalf("exit %d, stdout %q, stderr %q; want %q", r.Code, r.Stdout, r.Stderr, want)
	}
	got, err := os.ReadFile(filepath.Join(dir, "top.dat"))
	if want := []byte{5, 0, 0, 0, 6, 0, 0, 0}; err != nil || !bytes.Equal(got, want) {
		t.Errorf("top.dat: % X, %v; want % X", got, err, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "top.binary")); err == nil {
		t.Errorf("--dat-only wrote top.binary")
	}
}

// TestP1UnusedRemoval checks that -u on a P1 compile removes the method no
// call reaches, and tells it in the report every chip gives, between the
// compile's lines and the file written: the counts, and with -v the names. -q
// leaves them out, and OpenSpin's block is not among them.
func TestP1UnusedRemoval(t *testing.T) {
	const removal = "pnuts: Removed unused code: 1 method\r\npnuts: Hub bytes freed: "
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB main\n  repeat\n\nPRI spare\n  return 1\n"})
	plain := testkit.Invocation{Dir: dir}.Run("-q", "top.spin")
	if plain.Code != 0 {
		t.Fatalf("without -u: %+v", plain)
	}
	plainImage, err := os.ReadFile(filepath.Join(dir, "top.binary"))
	if err != nil {
		t.Fatal(err)
	}
	r := testkit.Invocation{Dir: dir}.Run("-u", "top.spin")
	wrote := strings.Index(r.Stdout, "pnuts: Wrote top.binary")
	at := strings.Index(r.Stdout, removal)
	if r.Code != 0 || at < 0 || wrote < at || strings.Contains(r.Stdout, "Removed method") || strings.Contains(r.Stdout, "Unused Method Elimination") {
		t.Errorf("-u: exit %d, stdout %q; want the counts before the Wrote line", r.Code, r.Stdout)
	}
	image, err := os.ReadFile(filepath.Join(dir, "top.binary"))
	if err != nil || len(image) >= len(plainImage) {
		t.Errorf("-u wrote %d bytes (%v), without -u %d", len(image), err, len(plainImage))
	}
	if v := (testkit.Invocation{Dir: dir}).Run("-u", "-v", "top.spin"); !strings.Contains(v.Stdout, "pnuts: Verbose- Removed method SPARE at top.spin:4\r\n") {
		t.Errorf("-u -v: stdout %q; want the method left out, with its place", v.Stdout)
	}
	if q := (testkit.Invocation{Dir: dir}).Run("-q", "-u", "top.spin"); q.Code != 0 || strings.Contains(q.Stdout, "Removed") || strings.Contains(q.Stdout, "Nothing") {
		t.Errorf("-u -q: exit %d, stdout %q; want no removal lines", q.Code, q.Stdout)
	}
}

// TestNoPreprocessOnP2 checks that --no-preprocess compiles a Spin2 source as
// written: a directive is a line of source, which the compiler rejects.
func TestNoPreprocessOnP2(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"t.spin2": "#define X\n" + spin2Source})
	if r := (testkit.Invocation{Dir: dir}).Run("-q", "t.spin2"); r.Code != 0 {
		t.Fatalf("with the preprocessor: exit %d, stderr %q", r.Code, r.Stderr)
	}
	r := testkit.Invocation{Dir: dir}.Run("-q", "--no-preprocess", "t.spin2")
	if r.Code != 1 || !strings.HasPrefix(r.Stderr, "t.spin2:1:error:") {
		t.Errorf("--no-preprocess: exit %d, stderr %q; want an error at line 1", r.Code, r.Stderr)
	}
}

// TestNoPreprocessReachesObjects checks, on both chips, that --no-preprocess
// compiles the objects of a program as written too, and not its source alone.
func TestNoPreprocessReachesObjects(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2": "OBJ\n  k : \"kid\"\nPUB main()\n  k.go()\n",
		"kid.spin2": "#define PIN 5\nPUB go()\n  pinlow(PIN)\n",
		"top.spin":  "OBJ\n  k : \"kid\"\nPUB main\n  k.go\n",
		"kid.spin":  "#define PIN 5\nPUB go\n  outa[PIN]~\n",
	})
	for _, ext := range []string{".spin2", ".spin"} {
		if r := testkit.Run(dir, "-q", "top"+ext); r.Code != 0 {
			t.Errorf("%s with the preprocessor: exit %d, stderr %q", ext, r.Code, r.Stderr)
		}
		r := testkit.Run(dir, "-q", "--no-preprocess", "top"+ext)
		if r.Code != 1 || !strings.HasPrefix(r.Stderr, "kid"+ext+":1:error:") {
			t.Errorf("%s --no-preprocess: exit %d, stderr %q; want an error at line 1 of the object", ext, r.Code, r.Stderr)
		}
	}
}

// A P1 error in an #include is reported at the included file's own name and
// line, in the unified diagnostic as in OpenSpin's form (ledger entry 39, D9).
func TestP1ErrorInAnInclude(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin": "' top\n#include \"inc.spin\"\nPUB main\n  return 0\n",
		"inc.spin": "CON\n  v = 1\n  w = nothere\n",
	})
	if r := testkit.Run(dir, "top.spin"); r.Code != 1 || !strings.Contains(r.Stderr, "inc.spin:3:error:Undefined symbol") {
		t.Errorf("unified: exit %d\n%s", r.Code, output(r))
	}
	if r := testkit.Run(dir, "--openspin", "-q", "top.spin"); r.Code != 1 || !strings.HasPrefix(r.Stdout, "inc.spin(3:7) : error : Undefined symbol\n") {
		t.Errorf("--openspin: exit %d\n%s", r.Code, output(r))
	}
}

// A P1 object with children is loaded once on the unified command line, so
// its preprocessor warning is told once; under --openspin it is loaded again
// after its children, as OpenSpin does, and the warning is told twice, though
// -f lists each file once. The child's warning is told once either way
// (ledger entry 55).
func TestP1ParentLoadedOnce(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin": "' top\n#define BAR 1\n#define BAR 2\nOBJ\n  k : \"kid\"\nPUB main\n  k.go\n",
		"kid.spin": "' kid\n#define FOO 1\n#define FOO 2\nPUB go\n",
	})
	const parent, child = "top.spin:3: warning: redefining `BAR'", "kid.spin:3: warning: redefining `FOO'"
	r := testkit.Run(dir, "-q", "top.spin")
	if n, m := strings.Count(r.Stderr, parent), strings.Count(r.Stderr, child); r.Code != 0 || n != 1 || m != 1 {
		t.Errorf("unified: exit %d, the parent's warning %d times and the child's %d; want 1 and 1\n%s", r.Code, n, m, output(r))
	}
	r = testkit.Run(dir, "--openspin", "-f", "top.spin")
	if n, m := strings.Count(r.Stderr, parent), strings.Count(r.Stderr, child); r.Code != 0 || n != 2 || m != 1 {
		t.Errorf("--openspin: exit %d, the parent's warning %d times and the child's %d; want 2 and 1\n%s", r.Code, n, m, output(r))
	}
	if want := "top.spin\nkid.spin\n"; r.Stdout != want {
		t.Errorf("--openspin -f: stdout %q, want %q", r.Stdout, want)
	}
}

// A source named by a path of any length compiles, and its documentation's
// title, the path up to ".spin", is printed whole: OpenSpin copies the name
// into buffers of 256 bytes, which a longer path overruns (ledger entry 37).
// The paths are over 256 characters and about 600; each compiles to the
// image of the same source named by a short path, quietly and with -v -d.
func TestOpenSpinLongPath(t *testing.T) {
	const src = "PUB main\n'' Returns one.\n  return 1\n"
	short := testkit.Dir(t, testkit.Files{"top.spin": src})
	if r := testkit.Run(short, "--openspin", "-q", "top.spin"); r.Code != 0 {
		t.Fatalf("short path: exit %d\n%s", r.Code, output(r))
	}
	want := readFile(t, short, "top.binary")
	for _, folders := range []int{3, 6} {
		var parts []string
		for i := range folders {
			parts = append(parts, strings.Repeat(string(rune('a'+i)), 99))
		}
		rel := strings.Join(append(parts, "top.spin"), "/")
		t.Run(strconv.Itoa(len(rel))+" characters", func(t *testing.T) {
			if len(rel) <= 256 {
				t.Fatalf("a path of %d characters is not over 256", len(rel))
			}
			dir := testkit.Dir(t, testkit.Files{rel: src})
			if r := testkit.Run(dir, "--openspin", "-q", rel); r.Code != 0 || r.Stdout != "" {
				t.Fatalf("-q: exit %d\n%s", r.Code, output(r))
			}
			if got := readFile(t, dir, filepath.FromSlash(strings.TrimSuffix(rel, ".spin")+".binary")); !bytes.Equal(got, want) {
				t.Errorf("-q: the image differs from the short path's")
			}
			r := testkit.Run(dir, "--openspin", "-v", "-d", rel)
			if title := "Object \"" + strings.TrimSuffix(rel, ".spin") + "\" Interface:\n"; r.Code != 0 || !strings.Contains(r.Stdout, title) {
				t.Errorf("-v -d: exit %d, no title of the whole path\n%s", r.Code, output(r))
			}
		})
	}
}

// TestOpenSpin checks a run under --openspin: OpenSpin's command line, its
// banner under the program's own name, its usage text and exit codes, then the P1
// compile.
func TestOpenSpin(t *testing.T) {
	const (
		title   = "Propeller Spin/PASM Compiler 'pnuts' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc.\n"
		banner  = title + "Version 1.2.3 Compiled on unknown\n"
		usageAt = "usage: pnuts --openspin\n"
	)
	files := testkit.Files{"top.spin": spinSource, "t.spin": spinSource, "t.spin2": spin2Source, "top.txt": ""}
	for _, tc := range []struct {
		name           string
		args           []string
		code           int
		stdout         string
		stderrStarting string
	}{
		{"a compile", []string{"top.spin"}, 0, banner + "Compiling...\ntop.spin\nDone.\nProgram size is 28 bytes\n", ""},
		{"a quiet compile", []string{"-q", "top.spin"}, 0, "", ""},
		{"an eeprom image", []string{"-e", "-M", "65536", "top.spin"}, 0,
			banner + "Compiling...\ntop.spin\nDone.\nProgram size is 65536 bytes\n", ""},
		{"-t implies quiet, writes no image, and exits 0", []string{"-t", "top.spin"}, 0, "top.spin\n", ""},
		{"-f lists the files read, each once", []string{"-f", "top.spin"}, 0, "top.spin\n", ""},
		{"-s exits 0", []string{"-s", "top.spin"}, 0, "PUB, main, 0, 0\n", ""},
		{"-t of a program that fails exits 1", []string{"-t", "-M", "16", "top.spin"}, 1,
			"top.spin\ntop.spin : error : Object exceeds runtime memory limit by 19 longs.\n", ""},
		{"-u -t prints the tree", []string{"-u", "-t", "top.spin"}, 0, "top.spin\n", ""},
		{"an extension-less name is its .spin file", []string{"-q", "t"}, 0, "", ""},
		{"-p1 is taken out first", []string{"-p", "-p1", "-q", "top.spin"}, 0, "", ""},
		{"-h is the usage text", []string{"-h"}, 1, banner, usageAt},
		{"-p still disables the preprocessor", []string{"-p", "-DX", "top.spin"}, 1, banner, usageAt},
		{"a unified option is not OpenSpin's", []string{"-l", "top.spin"}, 1, banner, usageAt},
		{"the extension error", []string{"top.txt"}, 1,
			"ERROR: spinfile must have .spin extension. You passed in: top.txt\n" + banner, usageAt},
		{"-o takes -D as the output's name", []string{"top.spin", "-o", "-D"}, 0,
			banner + "Compiling...\ntop.spin\nDone.\nProgram size is 28 bytes\n", ""},
		{"an output that cannot be written", []string{"-q", "-o", "nonexistent_dir/x.binary", "top.spin"}, 1,
			"top.spin : error : Unable to write output file nonexistent_dir/x.binary\n", ""},
		{"an output that cannot be written, loud", []string{"-o", "nonexistent_dir/x.binary", "top.spin"}, 1,
			banner + "Compiling...\ntop.spin\nDone.\nProgram size is 28 bytes\n" +
				"top.spin : error : Unable to write output file nonexistent_dir/x.binary\n", ""},
		{"the cache options", []string{"-q", "--cache", "--cache-dir", "c", "top.spin"}, 0, "", ""},
		{"-u with nothing to remove", []string{"-u", "top.spin"}, 0,
			banner + "Compiling...\ntop.spin\nDone.\nNothing removed.\nProgram size is 28 bytes\n", ""},
		{"-u quiet", []string{"-q", "-u", "top.spin"}, 0, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.Dir(t, files)
			args := append([]string{"--openspin"}, tc.args...)
			r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run(args...)
			if r.Code != tc.code || r.Stdout != tc.stdout || !strings.HasPrefix(r.Stderr, tc.stderrStarting) {
				t.Errorf("Run(%q): exit %d\nstdout %q\nstderr %q\nwant exit %d\nstdout %q\nstderr starting %q",
					args, r.Code, r.Stdout, r.Stderr, tc.code, tc.stdout, tc.stderrStarting)
			}
		})
	}
}
