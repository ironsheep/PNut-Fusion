package cli

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// everyOutput asks for all five outputs, as -l -m -O -F does.
var everyOutput = cmdline.Options{List: true, Map: true, Obj: true, FlashFile: true}

// TestOutputNames checks the names derived from a source name, including a
// source in capitals and a folder whose name carries a source extension. A
// derivation that replaced the first ".spin2" in the path, case-sensitively,
// would name the binary of OK2.SPIN2 OK2.SPIN2 and that of
// x.spin2dir/ok.spin2 x.bindir/ok.spin2.
func TestOutputNames(t *testing.T) {
	for _, tc := range []struct {
		name   string
		paths  jsstr.Flavor
		source string
		opts   cmdline.Options
		want   outputFiles
	}{
		{"lower case", jsstr.Posix, "ok.spin2", everyOutput,
			outputFiles{"ok.lst", "ok.map", "ok.flash", "ok.obj", "ok.bin", ""}},
		{"upper-case extension", jsstr.Posix, "OK2.SPIN2", everyOutput,
			outputFiles{"OK2.lst", "OK2.map", "OK2.flash", "OK2.obj", "OK2.bin", ""}},
		{"mixed-case extension", jsstr.Posix, "Mixed.Spin2", cmdline.Options{},
			outputFiles{"Mixed.lst", "Mixed.map", "Mixed.flash", "Mixed.obj", "Mixed.bin", ""}},
		{"a failing upper-case source's names", jsstr.Posix, "Bad.SPIN2", cmdline.Options{List: true},
			outputFiles{"Bad.lst", "Bad.map", "Bad.flash", "Bad.obj", "Bad.bin", ""}},
		{"a folder named like a source", jsstr.Posix, "x.spin2dir/ok.spin2", cmdline.Options{List: true},
			outputFiles{"x.spin2dir/ok.lst", "x.spin2dir/ok.map", "x.spin2dir/ok.flash", "x.spin2dir/ok.obj", "x.spin2dir/ok.bin", ""}},
		{"a folder named like a listing", jsstr.Posix, "y.lstdir/ok.spin2", cmdline.Options{List: true},
			outputFiles{"y.lstdir/ok.lst", "y.lstdir/ok.map", "y.lstdir/ok.flash", "y.lstdir/ok.obj", "y.lstdir/ok.bin", ""}},
		{"the name as typed", jsstr.Posix, "./sub/../ok.spin2", cmdline.Options{},
			outputFiles{"./sub/../ok.lst", "./sub/../ok.map", "./sub/../ok.flash", "./sub/../ok.obj", "./sub/../ok.bin", ""}},
		{"-a", jsstr.Posix, "app.spin2", cmdline.Options{AltBin: true},
			outputFiles{"app.lst", "app.map", "app.flash", "app.obj", "app.binary", ""}},
		{"-o relative, beside the source", jsstr.Posix, "sub/app.spin2", cmdline.Options{Output: "custom.bin", AltBin: true},
			outputFiles{"sub/app.lst", "sub/app.map", "sub/app.flash", "sub/app.obj", "sub/custom.bin", ""}},
		{"-o normalised", jsstr.Posix, "ok.spin2", cmdline.Options{Output: "./x/../y.bin"},
			outputFiles{"ok.lst", "ok.map", "ok.flash", "ok.obj", "y.bin", ""}},
		{"-o absolute: every output in its folder", jsstr.Posix, "sub/ok.spin2", cmdline.Options{Output: "/abs/out.bin"},
			outputFiles{"/abs/ok.lst", "/abs/ok.map", "/abs/ok.flash", "/abs/ok.obj", "/abs/out.bin", ""}},
		{"-o relative folder, from the source's folder", jsstr.Posix, "src/ok.spin2", cmdline.Options{Output: "../out/x.bin"},
			outputFiles{"out/ok.lst", "out/ok.map", "out/ok.flash", "out/ok.obj", "out/x.bin", ""}},
		{"-o naming the source's own folder keeps the names as typed", jsstr.Posix, "./sub/../ok.spin2", cmdline.Options{Output: "./y.bin"},
			outputFiles{"./sub/../ok.lst", "./sub/../ok.map", "./sub/../ok.flash", "./sub/../ok.obj", "y.bin", ""}},
		{"--doc goes where -o sends the rest", jsstr.Posix, "sub/Ok.SPIN2", cmdline.Options{Doc: true, Output: "/abs/out.bin"},
			outputFiles{"/abs/Ok.lst", "/abs/Ok.map", "/abs/Ok.flash", "/abs/Ok.obj", "/abs/out.bin", "/abs/Ok.txt"}},
		{"Windows: drive path, upper case", jsstr.Win32, `C:\a\b.SPIN2`, everyOutput,
			outputFiles{`C:\a\b.lst`, `C:\a\b.map`, `C:\a\b.flash`, `C:\a\b.obj`, `C:\a\b.bin`, ""}},
		{"Windows: UNC path, -o relative", jsstr.Win32, `\\srv\share\x.spin2`, cmdline.Options{Output: "y.bin"},
			outputFiles{`\\srv\share\x.lst`, `\\srv\share\x.map`, `\\srv\share\x.flash`, `\\srv\share\x.obj`, `\\srv\share\y.bin`, ""}},
		{"Windows: -o absolute", jsstr.Win32, `src\x.spin2`, cmdline.Options{Output: `D:\out\x.bin`},
			outputFiles{`D:\out\x.lst`, `D:\out\x.map`, `D:\out\x.flash`, `D:\out\x.obj`, `D:\out\x.bin`, ""}},
		{"Windows: a folder named like a source", jsstr.Win32, `x.spin2dir\ok.SPIN2`, cmdline.Options{},
			outputFiles{`x.spin2dir\ok.lst`, `x.spin2dir\ok.map`, `x.spin2dir\ok.flash`, `x.spin2dir\ok.obj`, `x.spin2dir\ok.bin`, ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := nameOutputs(tc.paths, tc.source, &tc.opts, cmdline.P2)
			if got != tc.want {
				t.Errorf("nameOutputs(%q) =\n %+v\nwant\n %+v", tc.source, got, tc.want)
			}
			if slices.Contains(got.removalOrder(), tc.source) {
				t.Errorf("an output of %q is the source itself: %+v", tc.source, got)
			}
		})
	}
}

