package diag_test

import (
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/diag"
)

// TestLines checks the printed form of a diagnostic on synthetic ones: a P2
// diagnostic is its one line, and a P1 one adds its column and context,
// indented, after the same first line.
func TestLines(t *testing.T) {
	for _, c := range []struct {
		name string
		d    diag.Diagnostic
		want []string
	}{
		{"a P2 diagnostic is one line",
			diag.Diagnostic{File: "a.spin2", Line: 3, Msg: "Divide by zero (m145)"},
			[]string{"a.spin2:3:error:Divide by zero (m145)"}},
		{"a P1 syntax error gives four lines",
			diag.Diagnostic{File: "top.spin", Line: 12, Column: 13, Msg: `Expected "," or ")"`,
				Context: &diag.Context{Source: "x := foo(1 2", Item: "2"}},
			[]string{`top.spin:12:error:Expected "," or ")"`, "    Column: 13", "    Line: x := foo(1 2", "    Offending Item: 2"}},
		{"an error at the end of the file has no line text and no item",
			diag.Diagnostic{File: "top.spin", Line: 20, Column: 1, Msg: "Expected PUB",
				Context: &diag.Context{EndOfFile: true, Source: "ignored", Item: "ignored"}},
			[]string{"top.spin:20:error:Expected PUB", "    Column: 1", "    Line: End Of File"}},
		{"an error with no position is its first line at line 1",
			diag.Diagnostic{File: "top.spin", Line: 1, Msg: "Too many files"},
			[]string{"top.spin:1:error:Too many files"}},
		{"a line with no item shows the line alone",
			diag.Diagnostic{File: "top.spin", Line: 4, Column: 2, Msg: "m",
				Context: &diag.Context{Source: "  pub"}},
			[]string{"top.spin:4:error:m", "    Column: 2", "    Line:   pub"}},
	} {
		if got := c.d.Lines(diag.PNut); !slices.Equal(got, c.want) {
			t.Errorf("%s: Lines(PNut) =\n %q\nwant\n %q", c.name, got, c.want)
		}
	}
}

// TestLinesGCC checks the GCC format on synthetic diagnostics: the column
// moves into the first line as file:line:column, a diagnostic with no column
// leaves it out, a space follows each colon after the place, and the other
// facts follow as in the PNut format.
func TestLinesGCC(t *testing.T) {
	for _, c := range []struct {
		name string
		d    diag.Diagnostic
		want []string
	}{
		{"a P2 diagnostic has no column",
			diag.Diagnostic{File: "a.spin2", Line: 3, Msg: "Divide by zero (m145)"},
			[]string{"a.spin2:3: error: Divide by zero (m145)"}},
		{"a P2 warning",
			diag.Diagnostic{File: "sub/b.spin2", Line: 12, Severity: diag.Warning, Msg: "w"},
			[]string{"sub/b.spin2:12: warning: w"}},
		{"a P1 syntax error carries its column in the first line",
			diag.Diagnostic{File: "top.spin", Line: 12, Column: 13, Msg: `Expected "," or ")"`,
				Context: &diag.Context{Source: "x := foo(1 2", Item: "2"}},
			[]string{`top.spin:12:13: error: Expected "," or ")"`, "    Line: x := foo(1 2", "    Offending Item: 2"}},
		{"an error at the end of the file",
			diag.Diagnostic{File: "top.spin", Line: 20, Column: 1, Msg: "Expected PUB",
				Context: &diag.Context{EndOfFile: true}},
			[]string{"top.spin:20:1: error: Expected PUB", "    Line: End Of File"}},
	} {
		if got := c.d.Lines(diag.GCC); !slices.Equal(got, c.want) {
			t.Errorf("%s: Lines(GCC) =\n %q\nwant\n %q", c.name, got, c.want)
		}
	}
}

func TestString(t *testing.T) {
	for _, c := range []struct {
		d    diag.Diagnostic
		want string
	}{
		{diag.Diagnostic{File: "a.spin2", Line: 3, Msg: "Divide by zero (m145)"}, "a.spin2:3:error:Divide by zero (m145)"},
		{diag.Diagnostic{File: "sub/b.spin2", Line: 12, Severity: diag.Warning, Msg: "w"}, "sub/b.spin2:12:warning:w"},
	} {
		if got := c.d.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}
