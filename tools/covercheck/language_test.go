package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	var gained, lost []langform.Key
	for _, e := range l.changed {
		if e.isNew {
			gained = append(gained, e.Key)
		}
		if e.lost {
			lost = append(lost, e.Key)
		}
	}
	if !slices.Equal(gained, []langform.Key{add, addImm}) || !slices.Equal(lost, []langform.Key{nop}) {
		t.Errorf("newly covered %v, no longer covered %v", gained, lost)
	}
	if len(l.noted) != 1 || l.noted[0].Key != left || l.noted[0].note != "no reference" {
		t.Errorf("noted %v", l.noted)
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
	want := map[langform.Chip]map[string]string{
		langform.P1: {"IF_B": "IF_C", "IF_C": "", "IF_E": "", "IF_Z": ""},
		langform.P2: {"IF_B": "", "IF_C": "", "IF_E": "", "IF_Z": "IF_E"},
	}
	for _, g := range l.groups {
		got := make(map[string]string)
		for _, e := range g.elements {
			got[e.Key.Name] = e.sameAs
		}
		if !maps.Equal(got, want[g.chip]) {
			t.Errorf("%v: %v, want %v", g.chip, got, want[g.chip])
		}
		if g.names != (count{1, 4}) {
			t.Errorf("%v: %v names covered, want 1 of 4", g.chip, g.names)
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
		{"P1 compiler", "9 of 10", "90.0%", "1 of 1", "1 of 1"},
		{"P2 compiler", "10 of 20", "50.0%", "1 of 2", "0 of 2"},
		{"Shared code", "5 of 5", "100.0%", "1 of 1", "1 of 1"},
		{"Total", "24 of 35", "68.6%", "3 of 4", "2 of 4"},
	}
	if got := compilerRows(regions, funcs, "m"); !slices.Equal(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// The figures of the summary, the detail, the history and the record are the
// same ones, and a second run writes the same bytes.
func TestReportFiguresAgree(t *testing.T) {
	f := newFixture(t)
	f.write("testdata/p2/SPIN-tests/add.spin2", "PUB main()\n")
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
		"docs/coverage/0.5.0/README.md":          fmt.Sprintf("| Propeller 2 | Language names | 1 of %d |", p2),
		"docs/coverage/0.5.0/p1.md":              fmt.Sprintf("2 of %d names covered", p1),
		"docs/coverage/0.5.0/p2-instructions.md": "| `ADD` |  | 1 | [SPIN/add][1] |\n",
		"docs/coverage/history.json":             fmt.Sprintf(`"statements":"2/3","sharedCode":"2/3","openspin":"2/4","p1Cases":19,"p1Names":"2/%d"`, p1),
		"docs/coverage/README.md":                fmt.Sprintf("| 1 of %d |", p2),
		"dist/coverage/stats.txt":                fmt.Sprintf("names: 3 of %d\n", p1+p2),
		"docs/coverage/0.5.0/language.tsv":       languageRecord,
	} {
		if !strings.Contains(f.read(file), want) {
			t.Errorf("%s lacks %q", file, want)
		}
	}
	if want := fmt.Sprintf("2 of %d", p1); !strings.Contains(out, want) || !strings.Contains(out, "first figures") {
		t.Errorf("the printed summary lacks %q or its first figures:\n%s", want, out)
	}
	if want := "[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.0/testdata/p2/SPIN-tests/add.spin2\n"; !strings.HasSuffix(f.read("docs/coverage/0.5.0/p2-instructions.md"), want) {
		t.Errorf("the page does not end with the link %q", want)
	}
	page := f.read("docs/coverage/0.5.0/p1.md")
	if got, want := strings.Count(page, "| 0 | **not covered**"), p1-2+p1Forms; got != want {
		t.Errorf("%d rows of uncovered names and forms, want %d", got, want)
	}
	if !strings.Contains(page, "| `PI` |  | 1 | PROGRAMS/pi (expected file corrects the reference) |") {
		t.Error("PI is not shown as resting on one case that corrects the reference")
	}
	before := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(f.root, "docs/coverage/*/*"))
	for _, file := range files {
		data, _ := os.ReadFile(file)
		before[file] = string(data)
	}
	if len(before) < 4 {
		t.Errorf("%d files in the release's folder", len(before))
	}
	f.checkLinks("docs/coverage")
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
		return f.read("docs/coverage/"+version+"/README.md") + f.read("docs/coverage/"+version+"/p2-instructions.md")
	}
	report("0.5.0")
	f.tag("0.5.0")
	f.write("docs/coverage/0.5.0/language.tsv", strings.Replace(languageRecord, "p2 instruction ADD", "p2 instruction SUB", 1))
	f.write("dist/coverage/language.tsv", strings.Replace(languageRecord, "p2 instruction ADD", "p2 instruction XOR", 1))
	for range 2 {
		pages := report("0.6.0")
		for _, want := range []string{
			"covered now and not at 0.5.0: **1**.",
			"covered at 0.5.0 and not now: **1**.",
			"## Covered at 0.5.0 and not now\n\n- P2 Instructions: ADD\n",
			"| `ADD` |  | 0 | **not covered**, and was at 0.5.0 |  |\n",
			"| `XOR` |  | 1 | SPIN/add | new |\n",
		} {
			if !strings.Contains(pages, want) {
				t.Errorf("the pages lack %q", want)
			}
		}
	}
}

