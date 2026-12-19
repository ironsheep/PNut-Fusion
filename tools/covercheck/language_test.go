package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// languageRecord has two names of P1 and one of P2.
const languageRecord = "element\tcases\tfirst case\tbasis\n" +
	"p1 instruction ADD\t3\tDAT-PASM/add\tgolden\n" +
	"p1 constant PI\t1\tPROGRAMS/pi\treviewed\n" +
	"p2 instruction ADD\t1\tSPIN/add\tgolden\n"

func key1(kind langform.Kind, name, form string) langform.Key {
	return langform.Key{Chip: langform.P1, Kind: kind, Name: name, Form: form}
}

func key2(kind langform.Kind, name string) langform.Key {
	return langform.Key{Chip: langform.P2, Kind: kind, Name: name}
}

func items(keys ...langform.Key) []langcov.Item {
	var out []langcov.Item
	for _, k := range keys {
		out = append(out, langcov.Item{Key: k, Cases: 1, Case: "S/c", Basis: langcov.Golden})
	}
	return out
}

func TestCount(t *testing.T) {
	for _, tt := range []struct {
		c    count
		want string
	}{{count{0, 0}, "–"}, {count{0, 3}, "0.0%"}, {count{2, 3}, "66.7%"}, {count{9999, 10000}, "99.9%"}, {count{3, 3}, "100.0%"}} {
		if got := tt.c.percent(); got != tt.want {
			t.Errorf("%v: %s, want %s", tt.c, got, tt.want)
		}
	}
	if text, err := (count{4, 3}).MarshalText(); err == nil {
		t.Errorf("4 of 3 is written as %s", text)
	}
	for _, text := range []string{"", "3", "3/", "/3", "4/3", "-1/3", "1/2/3", "1 of 3"} {
		var c count
		if err := c.UnmarshalText([]byte(text)); err == nil {
			t.Errorf("%q is read as %v", text, c)
		}
	}
}

// The elements of the list are sorted into what is covered, what is not, what no
// reference can judge, and what changed since the last release.
func TestJudgeLanguage(t *testing.T) {
	add, sub, nop := key1(langform.Instruction, "ADD", ""), key1(langform.Instruction, "SUB", ""), key1(langform.Instruction, "NOP", "")
	addImm, addReg := key1(langform.Instruction, "ADD", "immediate"), key1(langform.Instruction, "ADD", "register")
	pi, gone, left := key1(langform.Constant, "PI", ""), key1(langform.Constant, "GONE", ""), key2(langform.Method, "LEFT")
	list := []langform.Key{sub, add, nop, addReg, addImm, pi, left}

	notes := map[langform.Key]string{left: "no reference", add: "now covered", gone: "not on the list"}
	l, err := judgeLanguage(list, items(add, addImm, pi), notes, lastLanguage{"0.5.0", items(pi, nop, gone)})
	if err != nil {
		t.Fatal(err)
	}
	var order []langform.Key
	for _, g := range l.groups {
		for _, e := range g.elements {
			order = append(order, e.Key)
		}
	}
	if want := []langform.Key{addReg, nop, sub, add, addImm, pi}; !slices.Equal(order, want) {
		t.Errorf("order  %v\nwant   %v", order, want)
	}
	names, forms := l.totals(langform.P1)
	if names != (count{2, 4}) || forms != (count{1, 2}) {
		t.Errorf("P1 %v names, %v forms; want 2 of 4 and 1 of 2", names, forms)
	}
	if names, _ := l.totals(langform.P2); names != (count{}) {
		t.Errorf("P2 %v names; its only name is one no reference can judge", names)
	}
	if !slices.Equal(l.delisted, []langform.Key{gone}) || !slices.Equal(l.staleNotes, []langform.Key{add, gone}) {
		t.Errorf("delisted %v, notes out of date %v", l.delisted, l.staleNotes)
	}
	d := l.detail("0.6.0", langform.P1)
	if want := []string{"Instructions: ADD", "Instructions: ADD, immediate"}; !slices.Equal(d.New, want) {
		t.Errorf("newly covered %q, want %q", d.New, want)
	}
	if want := []string{"Instructions: NOP"}; !slices.Equal(d.Lost, want) {
		t.Errorf("no longer covered %q, want %q", d.Lost, want)
	}
	if noted := l.detail("0.6.0", langform.P2).Noted; len(noted) != 1 || noted[0].Reason != "no reference" {
		t.Errorf("noted %v", noted)
	}
	tables, holes := l.tables()
	if got := tables[0].Rows[0]; got.Change != "+2 −1" || got.Names != "1 of 3" || got.FormsPercent != "50.0%" {
		t.Errorf("the instructions' row is %+v", got)
	}
	if got := tables[0].Rows[1]; got.Change != "none" || got.Forms != "–" || got.NamesPercent != "100.0%" {
		t.Errorf("the constants' row is %+v", got)
	}
	// Three of the chip's six elements are the one hole.
	if len(holes) != 1 || holes[0].Uncovered != 3 || holes[0].Adds != "50.0 points" {
		t.Errorf("holes %+v", holes)
	}

	if l, err = judgeLanguage(list, items(add), nil, lastLanguage{}); err != nil || len(l.changed) > 0 || l.change(0, 0) != "first figures" {
		t.Errorf("the first release with a record: %v, changed %v", err, l.changed)
	}

	for _, k := range []langform.Key{gone, key1(langform.Instruction, "ADD", "gone")} {
		var exit *exitError
		if _, err := judgeLanguage(list, items(add, k), nil, lastLanguage{}); !errors.As(err, &exit) || exit.code != exitNotEvaluable || !strings.Contains(exit.msg, k.String()) {
			t.Errorf("a record with %v, which is not on the list: %v", k, err)
		}
	}
}

