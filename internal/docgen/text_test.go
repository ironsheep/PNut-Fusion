package docgen

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// A continuation indent wider than a line would never let wrapping shorten
// the line, so the document writes such a line whole.
func TestWrapIndentWiderThanALine(t *testing.T) {
	text := "  " + strings.Repeat("word ", 30) + "end"
	indent := strings.Repeat(" ", maxWidth+1)
	if got := wrap(text, indent); !slices.Equal(got, []string{text}) {
		t.Errorf("wrap with a %d-column indent = %q, want the text whole", len(indent), got)
	}
	// An indent of exactly the width still wraps, and ends.
	got := wrap(text, strings.Repeat(" ", maxWidth))
	if len(got) < 2 || got[0] != strings.TrimSuffix(text[:maxWidth+1], " ") {
		t.Errorf("wrap with a %d-column indent = %q", maxWidth, got)
	}
}

// A documented CON block whose names and values are wide enough to push its
// comment column past the line width keeps each constant on one line.
func TestWideConstantColumns(t *testing.T) {
	name := "A_" + strings.Repeat("N", 40)
	value := strings.Repeat("V", 60)
	src := "CON ' wide {Spin2_Doc_CON}\n  " + name + " = " + value + " ' " + strings.Repeat("comment ", 20) + "\nPUB go()\n"
	want := "  " + name + " = " + value + "    " + strings.TrimSpace(strings.Repeat("comment ", 20)) + "\n"
	if got := string(Generate("wide", src, Facts{Code: preproc.Code})); !strings.Contains(got, want) {
		t.Errorf("the constant is not written whole:\n%s", got)
	}
}

func TestUnits(t *testing.T) {
	for _, c := range []struct {
		s    string
		want int
	}{{"", 0}, {"abc", 3}, {"═══", 3}, {"a\U0001F600b", 4}} {
		if got := units(c.s); got != c.want {
			t.Errorf("units(%q) = %d, want %d", c.s, got, c.want)
		}
	}
	// A cut through a surrogate pair leaves U+FFFD.
	if got := substring("a\U0001F600b", 0, 2); got != "a�" {
		t.Errorf("substring through a pair = %q", got)
	}
	if got := substring("abcdef", 4, 1); got != "bcd" {
		t.Errorf("substring with its ends swapped = %q, want %q", got, "bcd")
	}
	if got := padStart("é", 3); got != "  é" {
		t.Errorf("padStart = %q", got)
	}
}

func TestSectionOf(t *testing.T) {
	for _, c := range []struct {
		line string
		want section
	}{
		{"CON", conSection},
		{"con ' x", conSection},
		{"Pub{x}", pubSection},
		{"PRI\tf()", priSection},
		{"PRı f()", priSection}, // dotless i is "I" in upper case
		{" CON", noSection},
		{"CONSTANT = 1", noSection},
		{"VA", noSection},
		{"DAT ", noSection},
	} {
		if got := sectionOf(c.line); got != c.want {
			t.Errorf("sectionOf(%q) = %d, want %d", c.line, got, c.want)
		}
	}
}

