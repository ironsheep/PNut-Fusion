package main

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// tree makes a source tree in a temporary folder with the given files.
func tree(t *testing.T, files map[string]string) sourceTree {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	st, err := newSourceTree(root)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestOneHeaderHasOneName(t *testing.T) {
	st := tree(t, map[string]string{"PropellerCompiler/CompileSpin.h": "", "SpinSource/openspin.cpp": ""})
	root := st.root
	tests := []struct {
		cwd, name, want string
		covered         bool
	}{
		{filepath.Join(root, "PropellerCompiler"), "CompileSpin.h", "PropellerCompiler/CompileSpin.h", true},
		{root, "SpinSource/../PropellerCompiler/CompileSpin.h", "PropellerCompiler/CompileSpin.h", true},
		{root, "SpinSource/openspin.cpp", "SpinSource/openspin.cpp", true},
		{root, filepath.Join(root, "SpinSource", "openspin.cpp"), "SpinSource/openspin.cpp", true},
		{root, "/usr/include/c++/12/cmath", "/usr/include/c++/12/cmath", false},
		{root, "README.md", "README.md", false},
	}
	for _, tt := range tests {
		got, covered := st.name(tt.cwd, tt.name)
		if got != tt.want || covered != tt.covered {
			t.Errorf("name(%q, %q) = %q, %t; want %q, %t", tt.cwd, tt.name, got, covered, tt.want, tt.covered)
		}
	}
}

func TestMergeCountsALineOnceUnderEveryObject(t *testing.T) {
	st := tree(t, map[string]string{"PropellerCompiler/h.h": "", "PropellerCompiler/a.cpp": ""})
	fn := []gcovFunction{{Name: "_Z1fv", Demangled: "f()", StartLine: 1, EndLine: 5}}
	// The header as two objects see it: one compiled in PropellerCompiler, one
	// at the root. Line 2 ran in one object with a block that did not, and
	// fully in the other: it is executed. Line 3 has an unexecuted block in
	// every object that ran it: partial. Line 4 never ran.
	inner := gcovReport{CWD: filepath.Join(st.root, "PropellerCompiler"), Files: []gcovSource{{
		File: "h.h", Functions: fn, Lines: []gcovLine{
			{Number: 2, Count: 3, UnexecutedBlock: true, Function: "_Z1fv"},
			{Number: 3, Count: 1, UnexecutedBlock: true, Function: "_Z1fv"},
			{Number: 4, Count: 0, UnexecutedBlock: true, Function: "_Z1fv"},
		},
	}}}
	outer := gcovReport{CWD: st.root, Files: []gcovSource{
		{File: "SpinSource/../PropellerCompiler/h.h", Functions: fn, Lines: []gcovLine{
			{Number: 2, Count: 4, Function: "_Z1fv"},
			{Number: 3, Count: 0, Function: "_Z1fv"},
			{Number: 4, Count: 0, UnexecutedBlock: true, Function: "_Z1fv"},
		}},
		{File: "/usr/include/c++/12/cmath", Lines: []gcovLine{{Number: 9, Count: 1}}},
	}}
	m := newMerged()
	m.add(inner, st)
	m.add(outer, st)
	if len(m.lines) != 3 {
		t.Fatalf("%d lines, want 3: %v", len(m.lines), m.lines)
	}
	want := map[int]struct {
		count int64
		state string
	}{2: {7, stateExecuted}, 3: {1, statePartial}, 4: {0, stateUnexecuted}}
	for n, w := range want {
		lc := m.lines[lineID{"PropellerCompiler/h.h", n}]
		if lc == nil || lc.count != w.count || lc.state() != w.state {
			t.Errorf("line %d = %+v, want count %d, %s", n, lc, w.count, w.state)
		}
	}
	if got := len(m.spellings["PropellerCompiler/h.h"]); got != 2 {
		t.Errorf("%d spellings recorded, want 2", got)
	}
	if m.outside["/usr/include/c++/12/cmath"] != 1 {
		t.Errorf("outside = %v", m.outside)
	}
}

func TestReadReport(t *testing.T) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write([]byte(`{"format_version":"1","current_working_directory":"/b","files":[{"file":"a.cpp","lines":[{"line_number":3,"count":2,"unexecuted_block":false,"function_name":"_Z1fv"}],"functions":[{"name":"_Z1fv","demangled_name":"f()","start_line":1,"end_line":4}]}]}`))
	_ = zw.Close()
	rep, err := readReport(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if rep.CWD != "/b" || len(rep.Files) != 1 || rep.Files[0].Lines[0].Count != 2 || rep.Files[0].Functions[0].Demangled != "f()" {
		t.Errorf("report = %+v", rep)
	}
}

func TestNormalizeLines(t *testing.T) {
	src := "  int a =  1; // one\n" +
		"x = \"// not a comment\"; /* a\n" +
		"still comment */ y = '\\'';\n" +
		"\treturn  false;\r\n" +
		"s = \"caf\xe9\";\n"
	got := normalizeLines([]byte(src))
	want := []string{
		"int a = 1;",
		`x = "// not a comment";`,
		`y = '\'';`,
		"return false;",
		`s = "café";`,
		"",
	}
	if !slices.Equal(got, want) {
		t.Errorf("normalizeLines =\n%q\nwant\n%q", got, want)
	}
}

func TestKeysAreUniqueWithinAFunction(t *testing.T) {
	src := "bool f()\n{\n    if (a)\n        return false;\n    if (b)\n        return false;\n    return true;\n}\nint g;\n"
	st := tree(t, map[string]string{"PropellerCompiler/a.cpp": src})
	s := newSources(st)
	f := []function{{"f()", 1, 8}}
	tests := []struct {
		line     int
		funcs    []function
		fn, text string
	}{
		{4, f, "f()", "return false; #1"},
		{6, f, "f()", "return false; #2"},
		{7, f, "f()", "return true;"},
		{9, nil, fileScope, "int g;"},
	}
	for _, tt := range tests {
		fn, text, err := s.key(lineID{"PropellerCompiler/a.cpp", tt.line}, &lineCount{funcs: tt.funcs})
		if err != nil || fn != tt.fn || text != tt.text {
			t.Errorf("line %d: %q %q %v; want %q %q", tt.line, fn, text, err, tt.fn, tt.text)
		}
	}
	if _, _, err := s.key(lineID{"PropellerCompiler/a.cpp", 99}, &lineCount{}); err == nil {
		t.Error("a line past the end of the source must be an error")
	}
}

func TestEnclosingIsTheInnermostFunction(t *testing.T) {
	lc := &lineCount{funcs: []function{{"outer()", 1, 50}, {"b()", 10, 12}, {"a()", 10, 12}}}
	if f, ok := lc.enclosing(); !ok || f.name != "a()" {
		t.Errorf("enclosing = %+v, %t; want a()", f, ok)
	}
}

func TestBuildRowsWritesEveryLineInOrder(t *testing.T) {
	st := tree(t, map[string]string{"SpinSource/b.cpp": "x;\ny;\n", "PropellerCompiler/a.cpp": "p;\n"})
	m := newMerged()
	m.lines[lineID{"SpinSource/b.cpp", 2}] = &lineCount{count: 0}
	m.lines[lineID{"SpinSource/b.cpp", 1}] = &lineCount{count: 2, counted: true}
	m.lines[lineID{"PropellerCompiler/a.cpp", 1}] = &lineCount{count: 1, counted: true, partial: true}
	rows, err := buildRows(m, newSources(st))
	if err != nil {
		t.Fatal(err)
	}
	want := linesHeader + "\n" +
		"PropellerCompiler/a.cpp\t1\t(file scope)\t1\tpartial\tp;\n" +
		"SpinSource/b.cpp\t1\t(file scope)\t2\texecuted\tx;\n" +
		"SpinSource/b.cpp\t2\t(file scope)\t0\tunexecuted\ty;\n"
	if got := linesText(rows); got != want {
		t.Errorf("lines.tsv =\n%s\nwant\n%s", got, want)
	}
}

func TestGainless(t *testing.T) {
	a, b, c := lineID{"f", 1}, lineID{"f", 2}, lineID{"f", 3}
	all := map[lineID]bool{a: true, b: true, c: true}
	before := map[lineID]bool{a: true}
	sets := []map[lineID]bool{
		{a: true},          // only what the programs execute
		{b: true},          // shares its one line with the next
		{b: true, c: true}, // the one case that executes c
	}
	got, err := gainless([]string{"x", "y", "z"}, sets, before, all)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"x", "y"}) {
		t.Errorf("gainless = %v, want [x y]", got)
	}
	if _, err := gainless([]string{"x"}, []map[lineID]bool{{lineID{"f", 9}: true}}, nil, all); err == nil {
		t.Error("a line one case executes and the union does not must be an error")
	}
}

