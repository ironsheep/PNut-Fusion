package cli_test

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases pin the file and the line a driver-level error is reported at:
// an error found between the compiles of the objects, after them, or while
// loading an object, rather than while a line of the source is read. The
// compiler reports it at the last position its source reader reached, which
// stays where it was when the reader moves from one file to the next. After a
// file has been compiled that is its end: the line after its last, or line 1
// for an empty file, and for a file whose last lines come from an include,
// the include.
//
// Each want is the full stderr of the compile as the reference pnut-ts 1.55.13
// prints it, line ending and (mNNN) code included. A compile that the
// reference rejects with a golden is staged from testdata/p2/EXCEPT-tests,
// and the others are quoted from runs of the reference on the files written
// here. All are compiled with -q and with relative names, so each line begins
// with the file as typed.

// attributionCase is one compile and the stderr it ends with.
type attributionCase struct {
	name  string
	files testkit.Files
	args  []string // before the source name
	src   string
	want  string // without the CRLF
}

func runAttribution(t *testing.T, dir string, c attributionCase) {
	t.Helper()
	testkit.Write(t, dir, c.files)
	r := testkit.Run(dir, append(append([]string{"-q"}, c.args...), c.src)...)
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1\n%s", r.Code, output(r))
	}
	if want := c.want + "\r\n"; r.Stderr != want {
		t.Errorf("stderr\n got: %q\nwant: %q", r.Stderr, want)
	}
}

// TestAttributionGoldenCases covers the errors the corpus holds goldens for.
func TestAttributionGoldenCases(t *testing.T) {
	dir := testkit.StageCorpus(t, "p2/EXCEPT-tests")
	for _, c := range []attributionCase{
		// The end of the object nested 15 deep.
		{name: "object nesting over 16", src: "gen_err_b_object_nesting.spin2",
			want: "gen_err_b_object_nesting.spin2:6:error:Object nesting exceeds 16 levels - illegal circular reference may exist"},
		// The end of the PASM file, after its first compile.
		{name: "PASM file used as an object", src: "gen_err_b_pasm_object.spin2",
			want: "gen_err_b_pasm_object__c.spin2:4:error:gen_err_b_pasm_object__c.spin2 is a PASM file and cannot be used as a Spin2 object"},
		// The end of the object whose second compile just ended.
		{name: "object data over the limit", src: "gen_err_f_obj_data_m691.spin2",
			want: "gen_err_f_obj_data_m691__c25.spin2:6:error:OBJ data exceeds 24576k limit (m691)"},
		// The end of the object just compiled.
		{name: "child objects over the limit", src: "gen_err_f_child_object_m490.spin2",
			want: "gen_err_f_child_object_m490__c25.spin2:6:error:Child Object exceeds 24576KB (m490)"},
		// The element being compiled when the write overflowed.
		{name: "image over the limit", src: "gen_err_f_image_m491.spin2",
			want: "gen_err_f_image_m491.spin2:31:error:Program exceeds 24576KB (m491)"},
		// The end of the top object, after the whole tree compiled.
		{name: "hub RAM exceeded", src: "gen_err_f_hub_ram.spin2",
			want: "gen_err_f_hub_ram.spin2:6:error:Program requirement exceeds 512KB hub RAM by 7320 bytes"},
	} {
		t.Run(c.name, func(t *testing.T) { runAttribution(t, dir, c) })
	}
}