// A name that is not covered is marked with a covered one that gives the same
// code, on its own chip, and is still not covered.
func TestSameCodeIsMarked(t *testing.T) {
	var list []langform.Key
	for _, name := range []string{"IF_B", "IF_C", "IF_E", "IF_Z"} {
		list = append(list, key1(langform.Condition, name, ""), key2(langform.Condition, name))
	}
	l, err := judgeLanguage(list, items(key1(langform.Condition, "IF_C", ""), key2(langform.Condition, "IF_E")), nil, lastLanguage{})
	if err != nil {
		t.Fatal(err)
	}
	for chip, want := range map[langform.Chip]map[string]string{
		langform.P1: {"IF_B": "IF_C", "IF_C": "", "IF_E": "", "IF_Z": ""},
		langform.P2: {"IF_B": "", "IF_C": "", "IF_E": "", "IF_Z": "IF_E"},
	} {
		got := make(map[string]string)
		for _, r := range l.detail("0.6.0", chip).Groups[0].Rows {
			got[r.Name] = r.SameAs
		}
		if !maps.Equal(got, want) {
			t.Errorf("%v: %v, want %v", chip, got, want)
		}
		if names, _ := l.totals(chip); names != (count{1, 4}) {
			t.Errorf("%v: %v names covered, want 1 of 4", chip, names)
		}
	}
}

// The largest holes come first, and there are no more than ten.
func TestLargestHoles(t *testing.T) {
	var list []langform.Key
	for kind := range kindTitles {
		for n := range int(kind) + 1 {
			list = append(list, key2(kind, fmt.Sprint("N", n)))
		}
	}
	l, err := judgeLanguage(list, nil, nil, lastLanguage{})
	if err != nil {
		t.Fatal(err)
	}
	_, holes := l.tables()
	if len(holes) != maxHoles || holes[0].Uncovered != len(kindTitles) || holes[9].Uncovered != len(kindTitles)-9 {
		t.Errorf("holes %+v", holes)
	}
}

// Every kind of the languages' elements has a title.
func TestKindTitles(t *testing.T) {
	elements, err := langcov.Elements(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range elements {
		if kindTitles[k.Kind] == "" {
			t.Errorf("%v has no title", k.Kind)
		}
	}
}

func TestCompilerRows(t *testing.T) {
	regions := []region{{"internal/p1/a", 10, 9}, {"internal/p2/b", 20, 10}, {"cmd/pnuts", 5, 5}}
	const funcs = "m/internal/p1/a/a.go:3:\tF\t\t100.0%\nm/internal/p2/b/b.go:3:\tG\t0.0%\nm/internal/p2/b/b.go:9:\tH\t50.0%\nm/cmd/pnuts/main.go:1:\tmain\t100.0%\ntotal:\t(statements)\t68.6%\n"
	want := []compilerRow{
		{"P1 compiler", "9 of 10", "90.0%", "1 of 1", "1 of 1", "–"},
		{"P2 compiler", "10 of 20", "50.0%", "1 of 2", "0 of 2", "–"},
		{"Shared code", "5 of 5", "100.0%", "1 of 1", "1 of 1", "–"},
		{"Total", "24 of 35", "68.6%", "3 of 4", "2 of 4", "was 60.0%"},
	}
	if got := compilerRows(regions, funcs, "m", "was 60.0%"); !slices.Equal(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// The figures of the summary, the detail, the history and the record are the
// same ones, and a second run writes the same bytes.
func TestReportFiguresAgree(t *testing.T) {
	f := newFixture(t)
	code, out, errw := f.run("-report", "docs/coverage", "-version", "0.5.0")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errw)
	}
	elements, err := langcov.Elements(f.root)
	if err != nil {
		t.Fatal(err)
	}
	p1, p1Forms, p2 := 0, 0, 0
	for _, k := range elements {
		switch {
		case k.Form != "" && k.Chip == langform.P1:
			p1Forms++
		case k.Form != "":
		case k.Chip == langform.P1:
			p1++
		default:
			p2++
		}
	}
	for file, want := range map[string]string{
		"docs/coverage/0.5.0/summary.html":     fmt.Sprintf("2 of %d</td>", p1),
		"docs/coverage/0.5.0/language-p1.html": fmt.Sprintf("2 of %d names covered", p1),
		"docs/coverage/0.5.0/language-p2.html": fmt.Sprintf("1 of %d names covered", p2),
		"docs/coverage/history.json":           fmt.Sprintf(`"statements":"2/3","openspin":"2/4","p1Names":"2/%d"`, p1),
		"docs/coverage/index.html":             fmt.Sprintf("1 of %d (0.", p2),
		"dist/coverage/stats.txt":              fmt.Sprintf("names: 3 of %d\n", p1+p2),
		"docs/coverage/0.5.0/language.tsv":     languageRecord,
	} {
		if !strings.Contains(f.read(file), want) {
			t.Errorf("%s lacks %q", file, want)
		}
	}
	if want := fmt.Sprintf("2 of %d", p1); !strings.Contains(out, want) || !strings.Contains(out, "first figures") {
		t.Errorf("the printed summary lacks %q or its first figures:\n%s", want, out)
	}
	page := f.read("docs/coverage/0.5.0/language-p1.html")
	if got, want := strings.Count(page, "<tr class=\"gap\">"), p1-2+p1Forms; got != want {
		t.Errorf("%d rows of uncovered names and forms, want %d", got, want)
	}
	if !strings.Contains(page, `<tr class="single"><td><code>PI</code></td><td></td><td class="n">1</td><td>PROGRAMS/pi (expected file corrects the reference)`) {
		t.Error("PI is not shown as resting on one case that corrects the reference")
	}
	before := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(f.root, "docs/coverage/*/*"))
	for _, file := range files {
		data, _ := os.ReadFile(file)
		before[file] = string(data)
	}
	if len(before) != 6 {
		t.Errorf("%d files in the release's folder, want 6", len(before))
	}
	f.run("-report", "docs/coverage", "-version", "0.5.0")
	for file, text := range before {
		if data, _ := os.ReadFile(file); string(data) != text {
			t.Errorf("a second run changes %s", file)
		}
	}
}

