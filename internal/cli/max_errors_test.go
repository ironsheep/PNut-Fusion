package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A program whose top object declares three children, each with one error:
// a and c in a method body, found as each finishes, and b in a CON block,
// found in its first pass. The fixed text of each compiles.
const (
	multiTop = "OBJ\n  a : \"a\"\n  b : \"b\"\n  c : \"c\"\n\nPUB main()\n  a.go()\n  b.go()\n  c.go()\n"

	multiA      = "PUB go() | x\n\n  x := missing_a\n"
	multiAFixed = "PUB go() | x\n\n  x := 1\n"
	multiB      = "CON\n  K = 5 *\n\nPUB go()\n"
	multiBFixed = "CON\n  K = 5 * 2\n\nPUB go()\n"
	multiC      = "PUB go() | y\n\n\n\n  y := missing_c\n"
	multiCFixed = "PUB go() | y\n\n\n\n  y := 1\n"
)

// multiProgram is the three-error program with the first fixed children
// repaired, as the certification of its list rewrites it one error at a time.
func multiProgram(t *testing.T, fixed int) string {
	t.Helper()
	files := testkit.Files{"top.spin2": multiTop, "a.spin2": multiA, "b.spin2": multiB, "c.spin2": multiC}
	repaired := []struct{ name, text string }{{"a.spin2", multiAFixed}, {"b.spin2", multiBFixed}, {"c.spin2", multiCFixed}}
	for _, r := range repaired[:fixed] {
		files[r.name] = r.text
	}
	return testkit.Dir(t, files)
}

// chainStderr is the list the three-error program must report: the stderr of
// a default run, which reports the first error, then of a default run with
// that error repaired, and so on until the program compiles.
func chainStderr(t *testing.T, args ...string) string {
	t.Helper()
	var list strings.Builder
	for fixed := 0; ; fixed++ {
		r := testkit.Run(multiProgram(t, fixed), append(args, "top.spin2")...)
		if r.Code == 0 {
			if fixed != 3 {
				t.Fatalf("the program compiled with %d of its 3 errors repaired", fixed)
			}
			return list.String()
		}
		if fixed == 3 {
			t.Fatalf("the repaired program fails:\n%s", r.Stderr)
		}
		if strings.Count(r.Stderr, ":error:")+strings.Count(r.Stderr, ": error:") != 1 {
			t.Fatalf("a default run with %d repaired reported other than one error:\n%s", fixed, r.Stderr)
		}
		list.WriteString(r.Stderr)
	}
}

// With --max-errors 0 every error is reported, each as a default run reports
// it alone, in the order the compile finds them, which is the order the
// certification finds them in; the run fails and writes no file.
func TestMaxErrorsZeroReportsEveryError(t *testing.T) {
	want := chainStderr(t, "-q")
	dir := multiProgram(t, 0)
	r := testkit.Run(dir, "-q", "-l", "-O", "-m", "--max-errors", "0", "top.spin2")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	if r.Stderr != want {
		t.Errorf("stderr\n got: %q\nwant: %q", r.Stderr, want)
	}
	if lines := wroteLines(r.Stdout); len(lines) != 0 {
		t.Errorf("a failed build announced %q", lines)
	}
	if got := existing(dir, "top.bin", "top.obj", "top.lst", "top.map"); len(got) != 0 {
		t.Errorf("the failed build left %q", got)
	}
}

// With a limit of 2 the compile stops at the third error, which it leaves out,
// and says so on stderr after the last diagnostic, with or without -q, under
// the name the command was invoked as. A limit the program's errors do not
// reach adds no line.
func TestMaxErrorsStopsAtTheLimitAndSaysSo(t *testing.T) {
	chain := chainStderr(t, "-q")
	cut := strings.Index(chain, "c.spin2")
	if cut < 0 {
		t.Fatalf("the chain names no c.spin2 error:\n%s", chain)
	}
	firstTwo := chain[:cut]
	for _, quiet := range []bool{true, false} {
		for _, program := range []string{"pnuts", "pnut-fusion"} {
			args := []string{"--max-errors", "2", "top.spin2"}
			if quiet {
				args = append([]string{"-q"}, args...)
			}
			r := testkit.Invocation{Dir: multiProgram(t, 0), Program: program}.Run(args...)
			want := firstTwo + program + ": Stopped after 2 errors; use --max-errors 0 to report them all\r\n"
			if r.Code != 1 || r.Stderr != want {
				t.Errorf("quiet %v, %s: exit %d, stderr\n got: %q\nwant: %q", quiet, program, r.Code, r.Stderr, want)
			}
		}
	}
	for _, limit := range []string{"3", "4"} {
		r := testkit.Run(multiProgram(t, 0), "-q", "--max-errors", limit, "top.spin2")
		if r.Code != 1 || r.Stderr != chain {
			t.Errorf("--max-errors %s on three errors: exit %d, stderr\n got: %q\nwant: %q", limit, r.Code, r.Stderr, chain)
		}
	}
}

