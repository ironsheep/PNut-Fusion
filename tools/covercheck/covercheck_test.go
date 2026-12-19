package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/regress"
)

const (
	fixtureModule = "example.com/m"
	fixtureSource = "package a\n\nfunc F(x int) int {\n\tif x > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n"
	// The block that is never executed is `{ return 1 }` of the if.
	fixtureProfile = "mode: atomic\n" +
		"example.com/m/a/a.go:3.19,4.11 1 1\n" +
		"example.com/m/a/a.go:4.11,6.3 1 0\n" +
		"example.com/m/a/a.go:7.2,7.10 1 1\n"
	fixtureFunc  = "example.com/m/a/a.go:3:\tF\t66.7%\ntotal:\t(statements)\t66.7%\n"
	fixtureStamp = "cmd: PNUT_FUSION_REGRESS=1 PNUT_FUSION_DIFF=/usr/local/bin/pnut-ts GOFLAGS= go test -count=1 -timeout 60m -covermode=atomic -coverpkg=example.com/m/a -coverprofile=/tmp/c.out  ./...\n"
	goodReview   = `{"entries":[{"file":"a/a.go","func":"F","text":"{ return 1 ; }","class":"needs-test","reason":"no test calls F with a positive argument"}]}`
)

// fixture is a one-package module with a coverage run of it.
type fixture struct {
	t    *testing.T
	root string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, root: t.TempDir()}
	f.write("go.mod", "module "+fixtureModule+"\n\ngo 1.27\n")
	f.write("a/a.go", fixtureSource)
	f.write("dist/coverage/coverage.out", fixtureProfile)
	f.write("dist/coverage/func.txt", fixtureFunc)
	f.write("dist/coverage/run.stamp", fixtureStamp)
	f.write("coverage/reviewed.json", goodReview)
	f.write("dist/coverage/language.tsv", languageRecord)
	f.write("coverage/language-notes.json", `{"notes":[]}`)
	for _, dir := range []string{"internal/p1/errtext", "internal/p2/errtext", "internal/p2/pfloat"} {
		f.write(dir+"/errors.go", "package p\n\ntype Error string\n\nconst First Error = \"Expected "+dir+"\"\n")
	}
	f.write("dist/p1-refcover/run.stamp", gcovStamp)
	f.write("dist/p1-refcover/lines.tsv", gcovLines)
	writeP1Corpus(t, filepath.Join(f.root, filepath.FromSlash(regress.TargetP1.Root)))
	writeP2Corpus(t, filepath.Join(f.root, filepath.FromSlash(regress.TargetP2.Root)))
	return f
}

func (f *fixture) write(name, content string) {
	f.t.Helper()
	p := filepath.Join(f.root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) read(name string) string {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.root, filepath.FromSlash(name)))
	if err != nil {
		f.t.Fatal(err)
	}
	return string(data)
}

func (f *fixture) run(args ...string) (code int, stdout, stderr string) {
	f.t.Helper()
	var out, errw bytes.Buffer
	code = run(append([]string{"-root", f.root}, args...), &out, &errw)
	return code, out.String(), errw.String()
}