// Each item of a CON line is read as the compiler reads it: a '#' item starts
// an enumeration and names nothing, a NAME = value item is a constant with its
// value as written, and any other name, with a count in brackets or without,
// is enumerated, before any start as after one, and past a NAME = value line.
// An enumerated name is listed as written, with the value the lookup gives
// it, and one the lookup does not know is left out. The line's comment goes
// with its last item that is not a start, the comments above with its first
// constant. The values are those pnut-ts gives the names (-l).
func TestEnumerationLines(t *testing.T) {
	src := strings.Join([]string{
		"CON ' probe {Spin2_Doc_CON}",
		"  BEFORE_A, BEFORE_B ' bare names before any start",
		"  ' above",
		"  #5[3]",
		"  A, #9, B = 1, C ' last",
		"  D[2]",
		"  E = 1",
		"  F",
		"  #0, F_A, F_B, #20, F_C",
		"  #12 [ 2 ] , SPACED, OUT",
		"  ' kept for the next",
		"  #1",
		"  ' and this",
		"  G, H  ' gh",
		"  I, #7 ' i",
		"PUB go()",
		"",
	}, "\n")
	values := map[string]int32{
		"BEFORE_A": 0, "BEFORE_B": 1, "A": 5, "C": 9, "D": 10, "F": 12,
		"F_A": 0, "F_B": 1, "F_C": 20, "SPACED": 12, "OUT": 14, "G": 1, "H": 2, "I": 3,
	}
	facts := Facts{Code: preproc.Code, Constant: func(name string) (int32, bool) {
		v, ok := values[name]
		return v, ok
	}}
	details := strings.Join([]string{
		"Probe",
		"_____",
		"  BEFORE_A =  0",
		"  BEFORE_B =  1    bare names before any start",
		"  above",
		"  A        =  5",
		"  B        =  1",
		"  C        =  9    last",
		"  D[2]     = 10",
		"  E        =  1",
		"  F        = 12",
		"  F_A      =  0",
		"  F_B      =  1",
		"  F_C      = 20",
		"  SPACED   = 12",
		"  OUT      = 14",
		"  kept for the next",
		"  and this",
		"  G        =  1",
		"  H        =  2    gh",
		"  I        =  3    i",
		"",
	}, "\n")
	got := string(Generate("enum_lines", src, facts))
	if !strings.Contains(got, "\n"+details+"\n") {
		t.Errorf("the constant details are not the compiler's:\n%s", got)
	}
	if !strings.Contains(got, "\n  BEFORE_A, BEFORE_B, A, B, C, D[2], E, F, F_A, F_B, F_C, SPACED, OUT, G, H, I\n") {
		t.Errorf("the constant summary is not the compiler's:\n%s", got)
	}

	delete(values, "F")
	if got := string(Generate("enum_lines", src, facts)); strings.Contains(got, "  F        =") {
		t.Errorf("a name the lookup does not know is listed:\n%s", got)
	}
	if got := string(Generate("enum_lines", src, Facts{Code: preproc.Code})); !strings.Contains(got, "\n  B, E\n") {
		t.Errorf("with no lookup, the enumerated names are listed:\n%s", got)
	}
}

// The document reads the lines the compile's record says are active, and no
// others, whatever they hold, and names as features the symbols the record
// says were tested: those found defined, sorted, or, with none, that no
// feature is active.
func TestLinesAndFeaturesAreTheCompilers(t *testing.T) {
	src := "CON ' starts {Spin2_Doc_CON}\n  #FIRST, NAMED\n#ifdef GONE\n  HIDDEN\n#endif\nPUB go()\nPUB gone()\n"
	values := map[string]int32{"NAMED": 7, "HIDDEN": 8}
	facts := Facts{
		Code: preproc.Code,
		Lines: source.Activity{
			Active: []bool{true, true, false, false, false, true, false},
			Tests:  []source.SymbolTest{{Name: "zeta", Defined: true}, {Name: "GONE"}, {Name: "ALPHA", Defined: true}},
		},
		Constant: func(name string) (int32, bool) {
			v, ok := values[name]
			return v, ok
		},
	}
	got := string(Generate("starts", src, facts))
	if !strings.Contains(got, "  NAMED = 7\n") || strings.Contains(got, "HIDDEN") || strings.Contains(got, "gone") {
		t.Errorf("the lines read are not the active ones:\n%s", got)
	}
	if !strings.Contains(got, "  (Active features: ALPHA, ZETA)\n") {
		t.Errorf("the features are not the tested symbols found defined:\n%s", got)
	}
	facts.Lines.Tests = []source.SymbolTest{{Name: "GONE"}}
	if got := string(Generate("starts", src, facts)); !strings.Contains(got, "  (No optional features active)\n") {
		t.Errorf("no feature is active, but the document does not say so:\n%s", got)
	}
	facts.Lines.Tests = nil
	if got := string(Generate("starts", src, facts)); strings.Contains(got, "features") {
		t.Errorf("with no symbol tested, the document names features:\n%s", got)
	}
}

