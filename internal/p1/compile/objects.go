package compile

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objlayout"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Limits of an object's children.
const (
	// objFileLimit is the most files an object's OBJ lines may name.
	objFileLimit = 32
	// maxInstances is the most instances one OBJ line may declare.
	maxInstances = 255
	// droppedFile marks, in the file number of an OBJ symbol, a child taken
	// as its interface only; the low bits number such children from 0, in the
	// order of their OBJ lines (OpenSpin d1991aa PropellerCompiler.cpp:820).
	droppedFile = 0x40
	// distillWords is the most words the distiller's list of objects may take
	// (OpenSpin d1991aa PropellerCompiler.h:49).
	distillWords = 0x4000
	// OffsetLimit is the first offset an object image's header and tables,
	// whose words keep 16 bits, cannot hold.
	OffsetLimit = 0x10000
	// pubConLimit is the most bytes the list of an object's PUB methods and
	// constants may take. OpenSpin's list holds 0x8000.
	pubConLimit = 0x2000
)

// CompileCon reads the object's CON blocks once, defining each constant as it
// is met, and keeps the constants the reading defined for the object's
// interface (OpenSpin d1991aa PropellerCompiler.cpp:350-462,
// Utilities.cpp:679-722).
func (o *Object) CompileCon(pass expr.Pass) *token.Error {
	defined, err := expr.ConstantsWith(o.Text, o.Symbols, pass, expr.ConOptions{
		Room: o.listRoom, Absent: o.absence(), Unnamed: o.unnamed(), Value: o.keepConstant(),
	})
	if err != nil {
		return err
	}
	o.declareBlocks()
	o.constants[pass] = defined
	for _, c := range defined {
		kind := listing.Con
		if c.Float {
			kind = listing.ConFloat
		}
		o.Info.Add(listing.Info{Kind: kind, Name: string(o.Text.Src[c.Start:c.End]), Value: c.Value})
	}
	return nil
}

// listRoom takes n bytes of the object's list of PUB methods and constants,
// which the object's file holds after its program, and reports whether the
// list had room for them (OpenSpin d1991aa Utilities.cpp:650-665).
func (o *Object) listRoom(n int) bool {
	if o.listed+n > pubConLimit {
		return false
	}
	o.listed += n
	return true
}

// DeclareObjects reads the object's OBJ lines, after the method table, and
// sets ObjFiles (OpenSpin d1991aa PropellerCompiler.cpp:710-851). Each line
// names a child and the file it is compiled from, with a count of instances
// in brackets for an array. The child's name is defined as an OBJ symbol
// whose value is the file's number and the index of the child's first entry
// in the object table, and each instance enters the table after what the
// image holds: a long holding the file's number, which LinkChildren replaces.
//
// A file the used set drops enters no table and takes no number among ObjFiles: the
// child's name is defined as an OBJ symbol of a file numbered among the
// dropped children, which AdoptChildren gives the constants of its
// interface.
func (o *Object) DeclareObjects() *token.Error {
	o.objStart, o.objCount = o.Image.Len(), 0
	o.ObjFiles, o.dropped, o.DroppedFiles = o.ObjFiles[:0], nil, nil
	o.ObjFileAt = o.ObjFileAt[:0]
	o.Names.Objects = nil
	r := o.newDeclReader()
	for {
		found, err := nextBlockOf(r, symbols.BlockObj)
		if err != nil || !found {
			return err
		}
		if err := o.objBlock(r); err != nil {
			return err
		}
	}
}

// objBlock reads the lines of one OBJ block, up to the next block.
func (o *Object) objBlock(r *reader) *token.Error {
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
		case tok.Type != symbols.Undefined:
			// The name is taken: the line declares no child.
			if err := r.fail(errtext.ExpectedUniqueObjectName); !o.failure(err) {
				return err
			}
			r.resumeAt()
			continue
		}
		from := r.last()
		o.beginLine(tok.Pos.Line)
		err = o.objLine(r, tok.Name, tok.Pos.Line)
		o.Image.endOther()
		if err != nil {
			if !o.failure(err) {
				return err
			}
			o.failedObject(tok.Name)
			r.resumeAt()
			continue
		}
		o.declareNames(from, r.cur.Mark())
	}
}