func TestExitCodes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*fixture)
		want   int
		stderr string
	}{
		{"every unexecuted block reviewed", func(*fixture) {}, 0, ""},
		{"a stale entry does not fail", func(f *fixture) {
			f.write("coverage/reviewed.json", `{"entries":[
 {"file":"a/a.go","func":"F","text":"{ return 1 ; }","class":"needs-test","reason":"no test calls F with a positive argument"},
 {"file":"a/a.go","func":"Gone","text":"return 9 ;","class":"defensive","reason":"a function that no longer exists"}]}`)
		}, 0, ""},
		{"a new unreviewed block", func(f *fixture) {
			f.write("coverage/reviewed.json", `{"entries":[]}`)
		}, 1, "not reviewed"},
		{"a reviewed entry for another block leaves this one unreviewed", func(f *fixture) {
			f.write("coverage/reviewed.json", `{"entries":[{"file":"a/a.go","func":"F","text":"return 0 ;","class":"defensive","reason":"some other block"}]}`)
		}, 1, "return 1"},
		{"an entry with no reason", func(f *fixture) {
			f.write("coverage/reviewed.json", `{"entries":[{"file":"a/a.go","func":"F","text":"{ return 1 ; }","class":"needs-test","reason":""}]}`)
		}, 3, "no real reason"},
		{"an entry with a placeholder reason", func(f *fixture) {
			f.write("coverage/reviewed.json", `{"entries":[{"file":"a/a.go","func":"F","text":"{ return 1 ; }","class":"needs-test","reason":"TODO"}]}`)
		}, 3, "placeholder"},
		{"an entry with an unknown class", func(f *fixture) {
			f.write("coverage/reviewed.json", `{"entries":[{"file":"a/a.go","func":"F","text":"{ return 1 ; }","class":"fine","reason":"it is fine"}]}`)
		}, 3, "not one of"},
		{"a filtered run (-run)", func(f *fixture) {
			f.write("dist/coverage/run.stamp", strings.Replace(fixtureStamp, "go test", "go test -run TestX", 1))
		}, 2, "filtered"},
		{"a filtered run (-short=true)", func(f *fixture) {
			f.write("dist/coverage/run.stamp", strings.Replace(fixtureStamp, "go test", "go test -short=true", 1))
		}, 2, "filtered"},
		{"a filtered run (GOFLAGS)", func(f *fixture) {
			// The environment form of a filter is a filter too.
			f.write("dist/coverage/run.stamp", strings.Replace(fixtureStamp, "GOFLAGS=", "GOFLAGS=-test.skip=Slow", 1))
		}, 2, "filtered"},
		{"a run without the regression suites", func(f *fixture) {
			f.write("dist/coverage/run.stamp", strings.Replace(fixtureStamp, "PNUT_FUSION_REGRESS=1 ", "", 1))
		}, 2, "regression suites"},
		{"a run of one package only", func(f *fixture) {
			f.write("dist/coverage/run.stamp", strings.Replace(fixtureStamp, "./...", "./a", 1))
		}, 2, "did not cover ./..."},
		{"no stamp", func(f *fixture) {
			_ = os.Remove(filepath.Join(f.root, "dist/coverage/run.stamp"))
		}, 2, "no run stamp"},
		{"no profile", func(f *fixture) {
			_ = os.Remove(filepath.Join(f.root, "dist/coverage/coverage.out"))
		}, 2, "no coverage profile"},
		{"no -func total", func(f *fixture) {
			f.write("dist/coverage/func.txt", "a.go:3:\tF\t66.7%\n")
		}, 2, "total"},
		{"a profile missing a covered package", func(f *fixture) {
			f.write("dist/coverage/run.stamp", strings.Replace(fixtureStamp, "-coverpkg=example.com/m/a", "-coverpkg=example.com/m/a,example.com/m/b", 1))
		}, 2, "example.com/m/b"},
		{"a profile older than the tree", func(f *fixture) {
			f.write("a/a.go", "package a\n")
		}, 2, "does not match the tree"},
		{"no review file", func(f *fixture) {
			_ = os.Remove(filepath.Join(f.root, "coverage/reviewed.json"))
		}, 2, "does not exist"},
		{"a malformed review file", func(f *fixture) {
			f.write("coverage/reviewed.json", "{")
		}, 2, "reviewed.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			tt.mutate(f)
			code, out, errw := f.run()
			if code != tt.want {
				t.Fatalf("exit %d, want %d\nstdout: %s\nstderr: %s", code, tt.want, out, errw)
			}
			if !strings.Contains(errw, tt.stderr) {
				t.Errorf("stderr does not mention %q: %s", tt.stderr, errw)
			}
			_, statErr := os.Stat(filepath.Join(f.root, "dist/coverage/stats.txt"))
			if (code == 0) != (statErr == nil) {
				t.Errorf("exit %d but the record of a clean check exists = %v", code, statErr == nil)
			}
		})
	}
}

func TestCleanCheckRecordsCoverageAndCounts(t *testing.T) {
	f := newFixture(t)
	code, out, errw := f.run()
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if want := "coverage: 66.7\nneeds-test: 1\ndefensive: 0\nhost-failure: 0\nnot-classified: 0\n"; f.read("dist/coverage/stats.txt") != want {
		t.Errorf("stats = %q, want %q", f.read("dist/coverage/stats.txt"), want)
	}
	if !strings.Contains(out, "66.7%") || !strings.Contains(out, "1 needs-test") {
		t.Errorf("stdout = %q", out)
	}
}

