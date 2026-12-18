package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// releasedFixture is a fixture whose run is the report of 0.5.0, tagged.
func releasedFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	if code, _, errw := f.run("-report", "docs/coverage", "-version", "0.5.0"); code != 0 {
		t.Fatalf("report: exit %d: %s", code, errw)
	}
	f.tag("0.5.0")
	return f
}

// replaceIn changes a file of the fixture, which must hold the text replaced.
func replaceIn(name, from, to string) func(*fixture) {
	return func(f *fixture) {
		f.t.Helper()
		text := f.read(name)
		if !strings.Contains(text, from) {
			f.t.Fatalf("%s does not hold %q", name, from)
		}
		f.write(name, strings.Replace(text, from, to, 1))
	}
}

func TestCompareWithTheLastRelease(t *testing.T) {
	const (
		record  = "dist/coverage/language.tsv"
		profile = "dist/coverage/coverage.out"
		lines   = "dist/p1-refcover/lines.tsv"
		history = "docs/coverage/history.json"
		tagged  = "docs/coverage/0.5.0/language.tsv"
	)
	remove := func(name string) func(*fixture) {
		return func(f *fixture) {
			if err := os.Remove(filepath.Join(f.root, name)); err != nil {
				f.t.Fatal(err)
			}
		}
	}
	for _, tt := range []struct {
		name   string
		edit   func(*fixture)
		want   int
		stdout string
		stderr string // what standard error holds; "" for nothing on it
	}{
		{"equal figures, with names uncovered", func(*fixture) {}, 0, "nothing is worse than at 0.5.0", ""},
		{"a block with no review", func(f *fixture) { f.write("coverage/reviewed.json", `{"entries":[]}`) }, 0, "nothing is worse", ""},
		{"a name gained", replaceIn(record, "p2 instruction ADD", "p2 instruction ABS\t1\tSPIN/a\tgolden\np2 instruction ADD"), 0, "P2 names: 2 of", ""},

		{"our code is lower", replaceIn(profile, "7.2,7.10 1 1", "7.2,7.10 1 0"), 1, "", "our code, statements: 1 of 3 (33.3%), worse than 2 of 3 (66.7%) at 0.5.0"},
		{"our code has more that is not covered", replaceIn(profile, "4.11,6.3 1 0", "4.11,6.3 2 0"), 1, "", "2 of 4 (50.0%), worse than 2 of 3"},
		{"OpenSpin is lower", replaceIn(lines, "\t5\texecuted", "\t0\tunexecuted"), 1, "", "OpenSpin, lines: 1 of 4"},
		{"a P1 name is lost", replaceIn(record, "p1 constant PI\t1\tPROGRAMS/pi\treviewed\n", ""), 1, "", "p1 constant PI: covered at 0.5.0 and not now"},
		{"the P1 names are lower", replaceIn(record, "p1 constant PI\t1\tPROGRAMS/pi\treviewed\n", ""), 1, "", "P1 names: 1 of"},
		{"the P2 names are lower", replaceIn(record, "p2 instruction ADD\t1\tSPIN/add\tgolden\n", ""), 1, "", "P2 names: 0 of"},
		{"the share rose and one name was lost", replaceIn(record, "p2 instruction ADD\t", "p2 instruction ABS\t1\tSPIN/a\tgolden\np2 instruction SUB\t"), 1, "P2 names: 2 of", "p2 instruction ADD: covered at 0.5.0 and not now"},
		{"a lost name cannot be noted away", func(f *fixture) {
			replaceIn(record, "p2 instruction ADD\t1\tSPIN/add\tgolden\n", "p2 instruction ABS\t1\tSPIN/a\tgolden\n")(f)
			f.write("coverage/language-notes.json", `{"notes":[{"chip":"p2","kind":"instruction","name":"ADD","reason":"no reference can judge it"}]}`)
		}, 1, "", "p2 instruction ADD: covered at 0.5.0 and not now"},

		{"the tree's history does not move the baseline", func(f *fixture) {
			replaceIn(history, `"p2Names":"1/`, `"p2Names":"0/`)(f)
			replaceIn(tagged, "p2 instruction ADD\t1\tSPIN/add\tgolden\n", "")(f)
			replaceIn(record, "p2 instruction ADD\t1\tSPIN/add\tgolden\n", "")(f)
		}, 1, "", "P2 names: 0 of"},
		{"no language record", remove(record), 2, "", "no language record"},
		{"a filtered run", replaceIn("dist/coverage/run.stamp", "go test", "go test -run TestX"), 2, "", "filtered"},
		{"no OpenSpin report", remove(lines), 2, "", "p1-refcover"},
		{"no history", remove(history), 2, "", "no release before 0.6.0"},
		{"the tag is missing", replaceIn(history, `"version":"0.5.0"`, `"version":"0.5.1"`), 2, "", "0.5.1 cannot be read from its tag"},
		{"the last release had no figures at its tag", func(f *fixture) {
			f.write(history, `{"releases":[{"version":"0.5.1","coverage":"60.0","needsTest":9}]}`)
			f.git("tag", "v0.5.1") // of the commit that has only 0.5.0's
		}, 2, "", "has no figures of that release"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := releasedFixture(t)
			tt.edit(f)
			code, out, errw := f.run("-compare", "-version", "0.6.0")
			if code != tt.want || !strings.Contains(out, tt.stdout) || !strings.Contains(errw, tt.stderr) || (tt.stderr == "") != (errw == "") {
				t.Errorf("exit %d, want %d with %q and %q\nstdout: %s\nstderr: %s", code, tt.want, tt.stdout, tt.stderr, out, errw)
			}
		})
	}
}