// TestAttributionEndOfTop covers the errors found once the tree is compiled,
// which are reported at the end of the top object's file.
func TestAttributionEndOfTop(t *testing.T) {
	for _, c := range []attributionCase{
		{name: "DEBUG without a fast enough clock", args: []string{"-d"}, src: "r.spin2",
			files: testkit.Files{"r.spin2": "CON _clkfreq = 5_000_000\nPUB main()\n  debug(\"x\")\n"},
			want:  "r.spin2:4:error:DEBUG requires at least 10 MHz of crystal/external clocking"},
		{name: "DEBUG_COGS not an integer", args: []string{"-d"}, src: "r.spin2",
			files: testkit.Files{"r.spin2": "CON _clkfreq = 200_000_000\n  DEBUG_COGS = 1.5\nPUB main()\n  debug(\"x\")\n"},
			want:  "r.spin2:5:error:DEBUG_COGS can only be defined as an integer constant"},
		{name: "DEBUG_DELAY not an integer", args: []string{"-d"}, src: "r.spin2",
			files: testkit.Files{"r.spin2": "CON _clkfreq = 200_000_000\n  DEBUG_DELAY = 1.5\nPUB main()\n  debug(\"x\")\n"},
			want:  "r.spin2:5:error:DEBUG_DELAY can only be defined as an integer constant"},
		{name: "_AUTOCLK not an integer", src: "r.spin2",
			files: testkit.Files{"r.spin2": "CON\n  _clkfreq = 200_000_000\n  _AUTOCLK = 1.5\nDAT\n  org\n  nop\n"},
			want:  "r.spin2:7:error:_AUTOCLK can only be defined as an integer constant"},
		// The output cannot be written (the folder of -o does not exist): the
		// error is Node's text for it.
		{name: "output not writable", args: []string{"-o", "nodir/w"}, src: "r.spin2",
			files: testkit.Files{"r.spin2": "PUB main()\n  repeat\n"},
			want:  "r.spin2:3:error:ENOENT: no such file or directory, open 'nodir/w'"},
		{name: "output not writable, source without a final newline", args: []string{"-o", "nodir/w"}, src: "r.spin2",
			files: testkit.Files{"r.spin2": "PUB main()\n  repeat"},
			want:  "r.spin2:2:error:ENOENT: no such file or directory, open 'nodir/w'"},
		// The file ends in an include: the end is the include's.
		{name: "output not writable, source ending in an include", args: []string{"-o", "nodir/w"}, src: "r.spin2",
			files: testkit.Files{"r.spin2": "PUB main()\n  repeat\n#include \"i.spin2\"", "i.spin2": "\n\n\n  \n"},
			want:  "i.spin2:5:error:ENOENT: no such file or directory, open 'nodir/w'"},
		{name: "output not writable, program with a child", args: []string{"-o", "nodir/w"}, src: "r.spin2",
			files: testkit.Files{"r.spin2": "OBJ\n  c : \"k\"\nPUB main()\n  c.go()\n", "k.spin2": "PUB go()\n  repeat\n\n\n"},
			want:  "r.spin2:5:error:ENOENT: no such file or directory, open 'nodir/w'"},
	} {
		t.Run(c.name, func(t *testing.T) { runAttribution(t, t.TempDir(), c) })
	}
}

// TestAttributionChildElementizerError requires an error the lexer finds in a
// child object to name that child's file and the line in it, whichever object
// was compiled before, and whether the child ends in a newline or in an
// include.
func TestAttributionChildElementizerError(t *testing.T) {
	for _, c := range []attributionCase{
		{name: "grandchild", src: "top.spin2",
			files: testkit.Files{
				"g.spin2":   "PUB go()\n\n\n  x := \"\"\n",
				"c.spin2":   "OBJ\n  g : \"g\"\nPUB go()\n  g.go()\n",
				"top.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  c.go()\n",
			},
			want: "g.spin2:4:error:Empty string (m021)"},
		{name: "second child after a child that compiled", src: "t2.spin2",
			files: testkit.Files{
				"c1.spin2": "PUB go()\n",
				"c2.spin2": "PUB go()\n\n\n  x := \"\"\n",
				"t2.spin2": "OBJ\n  a : \"c1\"\n  b : \"c2\"\nPUB main()\n  a.go()\n",
			},
			want: "c2.spin2:4:error:Empty string (m021)"},
		{name: "child ending without a newline", src: "top.spin2",
			files: testkit.Files{
				"c.spin2":   "PUB go()\n  x := \"\"",
				"top.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  c.go()",
			},
			want: "c.spin2:2:error:Empty string (m021)"},
		{name: "error in a file the child includes", src: "top.spin2",
			files: testkit.Files{
				"c.spin2":   "PUB go()\n  repeat\n#include \"i.spin2\"\n",
				"i.spin2":   "\n  x := \"\"\n",
				"top.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  c.go()\n",
			},
			want: "i.spin2:2:error:Empty string (m021)"},
	} {
		t.Run(c.name, func(t *testing.T) { runAttribution(t, t.TempDir(), c) })
	}
}