// A constant's value is its code as the compiler reads it: a quote in a string
// is not a comment, and a brace comment in the value is not part of it.
func TestValueIsTheCompilersCode(t *testing.T) {
	src := "CON ' values {Spin2_Doc_CON}\n" +
		"  QUOTE_CHAR = \"'\"              ' the quote character\n" +
		"  WIDTH = 4 { pixels }\n" +
		"  HEIGHT = 2 { rows } + 1       ' a comment inside the value\n" +
		"PUB go()\n"
	got := string(Generate("values", src, Facts{Code: preproc.Code}))
	for _, want := range []string{
		"  QUOTE_CHAR =   \"'\"    the quote character\n",
		"  WIDTH      =     4\n",
		"  HEIGHT     = 2 + 1    a comment inside the value\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the document does not hold %q:\n%s", want, got)
		}
	}
}

// The structure's size is the one the compile gave it.
func TestStructureSizeIsTheCompilers(t *testing.T) {
	src := "CON ' types {Spin2_Doc_CON}\n  STRUCT inner(LONG a)\n  STRUCT outer(inner i, BYTE b[3])\nPUB go()\n"
	sizes := map[string]int{"inner": 4, "outer": 99}
	got := string(Generate("types", src, Facts{StructSize: func(name string) (int, bool) {
		v, ok := sizes[name]
		return v, ok
	}}))
	if !strings.Contains(got, "STRUCT outer (99 bytes)\n") || !strings.Contains(got, "    BYTE  b[3]\n") {
		t.Errorf("the structure is not the compile's:\n%s", got)
	}
	if got := string(Generate("types", src, Facts{})); strings.Contains(got, "STRUCT inner (") {
		t.Errorf("a structure the compile did not size is listed:\n%s", got)
	}
}

// The Requires line states Facts.Version, and none for 0.
func TestRequiresIsTheCompilers(t *testing.T) {
	src := "{Spin2_v46}\nPUB go()\n"
	if got := string(Generate("v", src, Facts{Version: 45})); !strings.Contains(got, "  (Requires Spin2 Language v45)\n") {
		t.Errorf("the Requires line is not the compile's version:\n%s", got)
	}
	if got := string(Generate("v", src, Facts{})); strings.Contains(got, "Requires") {
		t.Errorf("a Requires line with no version:\n%s", got)
	}
}

// With no compile's code for a line, a line is its own code. A quote that is
// not closed masks nothing, and a blank line has no code.
func TestLinesWithNoCompileToAskAboutThem(t *testing.T) {
	if got := (&Facts{}).code("  X = 1 ' note"); got != "  X = 1 ' note" {
		t.Errorf("code of a line with no compile = %q", got)
	}
	if got := maskStrings(`a "b" c "d`); got != `a ### c "d` {
		t.Errorf("maskStrings = %q, want only the closed string masked", got)
	}
	if got := codePart(""); got != "" {
		t.Errorf("codePart of a blank line = %q", got)
	}
}

// A line that begins outside a block comment is all code; one that begins
// inside a comment is all comment when nothing says where the comment closes.
func TestSplitAtTheCloseOfABlockComment(t *testing.T) {
	facts := &Facts{Lines: source.Activity{Comments: []source.BlockComment{{}, {Kind: source.PlainComment, Depth: 1}}}}
	if inside, rest, closes := facts.split(1, "x = 1"); inside != "" || rest != "x = 1" || !closes {
		t.Errorf("a line outside a comment split as %q, %q, %v", inside, rest, closes)
	}
	if inside, rest, closes := facts.split(2, "still comment"); inside != "still comment" || rest != "" || closes {
		t.Errorf("a line inside a comment, with no way to find its close, split as %q, %q, %v", inside, rest, closes)
	}
}

func TestCodePartAndSignature(t *testing.T) {
	for _, c := range []struct{ line, code, sig string }{
		{"PUB go(a) : r | t ' note", "PUB go(a) : r | t", "PUB go(a) : r"},
		{`PUB say(p) : n  '' prints "it's"`, `PUB say(p) : n`, `PUB say(p) : n`},
		{`X = "'" ' quote`, `X = "'"`, `X = "'"`},
		{"PUB f() {c} ' x", "PUB f()", "PUB f()"},
		{"PUB f()|x", "PUB f()|x", "PUB f("},
	} {
		if got := codePart(c.line); got != c.code {
			t.Errorf("codePart(%q) = %q, want %q", c.line, got, c.code)
		}
		if got := signature(c.line); got != c.sig {
			t.Errorf("signature(%q) = %q, want %q", c.line, got, c.sig)
		}
	}
}
