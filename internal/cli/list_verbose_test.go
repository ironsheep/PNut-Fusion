package cli_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/listing"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// listedLines returns the rows of the annotated listing text by the line
// number they begin, each line's rows in order, and requires the bytes of
// every row, a row that goes on with a line's bytes among them, to be the
// image's at its hub address.
func listedLines(t *testing.T, text string, image []byte) map[int][]testkit.ListedRow {
	t.Helper()
	out := map[int][]testkit.ListedRow{}
	for _, ln := range testkit.ClassifyListing(text) {
		if ln.Kind != testkit.RowLine {
			continue
		}
		r, err := testkit.ParseRow(ln.Text)
		if err != nil {
			t.Fatalf("row %q: %v", ln.Text, err)
		}
		r.Text = strings.TrimSpace(r.Text)
		if r.Hub+len(r.Data) > len(image) || string(image[r.Hub:r.Hub+len(r.Data)]) != string(r.Data) {
			t.Errorf("row %q: the image does not hold those bytes at $%05X", ln.Text, r.Hub)
		}
		if r.Line > 0 {
			out[r.Line] = append(out[r.Line], r)
		}
	}
	return out
}

// buildListed builds the file top in dir with --list-verbose and the other
// arguments, and returns its annotated listing, read against the image the
// build wrote, by line.
func buildListed(t *testing.T, dir, top, image string, args ...string) map[int][]testkit.ListedRow {
	t.Helper()
	r := testkit.Run(dir, append(append([]string{"-q", "--list-verbose"}, args...), top)...)
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	text := readText(t, dir, strings.TrimSuffix(top, filepath.Ext(top))+".lst")
	img, err := os.ReadFile(filepath.Join(dir, image))
	if err != nil {
		t.Fatal(err)
	}
	return listedLines(t, text, img)
}

// readText returns the text of the file of the test's folder, which the test
// requires.
func readText(t *testing.T, dir, name string) string {
	t.Helper()
	return string(readFile(t, dir, name))
}

// A DAT line that puts nothing in the image, a label alone or a RES, has no
// row, and a RES moves the cog address of the line after it; on both chips.
// Each line of a method whose block is compiled pass after pass until its
// jumps settle has its row, with the bytes of the last pass, and so does each
// line of a P2 block the compile replays from a compile it kept.
func TestAnnotatedListingEdges(t *testing.T) {
	const dat = "DAT\n        org\nfirst\n        nop\nbuf     res 2\n        nop\n"
	relaxed := "  if a\n" + strings.Repeat("    a := $12345678\n", 40) + "  a := 1\n"
	for _, c := range []struct {
		name, top, image, src string
		// rows are the lines that must have rows, empty the lines that must
		// not, and cogs the cog address of a line's first row.
		rows, empty []int
		cogs        map[int]string
	}{
		{"P2 label and RES", "e.spin2", "e.bin", "PUB main()\n\n" + dat, []int{1, 6, 8}, []int{5, 7}, map[int]string{6: "000", 8: "003"}},
		{"P1 label and RES", "e.spin", "e.binary", "PUB main\n\n" + dat, []int{1, 6, 8}, []int{5, 7}, map[int]string{6: "000", 8: "003"}},
		{"P2 relaxed method", "r.spin2", "r.bin", "PUB main() | a\n" + relaxed, span(1, 43), nil, nil},
		{"P1 relaxed method", "r.spin", "r.binary", "PUB main | a\n" + relaxed, span(1, 43), nil, nil},
		{"P2 replayed block", "m.spin2", "m.bin",
			"PUB main() | a\n  repeat\n    if a > 1\n      a := 2\n    else\n      a := 3\n  a := 4\n", span(1, 7), nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{c.top: c.src})
			rows := buildListed(t, dir, c.top, c.image)
			for _, n := range c.rows {
				if len(rows[n]) == 0 {
					t.Errorf("line %d has no row", n)
				}
			}
			for _, n := range c.empty {
				if len(rows[n]) != 0 {
					t.Errorf("line %d, which puts no byte in the image, has rows %v", n, rows[n])
				}
			}
			for n, cog := range c.cogs {
				if len(rows[n]) == 0 || rows[n][0].Cog != cog {
					t.Errorf("line %d: rows %v, want cog address %s", n, rows[n], cog)
				}
			}
		})
	}
}

