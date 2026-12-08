package main

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	for _, tc := range []struct {
		file string
		line int
		msg  string
		want class
	}{
		{"Utilities.h", 211, "signed integer overflow: 1792488961 + 1557660672 cannot be represented in type 'int'", uniformWrap},
		{"CompileUtilities.cpp", 496, "left shift of 2 by 31 places cannot be represented in type 'int'", uniformWrap},
		{"CompileUtilities.cpp", 500, "negation of -2147483648 cannot be represented in type 'int'", uniformWrap},
		{"CompileSpin.cpp", 350, "null pointer passed as argument 2, which is declared to never be null", uniformWrap},
		{"ExpressionResolver.cpp", 847, "division by zero", hostVarying},
		{"ExpressionResolver.cpp", 809, "shift exponent 32 is too large for 32-bit type 'int'", hostVarying},
		{"ExpressionResolver.cpp", 376, "3e+09 is outside the range of representable values of type 'int'", hostVarying},
		{"UnusedMethodUtils.cpp", 934, "member access within null pointer of type 'struct Object'", hostVarying},
		{"ExpressionResolver.cpp", 48, "index -1 out of bounds for type 'int [16]'", exempt},
		{"ExpressionResolver.cpp", 620, "index -1 out of bounds for type 'int [16]'", exempt},
		{"ExpressionResolver.cpp", 373, "index -1 out of bounds for type 'int [16]'", exempt},
		{"ExpressionResolver.cpp", 604, "index -1 out of bounds for type 'int [16]'", exempt},
		{"ExpressionResolver.cpp", 624, "index -1 out of bounds for type 'int [16]'", exempt},
		{"ExpressionResolver.cpp", 954, "index -1 out of bounds for type 'int [16]'", exempt},
		{"ExpressionResolver.cpp", 342, "index -1 out of bounds for type 'int [16]'", hostVarying},
		{"ExpressionResolver.cpp", 955, "index -1 out of bounds for type 'int [16]'", hostVarying},
		// The exemption is the two lines, the file and the index -1 only.
		{"ExpressionResolver.cpp", 49, "index -1 out of bounds for type 'int [16]'", hostVarying},
		{"ExpressionResolver.cpp", 48, "index 16 out of bounds for type 'int [16]'", hostVarying},
		{"ExpressionResolver.cpp", 48, "index -2 out of bounds for type 'int [16]'", hostVarying},
		{"ExpressionResolver.cpp", 48, "index -1 out of bounds for type 'int [32]'", hostVarying},
		{"Utilities.cpp", 48, "index -1 out of bounds for type 'int [16]'", hostVarying},
	} {
		if got := classify(tc.file, tc.line, tc.msg); got != tc.want {
			t.Errorf("%s:%d %s: %v, want %v", tc.file, tc.line, tc.msg, got, tc.want)
		}
	}
}

func TestParseReport(t *testing.T) {
	stderr := []byte(strings.Join([]string{
		"Utilities.h:217:23: runtime error: left shift of 374622 by 15 places cannot be represented in type 'int'",
		"SpinSource/../PropellerCompiler/ExpressionResolver.cpp:847:21: runtime error: division by zero",
		"ExpressionResolver.cpp:48:9: runtime error: index -1 out of bounds for type 'int [16]'",
		"Utilities.h:217:23: runtime error: left shift of 374622 by 15 places cannot be represented in type 'int'",
		"=================================================================",
		"==1==ERROR: AddressSanitizer: heap-buffer-overflow on address 0x1",
		"SUMMARY: AddressSanitizer: heap-buffer-overflow /src/PropellerCompiler/UnusedMethodUtils.cpp:919:9 in f",
	}, "\n"))
	got := parseReport([]byte("Done.\n"), stderr)
	var locs []string
	var classes []class
	for _, f := range got {
		locs = append(locs, f.location())
		classes = append(classes, f.class)
	}
	wantLocs := []string{
		"Utilities.h:217 left shift of 374622 by 15 places cannot be represented in type 'int'",
		"ExpressionResolver.cpp:847 division by zero",
		"ExpressionResolver.cpp:48 index -1 out of bounds for type 'int [16]'",
		"UnusedMethodUtils.cpp:919 AddressSanitizer heap-buffer-overflow",
	}
	if !slices.Equal(locs, wantLocs) {
		t.Errorf("findings\n%s\nwant\n%s", strings.Join(locs, "\n"), strings.Join(wantLocs, "\n"))
	}
	if want := []class{uniformWrap, hostVarying, exempt, hostVarying}; !slices.Equal(classes, want) {
		t.Errorf("classes %v, want %v", classes, want)
	}
	if got := parseReport([]byte("Done.\n"), nil); len(got) != 0 {
		t.Errorf("a clean run has findings: %v", got)
	}
}

// A sanitizer run that was killed from outside has no report: the case is
// stopped, and the stop says so rather than blaming the program.
func TestCaptureStopsWhenTheSanitizerRunIsKilled(t *testing.T) {
	root := corpus(t, "UNUSED-tests", "case alpha\n\tfile top.spin\n\trun top.spin quiet\n", focusedFiles)
	a := loadArea(t, root)
	r := &fakeRunner{answers: map[string]func(string) result{"-q top.spin": answer("top.binary", image(), result{})}}
	san := &fakeRunner{answers: map[string]func(string) result{
		"-q top.spin": func(string) result { return result{exit: -1, stderr: []byte("signal: killed")} },
	}}
	out := filepath.Join(t.TempDir(), "alpha")
	_, err := (&capturer{runner: r, san: san, work: t.TempDir()}).captureCase(a, a.m.Cases[0], out)
	if err == nil || !strings.Contains(err.Error(), "did not end normally (exit -1) even run alone") || strings.Contains(err.Error(), "host-varying") {
		t.Fatalf("got %v", err)
	}
	if n := len(san.calls); n != 2 {
		t.Errorf("the sanitizer ran %d times, want 2: once and once alone", n)
	}
	if tree := treeOf(t, filepath.Dir(out)); len(tree) != 0 {
		t.Errorf("a stopped case wrote %v", keys(tree))
	}
}

