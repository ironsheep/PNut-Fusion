package program

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// An error PNut-Fusion reports at the mistake, where OpenSpin reports it
// somewhere else: its place, its text and the source it blames, and OpenSpin's
// own report, which Error keeps.
func TestWhere(t *testing.T) {
	for _, tc := range []struct {
		name     string
		files    map[string]string
		cfg      Config
		where    string
		item     string
		message  string
		openSpin string // the first line of OpenSpin's report
	}{
		{"a missing object", map[string]string{"top.spin": "PUB main\nOBJ\n  a : \"gone\"\n"}, Config{},
			"top.spin:3:7", `"gone"`, "Cannot find gone.spin", "gone.spin : error : Can not find/open file."},
		{"a missing object of an object", map[string]string{"top.spin": "OBJ\n  k : \"kid\"\nPUB main\n", "kid.spin": "PUB go\nOBJ\n\n  g : \"gone\"\n"}, Config{},
			"kid.spin:4:7", `"gone"`, "Cannot find gone.spin", "gone.spin : error : Can not find/open file."},
		{"a missing object named in an included file", map[string]string{"top.spin": "PUB main\n#include \"inc.spin\"\n", "inc.spin": "OBJ\n  g : \"gone\"\n"}, Config{},
			"inc.spin:2:7", `"gone"`, "Cannot find gone.spin", "gone.spin : error : Can not find/open file."},
		{"an empty object", map[string]string{"top.spin": "OBJ\n  k : \"kid\"\nPUB main\n", "kid.spin": ""}, Config{},
			"top.spin:2:7", `"kid"`, "Cannot compile kid.spin; the file is empty", "kid.spin : error : Can not find/open file."},
		{"an object in an encoding not read", map[string]string{"top.spin": "OBJ\n  k : \"kid\"\nPUB main\n", "kid.spin": "\xfe\xff\x00P"}, Config{NoPreprocess: true},
			"top.spin:2:7", `"kid"`, "Cannot read the text of kid.spin; save it as UTF-8", "Unrecognized text encoding format!"},
		{"a missing data file", map[string]string{"top.spin": "PUB main\nDAT\nx file \"a.bin\"\ny file \"no.bin\"\n", "a.bin": "a"}, Config{},
			"top.spin:4:8", `"no.bin"`, "Cannot find no.bin", "Cannot find/open dat file: no.bin "},
		{"an object that declares itself", map[string]string{"top.spin": "OBJ\n  k : \"kid\"\nPUB main\n", "kid.spin": "OBJ\n\n  t : \"kid\"\nPUB go\n"}, Config{},
			"kid.spin:3:7", `"kid"`, "Illegal circular reference", "kid.spin : error : Illegal Circular Reference"},
		{"a comment never closed", map[string]string{"top.spin": "PUB main\n  x := 1 { one\n  { two }\n"}, Config{},
			"top.spin:2:10", "{", `Expected "}"`, `top.spin(4:1) : error : Expected "}"`},
		{"a doc comment never closed", map[string]string{"top.spin": "PUB main\n\n{{ one }\n"}, Config{},
			"top.spin:3:1", "{{", `Expected "}}"`, `top.spin(4:1) : error : Expected "}}"`},
		{"a constant defined before and after", map[string]string{"top.spin": "CON\n  a = c\n  c = 7\nVAR\n  long v\nCON\n  a = 5\nPUB main\n"}, Config{},
			"top.spin:7:3", "a", "Symbol is already defined", "top.spin(2:3) : error : Symbol is already defined"},
		{"a constant read before it is defined", map[string]string{"top.spin": "CON\n  x = _clkmode\n  _clkmode = xtal1 + pll16x\nPUB main\n"}, Config{},
			"top.spin:3:3", "_clkmode", "_CLKFREQ or _XINFREQ must be specified", "top.spin(1:1) : error : _CLKFREQ or _XINFREQ must be specified"},
		{"_FREE larger than _STACK", map[string]string{"top.spin": "CON\n  _stack = 100\n  _free = 9000\nPUB main\n"}, Config{},
			"top.spin:3:3", "_free", "_STACK and _FREE must sum to under 8k", "top.spin(1:1) : error : _STACK and _FREE must sum to under 8k"},
		{"_FREE alone", map[string]string{"top.spin": "CON\n  x = 1\n  _free = 9000\nPUB main\n"}, Config{},
			"top.spin:3:3", "_free", "_STACK and _FREE must sum to under 8k", "top.spin(1:1) : error : _STACK and _FREE must sum to under 8k"},
		{"an object over the memory by one long", map[string]string{"top.spin": "VAR\n  long v[8170]\nPUB main\n"}, Config{},
			"top.spin:0:0", "", "Object exceeds runtime memory limit by 1 long", "top.spin : error : Object exceeds runtime memory limit by 1 longs."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := compileIn(writeFiles(t, tc.files), "top.spin", tc.cfg)
			e, ok := errors.AsType[*Error](err)
			if !ok {
				t.Fatalf("error %v (%T), want an *Error", err, err)
			}
			d := e.Where()
			file := d.File
			if file == "" {
				file = e.File
			}
			if got := file + ":" + strconv.Itoa(d.Line) + ":" + strconv.Itoa(d.Column); got != tc.where || d.Item != tc.item {
				t.Errorf("at %s blaming %q, want %s blaming %q", got, d.Item, tc.where, tc.item)
			}
			if got := e.Message(); got != tc.message {
				t.Errorf("message %q, want %q", got, tc.message)
			}
			if first, _, _ := strings.Cut(e.Error(), "\n"); first != tc.openSpin {
				t.Errorf("OpenSpin's report %q, want %q", first, tc.openSpin)
			}
		})
	}
}

