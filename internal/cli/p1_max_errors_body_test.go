package cli_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// p1RewriteChain is the list the P1 program files, whose top.spin has the
// failed constructs steps, must report: the stderr of a default run of it,
// then of a default run with the first of steps taken out, and so on, each run
// reporting one error, until the program with every one taken out compiles.
func p1RewriteChain(t *testing.T, files testkit.Files, steps []rewrite, args ...string) string {
	t.Helper()
	var list strings.Builder
	for fixed := 0; fixed <= len(steps); fixed++ {
		step := maps.Clone(files)
		for _, r := range steps[:fixed] {
			step["top.spin"] = r.apply(t, step["top.spin"])
		}
		r := testkit.Run(testkit.Dir(t, step), append(args, "top.spin")...)
		if fixed == len(steps) {
			if r.Code != 0 {
				t.Fatalf("the program with every failed construct taken out fails:\n%s", r.Stderr)
			}
			break
		}
		if n := strings.Count(r.Stderr, ":error:") + strings.Count(r.Stderr, ": error:"); r.Code != 1 || n != 1 {
			t.Fatalf("a default run with %d taken out: exit %d, want one error:\n%s", fixed, r.Code, r.Stderr)
		}
		list.WriteString(r.Stderr)
	}
	return list.String()
}

// p1WantList runs the P1 program files with --max-errors 0 and args, and
// checks that it fails with the list want, and writes no file.
func p1WantList(t *testing.T, files testkit.Files, want string, args ...string) {
	t.Helper()
	dir := testkit.Dir(t, files)
	r := testkit.Run(dir, append(append([]string{"-l", "-m", "--max-errors", "0"}, args...), "top.spin")...)
	if r.Code != 1 || r.Stderr != want {
		t.Errorf("%v: exit %d, stderr\n got: %q\nwant: %q", args, r.Code, r.Stderr, want)
	}
	if got := existing(dir, "top.binary", "top.lst", "top.map"); len(got) != 0 {
		t.Errorf("%v: the failed build left %q", args, got)
	}
}

// Three statements of one method fail. Each is passed over as if its line were
// blank, and the method goes on to its next line, so each is reported, as a
// default run of the program with the ones before it repaired reports it, and
// the run writes no file. Under -u the list is the same.
func TestP1MaxErrorsPassesOverFailedStatements(t *testing.T) {
	src := "CON\n  A = 5\n\nPUB main | x, y, z\n  x := nosuch1\n  y := 1\n  y := A +\n  z := 2\n  z := nosuch3 * 2\n  x := y + z\n"
	files := testkit.Files{"top.spin": src}
	want := p1RewriteChain(t, files, statements("x := nosuch1", "y := A +", "z := nosuch3 * 2"), "-q")
	if strings.Count(want, "error") != 3 {
		t.Fatalf("the chain is not three errors:\n%s", want)
	}
	p1WantList(t, files, want, "-q")
	p1WantList(t, files, want, "-q", "-u")
}

// Statements fail in blocks compiled more than once: an IF compiled on each
// pass of the REPEAT around it, a REPEAT's body, and a CASE's arm, whose
// bodies are compiled on each of its two readings. Each failed statement is
// the only one of its block, which passing it over leaves empty. Each error is
// reported once.
func TestP1MaxErrorsPassesOverStatementsOfBlocksCompiledAgain(t *testing.T) {
	src := "VAR\n  long x, y\n\nPUB main\n  repeat 3\n    if x\n      x := nosuch1\n    y++\n" +
		"  repeat y\n    x := y +\n  case x\n    1: y := nosuch2\n    2: y := 3\n  x := nosuch3 * 2\n  y := x\n"
	files := testkit.Files{"top.spin": src}
	want := p1RewriteChain(t, files, statements("x := nosuch1", "x := y +", "y := nosuch2", "x := nosuch3 * 2"), "-q")
	if strings.Count(want, "error") != 4 {
		t.Fatalf("the chain is not four errors:\n%s", want)
	}
	p1WantList(t, files, want, "-q")
}

