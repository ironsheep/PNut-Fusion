package cli_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// passedOver is src with each of stmts taken out of the line it is on, as the
// certification rewrites a statement that failed: its line stays, blank where
// the statement was, so the lines after it keep their numbers.
func passedOver(t *testing.T, src string, stmts ...string) string {
	t.Helper()
	for _, s := range stmts {
		if strings.Count(src, s) != 1 {
			t.Fatalf("the statement %q is not in the program once", s)
		}
		src = strings.Replace(src, s, "", 1)
	}
	return src
}

// rewrite is one step of a certification: a failed construct of top.spin2
// taken out. A statement is its text, taken out of its line; a construct of
// several lines is the span of them, from and to, numbered from 1, left blank.
type rewrite struct {
	stmt     string
	from, to int
	// old is a text of the program, which occurs once, written as with in
	// its place.
	old, with string
}

func stmt(s string) rewrite        { return rewrite{stmt: s} }
func blanked(from, to int) rewrite { return rewrite{from: from, to: to} }

// replaced is the rewrite that writes with where old is.
func replaced(old, with string) rewrite { return rewrite{old: old, with: with} }

// statements are the rewrites of the failed statements failed.
func statements(failed ...string) []rewrite {
	out := make([]rewrite, len(failed))
	for i, s := range failed {
		out[i] = stmt(s)
	}
	return out
}

func (r rewrite) apply(t *testing.T, src string) string {
	t.Helper()
	if r.stmt != "" {
		return passedOver(t, src, r.stmt)
	}
	if r.old != "" {
		if strings.Count(src, r.old) != 1 {
			t.Fatalf("the text %q is not in the program once", r.old)
		}
		return strings.Replace(src, r.old, r.with, 1)
	}
	lines := strings.Split(src, "\n")
	if r.from < 1 || r.to < r.from || r.to > len(lines) {
		t.Fatalf("no lines %d to %d in a program of %d", r.from, r.to, len(lines))
	}
	for i := r.from - 1; i < r.to; i++ {
		lines[i] = ""
	}
	return strings.Join(lines, "\n")
}

// rewriteChain is the list the program files, whose top.spin2 has the failed
// constructs steps, must report: the stderr of a default run of it, then of a
// default run with the first of steps taken out, and so on, each run
// reporting one error, until the program with every one taken out compiles.
func rewriteChain(t *testing.T, files testkit.Files, steps []rewrite, args ...string) string {
	t.Helper()
	var list strings.Builder
	for fixed := 0; fixed <= len(steps); fixed++ {
		step := maps.Clone(files)
		for _, r := range steps[:fixed] {
			step["top.spin2"] = r.apply(t, step["top.spin2"])
		}
		r := testkit.Run(testkit.Dir(t, step), append(args, "top.spin2")...)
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

// statementChain is rewriteChain for the program src alone, whose statements
// stmts fail.
func statementChain(t *testing.T, src string, failed []string, args ...string) string {
	t.Helper()
	return rewriteChain(t, testkit.Files{"top.spin2": src}, statements(failed...), args...)
}

// wantList runs the program files with --max-errors 0 and args, and checks
// that it fails with the list want, and writes no file.
func wantList(t *testing.T, files testkit.Files, want string, args ...string) {
	t.Helper()
	dir := testkit.Dir(t, files)
	r := testkit.Run(dir, append(append([]string{"-l", "-O", "-m", "--max-errors", "0"}, args...), "top.spin2")...)
	if r.Code != 1 || r.Stderr != want {
		t.Errorf("%v: exit %d, stderr\n got: %q\nwant: %q", args, r.Code, r.Stderr, want)
	}
	if got := existing(dir, "top.bin", "top.obj", "top.lst", "top.map"); len(got) != 0 {
		t.Errorf("%v: the failed build left %q", args, got)
	}
}

// Three statements of one method fail. Each is passed over as if its line
// were blank, and the method goes on to its next line, so each is reported, as
// the certification finds it, and the run writes no file. Under -u the list is
// the same.
func TestMaxErrorsPassesOverFailedStatements(t *testing.T) {
	src := "CON\n  A = 5\n\nPUB main() | x, y, z\n  x := nosuch1\n  y := 1\n  y := A +\n  z := 2\n  z := nosuch3 * 2\n  x := y + z\n"
	stmts := []string{"x := nosuch1", "y := A +", "z := nosuch3 * 2"}
	want := statementChain(t, src, stmts, "-q")
	dir := testkit.Dir(t, testkit.Files{"top.spin2": src})
	r := testkit.Run(dir, "-q", "-l", "-O", "-m", "--max-errors", "0", "top.spin2")
	if r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want)
	}
	if got := existing(dir, "top.bin", "top.obj", "top.lst", "top.map"); len(got) != 0 {
		t.Errorf("the failed build left %q", got)
	}
	if u := testkit.Run(dir, "-q", "-u", "--max-errors", "0", "top.spin2"); u.Code != 1 || u.Stderr != want {
		t.Errorf("-u: exit %d, stderr\n got: %q\nwant: %q", u.Code, u.Stderr, want)
	}
}

