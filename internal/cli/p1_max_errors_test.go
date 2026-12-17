package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A P1 program whose top object declares three children, each with one error:
// a and c in a method body, found as each finishes, and b in a CON block,
// found in its first pass. The fixed text of each compiles.
const (
	p1MultiTop = "OBJ\n  a : \"a\"\n  b : \"b\"\n  c : \"c\"\n\nPUB main\n  a.go\n  b.go\n  c.go\n"

	p1MultiA      = "PUB go | x\n\n  x := missing_a\n"
	p1MultiAFixed = "PUB go | x\n\n  x := 1\n"
	p1MultiB      = "CON\n  K = 5 *\n\nPUB go\n"
	p1MultiBFixed = "CON\n  K = 5 * 2\n\nPUB go\n"
	p1MultiC      = "PUB go | y\n\n\n\n  y := missing_c\n"
	p1MultiCFixed = "PUB go | y\n\n\n\n  y := 1\n"
)

// p1MultiFiles are the files of the three-error P1 program with the first
// fixed children repaired, as the certification of its list rewrites it one
// error at a time.
func p1MultiFiles(fixed int) testkit.Files {
	files := testkit.Files{"top.spin": p1MultiTop, "a.spin": p1MultiA, "b.spin": p1MultiB, "c.spin": p1MultiC}
	repaired := []struct{ name, text string }{{"a.spin", p1MultiAFixed}, {"b.spin", p1MultiBFixed}, {"c.spin", p1MultiCFixed}}
	for _, r := range repaired[:fixed] {
		files[r.name] = r.text
	}
	return files
}

// p1Chain is the stderr of each default run of the program files makes, which
// reports its first error, then of a default run with that error repaired, and
// so on until the program compiles: one entry for each error.
func p1Chain(t *testing.T, files func(fixed int) testkit.Files, args ...string) []string {
	t.Helper()
	var runs []string
	for fixed := 0; ; fixed++ {
		r := testkit.Run(testkit.Dir(t, files(fixed)), append(args, "top.spin")...)
		if r.Code == 0 {
			if fixed != 3 {
				t.Fatalf("the program compiled with %d of its 3 errors repaired", fixed)
			}
			return runs
		}
		if fixed == 3 {
			t.Fatalf("the repaired program fails:\n%s", r.Stderr)
		}
		if strings.Count(r.Stderr, ":error:")+strings.Count(r.Stderr, ": error:") != 1 {
			t.Fatalf("a default run with %d repaired reported other than one error:\n%s", fixed, r.Stderr)
		}
		runs = append(runs, r.Stderr)
	}
}

// With --max-errors 0 every error of a P1 compile is reported, each as a
// default run reports it alone, in the order the compile finds them, which is
// the order the certification finds them in; the run fails and writes no file.
func TestP1MaxErrorsZeroReportsEveryError(t *testing.T) {
	want := strings.Join(p1Chain(t, p1MultiFiles, "-q"), "")
	dir := testkit.Dir(t, p1MultiFiles(0))
	r := testkit.Run(dir, "-q", "-l", "-m", "--max-errors", "0", "top.spin")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	if r.Stderr != want {
		t.Errorf("stderr\n got: %q\nwant: %q", r.Stderr, want)
	}
	if lines := wroteLines(r.Stdout); len(lines) != 0 {
		t.Errorf("a failed build announced %q", lines)
	}
	if got := existing(dir, "top.binary", "top.lst", "top.map"); len(got) != 0 {
		t.Errorf("the failed build left %q", got)
	}
}

// With a limit of 2 the P1 compile stops at the third error, which it leaves
// out, and says so on stderr after the last diagnostic, with or without -q,
// under the name the command was invoked as. A limit the program's errors do
// not reach adds no line.
func TestP1MaxErrorsStopsAtTheLimitAndSaysSo(t *testing.T) {
	chain := p1Chain(t, p1MultiFiles, "-q")
	for _, quiet := range []bool{true, false} {
		for _, program := range []string{"pnuts", "pnut-fusion"} {
			args := []string{"--max-errors", "2", "top.spin"}
			if quiet {
				args = append([]string{"-q"}, args...)
			}
			r := testkit.Invocation{Dir: testkit.Dir(t, p1MultiFiles(0)), Program: program}.Run(args...)
			want := chain[0] + chain[1] + program + ": Stopped after 2 errors; use --max-errors 0 to report them all\r\n"
			if r.Code != 1 || r.Stderr != want {
				t.Errorf("quiet %v, %s: exit %d, stderr\n got: %q\nwant: %q", quiet, program, r.Code, r.Stderr, want)
			}
		}
	}
	for _, limit := range []string{"3", "4"} {
		r := testkit.Run(testkit.Dir(t, p1MultiFiles(0)), "-q", "--max-errors", limit, "top.spin")
		if want := strings.Join(chain, ""); r.Code != 1 || r.Stderr != want {
			t.Errorf("--max-errors %s on three errors: exit %d, stderr\n got: %q\nwant: %q", limit, r.Code, r.Stderr, want)
		}
	}
}

// On P1 too, --max-errors 1 is the default: the same streams and exit code as
// no option, which report the first error alone.
func TestP1MaxErrorsOneIsTheDefault(t *testing.T) {
	plain := testkit.Run(testkit.Dir(t, p1MultiFiles(0)), "top.spin")
	one := testkit.Run(testkit.Dir(t, p1MultiFiles(0)), "--max-errors", "1", "top.spin")
	if plain.Code != 1 || plain.Stderr != p1Chain(t, p1MultiFiles)[0] {
		t.Fatalf("the default run: exit %d, stderr %q; want the first error alone", plain.Code, plain.Stderr)
	}
	if one.Code != plain.Code || one.Stderr != plain.Stderr {
		t.Errorf("--max-errors 1: exit %d, stderr %q; want exit %d, stderr %q", one.Code, one.Stderr, plain.Code, plain.Stderr)
	}
	// The command line differs in the banner's echo of it, and nowhere else.
	if want := strings.Replace(plain.Stdout, "top.spin", "--max-errors 1 top.spin", 1); one.Stdout != want {
		t.Errorf("--max-errors 1: stdout\n got: %q\nwant: %q", one.Stdout, want)
	}
}

