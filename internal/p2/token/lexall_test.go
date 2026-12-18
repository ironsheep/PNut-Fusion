package token

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// lexAll lexes lines with LexAll, and returns the tokens with the lexical
// errors it found.
func lexAll(lines ...string) ([]Token, *Errors) { return LexAll(doc(lines...)) }

// A source with no lexical error lexes as Lex lexes it.
func TestLexAllOfCleanTextIsLex(t *testing.T) {
	src := []string{"PUB main() | t", "  t := $1F + %101 + 1.5e3", "  t := \"ab\""}
	got, errs := lexAll(src...)
	if errs != nil {
		t.Fatalf("errors %v", errs)
	}
	want := lex(t, src...)
	if !slices.Equal(got, want) {
		t.Errorf("LexAll\n got: %v\nwant: %v", got, want)
	}
}

// Each element in error is skipped and stands as a Broken term, the errors are
// in source order with their columns, and the elements around them are read as
// they are without the error.
func TestLexAllGoesOnPastAnElementInError(t *testing.T) {
	cases := []struct {
		name, src, msg string
		len            int
	}{
		{"double-binary", "x := %%5 + 1", "Invalid double-binary number", 3},
		{"too big", "x := 99999999999 + 1", "Constant exceeds 32 bits", 11},
		{"float", "x := 1e999 + 1", "Floating-point constant must be within +/- 3.4e+38", 5},
		{"name", "x := abcdefghijklmnopqrstuvwxyzabcdefg + 1", "Symbol exceeds 30 characters", 33},
		{"character", "x := ¤ + 1", "Unrecognized character", 1},
		{"brace", "x := } + 1", `"}" must be preceeded by "{" to form a comment`, 1},
		{"string", `x := "" + 1`, "Empty string (m021)", 2},
		{"packed", `x := %"abcdef" + 1`, "No more than 4 characters can be packed into a long", 9},
	}
	for _, c := range cases {
		toks, errs := lexAll("PUB main()", "  "+c.src)
		if errs == nil || len(errs.List) != 1 || errs.Barrier {
			t.Errorf("%s: errors %v, want one that is no barrier", c.name, errs)
			continue
		}
		e := errs.List[0]
		if e.Msg != c.msg || e.Line != 2 || e.Col != 8 || e.File != testFile {
			t.Errorf("%s: error %+v, want %q at line 2, column 8", c.name, *e, c.msg)
		}
		var broken []Token
		for _, tk := range toks {
			if tk.Broken {
				broken = append(broken, tk)
			}
		}
		if len(broken) != 1 || broken[0].Type != spin2.TypeUndefined || broken[0].Name != "" ||
			broken[0].Len != c.len || broken[0].Pos.Line != 2 || broken[0].Pos.Col != 8 {
			t.Errorf("%s: broken terms %+v, want one undefined term of %d units at line 2, column 8", c.name, broken, c.len)
		}
		// The text after the element is read: a "+" and a 1, then the line's end.
		tail := toks[len(toks)-4:]
		if tail[0].Type != spin2.TypeOp || tail[1].Value != 1 || tail[2].Type != spin2.TypeEnd || tail[3].Type != spin2.TypeEndFile {
			t.Errorf("%s: tokens after the element %+v", c.name, tail)
		}
	}
}

// A character outside the basic plane that nothing reads is one element in
// error of two units, and the text after it is read as it is.
func TestLexAllTakesASurrogatePairAsOneElement(t *testing.T) {
	toks, errs := lexAll("PUB main()", "  x := \U0001F600 + 1")
	if errs == nil || len(errs.List) != 1 || errs.List[0].Msg != "Unrecognized character" {
		t.Fatalf("errors %v, want one unrecognized character", errs)
	}
	for _, tk := range toks {
		if tk.Broken && tk.Len != 2 {
			t.Errorf("broken term of %d units, want 2", tk.Len)
		}
	}
	if tail := toks[len(toks)-4:]; tail[0].Type != spin2.TypeOp || tail[1].Value != 1 {
		t.Errorf("tokens after the element %+v", tail)
	}
}