// Statements fail in blocks compiled more than once: an IF compiled on each
// pass of the REPEAT around it, a REPEAT's body, and a CASE's case, whose
// blocks are compiled on each of its two passes. Each failed statement is the
// only one of its block, which passing it over leaves empty. Each error is
// reported once, and none follows from another.
func TestMaxErrorsPassesOverStatementsOfBlocksCompiledAgain(t *testing.T) {
	src := "VAR\n  long x, y\n\nPUB main()\n  repeat 3\n    if x\n      x := nosuch1\n    y++\n" +
		"  repeat y\n    x := y +\n  case x\n    1: y := nosuch2\n    2: y := 3\n  x := nosuch3 * 2\n  y := x\n"
	stmts := []string{"x := nosuch1", "x := y +", "y := nosuch2", "x := nosuch3 * 2"}
	want := statementChain(t, src, stmts, "-q")
	r := testkit.Run(testkit.Dir(t, testkit.Files{"top.spin2": src}), "-q", "--max-errors", "0", "top.spin2")
	if r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want)
	}
}

// A program that recorded an error has no image: the program with the failed
// statement passed over is too large for the hub, which the compile does not
// report, since it makes no image to check.
func TestMaxErrorsMakesNoImageOfAProgramWithErrors(t *testing.T) {
	src := "VAR\n  long b[$3FFFE]\n\nPUB main() | x\n  x := nosuch\n"
	first := testkit.Run(testkit.Dir(t, testkit.Files{"top.spin2": src}), "-q", "top.spin2")
	repaired := testkit.Run(testkit.Dir(t, testkit.Files{"top.spin2": passedOver(t, src, "x := nosuch")}), "-q", "top.spin2")
	if first.Code != 1 || repaired.Code != 1 || !strings.Contains(repaired.Stderr, "exceeds 512KB hub RAM") {
		t.Fatalf("control: exit %d, %q; repaired exit %d, %q; want the statement's error, then the hub's",
			first.Code, first.Stderr, repaired.Code, repaired.Stderr)
	}
	r := testkit.Run(testkit.Dir(t, testkit.Files{"top.spin2": src}), "-q", "--max-errors", "0", "top.spin2")
	if r.Code != 1 || r.Stderr != first.Stderr {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, first.Stderr)
	}
}

// failedHeaders is a method whose IF, REPEAT and CASE fail in their headers.
// The IF's statement fails first, then its ELSEIF condition, and the whole
// IF, its ELSE arm included, is passed over; the REPEAT's count fails, and
// neither the NEXT in its block, which would be refused outside a REPEAT, nor
// the error after it is reported; the CASE's second value fails, and the
// error in its OTHER's block is not reported. After a failed IF in a REPEAT, a
// NEXT compiles.
const failedHeaders = "PUB main() | x, y\n" + //  1
	"  if x\n" + //                          2
	"    x := nosuch1\n" + //                3
	"  elseif nosuch2\n" + //                4
	"    y++\n" + //                         5
	"  else\n" + //                          6
	"    y := nosuch3\n" + //                7
	"  repeat nosuch4\n" + //                8
	"    next\n" + //                        9
	"    x := nosuch5\n" + //               10
	"  case x\n" + //                       11
	"    1: y := 2\n" + //                  12
	"    nosuch6: y := 3\n" + //            13
	"    other: y := nosuch7\n" + //        14
	"  repeat\n" + //                       15
	"    if nosuch8\n" + //                 16
	"      y++\n" + //                      17
	"    next\n" + //                       18
	"  x := nosuch9\n" //                   19

// A flow-control block whose header fails is passed over whole, as if its
// lines were blank: what its block holds is not compiled, so nothing in it is
// reported, and the blocks around it are left as they were, so a NEXT after
// it in a REPEAT compiles.
func TestMaxErrorsPassesOverAFailedHeaderWithItsBlock(t *testing.T) {
	steps := []rewrite{stmt("x := nosuch1"), blanked(2, 7), blanked(8, 10), blanked(11, 14), blanked(16, 17), stmt("x := nosuch9")}
	files := testkit.Files{"top.spin2": failedHeaders}
	want := rewriteChain(t, files, steps, "-q")
	if n := strings.Count(want, ":error:"); n != len(steps) {
		t.Fatalf("the chain has %d errors, want %d:\n%s", n, len(steps), want)
	}
	wantList(t, files, want, "-q")
}