// failedObject enters the name of an OBJ line that failed as a child that is not
// there, unless the line declared it before it failed: a child that is not
// walked, and has every member.
func (o *Object) failedObject(name string) {
	if e, ok := o.Symbols.Find(name); ok && e.Type == symbols.Obj {
		return
	}
	file := wildFile + min(o.gone.wild, 0x7F)
	o.gone.wild++
	o.Symbols.Add(name, symbols.Obj, int32(file)<<8, 0)
	o.MarkAbsent(file)
}

// objLine reads the rest of the OBJ line, line n of the text, that declares
// the child name.
func (o *Object) objLine(r *reader, name string, n int) *token.Error {
	count := 1
	array := r.check(symbols.LeftB)
	if array {
		n, err := r.valueOrUnknown(expr.Options{MustResolve: true, Integer: true})
		if err != nil {
			return err
		}
		// A count not known is one instance: its range is not judged.
		if !n.Undefined {
			if n.Value < 1 || n.Value > maxInstances {
				return r.fail(errtext.BadObjectCount)
			}
			count = int(n.Value)
		}
		if err := r.expect(symbols.RightB, errtext.ExpectedRightBracket); err != nil {
			return err
		}
	}
	if err := r.expect(symbols.Colon, errtext.ExpectedColon); err != nil {
		return err
	}
	file, err := fileName(r)
	if err != nil {
		return err
	}
	index := slices.Index(o.ObjFiles, file)
	added := index < 0
	if added {
		if len(o.ObjFiles) == objFileLimit {
			return r.fail(errtext.TooManyObjects)
		}
		o.ObjFiles = append(o.ObjFiles, file)
		o.ObjFileAt = append(o.ObjFileAt, token.Span{Start: r.start, End: r.end})
		index = len(o.ObjFiles) - 1
	}
	in, dropped, uerr := o.dropsChild(name, file)
	if uerr != nil {
		return r.failUsed(uerr)
	}
	if dropped {
		// The file named last leaves the list, as OpenSpin takes it back; a
		// file another line names stays.
		if added {
			o.ObjFiles = o.ObjFiles[:len(o.ObjFiles)-1]
			o.ObjFileAt = o.ObjFileAt[:len(o.ObjFileAt)-1]
		}
		o.Symbols.Add(name, symbols.Obj, int32(droppedFile|len(o.dropped))<<8, 0)
		o.dropped = append(o.dropped, in)
		o.DroppedFiles = append(o.DroppedFiles, file)
	} else {
		o.Symbols.Add(name, symbols.Obj, int32(index)<<8|int32(o.Image.Len()>>2&0xFF), 0)
		o.Names.Objects = append(o.Names.Objects, ObjDecl{Name: name, File: index, First: o.objCount, Count: count, Array: array})
		o.Record.instance(name, index, count, n)
		for range count {
			if o.Image.Len() >= tableLimit {
				return r.fail(errtext.TooManySubroutines)
			}
			// OpenSpin does not check this write, which the table limit
			// keeps far below the image's.
			_ = o.Image.putLong(uint32(index))
			o.objCount++
		}
	}
	if array {
		o.declareForm(symbols.ObjDeclaration, symbols.ObjArray)
	} else {
		o.declareForm(symbols.ObjDeclaration, symbols.ObjOne)
	}
	if !added {
		o.declareForm(symbols.ObjDeclaration, symbols.ObjSameFile)
	}
	if strings.Contains(file, ".spin") {
		o.declareForm(symbols.ObjDeclaration, symbols.ObjExtension)
	}
	return r.expect(symbols.End, errtext.ExpectedEnd)
}

// dropsChild reports whether the object takes the child the OBJ line of the
// symbol name declares, of file, as its interface only, and that interface. The
// used set decides each line; without one no child is dropped.
func (o *Object) dropsChild(name, file string) (objfile.Interface, bool, error) {
	if o.Used == nil {
		return nil, false, nil
	}
	dropped, err := o.dropsInstance(name)
	if err != nil || !dropped {
		return nil, false, err
	}
	var in objfile.Interface
	ok := false
	if o.Interface != nil {
		in, ok = o.Interface(file)
	}
	if !ok {
		return nil, false, fmt.Errorf("no interface for the dropped object %s", file)
	}
	return in, true, nil
}