// git runs git in the fixture's folder.
func (f *fixture) git(args ...string) {
	f.t.Helper()
	args = append([]string{"-C", f.root, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)
	if code, out := exitCode(f.t, exec.Command("git", args...)); code != 0 {
		f.t.Fatalf("git %v: %s", args, out)
	}
}

// tag makes the fixture's folder a repository whose one commit holds its
// reports, tagged as the release version.
func (f *fixture) tag(version string) {
	f.t.Helper()
	f.git("init", "-q")
	f.git("add", "docs")
	f.git("commit", "-q", "-m", version)
	f.git("tag", "v"+version)
}

// The changes are since the record at the last release's tag, whatever the tree
// has in its place.
func TestReportComparesWithTheTag(t *testing.T) {
	f := newFixture(t)
	report := func(version string) string {
		t.Helper()
		if code, _, errw := f.run("-report", "docs/coverage", "-version", version); code != 0 {
			t.Fatalf("%s: exit %d: %s", version, code, errw)
		}
		return f.read("docs/coverage/" + version + "/language-p2.html")
	}
	report("0.5.0")
	f.tag("0.5.0")
	f.write("docs/coverage/0.5.0/language.tsv", strings.Replace(languageRecord, "p2 instruction ADD", "p2 instruction SUB", 1))
	f.write("dist/coverage/language.tsv", strings.Replace(languageRecord, "p2 instruction ADD", "p2 instruction XOR", 1))
	for range 2 { // the second run finds the last release's folder gone from the tree
		page := report("0.6.0")
		for _, want := range []string{"<h2>Covered at 0.5.0 and not now</h2>\n<ul>\n<li>Instructions: ADD</li>\n</ul>", "<h2>Newly covered since 0.5.0</h2>\n<ul>\n<li>Instructions: XOR</li>\n</ul>"} {
			if !strings.Contains(page, want) {
				t.Errorf("the page lacks %q", want)
			}
		}
	}
}

// The language's pages are written for a run of the suites alone, with nothing
// said of the compiler's code.
func TestLanguageReport(t *testing.T) {
	f := newFixture(t)
	if err := os.Remove(filepath.Join(f.root, "dist/coverage/coverage.out")); err != nil {
		t.Fatal(err)
	}
	code, out, errw := f.run("-language-report", "dist/language")
	if code != 0 || !strings.Contains(out, "P2 language") || strings.Contains(out, "The compiler itself") {
		t.Fatalf("exit %d: %s%s", code, out, errw)
	}
	for _, name := range []string{"summary.html", "language-p1.html", "language-p2.html"} {
		f.read("dist/language/" + name)
	}
	if strings.Contains(f.read("dist/language/summary.html"), "gaps.html") {
		t.Error("the summary links a page that was not written")
	}
	if err := os.Remove(filepath.Join(f.root, "dist/coverage/language.tsv")); err != nil {
		t.Fatal(err)
	}
	if code, _, errw := f.run("-language-report", "dist/language"); code != 2 || !strings.Contains(errw, "no language record") {
		t.Errorf("no record: exit %d: %s", code, errw)
	}
}