// sanitizerAnswer is a sanitizer run that prints report on stderr.
func sanitizerAnswer(report string) func(string) result {
	return func(string) result { return result{stderr: []byte(report)} }
}

// A run with a host-varying finding and no marker stops its case, naming the
// run and the location; with a marker it is scanned and the case captured; an
// exempt finding keeps its golden.
func TestCaptureScansEveryRun(t *testing.T) {
	const divide = "ExpressionResolver.cpp:847:21: runtime error: division by zero\n"
	const mathStack = "ExpressionResolver.cpp:48:9: runtime error: index -1 out of bounds for type 'int [16]'\n" +
		"ExpressionResolver.cpp:620:9: runtime error: index -1 out of bounds for type 'int [16]'\n"
	const wrap = "Utilities.h:211:18: runtime error: signed integer overflow: 1792488961 + 1557660672 cannot be represented in type 'int'\n"
	const manifest = "case alpha\n\tfile top.spin\n\trun top.spin quiet\n\trun no-golden=3 top.spin quiet symbols\n"
	for _, tc := range []struct {
		name         string
		quiet, ledge string // the sanitizer's report for the default run and the ledger run
		stop         []string
		tally        scanTally
		stale        int
	}{
		{name: "clean", tally: scanTally{legs: 2, noGolden: 1, clean: 2}, stale: 1},
		{name: "wrap and mathStack", quiet: wrap + mathStack, ledge: divide, tally: scanTally{legs: 2, noGolden: 1, uniform: 1, exempt: 1, varying: 1}},
		{name: "a marked run without a finding is listed", quiet: wrap, ledge: mathStack, tally: scanTally{legs: 2, noGolden: 1, uniform: 1, exempt: 1}, stale: 1},
		{name: "an unmarked divide by zero", quiet: divide, stop: []string{"run [", "top.spin", "ExpressionResolver.cpp:847 division by zero", "no no-golden marker"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpus(t, "UNUSED-tests", manifest, focusedFiles)
			a := loadArea(t, root)
			r := &fakeRunner{answers: map[string]func(string) result{
				"-q top.spin":    answer("top.binary", image(), result{}),
				"-q -e top.spin": answer("top.eeprom", eepromOf(t), result{}),
			}}
			san := &fakeRunner{answers: map[string]func(string) result{
				"-q top.spin":    sanitizerAnswer(tc.quiet),
				"-q -s top.spin": sanitizerAnswer(tc.ledge),
			}}
			p := &capturer{runner: r, san: san, work: t.TempDir()}
			out := filepath.Join(t.TempDir(), "alpha")
			got, err := p.captureCase(a, a.m.Cases[0], out)
			if tc.stop != nil {
				if err == nil {
					t.Fatal("the case was captured")
				}
				for _, want := range tc.stop {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("the error lacks %q: %v", want, err)
					}
				}
				if tree := treeOf(t, filepath.Dir(out)); len(tree) != 0 {
					t.Errorf("a stopped case wrote %v", keys(tree))
				}
				if len(r.calls) != 0 {
					t.Errorf("OpenSpin ran for a case the sanitizer stopped: %v", r.calls)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := treeOf(t, out)["top.binary.GOLD"]; !ok {
				t.Errorf("no golden: %v", keys(treeOf(t, out)))
			}
			s := got.scan
			if s.legs != tc.tally.legs || s.noGolden != tc.tally.noGolden || s.clean != tc.tally.clean ||
				s.uniform != tc.tally.uniform || s.varying != tc.tally.varying || s.exempt != tc.tally.exempt || len(s.stale) != tc.stale {
				t.Errorf("tally %+v, want %+v with %d stale", s, tc.tally, tc.stale)
			}
		})
	}
}

func TestScanReportCountsMathStackApart(t *testing.T) {
	var t1, total scanTally
	found := parseReport(nil, []byte("ExpressionResolver.cpp:48:9: runtime error: index -1 out of bounds for type 'int [16]'\n"))
	t1.add("a", false, summarize(found), found)
	total.merge(t1)
	total.merge(t1)
	report := total.report()
	for _, want := range []string{"2 legs scanned", "0 with a host-varying finding", "2 with an exempt mathStack finding", "    2 legs  exempt mathStack ExpressionResolver.cpp:48 index -1", "0 no-golden legs"} {
		if !strings.Contains(report, want) {
			t.Errorf("the report lacks %q:\n%s", want, report)
		}
	}
}

func TestCaptureRefusesASanitizerOfAnotherLevel(t *testing.T) {
	root := corpus(t, "UNUSED-tests", focusedManifest, focusedFiles)
	r := &fakeRunner{answers: focusedAnswers(t)}
	// A sanitizer that fails to start fails the level check, which is refused
	// before any case runs.
	bad := runnerFunc(func(_ string, _ []string) result { return result{exit: -1, stderr: []byte("no such file")} })
	err := capture(config{corpus: root, out: t.TempDir(), work: t.TempDir(), jobs: 1, san: bad}, r, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "the sanitizer build") {
		t.Fatalf("got %v, want a refusal naming the sanitizer build", err)
	}
}

// runnerFunc is a runner in one function.
type runnerFunc func(dir string, args []string) result

func (f runnerFunc) run(dir string, args []string) result { return f(dir, args) }