// p1FailedHeaders is a method whose IF, REPEAT and CASE fail in their headers.
// The IF's statement fails first, then its ELSEIF condition, and the whole IF,
// its ELSE arm included, is passed over; the REPEAT's count fails, and neither
// the NEXT in its block, which would be refused outside a REPEAT, nor the error
// after it is reported; the CASE's second value fails, and the error in its
// OTHER's block is not reported. After a failed IF in a REPEAT, a NEXT
// compiles.
const p1FailedHeaders = "PUB main | x, y\n" + // 1
	"  if x\n" + //                              2
	"    x := nosuch1\n" + //                    3
	"  elseif nosuch2\n" + //                    4
	"    y++\n" + //                             5
	"  else\n" + //                              6
	"    y := nosuch3\n" + //                    7
	"  repeat nosuch4\n" + //                    8
	"    next\n" + //                            9
	"    x := nosuch5\n" + //                   10
	"  case x\n" + //                           11
	"    1: y := 2\n" + //                      12
	"    nosuch6: y := 3\n" + //                13
	"    other: y := nosuch7\n" + //            14
	"  repeat\n" + //                           15
	"    if nosuch8\n" + //                     16
	"      y++\n" + //                          17
	"    next\n" + //                           18
	"  x := nosuch9\n" //                       19

// A flow-control block whose header fails is passed over whole, as if its
// lines were blank: what its block holds is not compiled, so nothing in it is
// reported, and the blocks around it are left as they were, so a NEXT after it
// in a REPEAT compiles.
func TestP1MaxErrorsPassesOverAFailedHeaderWithItsBlock(t *testing.T) {
	steps := []rewrite{stmt("x := nosuch1"), blanked(2, 7), blanked(8, 10), blanked(11, 14), blanked(16, 17), stmt("x := nosuch9")}
	files := testkit.Files{"top.spin": p1FailedHeaders}
	want := p1RewriteChain(t, files, steps, "-q")
	if n := strings.Count(want, "error"); n != len(steps) {
		t.Fatalf("the chain has %d errors, want %d:\n%s", n, len(steps), want)
	}
	p1WantList(t, files, want, "-q")
}

// A REPEAT whose header fails, in a REPEAT, takes its NEXT with it: the NEXT
// after it is the outer REPEAT's, which still owns it, and compiles.
func TestP1MaxErrorsKeepsTheBlocksAroundAFailedHeader(t *testing.T) {
	src := "PUB main | x\n  repeat\n    repeat nosuch1\n      quit\n    next\n  x := nosuch2\n"
	files := testkit.Files{"top.spin": src}
	want := p1RewriteChain(t, files, []rewrite{blanked(3, 4), stmt("x := nosuch2")}, "-q")
	p1WantList(t, files, want, "-q")
}

// The errors of the methods are found PUB first, then PRI: an error of a PRI
// above a PUB's is reported after it, and an error in each of three methods is
// reported.
func TestP1MaxErrorsReportsTheErrorsOfEveryMethod(t *testing.T) {
	for _, c := range []struct {
		src   string
		steps []string
	}{
		{"PRI helper | x\n  x := nosuch1\n\nPUB main | y\n  y := nosuch2\n", []string{"y := nosuch2", "x := nosuch1"}},
		{"CON\n  A = 5\n\nPUB main | x\n  x := nosuch1\n\nPUB second | y\n  y := A +\n\nPUB third | z\n  z := nosuch3 * 2\n",
			[]string{"x := nosuch1", "y := A +", "z := nosuch3 * 2"}},
	} {
		files := testkit.Files{"top.spin": c.src}
		p1WantList(t, files, p1RewriteChain(t, files, statements(c.steps...), "-q"), "-q")
	}
}

// Under -u, errors in a method removal would drop, the program's only errors,
// are reported as without -u, and nothing is written.
func TestP1MaxErrorsUnderUnusedReportsAnUnusedMethodsErrors(t *testing.T) {
	src := "PUB main | x\n  x := 1\n\nPRI unused | y\n  y := nosuch1\n  y := y +\n"
	files := testkit.Files{"top.spin": src}
	want := p1RewriteChain(t, files, statements("y := nosuch1", "y := y +"), "-q")
	p1WantList(t, files, want, "-q")
	p1WantList(t, files, want, "-q", "-u")
}

// With the limit a default run has, a program of several body errors reports
// the first alone: the error a repaired-nothing run reports.
func TestP1BodyErrorsAtLimitOneReportTheFirstAlone(t *testing.T) {
	src := "PUB main | x, y\n  x := nosuch1\n  y := x +\n"
	want := p1RewriteChain(t, testkit.Files{"top.spin": src}, statements("x := nosuch1", "y := x +"), "-q")
	r := testkit.Run(testkit.Dir(t, testkit.Files{"top.spin": src}), "-q", "top.spin")
	if r.Code != 1 || !strings.HasPrefix(want, r.Stderr) || strings.Count(r.Stderr, "error") != 1 {
		t.Errorf("exit %d, stderr %q; want the first error of %q", r.Code, r.Stderr, want)
	}
}
