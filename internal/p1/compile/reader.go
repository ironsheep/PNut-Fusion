package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// reader reads an object's tokens for a stage. It finds each name among the
// object's symbols as it reads it, and keeps the bytes an error blames: those
// of the element read last, which a step back does not change, as OpenSpin's
// do not (OpenSpin d1991aa Elementizer.cpp:715-720), or those a step that
// reads several elements leaves there.
type reader struct {
	f    *token.File
	cur  *token.Cursor
	syms *symbols.Table
	res  *expr.Resolver

	// start and end are the bytes an error blames.
	start, end int
	// pending is an error left set by a step that did not fail, which the
	// next constant expression fails with (methodPass.terminateString).
	pending errtext.Error
	// label, when set, is told of each DAT label a constant expression reads
	// (expr.Options.Label).
	label func(tok token.Token, hub bool)
	// absent is told of the names and members an expression uses that are not
	// there; nil when the compile ends at its first error.
	absent expr.Absences
	// forms, when set, is told of the forms each expression's value is made of
	// (expr.Options.Forms), and unnamed of the elements whose names it does not
	// use (expr.Options.Unnamed).
	forms   func(keys []langform.Key)
	unnamed func(at int)
}

func newReader(f *token.File, syms *symbols.Table) *reader {
	cur := f.Cursor()
	return &reader{f: f, cur: cur, syms: syms, res: expr.NewResolver(f, cur, syms)}
}

// next reads the next element, with a name the lexer did not know replaced by
// the object's symbol of that name, if it has one. At the element a lexical
// error was found in it returns the element and the error.
func (r *reader) next() (token.Token, *token.Error) {
	tok, err := r.cur.Next()
	r.start, r.end = tok.Start, tok.End
	if err != nil {
		return tok, err
	}
	if tok.Type == symbols.Undefined && tok.Name != "" {
		if e, ok := r.syms.Find(tok.Name); ok {
			tok.Entry = e
		}
	}
	return tok, nil
}

// scan reads the next element for a step that reads past elements it takes no
// interest in, as one that looks for the next block designator does. An element
// LexAll went on past is read over: the line that holds it has its own error.
// With an element in the error Lex stopped at, it is next.
func (r *reader) scan() (token.Token, *token.Error) {
	for {
		tok, err := r.next()
		if err == nil || !err.Lexical {
			return tok, err
		}
	}
}

// backup steps back over the element read last, so next reads it again. The
// bytes an error blames stay those of the element.
func (r *reader) backup() { r.cur.Backup() }

// last is the index among the tokens of the element read last.
func (r *reader) last() int { return r.cur.Mark() - 1 }

// fail returns the error msg, blaming the bytes the reader holds.
func (r *reader) fail(msg errtext.Error) *token.Error {
	return r.res.Explain(&token.Error{Msg: msg, Start: r.start, End: r.end, Pos: r.f.Position(r.start)})
}

// expect reads the next element and requires it to be a typ, or returns msg,
// the text for the element missing, blaming the element read. An element in
// lexical error is not a typ, and msg replaces the lexical error (OpenSpin
// d1991aa Elementizer.cpp:563-593).
func (r *reader) expect(typ symbols.Type, msg errtext.Error) *token.Error {
	if tok, err := r.next(); err != nil || tok.Type != typ {
		return r.fail(msg)
	}
	return nil
}

// check reads the next element, and steps back over it unless it is a typ.
func (r *reader) check(typ symbols.Type) bool {
	tok, err := r.next()
	if err == nil && tok.Type == typ {
		return true
	}
	r.backup()
	return false
}

// commaOrEnd reads the element after an item of a list: a comma, which
// reports that another item follows, or the end of the line.
func (r *reader) commaOrEnd() (bool, *token.Error) {
	tok, err := r.next()
	switch {
	case err != nil:
	case tok.Type == symbols.Comma:
		return true, nil
	case tok.Type == symbols.End:
		return false, nil
	}
	return false, r.fail(errtext.ExpectedCommaOrEnd)
}

// value resolves the expression that starts at the next element. An error
// found in its value blames the whole expression. An error left pending is
// the error the expression starts with (expr.Options.Pending), so the
// expression fails.
//
// In a compile that goes on past errors, an expression that must resolve and
// uses a name that is not there fails with an error that adds nothing to the
// errors (token.Error.Recorded): the stage that reads it cannot go on without
// its value.
func (r *reader) value(o expr.Options) (expr.Result, *token.Error) {
	res, err := r.valueOrUnknown(o)
	if err == nil && o.MustResolve && res.Undefined && r.absent != nil {
		return res, r.unknown()
	}
	return res, err
}

// valueOrUnknown is value for a stage that can go on without the value of an
// expression that uses a name that is not there: Result.Undefined says it did.
func (r *reader) valueOrUnknown(o expr.Options) (expr.Result, *token.Error) {
	o.Pending, o.Label, o.Forms, o.Unnamed = r.pending, r.label, r.forms, r.unnamed
	if o.MustResolve {
		o.Absent = r.absent
	}
	res, err := r.res.Resolve(o)
	if err != nil {
		return res, err
	}
	r.start, r.end = res.Start, res.End
	return res, nil
}

// isName reports whether tok is a name: the bytes of a symbol, starting with a
// character a name can start with.
func isName(tok token.Token) bool {
	if tok.Name == "" {
		return false
	}
	c := tok.Name[0]
	return '0' <= c && c <= '9' || 'A' <= c && c <= 'Z' || c == '_'
}
