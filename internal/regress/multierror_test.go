package regress

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// TestMultiError judges the multi-error areas (MultiErrorSuites):
//
//	PNUT_FUSION_REGRESS=1 go -C internal/regress test -run '^TestMultiError$'
//	    PNut-Fusion's compiler (in-process, or the binary PNUT_FUSION_COMPILER
//	    and PNUT_FUSION_P1_COMPILER name) against each .errlist.GOLD
//	MULTI_ERROR_REFERENCE=1 PNUT_FUSION_COMPILER=/usr/local/bin/pnut-ts go -C internal/regress test -run '^TestMultiError$'
//	MULTI_ERROR_REFERENCE=1 PNUT_FUSION_P1_COMPILER=$PWD/dist/ref/openspin go -C internal/regress test -run '^TestMultiError$'
//	    each case's chain on the reference against its .errlist.GOLD;
//	    -args -update-errlists writes the golds from the chain instead
//
// Each target is judged by the compiler its variable names. With
// MULTI_ERROR_REFERENCE=1 that compiler must be the reference, at its
// corpus's REFERENCE level, and a target whose variable is unset is left to
// the run that names its reference; a run that names neither fails. Without
// it the compiler must be PNut-Fusion's, at the version the build stamped, or
// the in-process compiler when the variable is unset: a reference is never
// given --max-errors.
func TestMultiError(t *testing.T) {
	reference := os.Getenv(multiErrorReferenceEnv) == "1"
	if *updateErrLists && !reference {
		t.Fatalf("-update-errlists writes the golds from the reference's chain: set %s=1", multiErrorReferenceEnv)
	}
	judged := 0
	for _, suite := range MultiErrorSuites {
		runner, binary, ok := multiErrorRunner(t, suite, reference)
		if !ok {
			continue
		}
		judged++
		t.Run(suite.Target.Name, func(t *testing.T) {
			requireMultiErrorRunner(t, suite.Target, runner, binary, reference)
			runMultiErrorSuite(t, suite, runner, reference)
		})
	}
	requireSomeJudged(t, judged, reference)
}

// multiErrorRunner returns the compiler that judges suite's target, as
// TestMultiError chooses it, and the binary, for an external one; ok is false
// when this run leaves the target unjudged.
func multiErrorRunner(t *testing.T, suite MultiErrorSuite, reference bool) (runner Runner, binary External, ok bool) {
	t.Helper()
	env := compilerEnv[suite.Target.Name]
	switch {
	case os.Getenv(env) != "":
		ext, _, err := externalFromEnv(os.Getenv, env, "the "+suite.Target.Name+" compiler", "")
		if err != nil {
			t.Fatal(err)
		}
		return Identify(ext), ext, true
	case reference:
		return nil, External{}, false // the run that names this target's reference judges it
	case os.Getenv("PNUT_FUSION_REGRESS") != "":
		return InProcess{Bare: true}, External{}, true
	}
	return nil, External{}, false
}

// requireMultiErrorRunner stops t unless runner is what the run needs: the
// reference, for a reference run, or PNut-Fusion's compiler.
func requireMultiErrorRunner(t *testing.T, target Target, runner Runner, binary External, reference bool) {
	t.Helper()
	if reference {
		requireMultiErrorReference(t, target, runner, binary)
	} else {
		requireMultiErrorOwn(t, runner)
	}
}

// requireSomeJudged fails a reference run that judged no target, and skips
// any other run that judged none.
func requireSomeJudged(t *testing.T, judged int, reference bool) {
	t.Helper()
	if judged > 0 {
		return
	}
	if reference {
		t.Fatalf("%s=1 names no reference: set PNUT_FUSION_COMPILER to pnut-ts or %s to OpenSpin", multiErrorReferenceEnv, p1CompilerEnv)
	}
	t.Skip("regression suite is opt-in: set PNUT_FUSION_REGRESS=1 (see make regress)")
}