// A row's source text is its line as the file was written, a brace comment the
// preprocessor blanks out included, in the top file and in a file it
// #includes; on both chips.
func TestAnnotatedListingShowsTheLineAsWritten(t *testing.T) {
	for _, c := range []struct {
		name, top, image string
		files            testkit.Files
		// texts are the source text of a line's first row, by the line's
		// number in its own file. The top files' line 1 puts no byte in the
		// image, so a row of line 1 is the included file's.
		texts map[int]string
	}{
		{"P2", "w.spin2", "w.bin", testkit.Files{
			"w.spin2":   "DAT\n{a} byte 1\n  byte 2 {b}\n#include \"inc.spin2\"\n",
			"inc.spin2": "{c} byte 3\n",
		}, map[int]string{1: "{c} byte 3", 2: "{a} byte 1", 3: "byte 2 {b}"}},
		{"P1", "w.spin", "w.binary", testkit.Files{
			"w.spin": "PUB main\n\nDAT\n{a} byte 1\n  byte 2 {b}\n",
		}, map[int]string{4: "{a} byte 1", 5: "byte 2 {b}"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, c.files)
			rows := buildListed(t, dir, c.top, c.image)
			for n, want := range c.texts {
				if len(rows[n]) == 0 || rows[n][0].Text != want {
					t.Errorf("line %d: rows %v, want the text %q", n, rows[n], want)
				}
			}
		})
	}
}

// keptListings are the cases whose annotated listings are kept beside each
// corpus, in testdata/p2/LISTINGS and testdata/p1/LISTINGS. Each is built from
// the named sources of its corpus folder, staged alone, and its listing is
// kept under the case's name.
var keptListings = []struct {
	name, kept, rel string
	files           []string
	args            []string
}{
	{"spin_control_with", "p2/LISTINGS", "p2/SPIN-tests", []string{"spin_control_with.spin2"}, nil},
	{"fvar_fvars_encoding", "p2/LISTINGS", "p2/DAT-PASM-tests", []string{"fvar_fvars_encoding.spin2"}, nil},
	{"blink_pasm", "p2/LISTINGS", "p2/DAT-PASM-tests", []string{"blink_pasm.spin2"}, nil},
	{"fs_inline_pasm", "p2/LISTINGS", "p2/DAT-PASM-tests", []string{"fs_inline_pasm.spin2"}, nil},
	{"debug_test_000", "p2/LISTINGS", "p2/DBG-tests", []string{"debug_test_000.spin2"}, []string{"-d"}},
	{"map_demo", "p2/LISTINGS", "p2/MAP-tests/spec-example",
		[]string{"map_demo.spin2", "demo_led.spin2", "demo_motor.spin2", "demo_buf.spin2"}, nil},
	{"Pause", "p1/LISTINGS", "p1/PROGRAMS/Pause", []string{"Pause.spin"}, nil},
	{"data_label_refs", "p1/LISTINGS", "p1/DAT-PASM-tests/data_label_refs", []string{"top.spin"}, nil},
	{"dat_directives", "p1/LISTINGS", "p1/DAT-PASM-tests/dat_directives", []string{"top.spin"}, nil},
	{"encodings", "p1/LISTINGS", "p1/DAT-PASM-tests/encodings", []string{"top.spin"}, nil},
	{"txxdemo", "p1/LISTINGS", "p1/PROGRAMS/Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin",
		[]string{"txxdemo.spin", "txx.spin"}, nil},
	{"map_demo", "p1/LISTINGS", "p1/MAPS/spec-example",
		[]string{"map_demo.spin", "demo_led.spin", "demo_motor.spin", "demo_buf.spin", "demo_twin.spin"}, nil},
}