func TestStaleRecordIsRemovedByAFailingCheck(t *testing.T) {
	f := newFixture(t)
	if code, _, errw := f.run(); code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	f.write("coverage/reviewed.json", `{"entries":[]}`)
	if code, _, _ := f.run(); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if _, err := os.Stat(filepath.Join(f.root, "dist/coverage/stats.txt")); err == nil {
		t.Error("the record of the earlier clean check survived a failing check")
	}
}

// -list-stale names the entries whose block no longer goes unexecuted, and only
// those.
func TestListStaleNamesTheStaleEntries(t *testing.T) {
	f := newFixture(t)
	f.write("coverage/reviewed.json", `{"entries":[
 {"file":"a/a.go","func":"F","text":"{ return 1 ; }","class":"needs-test","reason":"no test calls F with a positive argument"},
 {"file":"a/a.go","func":"Gone","text":"return 9 ;","class":"defensive","reason":"a function that no longer exists"}]}`)
	code, out, errw := f.run("-list-stale")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if !strings.Contains(out, `"func":"Gone"`) || strings.Contains(out, `"func":"F"`) {
		t.Errorf("listed\n%s\nwant only the Gone entry", out)
	}
	f.write("coverage/reviewed.json", goodReview)
	if _, out, _ := f.run("-list-stale"); strings.Contains(out, `"file"`) {
		t.Errorf("a review with no stale entry listed\n%s", out)
	}
}

func TestEmitUnlistedThenMerge(t *testing.T) {
	f := newFixture(t)
	f.write("coverage/reviewed.json", `{"entries":[]}`)
	code, out, errw := f.run("-emit-unlisted")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if !strings.Contains(out, `"text":"{ return 1 ; }"`) || !strings.Contains(out, `"at":"a/a.go:4"`) {
		t.Fatalf("emitted entries lack the block and its place:\n%s", out)
	}
	// Unclassified, the emitted entries are refused, and the review stays as it was.
	f.write("emitted.json", out)
	if code, _, errw := f.run("-merge-reviewed", filepath.Join(f.root, "emitted.json")); code != 3 || !strings.Contains(errw, "not merged") {
		t.Fatalf("merging unclassified entries: exit %d: %s", code, errw)
	}
	if f.read("coverage/reviewed.json") != `{"entries":[]}` {
		t.Error("a refused merge changed the review")
	}
	f.write("classified.json", strings.Replace(strings.Replace(out, `"class":""`, `"class":"defensive"`, 1), `"reason":""`, `"reason":"x is never positive here"`, 1))
	if code, _, errw := f.run("-merge-reviewed", filepath.Join(f.root, "classified.json")); code != 0 {
		t.Fatalf("merging classified entries: exit %d: %s", code, errw)
	}
	if strings.Contains(f.read("coverage/reviewed.json"), `"at"`) {
		t.Error("the emitted place was stored in the review")
	}
	if code, _, errw := f.run(); code != 0 {
		t.Fatalf("check after merge: exit %d: %s", code, errw)
	}
	if got := f.read("dist/coverage/stats.txt"); !strings.Contains(got, "defensive: 1") {
		t.Errorf("stats = %q, want the block counted as defensive", got)
	}
}

func TestMergeReplacesAndSorts(t *testing.T) {
	f := newFixture(t)
	f.write("incoming.json", `{"entries":[
 {"file":"a/a.go","func":"F","text":"{ return 1 ; }","class":"defensive","reason":"reclassified after review"},
 {"file":"a/a.go","func":"Aaa","text":"x ;","class":"host-failure","reason":"an OS call fails"}]}`)
	code, out, errw := f.run("-merge-reviewed", filepath.Join(f.root, "incoming.json"))
	if code != 0 || !strings.Contains(out, "1 added, 1 updated") {
		t.Fatalf("exit %d: %s%s", code, out, errw)
	}
	got := f.read("coverage/reviewed.json")
	if aaa, f1 := strings.Index(got, `"func":"Aaa"`), strings.Index(got, `"func":"F"`); aaa < 0 || f1 < 0 || aaa > f1 {
		t.Errorf("entries are not in key order:\n%s", got)
	}
	if strings.Count(got, "\n") != 6 {
		t.Errorf("the file is not one entry per line:\n%s", got)
	}
}