// An edited list fails: each area is copied with every case's list edited, its
// first error moved one line on, and each case then fails against the
// compilers this run names, as TestMultiError chooses them: the reference's
// chain under MULTI_ERROR_REFERENCE=1, PNut-Fusion's compiler otherwise. A
// case with an expected list is then given its golden back and its expected
// list edited the same way, and fails again: the expected list's check fails,
// and so, for PNut-Fusion's compiler, does its run.
func TestMultiErrorEditedListFails(t *testing.T) {
	reference := os.Getenv(multiErrorReferenceEnv) == "1"
	judged := 0
	for _, suite := range MultiErrorSuites {
		runner, binary, ok := multiErrorRunner(t, suite, reference)
		if !ok {
			continue
		}
		judged++
		t.Run(suite.Target.Name, func(t *testing.T) {
			requireMultiErrorRunner(t, suite.Target, runner, binary, reference)
			root := filepath.Join(repoRoot, filepath.FromSlash(suite.Target.Root))
			dir := filepath.Join(t.TempDir(), suite.Dir)
			if err := os.CopyFS(dir, os.DirFS(filepath.Join(root, suite.Dir))); err != nil {
				t.Fatal(err)
			}
			if ledger, err := os.ReadFile(filepath.Join(root, p1corpus.LedgerName)); err == nil {
				if err := os.WriteFile(filepath.Join(filepath.Dir(dir), p1corpus.LedgerName), ledger, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			area, err := loadMultiErrorArea(suite, dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range area.m.Cases {
				gold, err := os.ReadFile(area.goldPath(c))
				if err != nil {
					t.Fatal(err)
				}
				line := editFirstLine(t, area.goldPath(c))
				problems := area.flowMultiError(runner, c, reference, false, t.TempDir)
				if len(problems) == 0 {
					t.Errorf("%s: the list with its first error at line %d passed", c.Name, line)
					continue
				}
				first, _, _ := strings.Cut(problems[0], "\n")
				t.Logf("%s, the edited list: %s", c.Name, first)
				if !correctsD9(c.Runs[0]) {
					continue
				}
				if err := os.WriteFile(area.goldPath(c), gold, 0o644); err != nil {
					t.Fatal(err)
				}
				expect := expectPath(area.goldPath(c))
				line = editFirstLine(t, expect)
				problems = area.flowMultiError(runner, c, reference, false, t.TempDir)
				checked := slices.ContainsFunc(problems, func(p string) bool { return strings.HasPrefix(p, filepath.Base(expect)+": ") })
				ran := slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, "--max-errors") })
				if !checked || !reference && !ran {
					t.Errorf("%s: the expected list with its first error at line %d: the check failed %v, our run failed %v: %q", c.Name, line, checked, ran, problems)
					continue
				}
				first, _, _ = strings.Cut(problems[0], "\n")
				t.Logf("%s, the edited expected list: %s", c.Name, first)
			}
		})
	}
	requireSomeJudged(t, judged, reference)
}

// editFirstLine moves the first error of the list file name one line on, and
// returns its new line.
func editFirstLine(t *testing.T, name string) int {
	t.Helper()
	list, err := readErrList(name)
	if err != nil {
		t.Fatal(err)
	}
	list[0].Line++
	if err := os.WriteFile(name, formatErrList(list), 0o644); err != nil {
		t.Fatal(err)
	}
	return list[0].Line
}

// multiErrorReferenceEnv, set to 1, makes TestMultiError run each case's
// chain on the reference compiler.
const multiErrorReferenceEnv = "MULTI_ERROR_REFERENCE"

// compilerEnv names the variable that names each target's compiler.
var compilerEnv = map[string]string{TargetP2.Name: "PNUT_FUSION_COMPILER", TargetP1.Name: p1CompilerEnv}

// updateErrLists makes a reference run of TestMultiError write each case's
// .errlist.GOLD from its chain in place of comparing against it.
var updateErrLists = flag.Bool("update-errlists", false, "write each multi-error case's .errlist.GOLD from the reference's chain (with MULTI_ERROR_REFERENCE=1)")

// requireMultiErrorReference stops t unless runner is target's reference at
// its corpus's REFERENCE level.
func requireMultiErrorReference(t *testing.T, target Target, runner Runner, binary External) {
	t.Helper()
	if isOwn(runner) {
		t.Fatalf("%s is PNut-Fusion's compiler: %s=1 runs each chain on the reference", runner.Name(), multiErrorReferenceEnv)
	}
	if target == TargetP1 {
		requireP1ReferenceLevel(t, runner, filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root), "REFERENCE"))
		return
	}
	requireReferenceLevel(t, binary)
	if t.Failed() {
		t.FailNow()
	}
}