// Each P1 error is written in the --diagnostics form chosen.
func TestP1MaxErrorsWritesEachErrorInTheChosenForm(t *testing.T) {
	want := strings.Join(p1Chain(t, p1MultiFiles, "-q", "--diagnostics", "gcc"), "")
	r := testkit.Run(testkit.Dir(t, p1MultiFiles(0)), "-q", "--diagnostics", "gcc", "--max-errors", "0", "top.spin")
	if r.Code != 1 || r.Stderr != want || strings.Count(r.Stderr, ": error: ") != 3 {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want)
	}
}

// Under -u the P1 program's errors are the analysis compile's, reported as a
// build without -u reports them; nothing more is compiled and nothing written.
func TestP1MaxErrorsUnderUnusedReportsTheSameList(t *testing.T) {
	want := testkit.Run(testkit.Dir(t, p1MultiFiles(0)), "-q", "--max-errors", "0", "top.spin")
	dir := testkit.Dir(t, p1MultiFiles(0))
	r := testkit.Run(dir, "-q", "-u", "--max-errors", "0", "top.spin")
	if want.Code != 1 || strings.Count(want.Stderr, ":error:") != 3 {
		t.Fatalf("without -u: exit %d, stderr %q; want the three errors", want.Code, want.Stderr)
	}
	if r.Code != want.Code || r.Stderr != want.Stderr || r.Stdout != want.Stdout {
		t.Errorf("-u: exit %d, stderr %q, stdout %q\nwant exit %d, stderr %q, stdout %q",
			r.Code, r.Stderr, r.Stdout, want.Code, want.Stderr, want.Stdout)
	}
	if got := existing(dir, "top.binary"); len(got) != 0 {
		t.Errorf("-u left %q", got)
	}
}

// A P1 compile prints the preprocessor's messages of every file it loaded
// first, as it prints them before its one error, and then its errors, in the
// order found: a message of b comes before a's error.
func TestP1MaxErrorsPrintsTheMessagesFirst(t *testing.T) {
	// The b with its error carries the warning; the repaired b does not.
	warned := func(fixed int) testkit.Files {
		files := p1MultiFiles(fixed)
		if fixed < 2 {
			files["b.spin"] = "' b\n#define TWICE 1\n#define TWICE 2\n" + files["b.spin"]
		}
		return files
	}
	chain := p1Chain(t, warned, "-q")
	warning, errB, ok := strings.Cut(chain[1], "\r\n")
	if !ok || !strings.Contains(warning, "warning") || strings.Contains(chain[0]+chain[2], "warning") {
		t.Fatalf("the chain: %q; want b's run alone to carry a warning, on its first line", chain)
	}
	r := testkit.Run(testkit.Dir(t, warned(0)), "-q", "--max-errors", "0", "top.spin")
	if want := warning + "\r\n" + chain[0] + errB + chain[2]; r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want)
	}
}

// A P1 build that fails stores nothing in the object cache, not even a child
// that compiled after the one that failed; the next good build fills it, and
// verifies against an uncached build.
func TestP1MaxErrorsStoresNothingInTheCache(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": p1MultiTop, "a.spin": p1MultiA, "b.spin": p1MultiBFixed, "c.spin": p1MultiCFixed})
	tree := testkit.NewCacheTree(t, dir)
	failed := tree.Run("-q", "--max-errors", "0", "--cache", "--cache-clear", "--cache-dir", tree.CacheDir, "top.spin")
	if failed.Code != 1 || strings.Count(failed.Stderr, ":error:") != 1 {
		t.Fatalf("exit %d, stderr %q; want a's error alone", failed.Code, failed.Stderr)
	}
	if got := tree.Entries("", ".bin"); len(got) != 0 {
		t.Errorf("the failed build stored %q", got)
	}
	tree.Rewrite("a.spin", []byte(p1MultiAFixed))
	good := tree.Run("-q", "--max-errors", "0", "--cache", "--cache-dir", tree.CacheDir, "--cache-verify", "top.spin")
	if good.Code != 0 || !strings.Contains(good.Stdout, "Object cache: 0 hit(s), 3 miss(es)") {
		t.Errorf("the good build: exit %d; want 0 and every child compiled\n%s", good.Code, output(good))
	}
	if got := tree.Entries("", ".bin"); len(got) != 3 {
		t.Errorf("the good build stored %q, want its three children", got)
	}
}

// An object two parents declare compiles for each, and finds its error for
// each: the error is the same report, made once.
func TestP1MaxErrorsReportsAnErrorOnce(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin": "OBJ\n  p : \"p\"\n  q : \"q\"\n\nPUB main\n  p.go\n  q.go\n",
		"p.spin":   "OBJ\n  a : \"a\"\n\nPUB go\n  a.go\n",
		"q.spin":   "OBJ\n  a : \"a\"\n\nPUB go\n  a.go\n",
		"a.spin":   p1MultiA,
	})
	want := testkit.Run(dir, "-q", "top.spin")
	r := testkit.Run(dir, "-q", "--max-errors", "0", "top.spin")
	if want.Code != 1 || r.Code != 1 || r.Stderr != want.Stderr {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want.Stderr)
	}
}