// TestAttributionErrorInIncludedFile requires an error on a line that came
// from an #include to name the included file and the line in it.
func TestAttributionErrorInIncludedFile(t *testing.T) {
	runAttribution(t, t.TempDir(), attributionCase{src: "h.spin2",
		files: testkit.Files{
			"inc3.spin2": "PUB helper()\n\n\n  junk junk\n",
			"h.spin2":    "PUB main()\n#include \"inc3.spin2\"\n",
		},
		want: "inc3.spin2:4:error:Expected an instruction or variable"})
}

// TestAttributionObjectLoading covers the errors found while an object file
// is being found and read: the declaring file, at the line of the OBJ string
// or of the FILE statement, and the file with no code, at its end.
func TestAttributionObjectLoading(t *testing.T) {
	for _, c := range []attributionCase{
		{name: "object not found in the top", src: "r.spin2",
			files: testkit.Files{"r.spin2": "PUB x()\n  return\n\nOBJ\n  nope : \"nothere\"\n"},
			want:  "r.spin2:5:error:Cannot find nothere.spin2"},
		{name: "object not found in a child", src: "r.spin2",
			files: testkit.Files{
				"r.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  repeat\n",
				"c.spin2": "PUB go()\n\n\nOBJ\n  nope : \"nothere\"\n",
			},
			want: "c.spin2:5:error:Cannot find nothere.spin2"},
		{name: "object not found, source without a final newline", src: "r.spin2",
			files: testkit.Files{"r.spin2": "OBJ\n  nope : \"nothere\"\nPUB main()\n  repeat"},
			want:  "r.spin2:2:error:Cannot find nothere.spin2"},
		{name: "empty object file", src: "r.spin2",
			files: testkit.Files{"r.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  repeat\n", "c.spin2": ""},
			want:  "c.spin2:1:error:No PUB method or DAT block found"},
		{name: "object file with no code", src: "r.spin2",
			files: testkit.Files{"r.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  repeat\n", "c.spin2": "CON\n  K = 1\n"},
			want:  "c.spin2:3:error:No PUB method or DAT block found"},
		{name: "data file not found in the top", src: "r.spin2",
			files: testkit.Files{"r.spin2": "PUB main()\n  repeat\nDAT\n  x byte 0\n  d FILE \"missing.dat\"\n"},
			want:  "r.spin2:5:error:DAT file not found [missing.dat] (preload)"},
		{name: "data file not found in a child", src: "r.spin2",
			files: testkit.Files{
				"r.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  c.go()\n",
				"c.spin2": "PUB go()\n  repeat\n\nDAT\n  x byte 0\n  d FILE \"missing.dat\"\n",
			},
			want: "c.spin2:6:error:DAT file not found [missing.dat] (preload)"},
		{name: "data file not found, source without a final newline", src: "r.spin2",
			files: testkit.Files{"r.spin2": "PUB main()\n  repeat\nDAT\n  x byte 0\n  d FILE \"missing.dat\""},
			want:  "r.spin2:5:error:DAT file not found [missing.dat] (preload)"},
	} {
		t.Run(c.name, func(t *testing.T) { runAttribution(t, t.TempDir(), c) })
	}
}
