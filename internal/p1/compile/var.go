package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// varLimit is the most bytes the variables of one size may take, and the
// largest count a variable may have.
const varLimit = 0x8000

// Vars is the size, in bytes, of each part of an object's variables. They
// are laid out longs first, then words, then bytes, each part in the order
// of the text. A count of 0 takes no room.
type Vars struct {
	Long, Word, Byte int32
}

// Size is the room the variables take, before it is rounded up to a long.
func (v Vars) Size() int32 { return v.Long + v.Word + v.Byte }

// offset returns where the variable of size size, at offset at among the
// variables of its size, is among all the object's variables.
func (v Vars) offset(size, at int32) int32 {
	if size < symbols.SizeLong {
		at += v.Long
	}
	if size == symbols.SizeByte {
		at += v.Word
	}
	return at
}

// DeclareVars reads the object's VAR blocks, defines each variable at its
// offset among the variables of its size, and sets Vars (OpenSpin d1991aa
// PropellerCompiler.cpp:1053-1183). A variable's value is that offset; the
// method compiler adds the sizes of the larger parts before it.
func (o *Object) DeclareVars() *token.Error {
	r := o.newDeclReader()
	o.Vars = Vars{}
	o.Names.Vars = nil
	for {
		found, err := nextBlockOf(r, symbols.BlockVar)
		if err != nil || !found {
			o.placeVars()
			o.Record.varsPlaced(o.Names.Vars, o.Vars.Size())
			return err
		}
		if o.Record != nil {
			at := r.cur.Mark() - 1
			o.Record.varStatement(o.Text.Tokens[at].Pos.Line, o.blockEnd(at))
		}
		if err := o.varBlock(r); err != nil {
			return err
		}
	}
}

// placeVars gives each variable the object's blocks declared its place among
// all of the object's variables, now that the size of each part is known.
func (o *Object) placeVars() {
	for i := range o.Names.Vars {
		v := &o.Names.Vars[i]
		v.Offset = int(o.Vars.offset(v.Size, int32(v.Offset)))
	}
}

// varBlock reads the lines of one VAR block, up to the next block.
func (o *Object) varBlock(r *reader) *token.Error {
	for {
		tok, err := r.next()
		switch {
		case err != nil:
			return err
		case tok.EOF:
			return nil
		case tok.Type == symbols.End:
			continue
		case tok.Type == symbols.Block:
			r.backup()
			return nil
		case tok.Type != symbols.Size:
			return r.fail(errtext.ExpectedSize)
		}
		from := r.last()
		if err := o.varLine(r, tok.Value&0xFF); err != nil {
			return err
		}
		o.declareNames(from, r.cur.Mark())
	}
}

// varLine reads the names of a line of variables of the size size, each with
// an optional count in brackets, from 0 to varLimit. OpenSpin checks the top
// alone, and gives the variable after a negative count a negative offset
// (ledger entry 11).
//
// A compile that goes on past errors reports an item that fails and goes on at
// the next one: the name it declares has no place the compile knows, so its uses
// are unknown and silent.
func (o *Object) varLine(r *reader, size int32) *token.Error {
	for {
		first := r.cur.Mark()
		more, err := o.varItem(r, size)
		if err != nil {
			if !o.failure(err) {
				return err
			}
			more, err = o.skipVarItem(r, first)
		}
		if err != nil || !more {
			return err
		}
	}
}

// skipVarItem goes on after the item of a line of variables whose first element
// is the token at index first, and which failed: at the comma or the end of the
// line that ends it, with the names the item declares, or may have hidden,
// failed. It reports whether another item follows.
func (o *Object) skipVarItem(r *reader, first int) (bool, *token.Error) {
	toks := r.f.Tokens
	end, names := r.f.FailedItem(first, r.cur.Mark()-1)
	if t := toks[first]; t.Type == symbols.Undefined && t.Name != "" {
		names = append(names, t.Name)
	}
	o.markFailed(names)
	r.cur.Seek(end)
	return r.commaOrEnd()
}

// varItem reads one item of a line of variables of the size size, a name with its
// count, declares it, and reads the comma or the end of the line after it. It
// reports whether another item follows.
func (o *Object) varItem(r *reader, size int32) (bool, *token.Error) {
	tok, err := r.next()
	if err != nil {
		return false, err
	}
	if tok.Type != symbols.Undefined {
		return false, r.fail(errtext.ExpectedUniqueVariableName)
	}
	count := int32(1)
	array := r.check(symbols.LeftB)
	if array {
		n, err := r.valueOrUnknown(expr.Options{MustResolve: true, Integer: true})
		if err != nil {
			return false, err
		}
		// A count not known takes no room, and is not judged: the variables
		// after it are where the source puts them or sooner, and the limits
		// on the space are not reported once an error is held.
		if count = n.Value; !n.Undefined && (count < 0 || count > varLimit) {
			return false, r.fail(errtext.TooMuchVariableSpace)
		}
		if err := r.expect(symbols.RightB, errtext.ExpectedRightBracket); err != nil {
			return false, err
		}
	}
	drop, uerr := o.dropsVariable(tok.Name)
	if uerr != nil {
		return false, r.failUsed(uerr)
	}
	if !drop {
		part := &o.Vars.Long
		switch size {
		case symbols.SizeByte:
			part = &o.Vars.Byte
		case symbols.SizeWord:
			part = &o.Vars.Word
		}
		at := *part
		*part += count << size
		if at+count<<size > varLimit {
			return false, r.fail(errtext.TooMuchVariableSpace)
		}
		o.Symbols.Add(tok.Name, symbols.VarByte+symbols.Type(size), at, 0)
		o.Names.Vars = append(o.Names.Vars, VarDecl{Name: tok.Name, Size: size, Count: count, Offset: int(at)})
		o.Record.variable(tok.Pos.Line)
		o.declareForm(symbols.VarDeclaration, symbols.SizeNames[size])
		if array {
			o.declareForm(symbols.VarDeclaration, symbols.WithCount)
		}
	}
	return r.commaOrEnd()
}