// Each case above writes, with --list-verbose, the annotated listing kept for
// it, byte for byte.
func TestAnnotatedListingsMatchTheKeptFiles(t *testing.T) {
	for _, c := range keptListings {
		t.Run(c.kept+"/"+c.name, func(t *testing.T) {
			dir := testkit.StageFiles(t, c.rel, c.files...)
			top := c.files[0]
			r := testkit.Run(dir, append(append([]string{"-q", "--list-verbose"}, c.args...), top)...)
			if r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			got := readText(t, dir, strings.TrimSuffix(top, filepath.Ext(top))+".lst")
			want := readText(t, testkit.Corpus(t, c.kept), c.name+".lst")
			if got != want {
				t.Errorf("the listing differs from %s.lst\n%s", c.name, firstDifferingLine(got, want))
			}
		})
	}
}

// The comparison can fail: a kept listing with one byte changed does not match.
func TestAnnotatedListingComparisonCanFail(t *testing.T) {
	c := keptListings[0]
	dir := testkit.StageFiles(t, c.rel, c.files...)
	if r := testkit.Run(dir, "-q", "--list-verbose", c.files[0]); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	got := readText(t, dir, strings.TrimSuffix(c.files[0], filepath.Ext(c.files[0]))+".lst")
	want := readText(t, testkit.Corpus(t, c.kept), c.name+".lst")
	altered := strings.Replace(want, "A1 CB 1D", "A1 CB 1E", 1)
	if altered == want {
		t.Fatal("the alteration changed nothing")
	}
	if got == altered {
		t.Error("an altered listing still matches")
	}
}

// firstDifferingLine describes where two texts first differ.
func firstDifferingLine(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range min(len(g), len(w)) {
		if g[i] != w[i] {
			return "line " + strconv.Itoa(i+1) + "\n got:  " + g[i] + "\n want: " + w[i]
		}
	}
	return "lengths differ: " + strconv.Itoa(len(g)) + " lines, want " + strconv.Itoa(len(w))
}

// span is the numbers from first to last.
func span(first, last int) []int {
	var out []int
	for n := first; n <= last; n++ {
		out = append(out, n)
	}
	return out
}

// plainFacts returns the facts of a plain listing, each label and value as
// its line gives them, and its symbol lines.
func plainFacts(plain string) (facts, symbols []string) {
	for _, line := range strings.Split(plain, "\n") {
		switch {
		case strings.HasPrefix(line, "TYPE: "):
			symbols = append(symbols, line)
		case strings.HasPrefix(line, "Spin"):
			facts = append(facts, line)
		case strings.Contains(line, ": ") && !strings.Contains(line, "- "):
			label, value, _ := strings.Cut(line, ":")
			facts = append(facts, label+" "+strings.TrimSpace(value))
		}
	}
	return facts, symbols
}

// -l with --list-verbose writes one listing, the annotated one, which is
// what --list-verbose writes alone; its first line holds every fact the
// plain listing's header gives, and its symbols are the plain listing's
// symbol lines. On both chips.
func TestListWithListVerboseWritesTheAnnotatedListingOnce(t *testing.T) {
	for _, c := range []struct{ name, src string }{
		{"ok.spin2", "CON _clkfreq = 200_000_000\nVAR long v\nPUB main()\n  v := 1\nDAT\nx long 5\n"},
		{"ok.spin", "CON _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\nVAR long v\nPUB main\n  v := 1\nDAT\nx long 5\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{c.name: c.src})
			lst := strings.TrimSuffix(c.name, filepath.Ext(c.name)) + ".lst"
			r := testkit.Run(dir, "-l", "--list-verbose", c.name)
			if r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			if n := strings.Count(r.Stdout, "Wrote "+lst); n != 1 {
				t.Errorf("%d lines announce %s, want 1:\n%s", n, lst, r.Stdout)
			}
			both := readText(t, dir, lst)
			if r := testkit.Run(dir, "-q", "--list-verbose", c.name); r.Code != 0 {
				t.Fatalf("--list-verbose alone: exit %d\n%s", r.Code, output(r))
			}
			if alone := readText(t, dir, lst); alone != both {
				t.Errorf("-l with --list-verbose wrote\n%s\n--list-verbose alone\n%s", both, alone)
			}
			if r := testkit.Run(dir, "-q", "-l", c.name); r.Code != 0 {
				t.Fatalf("-l alone: exit %d\n%s", r.Code, output(r))
			}
			facts, symbols := plainFacts(readText(t, dir, lst))
			if len(facts) < 4 || len(symbols) == 0 {
				t.Fatalf("the plain listing gives facts %q and symbols %q", facts, symbols)
			}
			header, rest, _ := strings.Cut(both, "\n")
			if got := strings.Split(header, "   "); strings.Join(got, "|") != strings.Join(facts, "|") {
				t.Errorf("the annotated listing's facts %q, the plain listing's %q", got, facts)
			}
			_, syms, ok := strings.Cut(rest, "\n"+listing.SymbolsHeading+"\n")
			if !ok || syms != strings.Join(symbols, "\n")+"\n" {
				t.Errorf("the annotated listing's symbols\n%s\nthe plain listing's\n%s", syms, strings.Join(symbols, "\n"))
			}
			if !strings.Contains(rest, "\n"+listing.ColumnHeads+"\n") {
				t.Errorf("the annotated listing has no rows:\n%s", both)
			}
		})
	}
}

