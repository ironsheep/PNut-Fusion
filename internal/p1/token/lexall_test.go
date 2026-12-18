package token_test

import (
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

func lexAll(s string) *token.File { return token.LexAll("top.spin", token.FromUTF8(s)) }

// A text with no lexical error lexes as Lex lexes it.
func TestLexAllOfCleanTextIsLex(t *testing.T) {
	src := "PUB main | t\n  t := $1F + %101 + 1.5e3 + \"ab\"\n"
	got, want := lexAll(src), lex(src)
	if got.Err != nil || len(got.Errs) != 0 || got.Barrier || !slices.Equal(got.Tokens, want.Tokens) {
		t.Errorf("LexAll: %+v\nwant: %+v", got, want)
	}
}

// Each element in error stays in the tokens, as an element with no name, the
// cursor returns its error for it, and the text after it is read as it is
// without it.
func TestLexAllGoesOnPastAnElementInError(t *testing.T) {
	cases := []struct {
		name, src string
		msg       errtext.Error
		blamed    string
	}{
		{"double-binary", "%%5", errtext.BadDoubleBinary, "%%5"},
		{"binary", "%2", errtext.BadBinary, "%2"},
		{"too big", "99999999999", errtext.ConstantTooBig, "99999999999"},
		{"float", "1e999", errtext.FloatOutOfRange, "1e999 "}, // the error blames the character that ended it too
		{"name", "abcdefghijklmnopqrstuvwxyzabcdefghi", errtext.SymbolTooLong, "abcdefghijklmnopqrstuvwxyzabcde"},
		{"character", "`", errtext.UnrecognizedChar, "`"},
		{"brace", "}", errtext.StrayClosingBrace, "}"},
		{"string", `""`, errtext.EmptyString, `""`},
	}
	for _, c := range cases {
		src := "PUB main | t\n  t := " + c.src + " + 1\n"
		f := lexAll(src)
		if f.Err != nil || f.Barrier || len(f.Errs) != 1 {
			t.Errorf("%s: Err %v, %d errors, barrier %t; want one error, no barrier", c.name, f.Err, len(f.Errs), f.Barrier)
			continue
		}
		e := f.Errs[0]
		if e.Msg != c.msg || !e.Lexical || string(f.Src[e.Start:e.End]) != c.blamed || e.Pos != (token.Pos{Line: 2, Col: 8}) {
			t.Errorf("%s: error %+v blames %q, want %q at 2:8", c.name, *e, f.Src[e.Start:e.End], c.blamed)
		}
		cur, found := f.Cursor(), false
		for {
			tok, err := cur.Next()
			if tok.EOF {
				break
			}
			if err == nil {
				continue
			}
			found = true
			if err != e || tok.Type != symbols.Undefined || tok.Name != "" || tok.Start != e.Start {
				t.Errorf("%s: the cursor gave %+v and %+v", c.name, tok, err)
			}
			if !f.Broken(tok.Start, tok.End) || f.Broken(0, 3) {
				t.Errorf("%s: Broken reports the wrong elements", c.name)
			}
			// What follows the element is a "+", a 1 and the end of the line.
			plus, _ := cur.Next()
			one, _ := cur.Next()
			endLine, _ := cur.Next()
			if plus.Name != "+" || one.Value != 1 || endLine.Type != symbols.End {
				t.Errorf("%s: after the element %+v %+v %+v", c.name, plus, one, endLine)
			}
		}
		if !found {
			t.Errorf("%s: the cursor met no error", c.name)
		}
		if one := lex(src); one.Err == nil || one.Err.Msg != c.msg {
			t.Errorf("%s: Lex gave %v", c.name, one.Err)
		}
	}
}

// An element in error ends where its characters do: a number that is out of
// range takes its fraction and exponent, and a binary number that is not one
// takes the word it starts, or no more than its prefix when a character that is
// not part of a word follows.
func TestLexAllElementInErrorTakesItsOwnCharacters(t *testing.T) {
	for _, c := range []struct {
		name, src string
		msg       errtext.Error
	}{
		{"float with a fraction and a signed exponent", "1.5e+999", errtext.FloatOutOfRange},
		{"binary with a word after it", "%2zz", errtext.BadBinary},
		{"double-binary with a word after it", "%%9ab", errtext.BadDoubleBinary},
		{"binary with a separator after it", "% ", errtext.BadBinary},
	} {
		f := lexAll("t := " + c.src + " + 1\n")
		if len(f.Errs) != 1 || f.Errs[0].Msg != c.msg {
			t.Errorf("%s: errors %v, want the one %q", c.name, f.Errs, c.msg)
			continue
		}
		cur, seen := f.Cursor(), false
		for {
			tok, err := cur.Next()
			if tok.EOF {
				break
			}
			if err == nil {
				continue
			}
			seen = true
			// What follows the element is a "+", a 1 and the end of the line.
			plus, _ := cur.Next()
			one, _ := cur.Next()
			if plus.Name != "+" || one.Value != 1 {
				t.Errorf("%s: after the element %+v %+v", c.name, plus, one)
			}
		}
		if !seen {
			t.Errorf("%s: the cursor met no error", c.name)
		}
	}
}

// A list item on a last line that has no end of line ends at the end of the
// file, and is balanced only when its brackets are closed.
func TestItemEndOfALastLineWithNoEndOfLine(t *testing.T) {
	for _, c := range []struct {
		src      string
		balanced bool
	}{
		{"a = 1", true},
		{"a = (1", false},
	} {
		f := lexAll(c.src)
		last := len(f.Tokens) - 1
		if end, balanced := f.ItemEnd(0); end != last || balanced != c.balanced {
			t.Errorf("%q: item ends at %d, balanced %t; want %d, %t", c.src, end, balanced, last, c.balanced)
		}
	}
}

// Every error is kept, in the order of the text.
func TestLexAllKeepsEveryErrorInSourceOrder(t *testing.T) {
	f := lexAll("PUB main | t\n  t := %%5\n  t := 2\n  t := 99999999999 + `\n  t := 3\n")
	var got []token.Pos
	for _, e := range f.Errs {
		got = append(got, e.Pos)
	}
	want := []token.Pos{{Line: 2, Col: 8}, {Line: 4, Col: 8}, {Line: 4, Col: 22}}
	if !slices.Equal(got, want) {
		t.Errorf("errors at %v, want %v", got, want)
	}
	if last := f.Tokens[len(f.Tokens)-1]; !last.EOF {
		t.Errorf("the last token %+v is not the end of the file", last)
	}
}

// An element that swallows the rest of the text ends the lexing as it ends Lex's,
// and is the last error, with Barrier set.
func TestLexAllEndsAtABarrier(t *testing.T) {
	for _, c := range []struct {
		name, src string
		msg       errtext.Error
	}{
		{"string", "  t := \"abc\n  t := 3\n", errtext.NoClosingQuote},
		{"brace", "  { open\n  t := 3\n", errtext.NoClosingBrace},
		{"doc brace", "  {{ open\n  t := 3\n", errtext.NoClosingDocBrace},
	} {
		f := lexAll("PUB main | t\n  t := %%5\n" + c.src)
		if !f.Barrier || len(f.Errs) != 2 || f.Errs[0].Msg != errtext.BadDoubleBinary || f.Errs[1].Msg != c.msg {
			t.Errorf("%s: %d errors, barrier %t; want the lexical error and %q ending it", c.name, len(f.Errs), f.Barrier, c.msg)
		}
		if last := f.Tokens[len(f.Tokens)-1]; last.EOF || last.Start != f.Errs[1].Start {
			t.Errorf("%s: the last token %+v is not the element that ended the lexing", c.name, last)
		}
	}
}
