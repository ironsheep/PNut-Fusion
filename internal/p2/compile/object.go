package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p2/debugdata"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// object is the compile of one object: everything that lives from the
// object's first pass to its image.
type object struct {
	s   *Session
	cur *cursor

	// blockReach, while the parameters of a fill, move, swap or compare of
	// bytes, words or longs compile, is the length in bytes each @name
	// parameter reaches from the name, by the token index of the name, when the
	// count is constant.
	blockReach map[int]int64

	// The object's names. main holds what the whole object sees: its
	// constants, structures, variables, DAT labels, methods and objects,
	// and its child objects' constants and methods. local holds the
	// parameters, results and locals of the method being compiled, and
	// inline the labels of the inline PASM2 block being assembled. A name
	// is looked up in that order.
	main, local, inline *symbols.Table[symbol]

	// overrides are the constants the parent object sets for this one on
	// its OBJ line. A constant of the object with one of their names takes
	// the parent's type and value. Nil for the top object.
	overrides *symbols.Table[symbol]

	// exports is the object's interface, in the order its entries were
	// made: a constant is entered when a CON pass first resolves it.
	exports []export
	// interfaceSize is the bytes the interface's entries take, the PUB
	// methods' with the constants' and structures'.
	interfaceSize int

	// conUnresolved is set when the last CON pass left a constant
	// unresolved, which calls for another.
	conUnresolved bool

	// gone is what the object's source uses that is not there, each cause
	// reported once.
	gone absences

	// conFailed are the CON items a pass failed, by the index of the item's
	// first token: the index of the comma or the line end after it. The
	// passes after it pass the item over. failedHeaders are the methods whose
	// headers failed, by the index of the method's name: their bodies are not
	// compiled.
	conFailed     map[int]int
	failedHeaders map[int]struct{}

	// unresolved are the constants the last CON pass left with no value, in a
	// compile that goes on past its errors.
	unresolved map[string]struct{}

	// unknownClock is set when the clock setting is not known: a constant it
	// reads failed, or it was made without a constant that had no value yet.
	// clockDoubt is the error of a setting that failed so, and clockPending is
	// set for one that did not, whose readers' errors clockHeld holds, until
	// the last CON pass settles them; clockGone is set when that constant then
	// had no value at all.
	unknownClock bool
	clockDoubt   error
	clockPending bool
	clockHeld    []error
	clockGone    bool

	// unknownMember is set by getObj when the token it read stands for a
	// member of a child that is not there, whose value no part of the compile
	// knows.
	unknownMember bool

	// pasmMode is set for an object with DAT blocks and no blocks but CON
	// and DAT: its image is its DAT bytes alone.
	pasmMode bool

	// instances is the child instances the OBJ blocks made: the pairs of
	// longs that start the image.
	instances int

	// block is the kind of block being compiled, which decides what an
	// expression may use: no $ in CON and OBJ, registers in CON.
	block blockKind

	// dat is the assembler pass running, and nil outside one.
	dat *datAssembler

	// datFailed are the DAT lines the first assembler pass failed, by the
	// index of the line's first token: the second pass does not report them
	// again. unreliable are the labels defined where the address of the
	// assembler was not known, whose values are not the source's; addrUsed is
	// set when the statement or line being compiled has read one, or $ where
	// the address was not known.
	datFailed  map[int]struct{}
	unreliable map[string]struct{}
	addrUsed   bool

	// image is the object's bytes as far as they are compiled.
	image objImage

	// asmLocal is the count of local-label scopes the assembler opened.
	asmLocal int

	// structRecords are the structures the last CON pass defined, by id.
	structRecords []*structRecord
	// structBytes is the room the records of the definitions take.
	structBytes int

	// varSize is the size of the object's variables, which the VAR blocks
	// lay out from 4, past the long that points to the object.
	varSize int
	// varSizes are the bytes each VAR variable takes, by name: its size times
	// its count.
	varSizes map[string]int
	// ownVar is the size of the object's own variable block, before the
	// blocks of its children are added to varSize.
	ownVar int
	// name is the name of the object's file.
	name string

	// files are the data files of the object's FILE statements.
	files []datFile

	// clock is the clock setting the constants ask for, which ASMCLK
	// assembles.
	clock clock.Config

	// debug is the DEBUG settings the constants ask for.
	debug debugSettings

	// pubs are the PUB methods, in the object's interface after its
	// constants.
	pubs []pubExport

	// listingLocal are the names of the methods' parameters, results and
	// locals, and of their inline blocks' labels, which the listing shows
	// with the object's own names.
	listingLocal []listedSymbol

	// The state of the method compiler: the flow-control blocks open, the
	// compiles of blocks kept to be replayed, the column the block being
	// compiled is indented past, and the method's result count.
	blocks      blockStack
	memo        blockMemo
	scopeColumn int
	results     int

	// math is what the last constant expression evaluated was, which a
	// kept block compile is keyed by, as debugFirst and debugDepth are by
	// the DEBUG statement state.
	math       mathMode
	debugFirst bool
	debugDepth int

	// record is the DEBUG record of the statement being compiled, and
	// source the object's preprocessed text, which the statement's text is
	// taken from.
	record debugdata.Record
	source *source.Document
	// debugEnd is the cursor's mark on the last line a DEBUG statement's
	// backtick string ran on to, and 0 for a statement whose string, if it
	// has one, ends on its own line: the statement's tokens end with that
	// line.
	debugEnd int

	// uses are what the tokens name where their types do not say, by index, and
	// constantKeys what each of the object's constants is made of, by its name:
	// the built-in names of its value and the forms of its definition. debugForms
	// are the forms the DEBUG statement being compiled has so far, and clockKeys
	// those of the constants the clock setting is made from. All are nil until
	// there is one, and in a compile that records no forms.
	uses         []nameUse
	constantKeys map[string][]langform.Key
	debugForms   []string
	clockKeys    []langform.Key

	// rec records what the object's code names, for a compile given an
	// Analysis; nil otherwise.
	rec *recorder

	// kept is what the compile's used set keeps of the object; nil for a
	// compile without one, which keeps everything. regions numbers the DAT
	// regions of the assembler pass under way, for the set to be asked of.
	kept    *kept
	regions regionCursor
	// interfaceOnly is set for an object the used set drops: its constants and
	// structures are compiled, which its parent's names of it need, and nothing
	// else.
	interfaceOnly bool
}