// AdoptChildren reads the files of the object's children, in the order of
// ObjFiles, and enters what each names as the object's own symbols, under
// the child's number: its PUB methods, numbered from 1 in the child's method
// table, and its constants. Then it enters the constants of each child taken
// as its interface only (OpenSpin d1991aa PropellerCompiler.cpp:924-1051).
//
// A file the parent refuses (objfile.Parse) is "Invalid object file"
// (badObject).
func (o *Object) AdoptChildren(files [][]byte) *token.Error {
	o.children = make([]objfile.File, len(files))
	for i, data := range files {
		if o.absentChild(i) {
			// A child whose file was not found has no interface: every member
			// is there.
			continue
		}
		f, err := objfile.Parse(data, o.Options.DatOnly)
		if err != nil {
			return o.badObject(i)
		}
		pub := int32(1)
		for _, e := range f.Interface {
			switch e.Kind {
			case objfile.Pub:
				o.Symbols.Add(symbols.ObjectName(e.Name, i), symbols.ObjPub, pub|int32(e.Params)<<8, 0)
				pub++
			default:
				o.addConstant(e, i)
			}
		}
		o.children[i] = f
	}
	for n, in := range o.dropped {
		for _, e := range in.Constants() {
			o.addConstant(e, droppedFile|n)
		}
	}
	return nil
}

// addConstant enters the constant e of the child of file number file.
func (o *Object) addConstant(e objfile.Entry, file int) {
	typ := symbols.ObjCon
	if e.Kind == objfile.ConFloat {
		typ = symbols.ObjConFloat
	}
	o.Symbols.Add(symbols.ObjectName(e.Name, file), typ, e.Value, 0)
}

// badObject is the error of the child file i a parent refuses. It names the
// file, and blames the quoted name on the OBJ line that first names it.
// OpenSpin prints it at line 1, column 1, with no line and no item, and names
// the file by the text that starts i bytes into the first of its 256-byte
// slots of names, the tail of another name for any child but the first
// (OpenSpin d1991aa PropellerCompiler.cpp:913-922, ledger entry 10).
func (o *Object) badObject(i int) *token.Error {
	at := o.ObjFileAt[i]
	return &token.Error{
		Msg:   errtext.InvalidObjectFile(o.ObjFiles[i]),
		Start: at.Start, End: at.End, Pos: o.Text.Position(at.Start),
	}
}

// LinkChildren ends the object's own bytes at a long, unless the compile is
// of DAT blocks alone, writes the object's first long, and appends the
// program of each child after them, in the order of ObjFiles. Each entry of
// the object table then gets the offset of its child's program and the
// offset of the instance's variables, which follow the object's own, each
// instance after the one before (OpenSpin d1991aa
// PropellerCompiler.cpp:1449-1542). Every word keeps 16 bits. It sets VarSize.
// The records of each child's line table (ChildLines) go with its program.
//
// The object's first long is the word of its own length, the index, in longs,
// of its object table, and the count of its entries.
func (o *Object) LinkChildren() *token.Error {
	vars := int(o.Vars.Size())
	if vars&3 != 0 {
		vars = (vars | 3) + 1
	}
	if vars > varLimit {
		return o.causedAt(o.firstVar(), errtext.TooMuchVariableSpace)
	}
	if !o.Options.DatOnly {
		o.Image.beginOther(linetable.Fill)
		for o.Image.Len()&3 != 0 {
			if err := o.Image.put(0); err != nil {
				return o.atEnd(o.Image.tooBig())
			}
		}
		o.Image.endOther()
	}
	o.Image.setWord(0, uint16(o.Image.Len()))
	o.Image.set(2, byte(o.objStart>>2))
	o.Image.set(3, byte(o.objCount))
	at := make([]int, len(o.children))
	for i, c := range o.children {
		at[i] = o.Image.Len()
		for _, b := range c.Program {
			if err := o.Image.put(b); err != nil {
				return o.causedAt(&o.ObjFileAt[i], o.Image.tooBig())
			}
		}
		if i < len(o.ChildLines) {
			o.Image.place(o.ChildLines[i], at[i], len(c.Program))
		}
	}
	for k := range o.objCount {
		entry := o.objStart + 4*k
		file := int(binary.LittleEndian.Uint32(o.Image.Bytes()[entry:]))
		o.Image.setWord(entry, uint16(at[file]))
		o.Image.setWord(entry+2, uint16(vars))
		if vars += o.children[file].VarSize; vars > varLimit {
			return o.causedAt(&o.ObjFileAt[file], errtext.TooMuchVariableSpace)
		}
	}
	o.VarSize = vars
	return nil
}

