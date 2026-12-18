package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// cursor walks an object's tokens. It reads them one at a time, can step
// back, and remembers the token it read last, its current token: an error
// is reported at the current token's position.
//
// The cursor is how PNut reads its element list, and its quirks are PNut's:
// the end of the file is read again and again once reached; stepping back
// makes the token before the one stepped over current again, read as the
// lexer wrote it; and a saved place, once restored, moves the reading point
// but leaves the current token, and so the error position, where it was.
type cursor struct {
	toks []token.Token // ends with a TypeEndFile
	next int           // index of the token get reads next
	cur  token.Token   // the token read last, as the compiler saw it

	// lookup is the symbol a name the program defines stands for. get
	// gives a TypeUndefined name its symbol's type and value.
	lookup func(name string) (symbol, bool)

	// objDots are the indexes of the dots of the obj.NAME references the
	// compiler read as one constant. back steps over such a reference as a
	// unit, and forgets its dot as it does.
	objDots map[int]bool

	// lineColumn is the column of the token that starts the line or block
	// being compiled, as column last set it.
	lineColumn int
}

// newCursor returns a cursor at the first of toks. lookup finds the symbols
// get substitutes; nil finds none.
func newCursor(toks []token.Token, lookup func(string) (symbol, bool)) (*cursor, error) {
	switch {
	case len(toks) == 0:
		return nil, errtext.NoTokens
	case toks[len(toks)-1].Type != spin2.TypeEndFile:
		return nil, errtext.NoEndOfFile
	}
	if lookup == nil {
		lookup = func(string) (symbol, bool) { return symbol{}, false }
	}
	return &cursor{toks: toks, lookup: lookup, objDots: make(map[int]bool)}, nil
}

// get reads the next token and makes it current. A name the program has
// defined comes back as its symbol: the symbol's type and value in the
// name's place, with the name's text and position. At the end of the file
// get reads the end of the file again.
func (c *cursor) get() token.Token {
	t := c.read()
	if t.Type == spin2.TypeUndefined {
		if sym, ok := c.lookup(t.Name); ok {
			t.Type, t.Value = sym.Type, int64(sym.Value)
		}
	}
	c.cur = t
	return t
}

// getRaw reads the next token as the lexer wrote it and makes it current.
func (c *cursor) getRaw() token.Token {
	c.cur = c.read()
	return c.cur
}

func (c *cursor) read() token.Token {
	t := c.toks[c.next]
	if t.Type != spin2.TypeEndFile {
		c.next++
	}
	return t
}

// back steps back over the current token: the token before it becomes
// current again, as the lexer wrote it, and get reads the stepped-over
// token next. Over the dot of an obj.NAME constant it steps back over the
// whole reference. Near the start it stops at the first token, which it
// makes current, and get then reads the second.
func (c *cursor) back() {
	c.next -= min(c.next, 2)
	at := c.next
	c.cur = c.toks[at]
	c.next++
	if c.objDots[at] {
		delete(c.objDots, at)
		c.back() // off the dot to the object
		c.back() // and before it
	}
}

// markObjDot records that the dot at index i joins an obj.NAME reference
// read as one constant.
func (c *cursor) markObjDot(i int) { c.objDots[i] = true }

// peek returns the type of the next token as the lexer wrote it, without
// reading it.
func (c *cursor) peek() spin2.ElementType { return c.toks[c.next].Type }

// peekToken returns the next token as the lexer wrote it, without reading
// it.
func (c *cursor) peekToken() token.Token { return c.toks[c.next] }

// builtinConstant is the name of the constant just read, if it is one the
// language defines: the lexer gives such a name its value, and leaves the name
// of a constant of the program's own undefined.
func (c *cursor) builtinConstant() (string, bool) {
	t := c.toks[c.next-1]
	if t.Type != spin2.TypeConInt && t.Type != spin2.TypeConFloat || t.Name == "" {
		return "", false
	}
	first := t.Name[0]
	return t.Name, first == '_' || 'A' <= first && first <= 'Z'
}

// accept reads the next token if it is of type typ, and reports whether it
// did.
func (c *cursor) accept(typ spin2.ElementType) bool {
	if c.peek() != typ {
		return false
	}
	c.get()
	return true
}

// expect reads the next token and returns err unless it is of type typ.
func (c *cursor) expect(typ spin2.ElementType, err errtext.Error) error {
	if c.get().Type != typ {
		return err
	}
	return nil
}

// column makes the current token's column the line's column.
func (c *cursor) column() {
	if c.cur.Pos.Col != 0 {
		c.lineColumn = c.cur.Pos.Col
	}
}

// mark returns the reading point, for reset.
func (c *cursor) mark() int { return c.next }

// reset moves the reading point to one mark returned. The current token
// stays as it is.
func (c *cursor) reset(m int) { c.next = m }
