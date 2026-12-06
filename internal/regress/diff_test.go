package regress

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// TestP2Diff compiles the diagnostic cases with the Go compiler and with the
// reference pnut-ts, in sibling staged copies of the corpus, and requires the
// diagnostics to agree line for line (see DiffDiagnostics). It is opt-in and
// needs the reference binary (make regress-diff):
//
//	PNUT_FUSION_DIFF=/usr/local/bin/pnut-ts PNUT_FUSION_REGRESS=1 go -C internal/regress test -run '^TestP2Diff$'
//
// The cases are every EXCEPT and EXCEPT-debug source, and the PREPROC sources
// whose run reports anything on stderr (a warning or an error) in either
// compiler. A difference passes only when its case is in Declared; the
// declared list is judged against goldens, so a declared case that happens
// to agree with the reference here is not stale for this test.

// diffSuites are the suites whose cases are compared, by name.
var diffSuites = map[string]bool{"EXCEPT": true, "EXCEPT-debug": true, "PREPROC": true}

// diffTally counts one suite's cases.
type diffTally struct {
	ran, selected, declared atomic.Int64
}

func TestP2Diff(t *testing.T) {
	refPath := os.Getenv("PNUT_FUSION_DIFF")
	if refPath == "" {
		t.Skip("diagnostic diff is opt-in: set PNUT_FUSION_DIFF to the reference pnut-ts (see make regress-diff)")
	}
	ref := External{Path: refPath}
	requireReferenceLevel(t, ref)
	var own Runner = InProcess{}

	tallies := make(map[string]*diffTally)
	for _, suite := range P2Suites {
		if diffSuites[suite.Name] {
			tallies[suite.Name] = new(diffTally)
		}
	}
	t.Cleanup(func() {
		var all diffTally
		for _, suite := range P2Suites {
			if tl := tallies[suite.Name]; tl != nil {
				fmt.Printf("diff %-12s compared %4d of %4d cases, %d declared\n",
					suite.Name, tl.selected.Load(), tl.ran.Load(), tl.declared.Load())
				all.ran.Add(tl.ran.Load())
				all.selected.Add(tl.selected.Load())
				all.declared.Add(tl.declared.Load())
			}
		}
		fmt.Printf("diff total: compared %d of %d cases, %d declared, %d declared in the list\n",
			all.selected.Load(), all.ran.Load(), all.declared.Load(), len(Declared))
	})

	for _, suite := range P2Suites {
		if !diffSuites[suite.Name] {
			continue
		}
		tally := tallies[suite.Name]
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			refDir, ownDir := stageCorpus(t, suite.Dir), stageCorpus(t, suite.Dir)
			for _, file := range suiteFiles(t, suite, ownDir) {
				name := caseName(ownDir, file)
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					tally.ran.Add(1)
					rel := strings.TrimPrefix(file, ownDir+string(filepath.Separator))
					ownRes := runCase(own, suite, ownDir, rel)
					refRes := runCase(ref, suite, refDir, rel)
					// A PREPROC case is a case here only for what it reports.
					if suite.Name == "PREPROC" && len(ownRes.Stderr) == 0 && len(refRes.Stderr) == 0 &&
						ownRes.ExitCode == 0 && refRes.ExitCode == 0 {
						return
					}
					tally.selected.Add(1)
					problems := DiffDiagnostics(refRes, ownRes, refDir, ownDir)
					if len(problems) > 0 {
						if _, ok := Declared[suite.Name+"/"+name]; ok {
							tally.declared.Add(1)
						}
					}
					diffSettle(t, suite.Name+"/"+name, problems)
				})
			}
		})
	}
}

// runCase compiles the suite's source at rel, below dir, with the options the
// suite gives it there.
func runCase(r Runner, suite Suite, dir, rel string) Result {
	file := filepath.Join(dir, rel)
	base := strings.TrimSuffix(filepath.Base(rel), ".spin2")
	args := append(append([]string{}, suite.Args(base, filepath.Dir(file))...), "--", file)
	return r.Run(filepath.Dir(file), args)
}

// diffSettle reports a case's differences from the reference. A declared case
// is reported on a declared line and passes; any other difference fails.
func diffSettle(t *testing.T, casePath string, problems []string) {
	t.Helper()
	if len(problems) == 0 {
		return
	}
	if id, ok := Declared[casePath]; ok {
		fmt.Printf("declared: %s (%s)\n", casePath, id)
		for _, p := range problems {
			t.Logf("%s", p)
		}
		return
	}
	for _, p := range problems {
		t.Errorf("%s", p)
	}
}

