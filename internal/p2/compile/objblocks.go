package compile

import (
	"errors"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Limits of an object's OBJ blocks.
const (
	// objFilesLimit is the OBJ declarations of an object. Each is a file of
	// its own, even when it names a file another names.
	objFilesLimit = 255
	// objInstancesLimit is the instances of child objects an object has,
	// the elements of its OBJ arrays counted one each.
	objInstancesLimit = 1024
	// objParamsLimit is the constants one OBJ line overrides.
	objParamsLimit = 16
	// objNameLimit is the characters of an object file's name PNut keeps,
	// not counting its extension.
	objNameLimit = 32
)

// objDecl is one line of an OBJ block: the file of a child object, and how
// many instances the object has of it.
type objDecl struct {
	// spec is where the file was found.
	spec string
	// pos is the position of the end of the line's file name, where an
	// error about the file is reported.
	pos token.Pos
	// overrides are the constants the line sets in the child, nil for none.
	overrides *symbols.Table[symbol]
	// count is the instances the line makes, and array is set when it wrote
	// brackets for them, even around 1.
	count int
	array bool
	// name is the symbol the line declares, upper case, and at where it is.
	name string
	at   token.Pos
	// dropped is set when the used set drops the line: it keeps its symbol,
	// but makes no instance, and its object is compiled as an interface alone.
	dropped bool
	// absent is set when the file the line names was not found, in a compile
	// that goes on past the error. The line keeps its symbol and its instances;
	// its object is not compiled, and has every member a use asks for.
	absent bool
}

// objBlocksID reads the object's OBJ blocks. Each line declares a name for a
// child object, which stands for the instances the line makes in the
// object's table of them, an array of the count in brackets or one; and
// finds the file the child is compiled from. The child's constants are set,
// after a |, to the values the line gives. The table of instances starts the
// object's image, a pair of longs for each: the child's declaration number,
// and a variable offset left to be filled in when the children are linked.
func (o *object) objBlocksID() ([]objDecl, error) {
	c := o.cur
	var decls []objDecl
	o.block = inObjBlock
	defer func() { o.block = inOtherBlock }()
	c.reset(0)
	for {
		found, err := o.nextBlock(spin2.BlockObj)
		if err != nil || !found {
			return decls, err
		}
		for {
			t, err := o.getObj()
			if err != nil {
				return nil, err
			}
			if t.Type == spin2.TypeBlock {
				c.back()
				break
			}
			at := c.mark() - 1
			if o.taken(t) {
				if err := o.definitionFailed(errtext.ExpectedUniqueObjectName, at, at); err != nil {
					return nil, err
				}
				o.skipLine(at)
				continue
			}
			o.image.beginLine(t.Pos)
			d, err := o.objLine(t.Name, decls)
			o.image.endLine()
			if err != nil {
				if err := o.definitionFailed(err, at, -1); err != nil {
					return nil, err
				}
				d = o.failedObj(t.Name, len(decls))
				o.skipLine(at)
			}
			d.name, d.at = t.Name, t.Pos
			decls = append(decls, d)
		}
	}
}

// failedObj is the declaration of an OBJ line that failed, in a compile that
// goes on past its errors, whose name is name and declaration number id: a
// child that is not there, which has every member a use asks for, and is not
// compiled. It makes no instance.
func (o *object) failedObj(name string, id int) objDecl {
	o.markAbsent(id)
	if _, defined := o.lookupIn(name, symbols.Own); !defined {
		o.main.Add(name, symbols.Own, symbol{Type: spin2.TypeObj, Value: uint32(id)<<24 | uint32(o.instances)})
	}
	return objDecl{absent: true}
}

// skipLine goes on at the line after the one the cursor is on, which the
// token at from began.
func (o *object) skipLine(from int) {
	c := o.cur
	c.reset(lineEnd(c.toks, max(from, c.mark()-1)))
	c.accept(spin2.TypeEnd)
}

// objLine reads the rest of an OBJ line after the name it declares, which is
// the declaration number len(decls).
func (o *object) objLine(name string, decls []objDecl) (objDecl, error) {
	c := o.cur
	id := len(decls)
	count := 1
	from := c.mark()
	array := c.accept(spin2.TypeLeftb)
	if array {
		v, err := o.getValue(exprInt, resolveMust)
		if err != nil {
			return objDecl{}, err
		}
		if v.resolved {
			if n := int32(v.v); n < 1 || n > 255 {
				return objDecl{}, errtext.ObjectCountRange
			}
			count = int(v.v)
		}
		if err := c.expect(spin2.TypeRightb, errtext.ExpectedRightBrack); err != nil {
			return objDecl{}, err
		}
	}
	if err := c.expect(spin2.TypeColon, errtext.ExpectedColon); err != nil {
		return objDecl{}, err
	}
	file, err := o.fileName()
	if err != nil {
		return objDecl{}, err
	}
	d := objDecl{pos: c.cur.Pos, count: count, array: array}
	var found objFile
	if d.spec, found, err = o.findObject(file, decls); err != nil {
		return objDecl{}, err
	}
	o.declareObject(file, d, decls)
	if found != objFound {
		// The file is not there. The line is reported once for the file, and
		// the child is a wildcard.
		if found == objAbsent {
			if end := o.report(errtext.CannotFind(d.spec)); end != nil {
				return objDecl{}, end
			}
		}
		d.absent = true
		o.markAbsent(id)
	}
	if d.dropped, err = o.dropsInstance(name); err != nil {
		return objDecl{}, err
	}
	o.main.Add(name, symbols.Own, symbol{Type: spin2.TypeObj, Value: uint32(id)<<24 | uint32(o.instances)})
	for range count {
		if d.dropped {
			break
		}
		if o.instances >= objInstancesLimit {
			return objDecl{}, errtext.ObjectInstancesLimit
		}
		o.putLong(uint32(id))
		o.putLong(0)
		o.instances++
	}
	// The names the overrides use are not known to be used: the child may not
	// use the constant.
	o.declareNames(from)
	more, err := o.pipeOrEnd()
	if err != nil || !more {
		return d, err
	}
	d.overrides = symbols.NewTable[symbol](new(symbols.Sequence))
	for {
		if err := o.objOverride(d.overrides); err != nil {
			return objDecl{}, err
		}
		if more, err = o.commaOrEnd(); err != nil || !more {
			return d, err
		}
	}
}

// declareObject records the forms of the OBJ line d, which names its object's
// file as file and comes after those of decls.
func (o *object) declareObject(file string, d objDecl, decls []objDecl) {
	form := symbols.ObjOne
	if d.array {
		form = symbols.ObjArray
	}
	o.declareForm(symbols.ObjDeclaration, form)
	if hasObjectExt(file) {
		o.declareForm(symbols.ObjDeclaration, symbols.ObjExtension)
	}
	if slices.ContainsFunc(decls, func(before objDecl) bool { return before.spec == d.spec }) {
		o.declareForm(symbols.ObjDeclaration, symbols.ObjSameFile)
	}
}

// objOverride reads one constant an OBJ line sets in its child, name = value,
// and adds it to the line's overrides.
func (o *object) objOverride(table *symbols.Table[symbol]) error {
	c := o.cur
	t, err := o.getObj()
	if err != nil {
		return err
	}
	if t.Type != spin2.TypeUndefined {
		return errtext.ExpectedOverrideName
	}
	if err := c.expect(spin2.TypeEqual, errtext.ExpectedEqual); err != nil {
		return err
	}
	v, err := o.getValue(exprIntOrFloat, resolveMust)
	if err != nil {
		return err
	}
	if !v.resolved {
		// The child would compile with a constant of no value: its own
		// checks would be about a program the source does not say.
		return unknownValue
	}
	if table.Len() >= objParamsLimit {
		return errtext.ObjectParamsLimit
	}
	table.Add(t.Name, symbols.Own, conSymbol(v))
	form := symbols.ObjSetInteger
	if v.float {
		form = symbols.ObjSetFloat
	}
	o.declareForm(symbols.ObjDeclaration, form)
	return nil
}

// objectExt is the extension of an object's file.
const objectExt = ".spin2"

// hasObjectExt reports whether an OBJ line's file name has its extension.
func hasObjectExt(file string) bool {
	return len(file) >= len(objectExt) && strings.EqualFold(file[len(file)-len(objectExt):], objectExt)
}

// objFile says whether findObject found the file a line names.
type objFile uint8

const (
	// objFound is a file that is there.
	objFound objFile = iota
	// objAbsent is a file that is not, in a compile that goes on past the
	// error. The name returned with it is the file's, for the error.
	objAbsent
	// objAbsentAgain is a file that is not there, which an earlier line has
	// named, and reported.
	objAbsentAgain
)

// findObject returns where the object file a line names is. PNut keeps the
// first 32 characters of the name and a .spin2 extension, which a name
// without one gets. A name an earlier line used is found where that one was.
//
// A file that is not there ends the compile with the error that says so,
// unless the compile goes on past errors: then it is reported as absent, with
// the name PNut gives the file in the error.
func (o *object) findObject(file string, decls []objDecl) (string, objFile, error) {
	tail := objectExt
	if hasObjectExt(file) {
		tail = file[len(file)-len(objectExt):]
		file = file[:len(file)-len(objectExt)]
	}
	file = file[:min(len(file), objNameLimit)] + tail
	if len(decls) >= objFilesLimit {
		return "", objFound, errtext.ObjectFilesLimit
	}
	for _, d := range decls {
		if strings.EqualFold(jsstr.Base(d.spec, ""), file) {
			if d.absent {
				return d.spec, objAbsentAgain, nil
			}
			return d.spec, objFound, nil
		}
	}
	if finder := o.s.opts.Objects; finder != nil {
		spec, err := finder.Find(file)
		if err == nil {
			return spec, objFound, nil
		}
		if !errors.Is(err, source.ErrNotFound) {
			return "", objFound, err
		}
	}
	if o.s.errs == nil {
		return "", objFound, errtext.CannotFind(file)
	}
	return file, objAbsent, nil
}