var (
	pageLink      = regexp.MustCompile(`\]\(([^)]*)\)`)
	pageReference = regexp.MustCompile(`\]\[(\d+)\]`)
	pageHeading   = regexp.MustCompile(`(?m)^#+ (.*)$`)
)

// checkLinks requires every link between the pages under a folder to lead to a
// page that is there, and to a heading it has.
func (f *fixture) checkLinks(folder string) {
	f.t.Helper()
	headings := map[string]map[string]bool{}
	pages := map[string]string{}
	root := filepath.Join(f.root, filepath.FromSlash(folder))
	err := filepath.WalkDir(root, func(file string, _ os.DirEntry, err error) error {
		if err != nil || filepath.Ext(file) != ".md" {
			return err
		}
		data, err := os.ReadFile(file)
		pages[file], headings[file] = string(data), map[string]bool{}
		for _, m := range pageHeading.FindAllStringSubmatch(pages[file], -1) {
			headings[file][anchor(m[1])] = true
		}
		return err
	})
	if err != nil || len(pages) == 0 {
		f.t.Fatalf("%d pages under %s: %v", len(pages), folder, err)
	}
	for file, text := range pages {
		for _, m := range pageLink.FindAllStringSubmatch(text, -1) {
			if strings.HasPrefix(m[1], "https://") || strings.HasSuffix(m[1], "/Coverage.md") {
				continue
			}
			target, place, hasPlace := strings.Cut(m[1], "#")
			at := file
			if target != "" {
				at = filepath.Join(filepath.Dir(file), filepath.FromSlash(target))
			}
			if headings[at] == nil || hasPlace && !headings[at][place] {
				f.t.Errorf("%s links %s, which is not there", filepath.Base(file), m[1])
			}
		}
		for _, m := range pageReference.FindAllStringSubmatch(text, -1) {
			if !strings.Contains(text, "\n["+m[1]+"]: ") {
				f.t.Errorf("%s has no target %s", filepath.Base(file), m[1])
			}
		}
	}
}

// The language's pages are written for a run of the suites alone, with nothing
// said of the compiler's code.
func TestLanguageReport(t *testing.T) {
	f := newFixture(t)
	f.write("testdata/p2/SPIN-tests/add.spin2", "PUB main()\n")
	if err := os.Remove(filepath.Join(f.root, "dist/coverage/coverage.out")); err != nil {
		t.Fatal(err)
	}
	code, out, errw := f.run("-language-report", "dist/language")
	if code != 0 || !strings.Contains(out, "P2 language") || strings.Contains(out, "The compiler itself") {
		t.Fatalf("exit %d: %s%s", code, out, errw)
	}
	f.checkLinks("dist/language")
	if page := f.read("dist/language/p2-instructions.md"); !strings.HasSuffix(page, "[1]: ../../testdata/p2/SPIN-tests/add.spin2\n") {
		t.Errorf("the page does not end with the link to the case in the tree:\n%s", page[max(0, len(page)-200):])
	}
	if err := os.Remove(filepath.Join(f.root, "dist/coverage/language.tsv")); err != nil {
		t.Fatal(err)
	}
	if code, _, errw := f.run("-language-report", "dist/language"); code != 2 || !strings.Contains(errw, "no language record") {
		t.Errorf("no record: exit %d: %s", code, errw)
	}
}