// requireMultiErrorOwn stops t unless runner is PNut-Fusion's compiler, the
// binary at the version the build stamped into it.
func requireMultiErrorOwn(t *testing.T, runner Runner) {
	t.Helper()
	if !isOwn(runner) {
		t.Fatalf("%s is a reference, which is never given --max-errors: %s=1 runs each chain on it", runner.Name(), multiErrorReferenceEnv)
	}
	if _, inProcess := runner.(InProcess); !inProcess {
		requireOwnVersion(t, runner)
	}
}

// runMultiErrorSuite judges every case of the area by its flow, a parallel
// subtest each, and prints the area's count.
func runMultiErrorSuite(t *testing.T, suite MultiErrorSuite, runner Runner, reference bool) {
	t.Helper()
	dir := filepath.Join(repoRoot, filepath.FromSlash(suite.Target.Root), suite.Dir)
	area, err := loadMultiErrorArea(suite, dir)
	if err != nil {
		t.Fatal(err)
	}
	record := language.begin(t, runner)
	chip := langform.P2
	if suite.Target == TargetP1 {
		chip = langform.P1
	}
	var cases atomic.Int64
	start := time.Now()
	t.Cleanup(func() {
		what := "each list from --max-errors, with and without -u, equal to its .errlist.GOLD or its .errlist.EXPECT"
		switch {
		case reference && *updateErrLists:
			what = "each .errlist.GOLD written from the reference's chain"
		case reference:
			what = "each chain on the reference equal to its .errlist.GOLD"
		}
		fmt.Printf("%s %s: %d cases, %s, by %s in %s\n", suite.Target.Name, suite.Name, cases.Load(), what, runner.Name(), seconds(time.Since(start)))
	})
	for _, c := range area.m.Cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			problems := area.flowMultiError(runner, c, reference, *updateErrLists, t.TempDir)
			for _, problem := range problems {
				t.Errorf("%s: %s", c.Name, problem)
			}
			if record != nil && len(problems) == 0 {
				list, basis, err := area.judgedList(c)
				if err != nil {
					t.Fatal(err)
				}
				record.addErrors(suite.Name+"/"+c.Name, basis, chip, list)
			}
			cases.Add(1)
		})
	}
}

// judgedList returns the errors a run of case c by PNut-Fusion's compiler is held
// to: those of its list its limit lets it report, and the kind of file the list
// is.
func (a *multiErrorArea) judgedList(c p1corpus.Case) ([]listError, langcov.Basis, error) {
	name, basis := a.goldPath(c), langcov.Golden
	if correctsD9(c.Runs[0]) {
		name, basis = expectPath(name), langcov.Reviewed
	}
	list, err := readErrList(name)
	if err != nil {
		return nil, "", err
	}
	reported, _ := expectedOwnLines(list, c.Runs[0].MaxErrors)
	return reported, basis, nil
}

// TestMultiErrorAreasKeepTheRules applies every step of every case of the
// multi-error areas to a staged copy, with no compiler, and reads every case's
// list: each step keeps the rules of its rewrite, each list is well formed,
// and each expected list is held to its golden (checkExpect).
func TestMultiErrorAreasKeepTheRules(t *testing.T) {
	for _, suite := range MultiErrorSuites {
		t.Run(suite.Target.Name, func(t *testing.T) {
			area, err := loadMultiErrorArea(suite, filepath.Join(repoRoot, filepath.FromSlash(suite.Target.Root), suite.Dir))
			if err != nil {
				t.Fatal(err)
			}
			if len(area.m.Cases) == 0 {
				t.Fatal("the area has no case")
			}
			for _, c := range area.m.Cases {
				if err := area.applySteps(c, t.TempDir()); err != nil {
					t.Error(err)
				}
				list, err := readErrList(area.goldPath(c))
				if err != nil {
					t.Error(err)
					continue
				}
				// A barrier's error is in the list; no other stop's is.
				want := len(c.Steps)
				if c.Stop != nil && c.Stop.Class == p1corpus.StopBarrier {
					want++
				}
				if (c.Stop == nil || c.Stop.Class == p1corpus.StopBarrier) && len(list) != want {
					t.Errorf("%s: %d errors in its list and %d expected", c.Name, len(list), want)
				}
				if correctsD9(c.Runs[0]) {
					_, problems := area.checkExpect(c, list, t.TempDir())
					for _, p := range problems {
						t.Errorf("%s: %s", c.Name, p)
					}
				}
			}
		})
	}
}

