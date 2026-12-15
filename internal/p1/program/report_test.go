package program

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/tools/p1gen"
)

// goldenText returns the text of the golden file name of the corpus folder dir.
func goldenText(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// expectedText returns the text a run's artifact is held to: the expected file
// beside the golden name of the corpus folder dir, where the run's corrected
// behaviour has one, or else the golden.
func expectedText(t *testing.T, dir, name string) string {
	t.Helper()
	path, absent := p1corpus.Expected(filepath.Join(dir, name))
	if absent {
		t.Fatalf("%s: the corrected run writes no such artifact", name)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The top object's listing and documentation are what OpenSpin prints for -d
// and -v after the program's size (CLI/basic): the lines of its symbols, the
// distiller's count, the object's bytes, and the interface of its methods,
// among them one with a result, whose name it writes (ledger entry 15).
func TestReportMatchesGolden(t *testing.T) {
	dir := filepath.Join(corpus, "CLI-tests", "basic")
	golden := expectedText(t, dir, "top.loud.d.v.stdout.GOLD")
	_, want, ok := strings.Cut(golden, "Program size is 76 bytes\n")
	if !ok {
		t.Fatal("golden has no program size line")
	}
	res, err := compileIn(dir, "top.spin", Config{Preprocess: preproc.OpenSpin(false), Doc: true})
	if err != nil {
		t.Fatal(err)
	}
	r := res.Top.Report
	got := string(r.Listing.Lines()) + string(r.Documentation.Lines())
	if got != want {
		t.Errorf("listing and documentation\n got %q\nwant %q", got, want)
	}
	if got, want := string(r.Info.Symbols()), goldenText(t, dir, "top.loud.s.stdout.GOLD"); got != want {
		t.Errorf("symbols\n got %q\nwant %q", got, want)
	}
}

// A listing over the 2,000,000 bytes of its buffer fails the compile where the
// listing is written, with no -v needed: OBJ/dis_list_full adds a symbol for
// each of 140 chunks of methods, and the distiller finds the listing full after
// the last method, at the end of the text: the end of top.spin, whose last
// line, 283, is the last #include, though the last text read is the
// included file's (ledger entry 39, D9).
func TestListingTooLarge(t *testing.T) {
	dir := filepath.Join(corpus, "OBJ-tests", "dis_list_full")
	want := expectedText(t, dir, "top.errout.GOLD")
	_, err := compileIn(dir, "top.spin", Config{Preprocess: preproc.OpenSpin(false)})
	if err == nil {
		t.Fatalf("no error; golden:\n%s", want)
	}
	if got := err.Error(); got != want {
		t.Errorf("error\n%s\nwant\n%s", got, want)
	}
	if !strings.HasPrefix(want, "top.spin(284:1) : error : List is too large\n") {
		t.Errorf("golden is not the listing's error:\n%s", want)
	}
}

// A child whose listing overflows in a compile of DAT blocks alone, which has
// nothing that looks at the listing, leaves the error flag raised, and the next
// object that resolves an expression fails with it: the parent, at its first
// expression, and a second child, at its own.
func TestListingOverflowCarriesIntoTheNextObject(t *testing.T) {
	if testing.Short() {
		t.Skip("a child of 26,000 declarations of 30 characters")
	}
	var child strings.Builder
	child.WriteString("VAR\n")
	for i := range 26_000 {
		fmt.Fprintf(&child, "  byte V%05d%s\n", i, strings.Repeat("A", 24))
	}
	child.WriteString("\nPUB main\n  return 0\n")
	dir := writeFiles(t, map[string]string{
		"child.spin":  child.String(),
		"child2.spin": "DAT\n  long 1 + 2\nPUB x\n  return 1\n",
		"one.spin":    "CON\n  a = 1\n\nOBJ\n  c : \"child\"\n\nPUB main\n  return a\n",
		"two.spin":    "OBJ\n  c : \"child\"\n  d : \"child2\"\n\nPUB main\n  return 0\n",
		"none.spin":   "OBJ\n  c : \"child\"\n\nPUB main\n  return 0\n",
	})
	for _, tc := range []struct {
		top, want string
	}{
		{"one.spin", "one.spin(2:7) : error : List is too large\nLine:\n  a = 1\nOffending Item: 1\n"},
		{"two.spin", "child2.spin(2:8) : error : List is too large\nLine:\n  long 1 + 2\nOffending Item: 1\n"},
		{"none.spin", ""},
	} {
		_, err := compileIn(dir, tc.top, Config{Preprocess: preproc.OpenSpin(false), DatOnly: true})
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: error %v, want none: nothing in it looks at the listing", tc.top, err)
		case tc.want != "" && err == nil:
			t.Errorf("%s: no error; want\n%s", tc.top, tc.want)
		case tc.want != "" && err.Error() != tc.want:
			t.Errorf("%s: error\n%s\nwant\n%s", tc.top, err, tc.want)
		}
	}
}

// documentation compiles the top of files with -d, and with -M eeprom where it
// is not 0, and returns its documentation.
func documentation(t *testing.T, files map[string]string, eeprom int) (string, *Result) {
	t.Helper()
	res, err := compileIn(writeFiles(t, files), "top.spin", Config{Preprocess: preproc.OpenSpin(false), Doc: true, EepromSize: eeprom})
	if err != nil {
		t.Fatal(err)
	}
	return string(res.Top.Report.Documentation.Lines()), res
}

// Each method's interface ends with its result's name, as spelled, after the
// blanks and tabs that follow the colon, and its underline is as wide as the
// whole interface (ledger entry 15).
func TestDocumentationWritesResultNames(t *testing.T) {
	doc, _ := documentation(t, map[string]string{"top.spin": "'' top\r" +
		"PUB first(a, b) : r\r  r := a\r" +
		"PUB second:Res_2\r" +
		"PUB third(x) :\t  tabbed\r" +
		"PUB fourth(y)\r"}, 0)
	for _, line := range []string{
		"PUB  first(a, b) : r\n",
		"PUB  second : Res_2\n",
		"PUB  third(x) : tabbed\n",
		"PUB  fourth(y)\n",
		"\n" + strings.Repeat("_", len("PUB  first(a, b) : r")) + "\nPUB  first(a, b) : r\n",
		"\n" + strings.Repeat("_", len("PUB  second : Res_2")) + "\nPUB  second : Res_2\n",
		"\n" + strings.Repeat("_", len("PUB  third(x) : tabbed")) + "\nPUB  third(x) : tabbed\n",
	} {
		if !strings.Contains(doc, line) {
			t.Errorf("no %q in the documentation:\n%s", line, doc)
		}
	}
}

// The sizes the documentation prints are counts of longs, never negative: a
// program of 32 KiB or more prints its size (ledger entry 14).
func TestDocumentationSizesAreCounts(t *testing.T) {
	doc, res := documentation(t, map[string]string{"top.spin": "PUB main\r\rDAT\r  byte 0[40000]\r"}, 65536)
	longs := len(res.Top.File.Program) >> 2
	if longs < 0x2000 {
		t.Fatalf("a program of %d longs proves nothing", longs)
	}
	if want := "\nProgram:  " + strconv.Itoa(longs) + " Longs\nVariable: 0 Longs\n"; !strings.Contains(doc, want) {
		t.Errorf("no %q in the documentation:\n%s", want, doc)
	}
}

// Each object's documentation is its own text and nothing else: a top whose
// last doc comment ends its text without a line end prints none of a child's
// longer documentation after it (ledger entry 46).
func TestDocumentationHoldsOnlyItsObject(t *testing.T) {
	doc, _ := documentation(t, map[string]string{
		"top.spin":   "OBJ\r  c : \"child\"\rPUB main\r  c.go\r{{ top text }}",
		"child.spin": "'' " + strings.Repeat("childtext ", 40) + "\rPUB go\r",
	}, 0)
	if strings.Contains(doc, "childtext") {
		t.Errorf("the top's documentation holds the child's text:\n%s", doc)
	}
	if !strings.HasSuffix(doc, " top text ") && !strings.HasSuffix(doc, " top text \n") {
		t.Errorf("the top's documentation does not end with its last doc comment:\n%q", doc)
	}
}

// The documentation of an object that does not fit its own 2,000,000 bytes
// fails the compile at the element the documentation was reading when it
// found the buffer full, in each of the CLI cases whose text fills the
// documentation to a different place. The result names the documentation
// writes (ledger entry 15) move three of those places on.
func TestDocumentationTooLarge(t *testing.T) {
	if testing.Short() {
		t.Skip("generated texts of 2,000 lines of doc comments")
	}
	m, err := p1corpus.ReadFile(filepath.Join(corpus, "CLI-tests", "MANIFEST"))
	if err != nil {
		t.Fatal(err)
	}
	cases := 0
	for _, c := range m.Cases {
		if !strings.HasPrefix(c.Name, "doc_full_") {
			continue
		}
		cases++
		t.Run(c.Name, func(t *testing.T) {
			want := expectedText(t, filepath.Join(corpus, "CLI-tests", c.Name), "top.d.errout.GOLD")
			dir := t.TempDir()
			for _, g := range c.Generated {
				var b bytes.Buffer
				if err := p1gen.Generate(&b, g); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, g.Path), b.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, err := compileIn(dir, "top.spin", Config{Preprocess: preproc.OpenSpin(false), Doc: true})
			if err == nil {
				t.Fatalf("no error; golden:\n%s", want)
			}
			if got := err.Error(); got != want {
				t.Errorf("error\n%s\nwant\n%s", got, want)
			}
		})
	}
	if cases != 14 {
		t.Errorf("%d doc_full cases in the CLI manifest, want 14", cases)
	}
}