// TestP1OutputNames checks the names of a P1 build: the image is .binary
// whether or not -a is given, or .dat with --dat-only, and -F's image is the
// EEPROM image, .eeprom. -o names the image as it does on P2.
func TestP1OutputNames(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		opts   cmdline.Options
		want   outputFiles
	}{
		{"plain", "top.spin", cmdline.Options{}, outputFiles{"top.lst", "top.map", "top.eeprom", "top.obj", "top.binary", ""}},
		{"-a changes nothing", "top.spin", cmdline.Options{AltBin: true}, outputFiles{"top.lst", "top.map", "top.eeprom", "top.obj", "top.binary", ""}},
		{"--dat-only", "sub/Top.SPIN", cmdline.Options{DatOnly: true}, outputFiles{"sub/Top.lst", "sub/Top.map", "sub/Top.eeprom", "sub/Top.obj", "sub/Top.dat", ""}},
		{"-o relative, beside the source", "sub/top.spin", cmdline.Options{Output: "out.bin"}, outputFiles{"sub/top.lst", "sub/top.map", "sub/top.eeprom", "sub/top.obj", "sub/out.bin", ""}},
		{"-o in another folder takes every output there", "sub/top.spin", cmdline.Options{Output: "img/out.binary"}, outputFiles{"sub/img/top.lst", "sub/img/top.map", "sub/img/top.eeprom", "sub/img/top.obj", "sub/img/out.binary", ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := nameOutputs(jsstr.Posix, tc.source, &tc.opts, cmdline.P1); got != tc.want {
				t.Errorf("nameOutputs(%q) =\n %+v\nwant\n %+v", tc.source, got, tc.want)
			}
		})
	}
}

// TestOutputOverwritingSourceIsFound checks the refusal logic: an output
// that is the source file, however it is spelled, is found. pnut-ts
// Earlier PNut-TS releases, run as "pnut-ts -q -o ok.spin2", took -o's value
// as the source and wrote the binary over it. PNut-TS 1.55.13 reports a
// missing file name instead, so here -o's value is never the source, and
// -o naming the source explicitly is refused.
func TestOutputOverwritingSourceIsFound(t *testing.T) {
	resolve := func(name string) string {
		if path.IsAbs(name) {
			return path.Clean(name)
		}
		return path.Join("/work", name)
	}
	for _, tc := range []struct {
		source, output string
		clash          string // "" when nothing clashes
	}{
		{"ok.spin2", "ok.spin2", "ok.spin2"},
		{"ok.spin2", "./ok.spin2", "ok.spin2"},
		{"sub/ok.spin2", "ok.spin2", "sub/ok.spin2"},
		{"sub/ok.spin2", "/work/sub/ok.spin2", "/work/sub/ok.spin2"},
		{"ok.spin2", "ok.bin", ""},
		{"OK2.SPIN2", "", ""},
	} {
		names := nameOutputs(jsstr.Posix, tc.source, &cmdline.Options{Output: tc.output}, cmdline.P2)
		clash, found := names.overwrites(tc.source, resolve)
		if found != (tc.clash != "") || clash != tc.clash {
			t.Errorf("source %q, -o %q: overwrites = %q, %v; want %q", tc.source, tc.output, clash, found, tc.clash)
		}
	}
}

