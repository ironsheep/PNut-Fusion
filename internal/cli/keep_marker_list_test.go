package cli_test

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The programs of the tests of the marker errors under --max-errors, written
// for P2 as keepChip.files takes them, with ".EXT" for the extension an
// #include names.
const (
	// keepIncBegin has a Begin with no End, and keepIncEnd an End with no
	// Begin, each the only marker of its file.
	keepIncBegin = "VAR\n  long a\n{Spin2_Keep_Begin}\n  long b\n"
	keepIncEnd   = "VAR\n  long c\n{Spin2_Keep_End}\n"
	// keepTopEnd is a top object that includes both, with an End with no Begin
	// of its own.
	keepTopEnd = "#include \"inca.EXT\"\n#include \"incb.EXT\"\n\nPUB main()\n  repeat\n\nVAR\n  long d\n{Spin2_Keep_End}\n"
	// keepTwoFailed has two failed statements, and an End with no Begin in it
	// and in the file it includes.
	keepTwoFailed = "#include \"incb.EXT\"\n\nPUB main() | x, y\n  x := nosuch1\n  y := nosuch2\n  repeat\n\nVAR\n  long d\n{Spin2_Keep_End}\n"
)

// program is the files of a marker-list program for the chip.
func (c keepChip) program(in testkit.Files) testkit.Files {
	out := testkit.Files{}
	for name, text := range in {
		out[name] = strings.ReplaceAll(text, ".EXT", c.ext)
	}
	return c.files(out)
}

// namedLine is the file and line an error names.
var namedLine = regexp.MustCompile(`([A-Za-z0-9_]+\.spin2?):(\d+)`)

// markerChain is the list the program files must report under -u: the stderr
// of a default run of it, then of a default run with the line that error names
// left blank, and so on, each run reporting one error, until the program
// compiles. A marker error names the line of the marker, and a body error the
// line of its statement, so each run's program is the one before it with that
// error repaired.
func markerChain(t *testing.T, files testkit.Files, top string, args ...string) []string {
	t.Helper()
	files = maps.Clone(files)
	var chain []string
	for range 10 {
		r := testkit.Run(testkit.Dir(t, files), append(append([]string{"-q", "-u"}, args...), top)...)
		if r.Code == 0 {
			return chain
		}
		named := namedLine.FindAllStringSubmatch(r.Stderr, -1)
		if r.Code != 1 || len(named) != 1 {
			t.Fatalf("a default run of step %d: exit %d, want one error naming a line:\n%s", len(chain), r.Code, r.Stderr)
		}
		n, _ := strconv.Atoi(named[0][2])
		text := strings.Split(files[named[0][1]], "\n")
		if n < 1 || n > len(text) {
			t.Fatalf("step %d names line %d of %s, which has %d", len(chain), n, named[0][1], len(text))
		}
		text[n-1] = ""
		files[named[0][1]] = strings.Join(text, "\n")
		chain = append(chain, r.Stderr)
	}
	t.Fatalf("the program does not compile after 10 steps:\n%s", strings.Join(chain, ""))
	return nil
}

// isMarkerError reports whether the stderr of a run is a keep marker's error.
func isMarkerError(stderr string) bool { return strings.Contains(stderr, ":error:Spin2_Keep") }

func notMarkerError(stderr string) bool { return !isMarkerError(stderr) }

// markerList is the stderr of a run of the program files under -u with the
// limit, which must fail.
func markerList(t *testing.T, files testkit.Files, top, limit string) string {
	t.Helper()
	r := testkit.Run(testkit.Dir(t, files), "-q", "-u", "--max-errors", limit, top)
	if r.Code != 1 {
		t.Fatalf("--max-errors %s: exit %d, want 1\n%s", limit, r.Code, output(r))
	}
	return r.Stderr
}

// unmarkedFiles is files with every marker taken out, each line kept.
func unmarkedFiles(files testkit.Files) testkit.Files {
	out := testkit.Files{}
	for name, text := range files {
		out[name] = unmarked(text)
	}
	return out
}

// The markers that do not pair up are reported each, after the compile's
// errors, in the walk of the markers: by object, then by file and line. Each
// is the error a default run reports once the errors before it are repaired, so
// the list is the chain of such runs, in its order, on both chips. With the
// limit 1 the run is a default run.
func TestKeepMarkerListReportsEveryPairingError(t *testing.T) {
	for _, chip := range keepChips {
		top := "top" + chip.ext
		t.Run(chip.name+" three files, one group each", func(t *testing.T) {
			files := chip.program(testkit.Files{"top": keepTopEnd, "inca": keepIncBegin, "incb": keepIncEnd})
			chain := markerChain(t, files, top)
			if len(chain) != 3 || slices.ContainsFunc(chain, notMarkerError) {
				t.Fatalf("the chain is not three marker errors:\n%s", strings.Join(chain, ""))
			}
			if got, want := markerList(t, files, top, "0"), strings.Join(chain, ""); got != want {
				t.Errorf("stderr\n got: %q\nwant: %q", got, want)
			}
			dir := testkit.Dir(t, files)
			plain := testkit.Run(dir, "-q", "-u", top)
			one := testkit.Run(dir, "-q", "-u", "--max-errors", "1", top)
			if plain.Code != 1 || plain.Stderr != chain[0] || one.Code != plain.Code || one.Stderr != plain.Stderr || one.Stdout != plain.Stdout {
				t.Errorf("--max-errors 1: exit %d, stderr %q, stdout %q; want a default run's: exit %d, stderr %q, stdout %q",
					one.Code, one.Stderr, one.Stdout, plain.Code, plain.Stderr, plain.Stdout)
			}
		})
		t.Run(chip.name+" two compile errors, then two pairing errors", func(t *testing.T) {
			files := chip.program(testkit.Files{"top": keepTwoFailed, "incb": keepIncEnd})
			chain := markerChain(t, files, top)
			if len(chain) != 4 || slices.ContainsFunc(chain[:2], isMarkerError) || slices.ContainsFunc(chain[2:], notMarkerError) {
				t.Fatalf("the chain is not two compile errors, then two marker errors:\n%s", strings.Join(chain, ""))
			}
			if got, want := markerList(t, files, top, "0"), strings.Join(chain, ""); got != want {
				t.Errorf("stderr\n got: %q\nwant: %q", got, want)
			}
			// The compile's errors fill the limit: the first marker error is the
			// one past it.
			want := chain[0] + chain[1] + "pnuts: Stopped after 2 errors; use --max-errors 0 to report them all\r\n"
			if got := markerList(t, files, top, "2"); got != want {
				t.Errorf("--max-errors 2: stderr\n got: %q\nwant: %q", got, want)
			}
		})
	}
}