// --max-errors 1 is the default: the same streams and exit code as no option,
// which report the first error alone.
func TestMaxErrorsOneIsTheDefault(t *testing.T) {
	plain := testkit.Run(multiProgram(t, 0), "top.spin2")
	one := testkit.Run(multiProgram(t, 0), "--max-errors", "1", "top.spin2")
	if plain.Code != 1 || plain.Stderr != chainStderr(t)[:len(plain.Stderr)] || strings.Contains(plain.Stderr, "b.spin2") {
		t.Fatalf("the default run: exit %d, stderr %q; want the first error alone", plain.Code, plain.Stderr)
	}
	if one.Code != plain.Code || one.Stderr != plain.Stderr {
		t.Errorf("--max-errors 1: exit %d, stderr %q; want exit %d, stderr %q", one.Code, one.Stderr, plain.Code, plain.Stderr)
	}
	// The command line differs in the banner's echo of it, and nowhere else.
	if want := strings.Replace(plain.Stdout, "top.spin2", "--max-errors 1 top.spin2", 1); one.Stdout != want {
		t.Errorf("--max-errors 1: stdout\n got: %q\nwant: %q", one.Stdout, want)
	}
}

// Each error is written in the --diagnostics form chosen.
func TestMaxErrorsWritesEachErrorInTheChosenForm(t *testing.T) {
	want := chainStderr(t, "-q", "--diagnostics", "gcc")
	r := testkit.Run(multiProgram(t, 0), "-q", "--diagnostics", "gcc", "--max-errors", "0", "top.spin2")
	if r.Code != 1 || r.Stderr != want || strings.Count(r.Stderr, ": error: ") != 3 {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want)
	}
}

// Under -u the program's errors are the analysis compile's, reported as a
// build without -u reports them; nothing more is compiled and nothing written.
func TestMaxErrorsUnderUnusedReportsTheSameList(t *testing.T) {
	want := testkit.Run(multiProgram(t, 0), "-q", "--max-errors", "0", "top.spin2")
	dir := multiProgram(t, 0)
	r := testkit.Run(dir, "-q", "-u", "--max-errors", "0", "top.spin2")
	if r.Code != want.Code || r.Stderr != want.Stderr || r.Stdout != want.Stdout {
		t.Errorf("-u: exit %d, stderr %q, stdout %q\nwant exit %d, stderr %q, stdout %q",
			r.Code, r.Stderr, r.Stdout, want.Code, want.Stderr, want.Stdout)
	}
	if got := existing(dir, "top.bin"); len(got) != 0 {
		t.Errorf("-u left %q", got)
	}
}

// Each error is printed as the compile finds it, so it comes before the
// messages of an object file loaded after it. A file that fails to
// preprocess ends the compile there, as it ends it alone: its messages are
// the last thing printed, and the object after it is not compiled.
func TestMaxErrorsPrintsEachErrorAsItIsFound(t *testing.T) {
	broken := "#error b cannot be built\nPUB go()\n"
	files := testkit.Files{"top.spin2": multiTop, "a.spin2": multiA, "b.spin2": broken, "c.spin2": multiC}
	first := testkit.Run(testkit.Dir(t, files), "-q", "top.spin2")
	files["a.spin2"] = multiAFixed
	second := testkit.Run(testkit.Dir(t, files), "-q", "top.spin2")
	if first.Code != 1 || second.Code != 1 || !strings.HasPrefix(first.Stderr, "a.spin2:") || !strings.HasPrefix(second.Stderr, "b.spin2:") {
		t.Fatalf("the chain: exit %d, %q; then exit %d, %q", first.Code, first.Stderr, second.Code, second.Stderr)
	}
	files["a.spin2"] = multiA
	r := testkit.Run(testkit.Dir(t, files), "-q", "--max-errors", "0", "top.spin2")
	if want := first.Stderr + second.Stderr; r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want)
	}
}