// failedInline is a method with an inline block that fails, then a statement
// that compiles and one that fails, and a second method whose inline block
// has no END: the block runs to the end of the method, whose last line, in
// the next method's place, is where the missing END is reported.
const failedInline = "PUB main() | x\n" + //  1
	"  org\n" + //                     2
	"    mov x, #1\n" + //             3
	"    add x, #nosuch1\n" + //       4
	"  end\n" + //                     5
	"  x := 1\n" + //                  6
	"  x := nosuch2\n" + //            7
	"\n" + //                          8
	"PUB second() | y\n" + //          9
	"  orgh\n" + //                   10
	"    mov y, #1\n" + //            11
	"\n" + //                         12
	"PUB third() | z\n" + //          13
	"  z := nosuch3\n" //             14

// An inline block that fails is passed over to its END, or, with none, to
// the end of its method, and the method goes on after it.
func TestMaxErrorsPassesOverAFailedInlineBlock(t *testing.T) {
	steps := []rewrite{blanked(2, 5), stmt("x := nosuch2"), blanked(10, 11), stmt("z := nosuch3")}
	files := testkit.Files{"top.spin2": failedInline}
	wantList(t, files, rewriteChain(t, files, steps, "-q"), "-q")
}

// failedDebug is a method whose DEBUG statements fail only in a DEBUG build:
// one in a value, one after its record is entered, and one whose string runs
// on to the next line, where it fails. A statement after each fails in any
// build.
const failedDebug = "PUB main() | x\n" + //  1
	"  debug(udec(nosuch1))\n" + //   2
	"  x := nosuch2\n" + //           3
	"  debug(udec(x)) 5\n" + //       4
	"  x := nosuch3\n" + //           5
	"  debug(`abc\n" + //             6
	"  def`(nosuch4))\n" + //         7
	"  x := nosuch5\n" + //           8
	"  debug(udec(x))\n" //           9

// A DEBUG statement that fails is passed over to the last line its string
// runs on to, and the DEBUG statement after it compiles as it would with the
// failed ones blank. A build without DEBUG compiles no DEBUG statement, and
// reports the statements' errors alone.
func TestMaxErrorsPassesOverAFailedDebugStatement(t *testing.T) {
	files := testkit.Files{"top.spin2": failedDebug}
	debugSteps := []rewrite{
		stmt("debug(udec(nosuch1))"), stmt("x := nosuch2"), stmt("debug(udec(x)) 5"), stmt("x := nosuch3"),
		blanked(6, 7), stmt("x := nosuch5"),
	}
	wantList(t, files, rewriteChain(t, files, debugSteps, "-q", "-d"), "-q", "-d")

	// Without DEBUG the string's second line is a statement, which fails.
	plainSteps := []rewrite{stmt("x := nosuch2"), stmt("x := nosuch3"), stmt("def`(nosuch4))"), stmt("x := nosuch5")}
	wantList(t, files, rewriteChain(t, files, plainSteps, "-q"), "-q")
}

// A line that starts with a child's member the child does not have is passed
// over as a statement, whatever its indent: the ELSE after it, at the IF's
// indent, is still the IF's.
func TestMaxErrorsPassesOverALineThatNamesNoMember(t *testing.T) {
	top := "OBJ\n  k : \"kid\"\n\nPUB main() | x\n  if x\n    x++\n  k.nosuch1\n  else\n    x--\n  x := nosuch2\n"
	files := testkit.Files{"top.spin2": top, "kid.spin2": "CON\n  K = 3\n\nPUB go()\n"}
	wantList(t, files, rewriteChain(t, files, statements("k.nosuch1", "x := nosuch2"), "-q"), "-q")
}

// Methods are compiled PUB then PRI, each after the last one's errors: an
// error of a PRI above a PUB's is reported after it, and an error in each of
// three methods is reported.
func TestMaxErrorsReportsTheErrorsOfEveryMethod(t *testing.T) {
	for _, c := range []struct {
		src   string
		steps []string
	}{
		{"PRI helper() | x\n  x := nosuch1\n\nPUB main() | y\n  y := nosuch2\n", []string{"y := nosuch2", "x := nosuch1"}},
		{"CON\n  A = 5\n\nPUB main() | x\n  x := nosuch1\n\nPUB second() | y\n  y := A +\n\nPUB third() | z\n  z := nosuch3 * 2\n",
			[]string{"x := nosuch1", "y := A +", "z := nosuch3 * 2"}},
	} {
		files := testkit.Files{"top.spin2": c.src}
		wantList(t, files, statementChain(t, c.src, c.steps, "-q"), "-q")
	}
}

// threeBodyErrors is a program whose method has three statements that fail.
const threeBodyErrors = "PUB main() | x, y\n  x := nosuch1\n  y := 1\n  y := x +\n  x := nosuch3 * 2\n"

