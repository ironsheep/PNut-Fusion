package compile

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// recovered is a compile of src that goes on past the errors of its methods'
// bodies, with the errors it found, each once, as the places of their lines.
type recovered struct {
	*compiled
	found []token.Pos
}

// compileRecovering compiles src as a compile that reports each error and goes
// on does: the errors of statements and blocks are noted, once each, and
// passed over.
func compileRecovering(src string) *recovered {
	r := &recovered{}
	seen := map[token.Pos]bool{}
	r.compiled = compileSpinWith(lexText(src), spinConfig{report: func(err *token.Error) bool {
		if !seen[err.Pos] {
			seen[err.Pos] = true
			r.found = append(r.found, err.Pos)
		}
		return true
	}})
	return r
}

// lines are the lines the errors found are on, in the order found.
func (r *recovered) lines() []int {
	out := make([]int, len(r.found))
	for i, p := range r.found {
		out[i] = p.Line
	}
	return out
}

// blankOut is src with each of removed taken out of its line, as the
// certification rewrites a statement that failed, and each of the line spans
// in blanked, from and to, numbered from 1, left empty, as it rewrites a block
// whose header failed. Every line keeps its number.
func blankOut(t *testing.T, src string, removed []string, blanked [][2]int) string {
	t.Helper()
	for _, s := range removed {
		if strings.Count(src, s) != 1 {
			t.Fatalf("the statement %q is not in the program once", s)
		}
		src = strings.Replace(src, s, "", 1)
	}
	lines := strings.Split(src, "\n")
	for _, span := range blanked {
		for i := span[0] - 1; i < span[1]; i++ {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

// sameObject checks that got compiled to the object want did: its image, its
// line table, its methods and the passes its blocks took.
func sameObject(t *testing.T, got, want *compiled) {
	t.Helper()
	if want.err != nil {
		t.Fatalf("the program with its failed lines blank fails: %s", report(want.f, want.err))
	}
	if got.err != nil {
		t.Fatalf("the program failed: %s %s", got.stage, report(got.f, got.err))
	}
	if g, w := got.o.Image.Bytes(), want.o.Image.Bytes(); !slices.Equal(g, w) {
		i := 0
		for i < min(len(g), len(w)) && g[i] == w[i] {
			i++
		}
		t.Errorf("image of %d bytes, want %d, differs from byte %d:\n got: % X\nwant: % X", len(g), len(w), i,
			g[min(i, len(g)):min(i+32, len(g))], w[min(i, len(w)):min(i+32, len(w))])
	}
	if g, w := joinRuns(got.o.Image.Lines()), joinRuns(want.o.Image.Lines()); !slices.Equal(g, w) {
		t.Errorf("lines\n got: %v\nwant: %v", g, w)
	}
	if !slices.Equal(got.o.passes, want.o.passes) {
		t.Errorf("passes %v, want %v", got.o.passes, want.o.passes)
	}
	if !slices.Equal(got.o.Methods, want.o.Methods) {
		t.Errorf("methods\n got: %+v\nwant: %+v", got.o.Methods, want.o.Methods)
	}
}

// joinRuns joins the records of a line table that are two runs of one line
// with no byte between them. A statement passed over ends the run of the line
// around it, which a blank line does not, so the one difference between the
// tables is where such a line is cut in two; the table of a program with
// errors is read by nothing.
func joinRuns(records []linetable.Record) []linetable.Record {
	var out []linetable.Record
	for _, r := range records {
		if n := len(out); n > 0 {
			last := &out[n-1]
			if last.Kind == r.Kind && last.File == r.File && last.Line == r.Line && last.Cog == r.Cog && last.End() == r.Offset {
				last.Size += r.Size
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// longString is a STRING of n characters.
func longString(n int) string { return `string("` + strings.Repeat("a", n) + `")` }

// recoveryCase is a method that fails: the text of the statements that fail,
// the spans of the blocks whose headers fail, and the lines the errors are on.
type recoveryCase struct {
	name    string
	src     string
	removed []string
	blanked [][2]int
	lines   []int
}

var recoveryCases = []recoveryCase{
	{
		// Failed statements: one that has entered a STRING, between others that
		// have.
		name: "statements",
		src: "PUB main | x, y\n" + //                    1
			"  x := 1\n" + //                            2
			"  x := nosuch1\n" + //                      3
			"  y := string(\"ab\")\n" + //               4
			"  y := x +\n" + //                          5
			"  x := string(\"cd\") + nosuch2\n" + //     6
			"  x := 1\n" + //                            7
			"  y := string(\"ef\")\n", //                8
		removed: []string{"x := nosuch1", "y := x +", `x := string("cd") + nosuch2`},
		lines:   []int{3, 5, 6},
	},
	{
		// Blocks compiled again: an IF in a REPEAT, a REPEAT's body and a CASE's
		// arm, each failing in its only statement.
		name: "blocks compiled again",
		src: "PUB main | x, y\n" + //      1
			"  repeat 3\n" + //            2
			"    if x\n" + //              3
			"      x := nosuch1\n" + //    4
			"    y++\n" + //               5
			"  repeat y\n" + //            6
			"    x := y +\n" + //          7
			"  case x\n" + //              8
			"    1: y := nosuch2\n" + //   9
			"    2: y := 3\n" + //        10
			"  x := nosuch3 * 2\n" + //   11
			"  y := x\n", //               12
		removed: []string{"x := nosuch1", "x := y +", "y := nosuch2", "x := nosuch3 * 2"},
		lines:   []int{4, 7, 9, 11},
	},
	{
		// Headers that fail: an IF whose ELSEIF fails after a statement of its
		// own that failed, a REPEAT whose body holds a NEXT, a CASE with a bad
		// value before an OTHER that fails, and an IF in a REPEAT, which leaves a
		// NEXT the REPEAT still owns.
		name: "headers",
		src: "PUB main | x, y\n" + //      1
			"  if x\n" + //                2
			"    x := nosuch1\n" + //      3
			"  elseif nosuch2\n" + //      4
			"    y++\n" + //               5
			"  else\n" + //                6
			"    y := nosuch3\n" + //      7
			"  repeat nosuch4\n" + //      8
			"    next\n" + //              9
			"    x := nosuch5\n" + //     10
			"  case x\n" + //             11
			"    1: y := 2\n" + //        12
			"    nosuch6: y := 3\n" + //  13
			"    other: y := nosuch7\n" + // 14
			"  repeat\n" + //             15
			"    if nosuch8\n" + //       16
			"      y++\n" + //            17
			"    next\n" + //             18
			"  x := nosuch9\n", //        19
		removed: []string{"x := nosuch9"},
		blanked: [][2]int{{2, 7}, {8, 10}, {11, 14}, {16, 17}},
		lines:   []int{3, 4, 8, 13, 16, 19},
	},
	{
		// A header that fails with STRING refused leaves STRING allowed after it.
		name: "string refused",
		src: "PUB main | x, y\n" + //                    1
			"  repeat x from 1 to string(\"a\")\n" + //   2
			"    y := string(\"b\")\n" + //                3
			"  y := string(\"c\")\n", //                  4
		blanked: [][2]int{{2, 3}},
		lines:   []int{2},
	},
	{
		// A statement that fills the string pool leaves its error pending, for
		// the next constant expression; blank, it leaves none.
		name:    "pool full",
		src:     "PUB main | x\n" + strings.Repeat("  x := "+longString(255)+"\n", 127) + "  x := " + longString(256) + " + nosuch\n  x := string(\"b\")\n",
		removed: []string{"x := " + longString(256) + " + nosuch"},
		lines:   []int{129},
	},
}

// A program whose statements and blocks fail compiles, past its errors, to the
// object of the program with each failed statement taken out of its line and
// each failed block's lines blank, whichever the failures are in: what the
// failures compiled before they failed leaves nothing behind.
func TestAFailedConstructCompilesAsBlankLines(t *testing.T) {
	for _, c := range recoveryCases {
		t.Run(c.name, func(t *testing.T) {
			got := compileRecovering(c.src)
			if !slices.Equal(got.lines(), c.lines) {
				t.Errorf("errors on lines %v, want %v", got.lines(), c.lines)
			}
			want := compileSpin(lexText(blankOut(t, c.src, c.removed, c.blanked)), Options{}, nil)
			sameObject(t, got.compiled, want)
		})
	}
}

// A block that has a statement passed over is compiled again, and finds the
// error again: the compile is told of it more than once, and the errors it
// keeps are each on its line once.
func TestAFailedStatementIsReportedOnce(t *testing.T) {
	c := recoveryCases[1]
	var all []token.Pos
	f := lexText(c.src)
	compileSpinWith(f, spinConfig{report: func(err *token.Error) bool {
		all = append(all, err.Pos)
		return true
	}})
	if len(all) <= len(c.lines) {
		t.Fatalf("%d errors told, want more than the %d lines: the blocks are compiled more than once", len(all), len(c.lines))
	}
	if got := compileRecovering(c.src).lines(); !slices.Equal(got, c.lines) {
		t.Errorf("errors on lines %v, want %v", got, c.lines)
	}
}

// The errors of the methods are found PUB first, then PRI, each in the order
// of its text, whatever the order of the text.
func TestMethodErrorsAreFoundPubThenPri(t *testing.T) {
	src := "PRI helper | x\n  x := nosuch1\n\nPUB main | y\n  y := nosuch2\n  y := y +\n"
	if got, want := compileRecovering(src).lines(), []int{5, 6, 2}; !slices.Equal(got, want) {
		t.Errorf("errors on lines %v, want %v", got, want)
	}
}

// A method's locals are forgotten whether its compile ends in an error or not,
// so the next method does not see them.
func TestLocalsAreForgottenAfterAFailedMethod(t *testing.T) {
	c := compileSpin(lexText("PUB main | zlocal\n  zlocal := nosuch\n"), Options{}, nil)
	if c.err == nil {
		t.Fatal("the method compiled")
	}
	if _, ok := c.o.Symbols.Find("zlocal"); ok {
		t.Error("the failed method's local is still defined")
	}
}

// An error that a compile cannot go on from is returned as it is, with no
// statement passed over.
func TestAnErrorTheCompileCannotGoOnFromEndsIt(t *testing.T) {
	f := lexText("PUB main | x\n  x := nosuch1\n  x := nosuch2\n")
	told := 0
	c := compileSpinWith(f, spinConfig{report: func(*token.Error) bool { told++; return false }})
	if c.err == nil || c.err.Pos.Line != 2 || told != 1 {
		t.Errorf("error %v after %d reports, want the error of line 2 after one", c.err, told)
	}
}