// fakeReference stands in for a reference compiler: it reports the first line
// of the top that holds "nosuch" as an error, in pnut-ts's form, and a line
// that holds "toobig" as a limit error after it; a source with neither compiles.
// It refuses --max-errors, which no reference is given.
type fakeReference struct{}

func (fakeReference) Name() string { return "fake reference" }

func (fakeReference) Run(dir string, args []string) Result {
	if slices.Contains(args, "--max-errors") || slices.Contains(args, "-u") {
		return Result{ExitCode: 2, Stderr: []byte("the reference was given a switch of PNut-Fusion's\n")}
	}
	top := args[len(args)-1]
	data, err := os.ReadFile(filepath.Join(dir, top))
	if err != nil {
		return Result{ExitCode: 2, Stderr: []byte(err.Error())}
	}
	lines := strings.Split(string(data), "\n")
	for _, word := range []string{"nosuch", "toobig"} {
		for i, line := range lines {
			if strings.Contains(line, word) {
				text := "Expected an expression term (m172)"
				if word == "toobig" {
					text = "Limit exceeded (m999)"
				}
				return Result{ExitCode: 1, Stderr: fmt.Appendf(nil, "%s:%d:error:%s\n", filepath.Join(dir, top), i+1, text)}
			}
		}
	}
	return Result{}
}

// multiErrorFixture is a P2 area of one case, top.spin2 with errors on lines 5
// and 7, and the manifest lines of its steps.
func multiErrorFixture(t *testing.T, steps string, files map[string]string) *multiErrorArea {
	t.Helper()
	all := map[string]string{"c/top.spin2": "CON\n  A = 5\n\nPUB main() | x\n  x := nosuch1\n  x := A\n  x := A + nosuch2\n"}
	for k, v := range files {
		all[k] = v
	}
	dir := writeArea(t, "case c\n\tfile top.spin2\n\trun top.spin2 quiet\n"+steps, all)
	area, err := loadMultiErrorArea(MultiErrorSuites[0], dir)
	if err != nil {
		t.Fatal(err)
	}
	return area
}

