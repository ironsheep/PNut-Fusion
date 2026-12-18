package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	gcovStamp = "cmd: p1refcover -openspin dist/ref/openspin-gcov -out dist/p1-refcover -timeout 90m\n"
	// Line 12 is executed, line 14 partial, lines 15 and 17 unexecuted.
	gcovLines = gcovLinesHeader + "\n" +
		"PropellerCompiler/a.cpp\t12\tf(int)\t5\texecuted\tx = 1;\n" +
		"PropellerCompiler/a.cpp\t14\tf(int)\t2\tpartial\tp = q ? r : s;\n" +
		"PropellerCompiler/a.cpp\t15\tf(int)\t0\tunexecuted\treturn false; #1\n" +
		"SpinSource/b.cpp\t17\tmain\t0\tunexecuted\treturn false; #2\n"
	gcovReview = `{"entries":[
 {"file":"PropellerCompiler/a.cpp","func":"f(int)","text":"p = q ? r : s;","class":"host-failure","reason":"the allocation failure arm"},
 {"file":"PropellerCompiler/a.cpp","func":"f(int)","text":"return false; #1","class":"defensive","reason":"q is never null here"},
 {"file":"SpinSource/b.cpp","func":"main","text":"return false; #2","class":"needs-test","reason":"a top that fails to open"}]}`
)

// newGcovFixture is a fixture whose run is a p1-refcover report in
// dist/p1-refcover, reviewed in coverage/openspin-reviewed.json.
func newGcovFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	f.write("dist/p1-refcover/run.stamp", gcovStamp)
	f.write("dist/p1-refcover/lines.tsv", gcovLines)
	f.write("coverage/openspin-reviewed.json", gcovReview)
	return f
}

func (f *fixture) runGcov(args ...string) (int, string, string) {
	f.t.Helper()
	return f.run(append([]string{"-gcov", "dist/p1-refcover", "-reviewed", "coverage/openspin-reviewed.json"}, args...)...)
}

func TestGcovExitCodes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*fixture)
		want   int
		stderr string
	}{
		{"every unexecuted and partial line reviewed", func(*fixture) {}, 0, ""},
		{"a partial line not reviewed", func(f *fixture) {
			f.write("coverage/openspin-reviewed.json", strings.Replace(gcovReview, `"p = q ? r : s;"`, `"p = q;"`, 1))
		}, 1, "1 unexecuted or partial lines are not reviewed"},
		{"an entry with no reason", func(f *fixture) {
			f.write("coverage/openspin-reviewed.json", strings.Replace(gcovReview, `"q is never null here"`, `""`, 1))
		}, 3, "no real reason"},
		{"a filtered run (-case)", func(f *fixture) {
			f.write("dist/p1-refcover/run.stamp", strings.Replace(gcovStamp, "-timeout", "-case EXCEPT-tests/x -timeout", 1))
		}, 2, "filtered"},
		{"a filtered run (-mode=quiet)", func(f *fixture) {
			f.write("dist/p1-refcover/run.stamp", strings.Replace(gcovStamp, "-timeout", "-mode=quiet -timeout", 1))
		}, 2, "filtered"},
		{"a report of counters it did not make", func(f *fixture) {
			f.write("dist/p1-refcover/run.stamp", strings.Replace(gcovStamp, "-timeout", "-counters /tmp/x -timeout", 1))
		}, 2, "filtered"},
		{"a stamp that is not p1refcover's", func(f *fixture) {
			f.write("dist/p1-refcover/run.stamp", fixtureStamp)
		}, 2, "cmd: p1refcover"},
		{"no stamp", func(f *fixture) {
			_ = os.Remove(filepath.Join(f.root, "dist/p1-refcover/run.stamp"))
		}, 2, "no run stamp"},
		{"no report", func(f *fixture) {
			_ = os.Remove(filepath.Join(f.root, "dist/p1-refcover/lines.tsv"))
		}, 2, "no p1-refcover report"},
		{"a state that contradicts the count", func(f *fixture) {
			f.write("dist/p1-refcover/lines.tsv", strings.Replace(gcovLines, "\t5\texecuted", "\t0\texecuted", 1))
		}, 2, "does not agree"},
		{"two rows with one key", func(f *fixture) {
			f.write("dist/p1-refcover/lines.tsv", gcovLines+"PropellerCompiler/a.cpp\t16\tf(int)\t0\tunexecuted\treturn false; #1\n")
		}, 2, "one key"},
		{"one line given twice", func(f *fixture) {
			f.write("dist/p1-refcover/lines.tsv", gcovLines+"PropellerCompiler/a.cpp\t15\tf(int)\t0\tunexecuted\tother\n")
		}, 2, "both give"},
		{"an empty report", func(f *fixture) {
			f.write("dist/p1-refcover/lines.tsv", gcovLinesHeader+"\n")
		}, 2, "holds no line"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newGcovFixture(t)
			tt.mutate(f)
			code, out, errw := f.runGcov()
			if code != tt.want {
				t.Fatalf("exit %d, want %d\nstdout: %s\nstderr: %s", code, tt.want, out, errw)
			}
			if !strings.Contains(errw, tt.stderr) {
				t.Errorf("stderr does not mention %q: %s", tt.stderr, errw)
			}
			_, statErr := os.Stat(filepath.Join(f.root, "dist/p1-refcover/stats.txt"))
			if (code == 0) != (statErr == nil) {
				t.Errorf("exit %d but the record of a clean check exists = %v", code, statErr == nil)
			}
		})
	}
}

