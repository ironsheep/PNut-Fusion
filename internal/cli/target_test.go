package cli_test

import (
	"os"
	"path/filepath"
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

// p1Stub is what a P1 compile under the unified switches writes on stderr in
// a build with no P1 compiler.
const p1Stub = "pnut-fusion: ERROR- P1 (Spin/PASM) compilation is not in this build yet\r\n"

// echo is the banner and the command line a run without -q prints first.
func echo(args string) string { return bannerOut + "pnut-fusion: * pnut-fusion " + args + "\r\n" }

// TestTargetChoice checks which chip a command line compiles for and which
// file it compiles: the target words, then the extension, then the files a
// name with no extension can be, then P2.
func TestTargetChoice(t *testing.T) {
	p2Compiled := func(bin string) outcome {
		return outcome{code: 0, stdout: "pnut-fusion: Wrote " + bin + " (", prefix: true}
	}
	p1Reached := func(args string) outcome { return outcome{code: 1, stdout: echo(args), stderr: p1Stub} }
	both := testkit.Files{"t.spin": spinSource, "t.spin2": spin2Source}
	for _, tc := range []struct {
		name  string
		files testkit.Files
		args  []string
		want  outcome
		wrote string // a file the run must leave, "" for none
	}{
		{name: "a .spin file is P1", files: testkit.Files{"top.spin": spinSource},
			args: []string{"top.spin"}, want: p1Reached("top.spin")},
		{name: "a .SPIN file is P1", files: testkit.Files{"TOP.SPIN": spinSource},
			args: []string{"TOP.SPIN"}, want: p1Reached("TOP.SPIN")},
		{name: "a .spin2 file is P2", files: testkit.Files{"t.spin2": spin2Source},
			args: []string{"-q", "t.spin2"}, want: p2Compiled("t.bin"), wrote: "t.bin"},
		{name: "a name with only its .spin2 file is P2", files: testkit.Files{"t.spin2": spin2Source},
			args: []string{"-q", "t"}, want: p2Compiled("t.bin"), wrote: "t.bin"},
		{name: "a name with only its .spin file is P1", files: testkit.Files{"u.spin": spinSource},
			args: []string{"u"}, want: p1Reached("u")},
		{name: "a name with both files is refused", files: both, args: []string{"t"},
			want: rejected("[t] could be [t.spin] or [t.spin2]; give -p1 to compile [t.spin] or -p2 to compile [t.spin2]", "")},
		{name: "-p1 picks the .spin file", files: both, args: []string{"-p1", "t"}, want: p1Reached("-p1 t")},
		{name: "-p2 picks the .spin2 file", files: both, args: []string{"-q", "t", "-p2"},
			want: p2Compiled("t.bin"), wrote: "t.bin"},
		{name: "-p2 compiles a .spin file as Spin2", files: testkit.Files{"x.spin": spin2Source},
			args: []string{"-p2", "-q", "x.spin"}, want: p2Compiled("x.bin"), wrote: "x.bin"},
		{name: "-p1 is never a define's value", files: testkit.Files{"t.spin2": spin2Source},
			args: []string{"-D", "X", "-p1", "t.spin2"}, want: p1Reached("-D X -p1 t.spin2")},
		{name: "a P1 file taken as a define's value is still the source", files: testkit.Files{"top.spin": spinSource},
			args: []string{"-D", "X", "top.spin"}, want: p1Reached("-D X top.spin")},
		{name: "-p1 -p2 is an error", files: both, args: []string{"-p1", "-p2", "t"},
			want: rejected("option '-p1' cannot be used with option '-p2'", "")},
		{name: "--openspin -p2 is an error", files: both, args: []string{"--openspin", "t", "-p2"},
			want: rejected("option '--openspin' cannot be used with option '-p2'", "")},
		{name: "an unknown extension is P2, as before", files: testkit.Files{"top.txt": spinSource},
			args: []string{"top.txt"}, want: outcome{code: 1, stdout: echo("top.txt") + "pnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- File [top.txt] does not exist or is not a .spin2 file!\r\n"}},
		{name: "a missing P1 file", files: testkit.Files{}, args: []string{"-p1", "gone"},
			want: outcome{code: 1, stdout: echo("-p1 gone") + "pnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- File [gone] does not exist or is not a .spin file!\r\n"}},
		{name: "a P1 output that is the source is refused", files: testkit.Files{"top.spin": spinSource},
			args: []string{"-o", "top.spin", "top.spin"}, want: outcome{code: 1,
				stdout: echo("-o top.spin top.spin") + "pnut-fusion: Aborted!\r\n",
				stderr: "pnut-fusion: ERROR- Output file [top.spin] would overwrite the source\r\n"}},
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
		{[]string{"-u", "ok.spin2"}, "option '-u, --unused' is for P1 only: on P2 it arrives with dead-code removal"},
		{[]string{"-M", "16777217", "top.spin"}, "option '-M, --eeprom-size <bytes>' argument '16777217' is invalid. Allowed sizes are 0 to 16777216 bytes."},
		{[]string{"-M", "0x100", "top.spin"}, "option '-M, --eeprom-size <bytes>' argument '0x100' is invalid. Allowed sizes are 0 to 16777216 bytes."},
	} {
		dir := testkit.Dir(t, files)
		r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run(tc.args...)
		if want := "pnut-fusion: error: " + tc.msg + "\n"; r.Code != 1 || r.Stderr != want || r.Stdout != usageHint {
			t.Errorf("Run(%q): exit %d, stdout %q, stderr %q; want exit 1 and %q", tc.args, r.Code, r.Stdout, r.Stderr, want)
		}
	}
}

// TestP1TakesTheSharedOptions checks that the options both chips take reach
// a P1 compile: -a, -F with -M, -l, -m, -t, --no-preprocess and the cache
// options are accepted, and -D NAME=value is refused as on P2.
func TestP1TakesTheSharedOptions(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": spinSource})
	args := []string{"-q", "-a", "-F", "-M", "65536", "-l", "-m", "-t", "--no-preprocess", "-u", "--dat-only", "-C", "-I", ".", "-D", "X", "--", "top.spin"}
	if r := (testkit.Invocation{Dir: dir}).Run(args...); r.Code != 1 || r.Stdout != "" || r.Stderr != p1Stub {
		t.Errorf("Run(%q): exit %d, stdout %q, stderr %q; want the P1 compile reached", args, r.Code, r.Stdout, r.Stderr)
	}
	r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run("-D", "FOO=1", "--", "top.spin")
	want := outcome{code: 1, stdout: echo("-D FOO=1 -- top.spin") + "pnut-fusion: Aborted!\r\n",
		stderr: "pnut-fusion: ERROR- -D FOO=1 is not supported; -D takes a presence-only symbol name (use -D FOO)\r\n"}
	if r.Code != want.code || r.Stdout != want.stdout || r.Stderr != want.stderr {
		t.Errorf("-D FOO=1 on P1: exit %d\nstdout %q\nstderr %q\nwant %+v", r.Code, r.Stdout, r.Stderr, want)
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

// TestOpenSpin checks a run under --openspin: OpenSpin's command line, its
// banner under pnut-fusion's name, its usage text and exit codes, then the P1
// compile.
func TestOpenSpin(t *testing.T) {
	const (
		title   = "Propeller Spin/PASM Compiler 'pnut-fusion' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc.\n"
		banner  = title + "Version 1.2.3 Compiled on unknown\n"
		stub    = "pnut-fusion: ERROR- P1 (Spin/PASM) compilation is not in this build yet\n"
		usageAt = "usage: pnut-fusion --openspin\n"
	)
	files := testkit.Files{"top.spin": spinSource, "t.spin": spinSource, "t.spin2": spin2Source, "top.txt": ""}
	for _, tc := range []struct {
		name           string
		args           []string
		code           int
		stdout         string
		stderrStarting string
	}{
		{"a compile", []string{"top.spin"}, 1, banner + "Compiling...\ntop.spin\n", stub},
		{"a quiet compile", []string{"-q", "top.spin"}, 1, "", stub},
		{"-t implies quiet", []string{"-t", "top.spin"}, 1, "", stub},
		{"an extension-less name is its .spin file", []string{"-q", "t"}, 1, "", stub},
		{"-p1 is taken out first", []string{"-p", "-p1", "-q", "top.spin"}, 1, "", stub},
		{"-h is the usage text", []string{"-h"}, 1, banner, usageAt},
		{"-p still disables the preprocessor", []string{"-p", "-DX", "top.spin"}, 1, banner, usageAt},
		{"a unified option is not OpenSpin's", []string{"-l", "top.spin"}, 1, banner, usageAt},
		{"the extension error", []string{"top.txt"}, 1,
			"ERROR: spinfile must have .spin extension. You passed in: top.txt\n" + banner, usageAt},
		{"a -D with no value found after the banner", []string{"top.spin", "-o", "-D"}, 1,
			banner + "Compiling...\ntop.spin\n" + banner, usageAt},
		{"the cache options", []string{"-q", "--cache", "--cache-dir", "c", "top.spin"}, 1, "", stub},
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