var threeBodyStatements = []string{"x := nosuch1", "y := x +", "x := nosuch3 * 2"}

// Body errors are written in the --diagnostics form chosen.
func TestMaxErrorsWritesBodyErrorsInTheChosenForm(t *testing.T) {
	files := testkit.Files{"top.spin2": threeBodyErrors}
	want := statementChain(t, threeBodyErrors, threeBodyStatements, "-q", "--diagnostics", "gcc")
	if strings.Count(want, ": error: ") != 3 {
		t.Fatalf("the chain is not three gcc diagnostics:\n%s", want)
	}
	wantList(t, files, want, "-q", "--diagnostics", "gcc")
}

// A limit of 2 reports the first two body errors, and the limit line when a
// third is found; on a program with two, the list alone.
func TestMaxErrorsStopsAtTheLimitInABody(t *testing.T) {
	chain := statementChain(t, threeBodyErrors, threeBodyStatements, "-q")
	lines := strings.SplitAfter(chain, "\n")
	if len(lines) != 4 || lines[3] != "" {
		t.Fatalf("the chain is not three lines:\n%q", chain)
	}
	firstTwo := lines[0] + lines[1]
	r := testkit.Run(testkit.Dir(t, testkit.Files{"top.spin2": threeBodyErrors}), "-q", "--max-errors", "2", "top.spin2")
	if want := firstTwo + "pnuts: Stopped after 2 errors; use --max-errors 0 to report them all\r\n"; r.Code != 1 || r.Stderr != want {
		t.Errorf("three errors: exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want)
	}

	two := passedOver(t, threeBodyErrors, "x := nosuch3 * 2")
	if want := statementChain(t, two, threeBodyStatements[:2], "-q"); want != firstTwo {
		t.Fatalf("the two-error program's chain %q, want %q", want, firstTwo)
	}
	r = testkit.Run(testkit.Dir(t, testkit.Files{"top.spin2": two}), "-q", "--max-errors", "2", "top.spin2")
	if r.Code != 1 || r.Stderr != firstTwo {
		t.Errorf("two errors: exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, firstTwo)
	}
}

// Under -u, errors in a method removal would drop, the program's only
// errors, are reported as without -u, and nothing is written.
func TestMaxErrorsUnderUnusedReportsAnUnusedMethodsErrors(t *testing.T) {
	src := "PUB main() | x\n  x := 1\n\nPRI unused() | y\n  y := nosuch1\n  y := y +\n"
	files := testkit.Files{"top.spin2": src}
	want := statementChain(t, src, []string{"y := nosuch1", "y := y +"}, "-q")
	wantList(t, files, want, "-q")
	wantList(t, files, want, "-q", "-u")
}

// treeFiles is every file under dir, with its bytes, by its path there.
func treeFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		out[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A child served from the object cache and a sibling whose body fails: the
// build reports the sibling's errors and leaves the cache as it was, and the
// next good build verifies against an uncached build.
func TestMaxErrorsLeavesTheCacheWithABodyError(t *testing.T) {
	top := "OBJ\n  a : \"a\"\n  b : \"b\"\n\nPUB main()\n  a.go()\n  b.go()\n"
	good := "PUB go() | x\n  x := 1\n  x := 2\n"
	bad := "PUB go() | x\n  x := nosuch1\n  x := x +\n"
	dir := testkit.Dir(t, testkit.Files{"top.spin2": top, "a.spin2": good, "b.spin2": good})
	tree := testkit.NewCacheTree(t, dir)
	if first := tree.Build(testkit.Cold, "top.spin2"); first.Code != 0 || len(tree.Entries("", ".bin")) != 2 {
		t.Fatalf("the first build: exit %d, %d entries; want 0 and both children stored\n%s",
			first.Code, len(tree.Entries("", ".bin")), first.Stderr)
	}
	cached := treeFiles(t, tree.CacheDir)

	tree.Rewrite("b.spin2", []byte(bad))
	failed := tree.Build(testkit.Warm, "top.spin2", "--max-errors", "0")
	if failed.Code != 1 || strings.Count(failed.Stderr, ":error:") != 2 || !strings.Contains(failed.Stderr, "b.spin2:") {
		t.Errorf("the failed build: exit %d, stderr %q; want b's two errors", failed.Code, failed.Stderr)
	}
	if !maps.Equal(treeFiles(t, tree.CacheDir), cached) {
		t.Error("the failed build changed the cache")
	}

	tree.Rewrite("b.spin2", []byte(good))
	if next := tree.Build(testkit.Warm, "top.spin2", "--max-errors", "0", "--cache-verify"); next.Code != 0 {
		t.Errorf("the next good build: exit %d\n%s", next.Code, next.Stderr)
	}
}