// A compile that fails writes no annotated listing, and leaves none an earlier
// build wrote; on both chips.
func TestAFailedCompileWritesNoAnnotatedListing(t *testing.T) {
	for _, c := range []struct{ good, bad, name string }{
		{"PUB main()\n", "PUB main()\n  x := 1\n", "f.spin2"},
		{"PUB main\n", "PUB main\n  x := 1\n", "f.spin"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{c.name: c.good})
			lst := strings.TrimSuffix(c.name, filepath.Ext(c.name)) + ".lst"
			if r := testkit.Run(dir, "-q", "--list-verbose", c.name); r.Code != 0 {
				t.Fatalf("the good source: exit %d\n%s", r.Code, output(r))
			}
			if got := existing(dir, lst); len(got) != 1 {
				t.Fatalf("the good source wrote no %s", lst)
			}
			testkit.Write(t, dir, testkit.Files{c.name: c.bad})
			r := testkit.Run(dir, "--list-verbose", c.name)
			if r.Code != 1 {
				t.Errorf("exit %d, want 1\n%s", r.Code, output(r))
			}
			if lines := wroteLines(r.Stdout); len(lines) != 0 {
				t.Errorf("a failed compile announced %q", lines)
			}
			if got := existing(dir, lst); len(got) != 0 {
				t.Errorf("a failed compile left %q", got)
			}
		})
	}
}

// --list-verbose records the lines of every object, so a build with it is
// served nothing from the object cache, whose entries hold no lines; it still
// keeps the objects it compiles in the cache, which serves the next build
// without it.
func TestListVerboseIsServedNothingFromTheCache(t *testing.T) {
	tree := testkit.StageCache(t, allCacheFixtures(t)...)
	const entry = "optblock_rewind_parent.spin2"
	cached := []string{"-q", "--list-verbose", "--cache", "--cache-dir", tree.CacheDir, "--", entry}
	for _, run := range [][]string{append([]string{"--cache-clear"}, cached...), cached} {
		r := testkit.Run(tree.Dir, run...)
		if r.Code != 0 {
			t.Fatalf("%v: exit %d\n%s", run, r.Code, r.Stderr)
		}
		if servedFrom.MatchString(r.Stdout) {
			t.Errorf("%v: a build with --list-verbose was served from the cache:\n%s", run, r.Stdout)
		}
		text := readText(t, tree.Dir, strings.TrimSuffix(entry, ".spin2")+".lst")
		if n := strings.Count(text, "\n==== "); n < 2 {
			t.Errorf("%v: %d sections, want the child's beside the top object's:\n%s", run, n, text)
		}
		if strings.Contains(text, "(no bytes)") {
			t.Errorf("%v: a section with no bytes:\n%s", run, text)
		}
	}
	if warm := tree.Build(testkit.Warm, entry); warm.Hits < 1 {
		t.Errorf("a build without --list-verbose was served nothing the --list-verbose builds kept: %d hit(s)", warm.Hits)
	}
}