// A release is not compared with itself: the gate run again after its report is
// written judges the run against the release before.
func TestCompareTwiceForOneRelease(t *testing.T) {
	f := releasedFixture(t)
	replaceIn("dist/coverage/language.tsv", "p2 instruction ADD", "p2 instruction ABS\t1\tSPIN/a\tgolden\np2 instruction ADD")(f)
	first, _, _ := f.run("-compare", "-version", "0.6.0")
	if code, _, errw := f.run("-report", "docs/coverage", "-version", "0.6.0"); first != 0 || code != 0 {
		t.Fatalf("compare: exit %d, report: exit %d: %s", first, code, errw)
	}
	replaceIn("dist/coverage/language.tsv", "p2 instruction ABS\t1\tSPIN/a\tgolden\n", "")(f)
	if code, out, errw := f.run("-compare", "-version", "0.6.0"); code != 0 || !strings.Contains(out, "beside 0.5.0") {
		t.Errorf("exit %d: %s%s", code, out, errw)
	}
}

// The releases before 0.4.1 recorded the coverage of our code to one decimal and
// nothing else.
func TestCompareWithAnEarlyRelease(t *testing.T) {
	for _, tt := range []struct {
		coverage string
		want     int
	}{{"66.6", 0}, {"66.7", 0}, {"66.8", 1}, {"9.9", 0}, {"none", 2}} {
		f := newFixture(t)
		f.write("docs/coverage/history.json", `{"releases":[{"version":"0.4.0","coverage":"`+tt.coverage+`","needsTest":9}]}`)
		f.tag("0.4.0")
		code, out, errw := f.run("-compare", "-version", "0.4.1")
		if code != tt.want {
			t.Errorf("%s: exit %d, want %d: %s%s", tt.coverage, code, tt.want, out, errw)
		}
		if code == 0 && !strings.Contains(out, "P2 names: 1 of") && !strings.Contains(out, "was not recorded") {
			t.Errorf("%s: a figure with nothing to compare with is not reported so:\n%s", tt.coverage, out)
		}
	}
}

// Each figure made lower is the one that is worse.
func TestEachFigureIsCompared(t *testing.T) {
	was := release{Version: "0.5.0", Coverage: "50.0"}
	figuresOf := func(r *release) []*count {
		return []*count{&r.Statements, &r.OpenSpin, &r.P1Names, &r.P1Forms, &r.P2Names, &r.P2Forms}
	}
	for _, c := range figuresOf(&was) {
		*c = count{5, 10}
	}
	for lower := range figuresOf(&was) {
		now := was
		figuresOf(&now)[lower].covered--
		rows, err := compareWithLast(now, was)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range rows {
			if c.worse != (i == lower) {
				t.Errorf("with figure %d lower, %q is worse: %v", lower, c.title, c.worse)
			}
		}
	}
}

// Untested names added to a language lower its share, which is worse though
// nothing covered was lost, as is a figure that is gone.
func TestShare(t *testing.T) {
	for _, tt := range []struct {
		now, was count
		worse    bool
	}{
		{count{80, 100}, count{80, 100}, false},
		{count{80, 101}, count{80, 100}, true},
		{count{9998, 20000}, count{4999, 10000}, false},
		{count{9997, 20000}, count{4999, 10000}, true}, // the same to one decimal
		{count{1, 100}, count{0, 0}, false},
		{count{0, 0}, count{1, 100}, true},
	} {
		if got := share("x", tt.now, tt.was); got.worse != tt.worse {
			t.Errorf("%v beside %v: worse %v, want %v", tt.now, tt.was, got.worse, tt.worse)
		}
	}
}