// TestOutputsWrittenInOrder checks the order a build writes its outputs
// and the line that announces each. Measured on pnut-ts 1.55.13 with
// "pnut-ts -l -m -O -F ok.spin2" then "ls --full-time --time-style=+%s.%N":
// ok.obj and ok.lst .343372003, ok.map .344372003, ok.bin .345372003,
// ok.flash .349372003; its stdout announced them in the order
// "Wrote ok.obj (28 bytes)", "Wrote ok.lst", "Wrote ok.map",
// "Wrote ok.bin (6292 bytes)", "Wrote ok.flash (6436 bytes)".
func TestOutputsWrittenInOrder(t *testing.T) {
	dir := t.TempDir()
	var stdout bytes.Buffer
	s := newSession(nil, everyOutput, Env{Stdout: &stdout, Stderr: &stdout, WorkDir: dir},
		&reporter{stdout: &stdout, stderr: &stdout})
	names := nameOutputs(jsstr.Posix, "ok.spin2", &everyOutput, cmdline.P2)
	a := artifacts{
		object:  []byte("o"),
		listing: []byte("listing"),
		mapFile: []byte("map"),
		binary:  []byte("binary"),
		flash:   []byte("flash!"),
	}
	if err := s.writeOutputs(names, a); err != nil {
		t.Fatal(err)
	}
	want := "pnuts: Wrote ok.obj (1 bytes)\r\n" +
		"pnuts: Wrote ok.lst\r\n" +
		"pnuts: Wrote ok.map\r\n" +
		"pnuts: Wrote ok.bin (6 bytes)\r\n" +
		"pnuts: Wrote ok.flash (6 bytes)\r\n"
	if got := stdout.String(); got != want {
		t.Errorf("announced\n%q\nwant\n%q", got, want)
	}
	for name, data := range map[string][]byte{"ok.obj": a.object, "ok.lst": a.listing, "ok.map": a.mapFile, "ok.bin": a.binary, "ok.flash": a.flash} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(got, data) {
			t.Errorf("%s holds %q (%v), want %q", name, got, err, data)
		}
	}
}

// TestRemoveOutputsKeepsTheSource checks the failed-build cleanup: every
// output that exists goes, in the order listing, map, flash, object,
// binary, each announced in verbose output; the source and folders stay.
func TestRemoveOutputsKeepsTheSource(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"app.spin2", "app.lst", "app.flash", "app.bin"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "app.obj"), 0o755); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	opts := cmdline.Options{Output: "app.spin2"}
	s := newSession(nil, opts, Env{WorkDir: dir}, &reporter{stdout: &stdout, stderr: &stdout, verbose: true})
	s.source = "app.spin2"
	s.outputs = nameOutputs(jsstr.Posix, s.source, &opts, cmdline.P2)
	s.removeOutputs()

	want := "pnuts: Verbose- * Build failed, removing app.lst\r\n" +
		"pnuts: Verbose- * Build failed, removing app.flash\r\n"
	if got := stdout.String(); got != want {
		t.Errorf("announced\n%q\nwant\n%q", got, want)
	}
	for name, kept := range map[string]bool{"app.spin2": true, "app.obj": true, "app.lst": false, "app.flash": false} {
		_, err := os.Stat(filepath.Join(dir, name))
		if (err == nil) != kept {
			t.Errorf("%s exists %v, want %v", name, err == nil, kept)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "app.spin2")); string(got) != "app.spin2" {
		t.Errorf("the source now holds %q", got)
	}
}

// TestRemoveOutputsNeedsAResolvedSource checks that a run whose source
// never resolved removes nothing.
func TestRemoveOutputsNeedsAResolvedSource(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.bin"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	s := newSession(nil, cmdline.Options{}, Env{WorkDir: dir}, &reporter{stdout: &out, stderr: &out, verbose: true})
	s.removeOutputs()
	if _, err := os.Stat(filepath.Join(dir, "keep.bin")); err != nil || out.Len() != 0 {
		t.Errorf("keep.bin: %v; output %q", err, out.String())
	}
}

func TestWithExtension(t *testing.T) {
	for _, tc := range []struct {
		paths   jsstr.Flavor
		in, out string
	}{
		{jsstr.Posix, "a.spin2", "a.lst"},
		{jsstr.Posix, "a.SPIN2", "a.lst"},
		{jsstr.Posix, "a.b.spin2", "a.b.lst"},
		{jsstr.Posix, "x.spin2dir/a.spin2", "x.spin2dir/a.lst"},
		{jsstr.Posix, `x.spin2dir\a`, `x.lst`},
		{jsstr.Win32, `x.spin2dir\a`, `x.spin2dir\a.lst`},
		{jsstr.Win32, `C:.spin2`, `C:.spin2.lst`},
	} {
		if got := withExtension(tc.paths, tc.in, ".lst"); got != tc.out {
			t.Errorf("withExtension(%q) = %q, want %q", tc.in, got, tc.out)
		}
	}
	if !strings.HasSuffix(withExtension(jsstr.Posix, "app", ".lst"), "app.lst") {
		t.Error("a name with no extension does not gain one")
	}
}