// export is an entry of the object's interface: what a parent object can
// read of it.
type export struct {
	name  string
	float bool // a constant defined by a float expression
	value uint32
	// record is a structure's definition record, for a structure; nil for
	// a constant.
	record []byte
}

// blockKind is the kind of block whose lines are being compiled, as far as
// the expression rules and the record of forms tell blocks apart: CON, OBJ and
// VAR blocks write nothing in the image.
type blockKind uint8

const (
	inOtherBlock blockKind = iota
	inConBlock
	inObjBlock
	inVarBlock
)

// newObject starts the compile of the object whose tokens are toks.
func newObject(s *Session, toks []token.Token) (*object, error) {
	o := &object{
		s:      s,
		main:   symbols.NewTable[symbol](&s.seq),
		local:  symbols.NewTable[symbol](&s.seq),
		inline: symbols.NewTable[symbol](&s.seq),
	}
	c, err := newCursor(toks, o.lookup)
	if err != nil {
		return nil, err
	}
	o.cur = c
	if s.opts.Lines {
		o.image.lines = &linetable.Table{}
	}
	if s.opts.Forms {
		o.image.forms = &langform.Record{}
	}
	return o, nil
}

// datPass starts pass 0 or 1 of the assembler over the object's DAT
// blocks.
func (o *object) datPass(pass int, at datStart) *datAssembler {
	o.dat = newDatPass(&o.s.loc, pass, at, o.pasmMode)
	return o.dat
}

// dollar is the value of $ in an expression. Outside a DAT block it is the
// location counter as the last assembler pass of the compile left it,
// which may be another object's.
func (o *object) dollar() (uint32, error) {
	if o.block == inConBlock || o.block == inObjBlock {
		return 0, o.cur.at(errtext.DollarOnlyInDat)
	}
	if o.dat == nil {
		o.rec.dollar(o.cur.cur.Pos)
	} else if o.dat.addrUnknown {
		o.addrUsed = true
	}
	return o.s.loc.dollar(), nil
}

// lookup returns the symbol name stands for in the object's main table,
// else among the current method's names, else among the current inline
// block's labels. A VAR variable a method names is a use of it, and a DAT
// label's name read is a read a use of the label classes.
func (o *object) lookup(name string) (symbol, bool) {
	sym, ok := o.lookupIn(name, symbols.Own)
	if _, bad := o.unreliable[name]; ok && bad && isDatStorage(sym.Type) {
		o.addrUsed = true
	}
	if ok && o.rec != nil {
		tok := o.cur.mark() - 1
		switch {
		case isVarSymbol(sym.Type):
			o.rec.variableNamed(name, o.cur.toks[tok].Pos)
		case isDatStorage(sym.Type):
			o.rec.nameRead(name, tok, o.cur.toks[tok].Pos)
		}
	}
	return sym, ok
}

// isDatLabel reports whether name is a label of the object's DAT blocks, and
// not of an inline block.
func (o *object) isDatLabel(name string) bool {
	sym, ok := o.main.Lookup(name, symbols.Own)
	return ok && isDatStorage(sym.Value.Type)
}