func TestNormalizeIgnoresFormattingAndComments(t *testing.T) {
	a := normalize([]byte("{\n\t// explain\n\treturn  1 /* one */\n}"))
	b := normalize([]byte("{ return 1; }"))
	if a != b || a != "{ return 1 ; }" {
		t.Errorf("normalize = %q and %q", a, b)
	}
	long := normalize([]byte("x := " + strings.Repeat("a + ", 60) + "b"))
	other := normalize([]byte("x := " + strings.Repeat("a + ", 60) + "c"))
	if len(long) > maxText+12 || long == other {
		t.Errorf("a long block must be cut and still tell apart: %q vs %q", long, other)
	}
}

func TestMethodAndFunctionNames(t *testing.T) {
	dir := t.TempDir()
	src := "package a\n\ntype T[P any] struct{}\n\nfunc (t *T[P]) M() { println(1) }\n\nvar v = func() { println(2) }\n"
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	kr := newKeyer(dir)
	k, err := kr.keyOf(block{file: "a.go", startLine: 5, startCol: 19, endLine: 5, endCol: 34})
	if err != nil || k.Func != "T.M" {
		t.Errorf("method key = %+v, %v", k, err)
	}
	k, err = kr.keyOf(block{file: "a.go", startLine: 7, startCol: 16, endLine: 7, endCol: 30})
	if err != nil || k.Func != "(package)" {
		t.Errorf("package-level literal key = %+v, %v", k, err)
	}
}

// The front page of all releases shows each beside the one before, and links the
// report of each: its folder, or its tag where the tree has no pages of it. What
// the tree has of the others is left as it is.
func TestReportKeepsTheOtherReleases(t *testing.T) {
	f := newFixture(t)
	f.write("docs/coverage/history.json", `{"releases":[{"version":"0.0.8","coverage":"50.0","needsTest":9},{"version":"0.0.9","coverage":"60.0","needsTest":9}]}`)
	f.write("docs/coverage/0.0.8/gaps.html", "old")
	f.write("docs/coverage/0.0.9/README.md", "kept")
	for range 2 { // the second run replaces the release's row
		if code, out, errw := f.run("-report", "docs/coverage", "-version", "0.1.0"); code != 0 || !strings.Contains(out, "0.1.0") {
			t.Fatalf("report: exit %d: %s%s", code, out, errw)
		}
		if strings.Count(f.read("docs/coverage/history.json"), `"version"`) != 3 {
			t.Errorf("history = %s", f.read("docs/coverage/history.json"))
		}
		front := f.read("docs/coverage/README.md")
		for _, want := range []string{
			"| [0.1.0](0.1.0/README.md) | 66.7% (+6.7) | 66.7% | 1 (−8) |\n" +
				"| [0.0.9](0.0.9/README.md) | 60.0% (+10.0) | not recorded | 9 |\n" +
				"| [0.0.8](https://github.com/ironsheep/PNut-Fusion/tree/v0.0.8/docs/coverage/0.0.8) | 50.0% | not recorded | 9 |\n",
			"[**The report of 0.1.0**](0.1.0/README.md)",
		} {
			if !strings.Contains(front, want) {
				t.Errorf("the front page lacks %q:\n%s", want, front)
			}
		}
		// A release with none of a chip's figures has no row in its table.
		p1, _, _ := strings.Cut(front, "## Propeller 2")
		if strings.Contains(p1, "0.0.9") || !strings.Contains(p1, "| [0.1.0](0.1.0/README.md) | 19 |") {
			t.Errorf("the table of the Propeller 1:\n%s", p1)
		}
	}
	gaps := f.read("docs/coverage/0.1.0/gaps.md")
	for _, want := range []string{"| [a](#a) | 2 of 3 | 66.7% | 1 | 0 | 0 | 0 |", "## a\n",
		"| [a.go:4](https://github.com/ironsheep/PNut-Fusion/blob/v0.1.0/a/a.go#L4) | `F` | needs-test | no test calls F with a positive argument | `{ return 1 ; }` |"} {
		if !strings.Contains(gaps, want) {
			t.Errorf("gaps.md lacks %q:\n%s", want, gaps)
		}
	}
	if f.read("docs/coverage/0.0.9/README.md") != "kept" || f.read("docs/coverage/0.0.8/gaps.html") != "old" {
		t.Error("another release's folder was changed")
	}
}