// A build that fails stores nothing in the object cache, not even a child
// that compiled after the one that failed; the next good build fills it, and
// verifies against an uncached build.
func TestMaxErrorsStoresNothingInTheCache(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": multiTop, "a.spin2": multiA, "b.spin2": multiBFixed, "c.spin2": multiCFixed})
	tree := testkit.NewCacheTree(t, dir)
	failed := tree.Build(testkit.Cold, "top.spin2", "--max-errors", "0")
	if failed.Code != 1 || strings.Count(failed.Stderr, ":error:") != 1 {
		t.Fatalf("exit %d, stderr %q; want a's error alone", failed.Code, failed.Stderr)
	}
	if got := tree.Entries("", ".bin"); len(got) != 0 {
		t.Errorf("the failed build stored %q", got)
	}
	tree.Rewrite("a.spin2", []byte(multiAFixed))
	good := tree.Build(testkit.Warm, "top.spin2", "--max-errors", "0", "--cache-verify")
	if good.Code != 0 || good.Misses != 3 {
		t.Errorf("the good build: exit %d, %d miss(es); want 0 and every child compiled\n%s", good.Code, good.Misses, good.Stderr)
	}
	if got := tree.Entries("", ".bin"); len(got) != 3 {
		t.Errorf("the good build stored %q, want its three children", got)
	}
}

// An object declared twice compiles twice, and finds its error twice: the
// error is the same report, made once.
func TestMaxErrorsReportsAnErrorOnce(t *testing.T) {
	top := "OBJ\n  a1 : \"a\"\n  a2 : \"a\"\n\nPUB main()\n  a1.go()\n  a2.go()\n"
	dir := testkit.Dir(t, testkit.Files{"top.spin2": top, "a.spin2": multiA})
	want := testkit.Run(dir, "-q", "top.spin2")
	r := testkit.Run(dir, "-q", "--max-errors", "0", "top.spin2")
	if want.Code != 1 || r.Code != 1 || r.Stderr != want.Stderr {
		t.Errorf("exit %d, stderr\n got: %q\nwant: %q", r.Code, r.Stderr, want.Stderr)
	}
}

// A count that is not a decimal number is refused, on either chip, as -M
// refuses a size: before anything is compiled.
func TestMaxErrorsRefusesWhatIsNotACount(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": multiAFixed, "top.spin": "PUB go\n"})
	for _, source := range []string{"top.spin2", "top.spin"} {
		for _, value := range []string{"-1", "x"} {
			r := testkit.Run(dir, "--max-errors", value, source)
			want := "pnuts: error: option '--max-errors <n>' argument '" + value + "' is invalid. Allowed counts are 0 (no limit) and up.\n"
			if r.Code != 1 || r.Stderr != want {
				t.Errorf("%s --max-errors %s: exit %d, stderr\n got: %q\nwant: %q", source, value, r.Code, r.Stderr, want)
			}
		}
	}
}

// OpenSpin's command line has no --max-errors: under --openspin it is a word
// OpenSpin does not know, refused as any such word is.
func TestMaxErrorsIsUnknownUnderOpenSpin(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "PUB go\n"})
	if r := testkit.Run(dir, "--openspin", "-q", "top.spin"); r.Code != 0 {
		t.Fatalf("control: the program does not compile under --openspin: exit %d\n%s%s", r.Code, r.Stdout, r.Stderr)
	}
	unknown := testkit.Run(dir, "--openspin", "--no-such-word", "0", "top.spin")
	r := testkit.Run(dir, "--openspin", "--max-errors", "0", "top.spin")
	if unknown.Code == 0 || r.Code != unknown.Code || r.Stdout != unknown.Stdout || r.Stderr != unknown.Stderr {
		t.Errorf("--max-errors: exit %d, stdout %q, stderr %q\nwant an unknown word's: exit %d, stdout %q, stderr %q",
			r.Code, r.Stdout, r.Stderr, unknown.Code, unknown.Stdout, unknown.Stderr)
	}
}