func TestGcovCleanCheck(t *testing.T) {
	f := newGcovFixture(t)
	f.write("dist/coverage/stats.txt", "the Go profile's record\n")
	code, out, errw := f.runGcov()
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if want := "OpenSpin coverage 50.0% (2 of 4 lines executed); 3 unexecuted or partial lines, all reviewed: 1 needs-test, 1 defensive, 1 host-failure; 3 reviewed entries, 0 stale\n"; out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if got, want := f.read("dist/p1-refcover/stats.txt"), "coverage: 50.0\nneeds-test: 1\ndefensive: 1\nhost-failure: 1\nnot-classified: 0\n"; got != want {
		t.Errorf("stats = %q, want %q", got, want)
	}
	if f.read("dist/coverage/stats.txt") != "the Go profile's record\n" {
		t.Error("a check of the gcov report touched the Go profile's record")
	}
	if code, _, _ := f.runGcov("-report", "docs/coverage", "-version", "0.1.0"); code != 2 {
		t.Errorf("-report with -gcov: exit %d, want 2", code)
	}
}

func TestGcovEmitUnlisted(t *testing.T) {
	f := newGcovFixture(t)
	f.write("coverage/openspin-reviewed.json", `{"entries":[]}`)
	code, out, errw := f.runGcov("-emit-unlisted")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	for _, want := range []string{`"text":"p = q ? r : s;"`, `"at":"PropellerCompiler/a.cpp:14"`, `"at":"SpinSource/b.cpp:17"`} {
		if !strings.Contains(out, want) {
			t.Errorf("emitted entries lack %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "x = 1;") {
		t.Errorf("an executed line was emitted:\n%s", out)
	}
}

const reviewTSV = reviewTSVHeader + "\n" +
	"PropellerCompiler/a.cpp\t12\tf()\tneeds-test\tx is set\tR4/EXCEPT/closed_case\n" +
	"PropellerCompiler/a.cpp\t14\tf()\thost-failure\tthe allocation failure arm\n" +
	"PropellerCompiler/a.cpp\t15\tf()\tdefensive\tq is never null here\t\n" +
	"SpinSource/b.cpp\t17\tmain\tneeds-test\ta top that fails to open\tR3/EXCEPT/open_case\n"

func TestGenerateReview(t *testing.T) {
	f := newGcovFixture(t)
	// A TSV may have its header or not: split the rows over one of each.
	rows := strings.SplitAfter(reviewTSV, "\n")
	f.write("t/r.tsv", strings.Join(rows[:3], ""))
	f.write("t/s.tsv", strings.Join(rows[3:], ""))
	f.write("testdata/p1/EXCEPT-tests/MANIFEST", "case r3_open_case\n\tfile top.spin\n\trun top.spin quiet\n")
	code, out, errw := f.runGcov("-generate-review", "gen/review.json", "t/r.tsv", "t/s.tsv")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if !strings.Contains(out, "3 entries (1 needs-test, 1 defensive, 1 host-failure); 1 rows left out") {
		t.Errorf("stdout = %s", out)
	}
	if !strings.Contains(out, "SpinSource/b.cpp:17 main (case EXCEPT-tests/r3_open_case)") {
		t.Errorf("the open needs-test row does not name its committed case: %s", out)
	}
	got := f.read("gen/review.json")
	for _, want := range []string{
		`{"file":"PropellerCompiler/a.cpp","func":"f(int)","text":"p = q ? r : s;","class":"host-failure","reason":"the allocation failure arm"}`,
		`{"file":"SpinSource/b.cpp","func":"main","text":"return false; #2","class":"needs-test","reason":"a top that fails to open"}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the review lacks %s:\n%s", want, got)
		}
	}
	if strings.Contains(got, "x is set") {
		t.Errorf("a row whose line is executed was kept:\n%s", got)
	}
	// The generated review passes the check.
	if code, _, errw := f.runGcov("-reviewed", "gen/review.json"); code != 0 {
		t.Errorf("check against the generated review: exit %d: %s", code, errw)
	}
}

func TestGenerateReviewStops(t *testing.T) {
	tests := []struct {
		name string
		tsv  string
		want int
		msg  string
	}{
		{"a row whose line the report does not hold", reviewTSV + "PropellerCompiler/a.cpp\t13\tf()\tdefensive\ta comment line\n", 2, "maps to no key"},
		{"two rows with one key", reviewTSV + "SpinSource/b.cpp\t17\tmain\tdefensive\tagain\n", 2, "maps to the key of"},
		{"a row with no reason", strings.Replace(reviewTSV, "q is never null here", "", 1), 3, "no real reason"},
		{"a row with an unknown class", strings.Replace(reviewTSV, "\tdefensive\t", "\tfine\t", 1), 3, "not one of"},
		{"a file that is not a review TSV", "file\tline\n", 2, "has 2 columns"},
		{"a header that is not the first line", reviewTSV + reviewTSVHeader + "\n", 2, "is not a line number"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newGcovFixture(t)
			f.write("t/r.tsv", tt.tsv)
			code, out, errw := f.runGcov("-generate-review", "gen/review.json", "t/r.tsv")
			if code != tt.want {
				t.Fatalf("exit %d, want %d\nstdout: %s\nstderr: %s", code, tt.want, out, errw)
			}
			if !strings.Contains(errw, tt.msg) {
				t.Errorf("stderr does not mention %q: %s", tt.msg, errw)
			}
			if _, err := os.Stat(filepath.Join(f.root, "gen/review.json")); err == nil {
				t.Error("a stopped generation wrote the review")
			}
		})
	}
	f := newGcovFixture(t)
	f.write("dist/p1-refcover/run.stamp", strings.Replace(gcovStamp, "-timeout", "-area PROGRAMS -timeout", 1))
	f.write("t/r.tsv", reviewTSV)
	if code, _, _ := f.runGcov("-generate-review", "gen/review.json", "t/r.tsv"); code != 2 {
		t.Errorf("generating from a filtered run: exit %d, want 2", code)
	}
}