// pnutTSLine is a diagnostic as pnut-ts 1.55.13 printed it for
// EXCEPT-tests/exception_test_000.spin2 compiled in /tmp/w.
const pnutTSLine = "/tmp/w/exception_test_000.spin2:8:error:Expected an expression term (m172)\r\n"

// TestDiffDiagnostics seeds each kind of difference into a copy of the
// reference's text and requires every one to be reported; the unseeded copy
// and the legitimate differences (directory, program name) are not.
func TestDiffDiagnostics(t *testing.T) {
	ref := Result{ExitCode: 1, Stderr: []byte(pnutTSLine)}
	run := func(exit int, stderr, dir string) []string {
		return DiffDiagnostics(ref, Result{ExitCode: exit, Stderr: []byte(stderr)}, "/tmp/w", dir)
	}
	same := "/tmp/other/exception_test_000.spin2:8:error:Expected an expression term (m172)\r\n"
	if p := run(1, same, "/tmp/other"); len(p) != 0 {
		t.Errorf("identical text in another directory reported: %v", p)
	}
	for _, tc := range []struct {
		name, stderr string
		exit         int
	}{
		{"wrong text", strings.Replace(same, "Expected", "Unexpected", 1), 1},
		{"wrong code", strings.Replace(same, "(m172)", "(m173)", 1), 1},
		{"missing code", strings.Replace(same, " (m172)", "", 1), 1},
		{"wrong line", strings.Replace(same, ".spin2:8:", ".spin2:9:", 1), 1},
		{"wrong file", strings.Replace(same, "exception_test_000", "exception_test_001", 1), 1},
		{"warning for error", strings.Replace(same, ":error:", ":warning:", 1), 1},
		{"lost carriage return", strings.Replace(same, "\r\n", "\n", 1), 1},
		{"extra line", same + same, 1},
		{"no diagnostic", "", 1},
		{"wrong exit code", same, 0},
	} {
		if p := run(tc.exit, tc.stderr, "/tmp/other"); len(p) == 0 {
			t.Errorf("%s: not reported", tc.name)
		}
	}
}

// TestDiffDiagnosticsProgramName requires the program name to be forgiven
// only where it starts a line.
func TestDiffDiagnosticsProgramName(t *testing.T) {
	refText := "pnut-ts: WARNING: a message about pnut-ts\r\n"
	ref := Result{Stderr: []byte(refText)}
	ok := Result{Stderr: []byte("pnut-fusion: WARNING: a message about pnut-ts\r\n")}
	if p := DiffDiagnostics(ref, ok, "/a", "/b"); len(p) != 0 {
		t.Errorf("program prefix reported: %v", p)
	}
	for name, text := range map[string]string{
		"name inside the line": "pnut-ts: WARNING: a message about pnut-fusion\r\n",
		"prefix kept":          refText,
		"other prefix":         "pnut-xx: WARNING: a message about pnut-ts\r\n",
	} {
		if p := DiffDiagnostics(ref, Result{Stderr: []byte(text)}, "/a", "/b"); len(p) == 0 {
			t.Errorf("%s: not reported", name)
		}
	}
}

// TestDiffIsStricterThanTheGoldenRule documents why the diagnostic diff does
// not reuse CompareException: a wrong (mNNN) code passes that rule and fails
// this one.
func TestDiffIsStricterThanTheGoldenRule(t *testing.T) {
	dir := t.TempDir()
	gold := filepath.Join(dir, "g.errout.GOLD")
	out := filepath.Join(dir, "g.errout")
	wrong := strings.Replace(pnutTSLine, "(m172)", "(m999)", 1)
	if err := os.WriteFile(gold, []byte(pnutTSLine), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte(wrong), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CompareException(out, gold); err != nil {
		t.Fatalf("the golden rule no longer forgives the code: %v", err)
	}
	ref := Result{ExitCode: 1, Stderr: []byte(pnutTSLine)}
	got := Result{ExitCode: 1, Stderr: []byte(wrong)}
	if p := DiffDiagnostics(ref, got, "/tmp/w", "/tmp/w"); len(p) == 0 {
		t.Error("a wrong (mNNN) code was not reported")
	}
}