// Distill removes the duplicate child objects from the object's image and
// sets Distilled (OpenSpin d1991aa PropellerCompiler.cpp:1544-1555), and
// writes the count of longs it removed to the object's listing, where a full
// listing is an error (OpenSpin d1991aa DistillObjects.cpp:308-316). The
// image of a compile of DAT blocks alone is not distilled, nor an image of
// OffsetLimit bytes or more, whose tables cannot place its objects: OpenSpin
// distils one of up to 128 KiB over offsets cut to 16 bits, and writes the
// image it cuts short (ledger entry 8). Such an image is kept whole, and the
// runtime memory limit, which no image of that size fits, refuses it.
func (o *Object) Distill() *token.Error {
	o.Distilled = 0
	if o.Options.DatOnly || o.Image.Len() >= OffsetLimit {
		return nil
	}
	before := o.Image.Len()
	img, moves, err := distill.Distill(objlayout.Layout{}, o.Image.Bytes(), distill.Options{MaxWords: distillWords})
	switch {
	case errors.Is(err, distill.ErrOverflow):
		return o.atEnd(errtext.DistillerOverflow)
	case err != nil:
		return o.atEnd(errtext.Error(err.Error()))
	}
	o.Image.replace(img, moves)
	o.Distilled = before - len(img)
	// The count enters the listing, whose lines of symbols may have filled it.
	if !o.Symbols.List().Distilled(o.Distilled >> 2) {
		return o.atEnd(errtext.ListTooLarge)
	}
	return nil
}

// Final makes the object's file from its image, its variables and its
// interface, and sets File (OpenSpin d1991aa PropellerCompiler.cpp:1557-1606).
// The interface lists the constants of the CON blocks' first reading, the PUB
// methods the object keeps, and the constants of the second reading.
func (o *Object) Final() *token.Error {
	in := make(objfile.Interface, 0, len(o.constants[0])+len(o.Methods)+len(o.constants[1]))
	in = appendConstants(in, o.constants[0])
	for _, m := range o.Methods {
		if m.Pub && m.Index != 0 {
			in = append(in, objfile.Entry{Kind: objfile.Pub, Name: m.Key(), Params: m.Params})
		}
	}
	in = appendConstants(in, o.constants[1])
	// The checksum, the interface and the header long enter the image after
	// its bytes; the long needs room for four bytes and one more.
	if o.Image.Len()+1+in.Size()+4 >= o.Image.limit {
		return o.atEnd(o.Image.tooBig())
	}
	o.File = objfile.File{VarSize: o.VarSize, Program: slices.Clone(o.Image.Bytes()), Interface: in}
	return nil
}

// appendConstants appends the constants cs to the interface in.
func appendConstants(in objfile.Interface, cs []expr.Constant) objfile.Interface {
	for _, c := range cs {
		kind := objfile.Con
		if c.Float {
			kind = objfile.ConFloat
		}
		in = append(in, objfile.Entry{Kind: kind, Name: c.Name, Value: c.Value})
	}
	return in
}

// DetermineClock applies the clock and stack rules to the object's symbols
// and sets Clock. An error blames the object's first CON designator
// (clock.Where), and its cause is the constant to change (clock.Cause).
func (o *Object) DetermineClock() *token.Error {
	if slices.ContainsFunc(clock.Names, o.isGone) {
		// A constant the rules read has no value the compile knows: the clock is
		// unknown, and no rule is judged on it.
		return nil
	}
	res, msg := clock.Determine(o.Symbols)
	if msg != "" {
		start, end := clock.Where(o.Text)
		return &token.Error{Msg: msg, Start: start, End: end, Pos: o.Text.Position(start), Cause: clock.Cause(o.Text, o.Symbols, msg)}
	}
	o.Clock = res
	return nil
}

// firstVar is the first VAR designator of the text, or nil when it has none.
func (o *Object) firstVar() *token.Span {
	for _, t := range o.Text.Tokens {
		if t.Type == symbols.Block && t.Value == symbols.BlockVar {
			return &token.Span{Start: t.Start, End: t.End}
		}
	}
	return nil
}

// causedAt is atEnd's error for a mistake in the bytes cause.
func (o *Object) causedAt(cause *token.Span, msg errtext.Error) *token.Error {
	err := o.atEnd(msg)
	err.Cause = cause
	return err
}

// atEnd is the error msg at the element the stages read last, the end of the
// text, where OpenSpin's errors after the methods are reported.
func (o *Object) atEnd(msg errtext.Error) *token.Error {
	last := o.Text.Tokens[len(o.Text.Tokens)-1]
	return &token.Error{Msg: msg, Start: last.Start, End: last.End, Pos: last.Pos}
}