// A pairing error ends the markers of its object and file: none after it there
// is reported, since a fix of the marker may pair them. A marker with nothing to
// keep ends every marker after it, as with the limit 1.
func TestKeepMarkerListEndsAGroupAtAPairingError(t *testing.T) {
	cases := []struct {
		name  string
		files testkit.Files
	}{
		{"a Begin inside a pair, then two Ends", testkit.Files{"top": "VAR\n{Spin2_Keep_Begin}\n  long a\n{Spin2_Keep_Begin}\n" +
			"  long b\n{Spin2_Keep_End}\n  long c\n{Spin2_Keep_End}\n\nPUB main()\n  repeat\n"}},
		{"a Begin with no End in a file, then a good pair in the next", testkit.Files{"inca": keepIncBegin,
			"top": "#include \"inca.EXT\"\n\nVAR\n{Spin2_Keep_Begin}\n  long x\n{Spin2_Keep_End}\n\nPUB main()\n  repeat\n"}},
		{"nothing to keep, then a pairing error", testkit.Files{"top": "PUB main()\n  repeat\n\n{Spin2_Keep}\nPUB gone() : r\n  r := 2\n\n" +
			"VAR\n  long d\n{Spin2_Keep_End}\n"}},
	}
	for _, chip := range keepChips {
		top := "top" + chip.ext
		if "inca"+chip.ext >= top {
			t.Fatalf("the include file is not walked before the top file")
		}
		for _, tc := range cases {
			t.Run(chip.name+" "+tc.name, func(t *testing.T) {
				files := chip.program(tc.files)
				chain := markerChain(t, files, top)
				if len(chain) == 0 {
					t.Fatal("the program compiles")
				}
				if got := markerList(t, files, top, "0"); got != chain[0] {
					t.Errorf("stderr\n got: %q\nwant: %q", got, chain[0])
				}
			})
		}
	}
}

// No marker error is reported after the compile's errors where removal would
// not apply to the program: a top object with no PUB, or on P2 a $ read outside
// DAT, a $ in a line the compile passed over among them; nor when the compile
// stopped at its limit, or at an error nothing can be found past. The list is
// the one of the program without its markers. Each $ program with 0 in place
// of the $ does report its marker.
func TestKeepMarkerListWhereRemovalWouldNotApply(t *testing.T) {
	const end = "\nVAR\n  long d\n{Spin2_Keep_End}\n"
	type program struct {
		name, text, limit string
		dollar            bool
	}
	cases := []program{
		{"a top object with no PUB", "DAT\n  long nosuch1\n{Spin2_Keep_End}\n", "0", false},
		{"cut at the limit", "PUB main() | x\n  x := nosuch1\n  x := nosuch2\n  x := nosuch3\n" + end, "2", false},
		{"an unclosed string", "VAR\n  long d\n{Spin2_Keep_End}\n\nPUB main() | t\n  t := %%5\n  t := \"abc\n", "0", false},
	}
	p2 := []program{
		{"a $ read outside DAT", "VAR\n  long buf[$ + 1]\n\nPUB main() | y\n  y := nosuch1\n" + end, "0", true},
		{"a $ in a failed statement", "PUB main() | x\n  x := nosuch1 + $\n" + end, "0", true},
		{"a $ in a failed IF's block", "PUB main() | x\n  if nosuch1\n    x := $\n" + end, "0", true},
		{"a $ in the body of a failed method header", "PUB main()\n  repeat\n\nPUB main() | x\n  x := $\n" + end, "0", true},
		{"a $ in the body of a method whose locals fail", "PUB main()\n  repeat\n\nPUB go(a, a)\n  a := $\n" + end, "0", true},
		{"a $ in a failed VAR line", "VAR\n  long v[1] + $\n\nPUB main()\n  repeat\n" + end, "0", true},
	}
	for _, chip := range keepChips {
		top := "top" + chip.ext
		all := cases
		if chip.ext == ".spin2" {
			all = append(all, p2...)
		}
		for _, tc := range all {
			t.Run(chip.name+" "+tc.name, func(t *testing.T) {
				files := chip.program(testkit.Files{"top": tc.text})
				want := markerList(t, unmarkedFiles(files), top, tc.limit)
				if got := markerList(t, files, top, tc.limit); got != want {
					t.Errorf("stderr\n got: %q\nwant the program's without markers: %q", got, want)
				}
				if !tc.dollar {
					return
				}
				zero := chip.program(testkit.Files{"top": strings.ReplaceAll(tc.text, "$", "0")})
				if got := markerList(t, zero, top, tc.limit); !strings.Contains(got, "Spin2_Keep_End has no Spin2_Keep_Begin") {
					t.Errorf("with 0 for the $, no marker error:\n%s", got)
				}
			})
		}
	}
}