// A constant defined twice is blamed at the second definition, whichever of the
// two the compiler knew the value of first.
func TestWhereAConstantIsDefinedAgain(t *testing.T) {
	for _, src := range []string{
		"CON\n  A = B\n  A = 2\n  B = 3\nPUB main\n",
		"CON\n  A = B\n  A = C\n  B = 3\n  C = 4\nPUB main\n",
	} {
		_, err := compileIn(writeFiles(t, map[string]string{"top.spin": src}), "top.spin", Config{})
		e, ok := errors.AsType[*Error](err)
		if !ok {
			t.Fatalf("%q: error %v, want an *Error", src, err)
		}
		if d := e.Where(); d.Line != 3 || d.Column != 3 || d.Item != "A" || e.Message() != "Symbol is already defined" {
			t.Errorf("%q: line %d column %d %q item %q, want the second A", src, d.Line, d.Column, e.Message(), d.Item)
		}
	}
}

// A line that ends where something is missing is blamed after its last element,
// whatever comment follows it, and never at the next line, though the first pass
// of a CON or a DAT block reads on into it.
func TestWhereALineEndsTooSoon(t *testing.T) {
	const noTerm = `Expected a constant, unary operator, or "("`
	for _, tc := range []struct {
		src          string
		line, column int
		message      string
		item         string // "" for the end of the line
	}{
		{"CON\n  A = 5 +\n  B = 1\nPUB main\n", 2, 10, noTerm, ""},
		{"CON\n  A = 5 +\nPUB main\n", 2, 10, noTerm, ""},
		{"CON\n  A = 5 +\n\n  B = 1\nPUB main\n", 2, 10, noTerm, ""},
		{"CON\n  A = 5 +  ' note\n  B = 1\nPUB main\n", 2, 10, noTerm, ""},
		{"CON\n  A = 5 + { a\n b } ' c\n  B = 1\nPUB main\n", 2, 10, noTerm, ""},
		{"CON\n\tA =\n  B = 1\nPUB main\n", 2, 12, noTerm, ""},
		{"CON\n  A = 5 + , B\nPUB main\n", 2, 11, noTerm, ","},
		{"CON\n  #5 *\n  B\nPUB main\n", 2, 7, noTerm, ""},
		{"CON\n  A = (5\n  B = 1\nPUB main\n", 2, 9, `Expected ")"`, ""},
		{"DAT\n  a long 5 +\n  b long 1\nPUB main\n", 2, 13, noTerm, ""},
		{"DAT\n  a long 5,\n  b long 1\nPUB main\n", 2, 12, noTerm, ""},
		{"DAT\n  mov 5,\n  nop\nPUB main\n", 2, 9, noTerm, ""},
		{"DAT\n  mov 5, #\n  nop\nPUB main\n", 2, 11, noTerm, ""},
		// A line that fails for itself, after one that ended too soon and was
		// not yet refused.
		{"DAT\n  a long 5 +\n\n  b long 1 1\nPUB main\n", 4, 12, `Expected "," or end of line`, "1"},
		{"VAR\n  long a[5\n  long b\nPUB main\n", 2, 11, `Expected "]"`, ""},
		{"PUB main | x\n  x := 5 +\n  x := 2\n", 2, 11, "Expected an expression term", ""},
		{"OBJ\n  a :\n  b : \"x\"\nPUB main\n", 2, 6, `Invalid filename; use "FilenameInQuotes"`, ""},
		// Nothing is missing: the value is the mistake, or the quote that opens
		// a string never closed.
		{"DAT\n  org $1F1\nPUB main\n", 2, 7, "Origin exceeds $1F0 limit", "$1F1"},
		{"DAT\n  org $1F1 ' high\nPUB main\n", 2, 7, "Origin exceeds $1F0 limit", "$1F1"},
		{"DAT\n  byte \"ab\nPUB main\n", 2, 8, "Expected a terminating quote", `"`},
	} {
		_, err := compileIn(writeFiles(t, map[string]string{"top.spin": tc.src}), "top.spin", Config{})
		e, ok := errors.AsType[*Error](err)
		if !ok {
			t.Errorf("%q: error %v (%T), want an *Error", tc.src, err, err)
			continue
		}
		d := e.Where()
		if d.Line != tc.line || d.Column != tc.column || d.EndOfLine != (tc.item == "") || d.Item != tc.item || e.Message() != tc.message {
			t.Errorf("%q: %d:%d: %s, blaming %q (end of line: %t), want %d:%d: %s, blaming %q",
				tc.src, d.Line, d.Column, e.Message(), d.Item, d.EndOfLine, tc.line, tc.column, tc.message, tc.item)
		}
	}
}

// A file that is there and cannot be read is said so, and not to be missing.
func TestAFileThatCannotBeRead(t *testing.T) {
	dir := writeFiles(t, map[string]string{"top.spin": "OBJ\n  k : \"kid\"\nPUB main\n", "dat.spin": "PUB main\nDAT\n  file \"folder.bin\"\n"})
	for _, name := range []string{"kid.spin", "folder.bin"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for top, want := range map[string]string{"top.spin": "Cannot read kid.spin", "dat.spin": "Cannot read folder.bin"} {
		_, err := compileIn(dir, top, Config{})
		e, ok := errors.AsType[*Error](err)
		if !ok {
			t.Errorf("%s: error %v (%T), want an *Error", top, err, err)
			continue
		}
		if e.Message() != want {
			t.Errorf("%s: message %q, want %q", top, e.Message(), want)
		}
	}
}