// A block with no review is a line of the report and of the record, and stops
// nothing.
func TestReportShowsWhatIsNotClassified(t *testing.T) {
	f := newFixture(t)
	f.write("coverage/reviewed.json", `{"entries":[]}`)
	f.write("dist/coverage/stats.txt", "coverage: 99.9\n") // another run's
	if code, _, errw := f.run("-report", "docs/coverage", "-version", "0.1.0"); code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if gaps := f.read("docs/coverage/0.1.0/gaps.md"); !strings.Contains(gaps, "| `F` | not classified |  |") {
		t.Errorf("gaps.md does not show the block as not classified:\n%s", gaps)
	}
	want := "coverage: 66.7\nneeds-test: 0\ndefensive: 0\nhost-failure: 0\nnot-classified: 1\nnames: 3 of "
	if got := f.read("dist/coverage/stats.txt"); !strings.HasPrefix(got, want) {
		t.Errorf("stats = %q, want %q and the total", got, want)
	}
}

// A run that cannot be judged leaves the report as it was.
func TestReportRefusesWhatCannotBeJudged(t *testing.T) {
	remove := func(name string) func(*fixture) {
		return func(f *fixture) {
			if err := os.Remove(filepath.Join(f.root, name)); err != nil {
				f.t.Fatal(err)
			}
		}
	}
	write := func(name, text string) func(*fixture) { return func(f *fixture) { f.write(name, text) } }
	const notes = "coverage/language-notes.json"
	for _, tt := range []struct {
		name    string
		version string
		spoil   func(*fixture)
		want    int
		stderr  string
	}{
		{"a version that is not x.y.z", "dev-dirty", func(*fixture) {}, 2, "not a release version"},
		{"no language record", "0.1.0", remove("dist/coverage/language.tsv"), 2, "no language record"},
		{"an empty language record", "0.1.0", write("dist/coverage/language.tsv", strings.SplitAfter(languageRecord, "\n")[0]), 2, "holds nothing"},
		{"a name the language does not have", "0.1.0", write("dist/coverage/language.tsv", languageRecord+"p2 instruction GONE\t1\tSPIN/a\tgolden\n"), 2, "not this tree's record"},
		{"no notes", "0.1.0", remove(notes), 2, "no language notes"},
		{"a note with no reason", "0.1.0", write(notes, `{"notes":[{"chip":"p2","kind":"instruction","name":"SUB","reason":""}]}`), 3, "SUB"},
		{"a note of no element", "0.1.0", write(notes, `{"notes":[{"chip":"p3","kind":"instruction","name":"SUB","reason":"a real reason"}]}`), 2, "is no key"},
		{"two notes of one element", "0.1.0", write(notes, `{"notes":[{"chip":"p2","kind":"instruction","name":"SUB","reason":"a real reason"},{"chip":"p2","kind":"instruction","name":"SUB","reason":"a real reason"}]}`), 2, "two notes"},
		{"no OpenSpin report", "0.1.0", remove("dist/p1-refcover/lines.tsv"), 2, "p1-refcover"},
		{"no P1 corpus", "0.1.0", remove("testdata/p1/CON-tests/MANIFEST"), 2, "MANIFEST"},
		{"the last release's record is lost", "0.1.0", write("docs/coverage/history.json", `{"releases":[{"version":"0.0.9","coverage":"60.0","needsTest":9,"p1Names":"1/2"}]}`), 2, "language record of 0.0.9"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			tt.spoil(f)
			code, _, errw := f.run("-report", "docs/coverage", "-version", tt.version)
			if code != tt.want || !strings.Contains(errw, tt.stderr) {
				t.Errorf("exit %d, want %d with %q: %s", code, tt.want, tt.stderr, errw)
			}
			if _, err := os.Stat(filepath.Join(f.root, "docs/coverage/README.md")); err == nil {
				t.Error("a report was written")
			}
		})
	}
}

func TestVersionOrder(t *testing.T) {
	var h history
	for _, v := range []string{"0.10.0", "0.2.0", "1.0.0", "1.0.0-rc.1", "0.2.1"} {
		h.record(release{Version: v})
	}
	var got []string
	for _, r := range h.Releases {
		got = append(got, r.Version)
	}
	if want := "0.2.0 0.2.1 0.10.0 1.0.0-rc.1 1.0.0"; strings.Join(got, " ") != want {
		t.Errorf("order = %v, want %s", got, want)
	}
}
