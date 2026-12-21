package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// capturedCorpus is a corpus of one UNUSED case whose goldens the fixture
// runner r has captured, with extra files (by slash path under the area
// directory) written after the capture.
func capturedCorpus(t *testing.T, manifest string, r runner, extra map[string]string) string {
	t.Helper()
	root := corpus(t, "UNUSED-tests", manifest, focusedFiles)
	a := loadArea(t, root)
	if _, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], filepath.Join(root, "UNUSED-tests", "alpha")); err != nil {
		t.Fatal(err)
	}
	for rel, content := range extra {
		if err := os.WriteFile(filepath.Join(root, "UNUSED-tests", filepath.FromSlash(rel)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// runCheckOf checks the corpus root with r and returns what it printed.
func runCheckOf(t *testing.T, root string, r runner) (string, error) {
	t.Helper()
	var out strings.Builder
	err := check(config{corpus: root, work: t.TempDir(), jobs: 1, areas: []string{"UNUSED-tests"}}, r, &out)
	return out.String(), err
}

// withAnswers is focusedAnswers with the answers in replace put in place.
func withAnswers(t *testing.T, replace map[string]func(string) result) *fakeRunner {
	answers := focusedAnswers(t)
	answers["-q -s top.spin"] = answer("", nil, result{exit: 139})
	for k, v := range replace {
		answers[k] = v
	}
	return &fakeRunner{answers: answers}
}

func TestCheckPassesTheCompilerThatMadeTheGoldens(t *testing.T) {
	root := capturedCorpus(t, focusedManifest, withAnswers(t, nil), nil)
	out, err := runCheckOf(t, root, withAnswers(t, nil))
	if err != nil {
		t.Fatalf("check: %v\n%s", err, out)
	}
	for _, want := range []string{
		"candidate: OpenSpin 1.00.81\n",
		"sanitizer: none",
		// the no-golden leg crashes, which no corrected compiler does.
		"entry  3: STILL SHOWN (1 runs: 1 show it, 0 corrected, 0 changed otherwise)",
		"3 runs with no ledger marker: 3 give their goldens, 0 changed\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "REGRESSION") {
		t.Errorf("a regression is reported:\n%s", out)
	}
}

func TestCheckReportsARunWithNoMarkerThatChanged(t *testing.T) {
	root := capturedCorpus(t, focusedManifest, withAnswers(t, nil), nil)
	other := image()
	other[21] = 0x5B
	out, err := runCheckOf(t, root, withAnswers(t, map[string]func(string) result{
		"-q top.spin":    answer("top.binary", other, result{}),
		"-q -e top.spin": answer("top.eeprom", mustDerive(t, other), result{}),
	}))
	if !errors.Is(err, errRegression) {
		t.Fatalf("check returned %v, want errRegression\n%s", err, out)
	}
	want := "REGRESSION UNUSED-tests/alpha [top.spin quiet]: top.binary.GOLD differs: 64 bytes against 64, first difference at byte 21: $5B <=> $00\n"
	if !strings.Contains(out, want) {
		t.Errorf("the report lacks\n%s\n%s", want, out)
	}
}

func TestCheckReportsARunThatBreaksACaptureRule(t *testing.T) {
	root := capturedCorpus(t, focusedManifest, withAnswers(t, nil), nil)
	out, err := runCheckOf(t, root, withAnswers(t, map[string]func(string) result{
		"-q -u top.spin": answer("", nil, result{exit: 2}),
	}))
	if !errors.Is(err, errRegression) {
		t.Fatalf("check returned %v, want errRegression\n%s", err, out)
	}
	if !strings.Contains(out, "REGRESSION UNUSED-tests/alpha [top.spin quiet unused]: OpenSpin returns exit code 0, 1") {
		t.Errorf("the broken rule is not reported:\n%s", out)
	}
}

// correctedManifest has the unused compile, which fails, marked as one entry
// 3 corrects: a corrected OpenSpin compiles it.
const correctedManifest = `case alpha
	file top.spin
	run top.spin quiet
	run corrects=3 top.spin quiet unused
`

func TestCheckJudgesACorrectedRunByItsExpectedFiles(t *testing.T) {
	expect := map[string]string{
		"alpha/" + p1run.ExpectName("top.u.binary.GOLD"): string(image()),
		"alpha/" + p1run.AbsentName("top.u.errout.GOLD"): "",
	}
	root := capturedCorpus(t, correctedManifest, withAnswers(t, nil), expect)
	other := image()
	other[30] = 1
	for _, tc := range []struct {
		name   string
		unused func(string) result
		want   string
	}{
		{"the defect still shown", nil, "entry  3: STILL SHOWN (1 runs: 1 show it, 0 corrected, 0 changed otherwise)"},
		{"corrected as PNut-Fusion corrects it", answer("top.binary", image(), result{}),
			"entry  3: CORRECTED (1 runs: 0 show it, 1 corrected, 0 changed otherwise)"},
		{"corrected another way", answer("top.binary", other, result{}),
			"CHANGED entry 3 UNUSED-tests/alpha [top.spin quiet unused]: top.u.binary.GOLD is made, and is not expected: 64 bytes; top.u.binary.EXPECT differs: 64 bytes against 64, first difference at byte 30: $01 <=> $00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			replace := map[string]func(string) result{}
			if tc.unused != nil {
				replace["-q -u top.spin"] = tc.unused
			}
			out, err := runCheckOf(t, root, withAnswers(t, replace))
			if err != nil {
				t.Fatalf("check: %v\n%s", err, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("the report lacks\n%s\n%s", tc.want, out)
			}
		})
	}
}

func TestCheckJudgesALegWithNoGoldenByItsExpectedFiles(t *testing.T) {
	root := corpus(t, "UNUSED-tests", focusedManifest, focusedFiles)
	a := loadArea(t, root)
	leg := a.m.Cases[0].Runs[3]
	names, err := p1run.NamesOf(leg, p1run.Focused)
	if err != nil {
		t.Fatal(err)
	}
	const symbols = "PUB, main, 0, 0\n"
	root = capturedCorpus(t, focusedManifest, withAnswers(t, nil), map[string]string{
		"alpha/" + p1run.ExpectName(names.Exit):   "0\n",
		"alpha/" + p1run.ExpectName(names.Stdout): symbols,
	})
	corrects := answer("", nil, result{stdout: []byte(symbols)})
	for _, tc := range []struct {
		name      string
		answer    func(string) result
		sanitizer bool
		want      []string
	}{
		{"a crash still shows the issue", nil, false, []string{
			"NOT AS EXPECTED entry 3 UNUSED-tests/alpha [top.spin quiet symbols]: OpenSpin returns exit code 0, 1",
			"entry  3: STILL SHOWN (1 runs: 1 show it, 0 corrected, 0 changed otherwise)",
		}},
		// Undefined behaviour can give the expected output on one host.
		{"the expected output alone proves nothing", corrects, false, []string{
			"entry  3: NOT JUDGED, its legs need the sanitizer build (1 runs: 0 show it, 0 corrected, 0 changed otherwise, 1 with nothing to judge)",
		}},
		{"the expected output with a clean sanitizer report corrects it", corrects, true, []string{
			"entry  3: CORRECTED (1 runs: 0 show it, 1 corrected, 0 changed otherwise)",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			replace := map[string]func(string) result{}
			if tc.answer != nil {
				replace["-q -s top.spin"] = tc.answer
			}
			cfg := config{corpus: root, work: t.TempDir(), jobs: 1, areas: []string{"UNUSED-tests"}}
			if tc.sanitizer {
				cfg.san = &fakeRunner{answers: map[string]func(string) result{"-q -s top.spin": corrects}}
			}
			var out strings.Builder
			if err := check(cfg, withAnswers(t, replace), &out); err != nil {
				t.Fatalf("check: %v\n%s", err, out.String())
			}
			for _, want := range tc.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("the report lacks\n%s\n%s", want, out.String())
				}
			}
		})
	}
}

func TestCheckScansALegWithNoGoldenOnTheSanitizerBuild(t *testing.T) {
	root := capturedCorpus(t, focusedManifest, withAnswers(t, nil), nil)
	for _, tc := range []struct {
		name   string
		stderr string
		want   []string
	}{
		{"a host-varying finding shows the issue", "ExpressionResolver.cpp:847:21: runtime error: division by zero\n", []string{
			"SANITIZER entry 3 UNUSED-tests/alpha [top.spin quiet symbols]: ExpressionResolver.cpp:847 division by zero",
			"entry  3: STILL SHOWN (1 runs: 1 show it, 0 corrected, 0 changed otherwise)",
		}},
		{"a clean report corrects a leg with nothing to compare", "", []string{
			"entry  3: CORRECTED (1 runs: 0 show it, 1 corrected, 0 changed otherwise)",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			san := &fakeRunner{answers: map[string]func(string) result{
				"-q -s top.spin": answer("", nil, result{stderr: []byte(tc.stderr)}),
			}}
			// The plain build runs the leg within the capture rules, so only
			// the sanitizer build judges it.
			plain := withAnswers(t, map[string]func(string) result{"-q -s top.spin": answer("", nil, result{})})
			var out strings.Builder
			cfg := config{corpus: root, work: t.TempDir(), jobs: 1, areas: []string{"UNUSED-tests"}, san: san}
			if err := check(cfg, plain, &out); err != nil {
				t.Fatalf("check: %v\n%s", err, out.String())
			}
			for _, want := range tc.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("the report lacks\n%s\n%s", want, out.String())
				}
			}
			if len(san.calls) != 1 || san.calls[0] != "-q -s top.spin" {
				t.Errorf("the sanitizer build ran %v; want the leg with no golden alone", san.calls)
			}
		})
	}
}

func TestCheckAcceptsAnotherBannerYearAndVersion(t *testing.T) {
	root := capturedCorpus(t, focusedManifest, withAnswers(t, nil), nil)
	later := "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2027 Parallax Inc. DBA Parallax Semiconductor.\nVersion 1.00.82 Compiled on Jan  1 2027 00:00:00\n"
	out, err := runCheckOf(t, root, withAnswers(t, map[string]func(string) result{
		"-u -v top.spin": answer("top.binary", image(), result{
			stdout: []byte(later + "Compiling...\ntop.spin\nDone.\nUnused Method Elimination:\nNothing removed.\n--------------------------\nProgram size is 64 bytes\n"),
			stderr: []byte("top.spin:1: warning: w\n"),
		}),
	}))
	if err != nil {
		t.Fatalf("a later banner is a change: %v\n%s", err, out)
	}
}

func mustDerive(t *testing.T, program []byte) []byte {
	t.Helper()
	e, err := p1run.DeriveEeprom(program, p1run.DefaultEepromSize)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