// The chain gathers each step's error and ends where the source compiles
// clean, or at its stop; it fails closed, naming the step, when the reference
// does not do what the manifest says.
func TestMultiErrorChain(t *testing.T) {
	good := "\tstep top.spin2:5 blank 5\n\tstep top.spin2:7 blank 7\n"
	want := []listError{
		{File: "top.spin2", Line: 5, Text: "Expected an expression term (m172)"},
		{File: "top.spin2", Line: 7, Text: "Expected an expression term (m172)"},
	}
	area := multiErrorFixture(t, good, nil)
	list, err := area.chain(fakeReference{}, area.m.Cases[0], t.TempDir())
	if err != nil || listDifference(list, want) != "" {
		t.Fatalf("the chain: %v, %v; want %v", list, err, want)
	}

	toobig := map[string]string{"c/top.spin2": "PUB main() | x\n  x := nosuch1\n  x := 1\n  x := nosuch2 ' toobig\n  x := 2 ' toobig\n"}
	for _, tc := range []struct {
		name, steps string
		files       map[string]string
		want        string // in the error; "" for a chain that passes
		list        int
	}{
		{"a step at another place", "\tstep top.spin2:6 blank 5\n\tstep top.spin2:7 blank 7\n", nil,
			"step 1 expects the reference's error at top.spin2:6; it reports top.spin2:5:error:", 0},
		{"a step too few", "\tstep top.spin2:5 blank 5\n", nil, "must compile clean", 0},
		{"a rewrite that is not neutral", "\tstep top.spin2:5 replace 5 nosuch1 nosuch3\n\tstep top.spin2:7 blank 7\n", nil,
			"on what an earlier step rewrote", 0},
		{"a stop the reference reports", "\tstep top.spin2:2 blank 2\n\tstep top.spin2:4 blank 4\n\tstop top.spin2:5 limit \"Limit exceeded\"\n", toobig, "", 2},
		{"a barrier, whose error is in the list", "\tstep top.spin2:2 blank 2\n\tstop top.spin2:4 barrier \"Expected an expression term\"\n", toobig, "", 2},
		{"a barrier at another place", "\tstep top.spin2:2 blank 2\n\tstop top.spin2:3 barrier \"Limit exceeded\"\n", toobig,
			`the stop expects "Limit exceeded" at top.spin2:3`, 0},
		{"a stop text the reference does not report", "\tstep top.spin2:2 blank 2\n\tstep top.spin2:4 blank 4\n\tstop top.spin2:5 limit \"Hub RAM exceeded\"\n", toobig,
			`the stop expects "Hub RAM exceeded" at top.spin2:5; the reference reports top.spin2:5:error:Limit exceeded (m999)`, 0},
		{"a stop at another place", "\tstep top.spin2:2 blank 2\n\tstep top.spin2:4 blank 4\n\tstop top.spin2:3 limit \"Limit exceeded\"\n", toobig,
			`the stop expects "Limit exceeded" at top.spin2:3`, 0},
		{"a definition blanked (c1del)", "\tstep top.spin2:5 blank 2\n", nil, "line 2 lies in a CON block", 0},
	} {
		area := multiErrorFixture(t, tc.steps, tc.files)
		list, err := area.chain(fakeReference{}, area.m.Cases[0], t.TempDir())
		switch {
		case tc.want == "" && (err != nil || len(list) != tc.list):
			t.Errorf("%s: %v, %v; want %d errors", tc.name, list, err, tc.list)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: %v, %v; want an error holding %q", tc.name, list, err, tc.want)
		}
	}
}