func TestSelection(t *testing.T) {
	if _, err := newSelection(nil, nil, nil, nil, []string{"quiet+eeprom"}); err == nil {
		t.Error("a derived eeprom mode without its default compile's mode must be refused")
	}
	quiet := p1corpus.Run{Top: "top.spin", Options: []p1corpus.Option{{Term: p1corpus.Quiet}, {Term: p1corpus.Include, Value: "../lib"}}}
	s, err := newSelection(nil, []string{"EXCEPT-tests/a", "b"}, []string{"b"}, []string{quiet.ID()}, []string{"quiet", "quiet+eeprom"})
	if err != nil {
		t.Fatal(err)
	}
	if s.whole() {
		t.Error("a selection reports itself whole")
	}
	ex := &area{dir: "x"}
	ex.Dir = "EXCEPT-tests"
	if !s.hasCase(caseRef{ex, p1corpus.Case{Name: "a"}}) || s.hasCase(caseRef{ex, p1corpus.Case{Name: "b"}}) {
		t.Error("case selection: want a in and b, excluded, out")
	}
	eeprom := quiet
	eeprom.Options = append(slices.Clone(quiet.Options), p1corpus.Option{Term: p1corpus.Eeprom})
	unused := p1corpus.Run{Top: "top.spin", Options: []p1corpus.Option{{Term: p1corpus.Quiet}, {Term: p1corpus.Unused}}}
	if modeOf(eeprom) != "quiet+eeprom" || modeOf(p1corpus.Run{Raw: true}) != "raw" {
		t.Errorf("modeOf = %q, %q", modeOf(eeprom), modeOf(p1corpus.Run{Raw: true}))
	}
	if !s.hasRun(quiet, quiet) || !s.hasRun(eeprom, quiet) || s.hasRun(unused, unused) {
		t.Error("run selection: want the quiet run and its eeprom compile in, the unused run out")
	}
	var zero selection
	if !zero.whole() || !zero.hasRun(unused, unused) {
		t.Error("the zero selection is the whole corpus")
	}
}

func TestStampText(t *testing.T) {
	got := stampText([]string{"-run", "top.spin quiet", "-out", "d"})
	if want := "cmd: p1refcover -run \"top.spin quiet\" -out d\n"; got != want {
		t.Errorf("stamp = %q, want %q", got, want)
	}
	if !strings.HasPrefix(stampText(nil), "cmd: p1refcover") {
		t.Error("an empty command line still names the tool")
	}
}