// The text of the errors of a document is the first one's.
func TestLexicalErrorsTextIsTheFirstErrors(t *testing.T) {
	_, errs := lexAll("PUB main()", "  x := %%5 + `", "  x := 99999999999")
	if errs == nil || len(errs.List) < 2 {
		t.Fatalf("errors %v, want several", errs)
	}
	if got, want := errs.Error(), errs.List[0].Msg; got != want {
		t.Errorf("text %q, want %q", got, want)
	}
}

// A "}" in the text of a backtick string that nothing opened is an error that
// the lexing goes on past.
func TestLexAllGoesOnPastAStrayBraceInATickString(t *testing.T) {
	_, errs := lexAll("PUB main()", "  debug(`a } b`)")
	if errs == nil || len(errs.List) != 1 || errs.List[0].Msg != `"}" must be preceeded by "{" to form a comment` {
		t.Errorf("errors %v, want one stray brace", errs)
	}
}

// The errors of several lines are all kept, in the order of the text, and Lex
// stops at the first of them.
func TestLexAllKeepsEveryErrorInSourceOrder(t *testing.T) {
	src := []string{"PUB main()", "  x := %%5", "  y := 2", "  z := 99999999999 + ¤", "  w := 3"}
	toks, errs := lexAll(src...)
	if errs == nil || errs.Barrier || len(errs.List) != 3 {
		t.Fatalf("errors %v, want three", errs)
	}
	var lines, cols []int
	for _, e := range errs.List {
		lines, cols = append(lines, e.Line), append(cols, e.Col)
	}
	if !slices.Equal(lines, []int{2, 4, 4}) || !slices.Equal(cols, []int{8, 8, 22}) {
		t.Errorf("errors at lines %v, columns %v", lines, cols)
	}
	if last := toks[len(toks)-1]; last.Type != spin2.TypeEndFile {
		t.Errorf("the last token is %v, want the end of the file", last.Type)
	}
	if _, err := Lex(doc(src...)); err == nil || err.Error() != "Invalid double-binary number" {
		t.Errorf("Lex: %v, want the first error alone", err)
	}
}

// An element that swallows the rest of the text ends the lexing, and is the
// last error, marked as a barrier; the errors before it are kept.
func TestLexAllEndsAtABarrier(t *testing.T) {
	for _, c := range []struct {
		name, msg string
		lines     []string
	}{
		{"string", "Expected a terminating quote", []string{"PUB main()", "  x := %%5", `  y := "abc`, "  z := 3"}},
		{"brace", `Expected "}"`, []string{"PUB main()", "  x := %%5", "  { open", "  z := 3"}},
		{"doc brace", `Expected "}}"`, []string{"PUB main()", "  x := %%5", "  {{ open", "  z := 3"}},
	} {
		_, errs := lexAll(c.lines...)
		if errs == nil || !errs.Barrier || len(errs.List) != 2 {
			t.Errorf("%s: errors %v, want the lexical error and a barrier", c.name, errs)
			continue
		}
		if errs.List[0].Msg != "Invalid double-binary number" || errs.List[1].Msg != c.msg {
			t.Errorf("%s: errors %q and %q", c.name, errs.List[0].Msg, errs.List[1].Msg)
		}
	}
}

// A Lex error has no column, as before: only the errors LexAll finds are placed
// to the column.
func TestLexErrorHasNoColumn(t *testing.T) {
	_, err := Lex(doc("PUB main()", "  x := %%5"))
	e, ok := errors.AsType[*Error](err)
	if !ok {
		t.Fatalf("Lex: %v", err)
	}
	if _, line, col := e.Place(); line != 2 || col != 0 {
		t.Errorf("place line %d, column %d; want line 2 and no column", line, col)
	}
}