// The c1del probe, on both chips: blanking the failed CON definition deletes
// it, and its use then reports it missing, a cascade the chain would certify.
// The rules refuse it with the reason; repairing it in place (c1fix) is
// accepted, and so is blanking a failed statement.
func TestMultiErrorRewriteRules(t *testing.T) {
	const c0P2 = "CON\n  A = 5 +\n  B = A * 2\n\nPUB main() | x\n  x := B\n  x := nosuch\n"
	const c0P1 = "CON\n  A = 5 +\n  B = A * 2\n\nPUB main | x\n  x := B\n  x := nosuch\n"
	const inline = "PUB main() | x\n  org\n    mov x, #1\n    add x, #nosuch1\n  end\n  x := nosuch2\n"
	const dat = "PUB main()\n\nDAT\nlab     mov  x, #nosuch\n        add  x, #1\n        jmp  #lab\nx       long 0\n"
	const lists = "CON\n  A = 1, B = nosuch\n  #0, C, D\n\nVAR\n  long v[nosuch], w\n\nPUB go(p) | q\n  q := nosuch + p\n  q := k.nosuch\n"
	for _, tc := range []struct {
		name string
		src  string
		p2   bool
		rw   p1corpus.Rewrite
		want string // in the refusal; "" for a rewrite the rules accept
	}{
		{"c1del, P2", c0P2, true, p1corpus.Rewrite{Kind: p1corpus.RewriteBlank, From: 2, To: 2}, "line 2 lies in a CON block: blanking it would delete a definition"},
		{"c1del, P1", c0P1, false, p1corpus.Rewrite{Kind: p1corpus.RewriteBlank, From: 2, To: 2}, "line 2 lies in a CON block: blanking it would delete a definition"},
		{"c1fix, P2", c0P2, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 2, Old: "5 +", New: "0"}, ""},
		{"c1fix, P1", c0P1, false, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 2, Old: "5 +", New: "0"}, ""},
		{"a failed statement", c0P2, true, p1corpus.Rewrite{Kind: p1corpus.RewriteBlank, From: 7, To: 7}, ""},
		{"a method's header", c0P2, true, p1corpus.Rewrite{Kind: p1corpus.RewriteBlank, From: 5, To: 6}, "line 5 is the header of a method"},
		{"the defined name replaced", c0P2, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 2, Old: "A = 5 +", New: "Z = 0"}, "reaches the line's first word A"},
		{"a method's name replaced", c0P2, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 5, Old: "main()", New: "x()"}, "reaches the method's name main"},
		{"a header's parameter left out", "PUB go(a b) | x\n  x := a\n", true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 1, Old: "a b", New: "a"}, "leaves out b, a name the method's header defines"},
		{"a header's parameters parted", "PUB go(a b) | x\n  x := a\n", true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 1, Old: "a b", New: "a, b"}, ""},
		{"a header's local left out, P1", "PUB go | x y\n  x := 1\n", false, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 1, Old: "x y", New: "x"}, "leaves out y, a name the method's header defines"},
		{"a header's local size repaired, P1", "PUB go | x[LATE]\n  x := 1\n", false, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 1, Old: "LATE", New: "4"}, ""},
		{"a header's local and size left out, P1", "PUB go | x, y[LATE]\n  x := 1\n", false, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 1, Old: "y[LATE]", New: "z"}, "leaves out y, a name the method's header defines"},
		{"a list item replaced", lists, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 2, Old: "1, B = nosuch", New: "1"}, "holds a comma"},
		{"text that occurs twice", lists, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplace, From: 2, Old: " = ", New: " := "}, "occurs 2 times"},
		{"part of an inline block", inline, true, p1corpus.Rewrite{Kind: p1corpus.RewriteBlank, From: 4, To: 4}, "inline assembly block of lines 2 to 5"},
		{"a whole inline block", inline, true, p1corpus.Rewrite{Kind: p1corpus.RewriteBlank, From: 2, To: 5}, ""},
		{"a labelled DAT line", dat, true, p1corpus.Rewrite{Kind: p1corpus.RewriteBlank, From: 4, To: 4}, "line 4 begins with lab, which line 6 uses"},
		{"an unlabelled DAT line", dat, true, p1corpus.Rewrite{Kind: p1corpus.RewriteBlank, From: 5, To: 5}, ""},
		{"a missing name's uses", lists, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplaceAll, Old: "nosuch", New: "4"}, ""},
		{"a name CON assigns", lists, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplaceAll, Old: "B", New: "4"}, "line 2 assigns it"},
		{"an enumeration item", lists, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplaceAll, Old: "D", New: "4"}, "line 3 lists it in an enumeration"},
		{"a name VAR declares", lists, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplaceAll, Old: "w", New: "4"}, "line 6 declares it"},
		{"a parameter", lists, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplaceAll, Old: "p", New: "4"}, "line 8 is a method's header"},
		{"a name with no use", lists, true, p1corpus.Rewrite{Kind: p1corpus.RewriteReplaceAll, Old: "zz", New: "4"}, "the file has no use of it"},
	} {
		work := t.TempDir()
		if err := os.WriteFile(filepath.Join(work, "top.spin2"), []byte(tc.src), 0o644); err != nil {
			t.Fatal(err)
		}
		target := TargetP1
		if tc.p2 {
			target = TargetP2
		}
		var done rewritten
		step := p1corpus.Step{At: p1corpus.Place{File: "top.spin2", Line: 1}, Rewrite: tc.rw}
		err := applyRewrite(work, t.TempDir(), target, step, &done)
		after, _ := os.ReadFile(filepath.Join(work, "top.spin2"))
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: refused: %v", tc.name, err)
		case tc.want == "" && strings.Count(string(after), "\n") != strings.Count(tc.src, "\n"):
			t.Errorf("%s: the line count changed:\n%s", tc.name, after)
		case tc.want != "" && (!errors.Is(err, errRule) || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: %v; want a refusal holding %q", tc.name, err, tc.want)
		case tc.want != "" && string(after) != tc.src:
			t.Errorf("%s: a refused rewrite changed the file:\n%s", tc.name, after)
		}
	}
}

