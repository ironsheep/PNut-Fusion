package compile

import (
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// toks returns tokens of the given types, the i-th on line i+1, so a token
// read is known by its line. Names are TypeUndefined tokens; "A" and "B"
// are names, the rest are their types.
func toks(types ...spin2.ElementType) []token.Token {
	ts := make([]token.Token, len(types))
	for i, typ := range types {
		ts[i] = token.Token{Type: typ, Pos: token.Pos{Line: i + 1}}
	}
	return ts
}

func named(ts []token.Token, i int, name string) []token.Token {
	ts[i].Type, ts[i].Name, ts[i].Len = spin2.TypeUndefined, name, len(name)
	return ts
}

func mustCursor(t *testing.T, ts []token.Token, lookup func(string) (symbol, bool)) *cursor {
	t.Helper()
	c, err := newCursor(ts, lookup)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCursorRefusesAListItCannotWalk(t *testing.T) {
	for _, c := range []struct {
		toks []token.Token
		want error
	}{
		{nil, errtext.NoTokens},
		{toks(spin2.TypeEnd), errtext.NoEndOfFile},
	} {
		if _, err := newCursor(c.toks, nil); !errors.Is(err, c.want) {
			t.Errorf("newCursor(%d tokens) = %v, want %v", len(c.toks), err, c.want)
		}
	}
}

func TestCursorReadsTheEndOfFileForever(t *testing.T) {
	c := mustCursor(t, toks(spin2.TypeComma, spin2.TypeEndFile), nil)
	if got := c.get(); got.Pos.Line != 1 {
		t.Fatalf("first get read line %d", got.Pos.Line)
	}
	for range 3 {
		if got := c.get(); got.Type != spin2.TypeEndFile || got.Pos.Line != 2 {
			t.Fatalf("get at the end read %v on line %d", got.Type, got.Pos.Line)
		}
	}
	if c.mark() != 1 {
		t.Errorf("reading point %d, want 1: reading the end does not move it", c.mark())
	}
}

func TestCursorGetSubstitutesADefinedName(t *testing.T) {
	ts := named(toks(spin2.TypeUndefined, spin2.TypeEndFile), 0, "K")
	lookup := func(name string) (symbol, bool) {
		return symbol{Type: spin2.TypeConInt, Value: 0xFFFFFFFF}, name == "K"
	}
	c := mustCursor(t, ts, lookup)
	got := c.get()
	if got.Type != spin2.TypeConInt || got.Bits() != 0xFFFFFFFF {
		t.Errorf("get = %v %#x, want the symbol's type and value", got.Type, got.Bits())
	}
	if got.Name != "K" || got.Len != 1 || got.Pos.Line != 1 {
		t.Errorf("get kept name %q, length %d, line %d; want the name's", got.Name, got.Len, got.Pos.Line)
	}
	if c.cur != got {
		t.Error("the token get returns is not the current token")
	}

	c.reset(0)
	if raw := c.getRaw(); raw.Type != spin2.TypeUndefined {
		t.Errorf("getRaw = %v, want the name as the lexer wrote it", raw.Type)
	}
}

func TestCursorBack(t *testing.T) {
	// Lines 1-4: K , K EOF, where K is defined.
	ts := named(named(toks(spin2.TypeUndefined, spin2.TypeComma, spin2.TypeUndefined, spin2.TypeEndFile), 0, "K"), 2, "K")
	lookup := func(string) (symbol, bool) { return symbol{Type: spin2.TypeConInt, Value: 7}, true }
	c := mustCursor(t, ts, lookup)

	c.get()
	c.get()
	c.get() // line 3, K as its symbol
	c.back()
	if c.cur.Pos.Line != 2 || c.mark() != 2 {
		t.Errorf("back from line 3: current line %d, next index %d; want 2, 2", c.cur.Pos.Line, c.mark())
	}
	c.back()
	if c.cur.Pos.Line != 1 || c.cur.Type != spin2.TypeUndefined {
		t.Errorf("back to line 1: current %v on line %d; want the raw name on line 1", c.cur.Type, c.cur.Pos.Line)
	}

	// Near the start back stops at the first token, and get reads the
	// second next.
	c.reset(1)
	c.back()
	if c.cur.Pos.Line != 1 || c.mark() != 1 {
		t.Errorf("back with next index 1: current line %d, next index %d; want 1, 1", c.cur.Pos.Line, c.mark())
	}

	// Stepping back from the end of the file, read twice, steps back two
	// tokens from it: the end is not read again.
	c.reset(3)
	c.get()
	c.get()
	c.back()
	current := c.cur.Pos.Line
	if next := c.get().Pos.Line; current != 2 || next != 3 {
		t.Errorf("back from the end: current line %d, then get read line %d; want 2, 3", current, next)
	}
}

func TestCursorBackStepsOverAnObjectConstant(t *testing.T) {
	// Lines 1-6: + obj . NAME + EOF, with obj.NAME read as one constant.
	ts := toks(spin2.TypeOp, spin2.TypeObj, spin2.TypeDot, spin2.TypeUndefined, spin2.TypeOp, spin2.TypeEndFile)
	c := mustCursor(t, ts, nil)
	c.get()
	c.get()
	c.get()
	c.markObjDot(2)
	c.get() // NAME, the last of the reference

	c.back()
	if c.cur.Pos.Line != 1 || c.mark() != 1 {
		t.Fatalf("back over obj.NAME: current line %d, next index %d; want 1, 1", c.cur.Pos.Line, c.mark())
	}
	if len(c.objDots) != 0 {
		t.Error("back kept the dot's mark")
	}

	// Without the mark the dot is an ordinary token.
	c.reset(4)
	c.back()
	if c.cur.Pos.Line != 3 {
		t.Errorf("back after the mark is gone: current line %d, want 3", c.cur.Pos.Line)
	}
}

func TestCursorResetLeavesTheErrorPosition(t *testing.T) {
	c := mustCursor(t, toks(spin2.TypeComma, spin2.TypeColon, spin2.TypeEndFile), nil)
	m := c.mark()
	c.get()
	c.get()
	c.reset(m)
	if c.peek() != spin2.TypeComma {
		t.Errorf("peek after reset = %v, want the first token's type", c.peek())
	}
	err := c.at(errtext.DivideByZeroDiv)
	var e *Error
	if !errors.As(err, &e) || e.Pos.Line != 2 || e.Msg != "Divide by zero (m145)" {
		t.Errorf("error after reset = %#v, want the text at line 2, the token read last", err)
	}
	var again *Error
	if errors.As(c.at(err), &again); again != e {
		t.Error("an error with a position was given another")
	}
}