// A replace-all replaces every use, and only uses: not a member of the same
// name after a dot.
func TestMultiErrorReplaceAllReplacesEveryUse(t *testing.T) {
	src := scanSpin("CON\n  A = nosuch * 2 ' nosuch\n\nVAR\n  long v[NOSUCH]\n\nPUB go() | q\n  q := nosuch + k.nosuch\n", true)
	changed, err := src.replaceAll("nosuch", "4")
	if err != nil {
		t.Fatal(err)
	}
	want := "CON\n  A = 4 * 2 ' nosuch\n\nVAR\n  long v[4]\n\nPUB go() | q\n  q := 4 + k.nosuch\n"
	if got := src.text(); got != want || len(changed) != 3 {
		t.Errorf("got %q, lines %v; want %q on three lines", got, changed, want)
	}
}

// A file step adds its stub, and never replaces a file of the working folder.
func TestMultiErrorFileStep(t *testing.T) {
	caseDir, work := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(caseDir, p1corpus.StubDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(caseDir, p1corpus.StubDir, "kid.spin2"), []byte("PUB go()\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	step := p1corpus.Step{At: p1corpus.Place{File: "top.spin2", Line: 2}, Rewrite: p1corpus.Rewrite{Kind: p1corpus.RewriteFile, Stub: "kid.spin2"}}
	var done rewritten
	if err := applyRewrite(work, caseDir, TargetP2, step, &done); err != nil {
		t.Fatal(err)
	}
	if !done.holds(listError{File: "kid.spin2", Line: 1}) {
		t.Error("the stub is not held as rewritten")
	}
	if err := applyRewrite(work, caseDir, TargetP2, step, &done); !errors.Is(err, errRule) || !strings.Contains(err.Error(), "never replaces one") {
		t.Errorf("a second add: %v", err)
	}
}

// The list PNut-Fusion's compiler reports is held to the golden line for line:
// an edited golden fails, the limit line closes a list the limit cuts, a P1
// error's indented detail is not compared, and a golden P1 error with no place
// is compared on its message.
func TestMultiErrorOwnList(t *testing.T) {
	gold := []listError{
		{File: "top.spin2", Line: 5, Text: "Expected an expression term (m172)"},
		{File: "top.spin2", Line: 7, Text: "Expected an expression term (m172)"},
		{File: "kid.spin2", Line: 2, Text: "Undefined symbol (m120)"},
	}
	stderr := "/w/top.spin2:5:error:Expected an expression term (m172)\r\n/w/top.spin2:7:error:Expected an expression term (m172)\r\n/w/kid.spin2:2:error:Undefined symbol (m120)\r\n"
	limited := "/w/top.spin2:5:error:Expected an expression term (m172)\r\n/w/top.spin2:7:error:Expected an expression term (m172)\r\npnuts: " + limitLine(2) + "\r\n"
	edited := slices.Clone(gold)
	edited[1].Line = 8
	for _, tc := range []struct {
		name   string
		chip   multiErrorChip
		r      Result
		gold   []listError
		limit  int
		passes bool
	}{
		{"the list", multiErrorP2, Result{ExitCode: 1, Stderr: []byte(stderr)}, gold, 0, true},
		{"an edited golden", multiErrorP2, Result{ExitCode: 1, Stderr: []byte(stderr)}, edited, 0, false},
		{"an error too many", multiErrorP2, Result{ExitCode: 1, Stderr: []byte(stderr)}, gold[:2], 0, false},
		{"exit 0", multiErrorP2, Result{Stderr: []byte(stderr)}, gold, 0, false},
		{"stdout written", multiErrorP2, Result{ExitCode: 1, Stdout: []byte("x"), Stderr: []byte(stderr)}, gold, 0, false},
		{"a limit that cuts", multiErrorP2, Result{ExitCode: 1, Stderr: []byte(limited)}, gold, 2, true},
		{"a limit that cuts, no limit line", multiErrorP2, Result{ExitCode: 1, Stderr: []byte(stderr)}, gold, 2, false},
		{"a limit that does not cut", multiErrorP2, Result{ExitCode: 1, Stderr: []byte(stderr)}, gold, 3, true},
		{"P1 detail lines", multiErrorP1, Result{ExitCode: 1, Stderr: []byte("top.spin:5:error:Expected an expression term\r\n    Column: 8\r\n    Line:   x := nosuch1\r\n")},
			[]listError{{File: "top.spin", Line: 5, Text: "Expected an expression term"}}, 0, true},
		{"P1 no place", multiErrorP1, Result{ExitCode: 1, Stderr: []byte("top.spin:3:error:Can not find/open file.\r\n")},
			[]listError{{File: "nofile2.spin", Text: "Can not find/open file."}}, 0, true},
		{"P1 no place, another message", multiErrorP1, Result{ExitCode: 1, Stderr: []byte("top.spin:3:error:Can not open file.\r\n")},
			[]listError{{File: "nofile2.spin", Text: "Can not find/open file."}}, 0, false},
	} {
		problems := tc.chip.ownListProblems(tc.r, tc.gold, tc.limit)
		if (len(problems) == 0) != tc.passes {
			t.Errorf("%s: problems %q, want passing %v", tc.name, problems, tc.passes)
		}
	}
}

// The DEBUG banner that a compile under -d prints on stdout is removed for a
// run that names debug, and only for one: anything else on stdout stays.
func TestMultiErrorDebugBanner(t *testing.T) {
	debug := p1corpus.Run{Top: "top.spin2", Options: []p1corpus.Option{{Term: p1corpus.Quiet}, {Term: p1corpus.Debug}}}
	plain := p1corpus.Run{Top: "top.spin2", Options: []p1corpus.Option{{Term: p1corpus.Quiet}}}
	for _, tc := range []struct {
		name   string
		run    p1corpus.Run
		stdout string
		want   string
	}{
		{"pnut-ts under -d", debug, "pnut-ts: Compiling with DEBUG\r\n", ""},
		{"pnuts under -d", debug, "pnuts: Compiling with DEBUG\n", ""},
		{"more after the banner", debug, "pnut-fusion: Compiling with DEBUG\r\nx\r\n", "x\r\n"},
		{"the banner not first", debug, "x\r\npnuts: Compiling with DEBUG\r\n", "x\r\npnuts: Compiling with DEBUG\r\n"},
		{"a run without debug", plain, "pnuts: Compiling with DEBUG\r\n", "pnuts: Compiling with DEBUG\r\n"},
	} {
		got := lessDebugBanner(tc.run, Result{ExitCode: 1, Stdout: []byte(tc.stdout)})
		if string(got.Stdout) != tc.want || got.ExitCode != 1 {
			t.Errorf("%s: stdout %q, exit %d; want %q, exit 1", tc.name, got.Stdout, got.ExitCode, tc.want)
		}
	}
}

// A list file holds the errors in the form they are compared in, and reads
// back as itself; a line in another form is refused.
func TestMultiErrorListFile(t *testing.T) {
	list := []listError{{File: "top.spin2", Line: 5, Text: "Expected an expression term (m172)"}, {File: "nofile2.spin", Text: "Can not find/open file."}}
	name := filepath.Join(t.TempDir(), "top"+ErrListSuffix)
	if err := os.WriteFile(name, formatErrList(list), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readErrList(name)
	if err != nil || listDifference(got, list) != "" {
		t.Fatalf("read back %v, %v; want %v", got, err, list)
	}
	for _, bad := range []string{"", "top.spin2:5: error: x\n", "/w/top.spin2:5:error:x\n", "top.spin2:5:error:x \n"} {
		if err := os.WriteFile(name, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readErrList(name); err == nil {
			t.Errorf("%q: accepted", bad)
		}
	}
	e, ok := parseOpenSpinError([]byte("/w/kid.spin(3:14) : error : Expected \",\" or \")\"\nLine:\n"))
	if !ok || e != (listError{File: "kid.spin", Line: 3, Text: `Expected "," or ")"`}) {
		t.Errorf("OpenSpin's error read as %+v, %v", e, ok)
	}
	if e, ok := parseOpenSpinError([]byte("nofile2.spin : error : Can not find/open file.\n")); !ok || e != (listError{File: "nofile2.spin", Text: "Can not find/open file."}) {
		t.Errorf("OpenSpin's error with no place read as %+v, %v", e, ok)
	}
}
