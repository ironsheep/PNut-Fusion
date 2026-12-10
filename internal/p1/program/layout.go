package program

import (
	"cmp"
	"encoding/binary"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/layout"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// The program's place in the image OpenSpin composes (OpenSpin d1991aa
// CompileSpin.cpp:396-398): the 16 bytes of header, the program from pbase on,
// the variables after the program, and, 8 bytes after the variables, which are
// two stack frames in an EEPROM image, the stack.
const (
	pbase       = 0x10
	stackFrames = 8
)

// Layout reads the memory layout of the program, for its memory map. The
// layout comes from the program's final image: where each object lies, which
// instances run it and where each keeps its variables are the tables the
// interpreter reads, so a program whose distiller has merged two objects is laid
// out with the one image. What the image does not hold, the names of the
// instances, methods, labels and variables, comes from what each object's
// compile recorded.
//
// Addresses are offsets from the first byte of the top object, which is at
// pbase in the image. The variables start after the program. The stack starts
// where OpenSpin puts it, after the variables and the two stack frames that
// precede it, and the room kept for it is the compile's stack requirement,
// _STACK and _FREE added.
//
// A compile of DAT blocks alone (Config.DatOnly) makes no program, and its
// result has no layout to read. The error is a *layout.Error: the compile's
// records, which the image has no room to contradict, do not agree with it.
func (r *Result) Layout() (*layout.Layout, error) {
	top := r.Top
	if top == nil {
		return nil, layout.Fail("(top)", "no compiled object for the top file")
	}
	image := top.File.Program
	walked, err := layout.Tree[*Object]{
		Reader:     reader{image: image},
		Top:        top,
		TopSource:  top.Name,
		ImageBytes: len(image),
		VarBytes:   top.File.VarSize,
	}.Walk()
	if err != nil {
		return nil, err
	}
	return &layout.Layout{
		TopSource:  top.Name,
		ImageBytes: len(image),
		VarBytes:   top.File.VarSize,
		TopVarBase: len(image),
		HubBase:    pbase,
		Stack: &layout.Stack{
			Base:  len(image) + top.File.VarSize + stackFrames,
			Bytes: int(top.Clock.StackRequirement) * 4,
		},
		Images:       walked.Images,
		Instances:    walked.Instances,
		Declarations: walked.Declarations,
	}, nil
}

// reader reads the tables of the program's image and the records of its
// objects' compiles, for the walk of the tree.
type reader struct {
	image []byte
}

// Tables reads the tables of the object that starts at base. The first long
// holds the object's own length in a word, then the index in longs of its
// table of child instances, which is also one more than the entries of its
// method table, and the count of that table's entries.
func (r reader) Tables(base int, where string) (*layout.Tables, error) {
	img := r.image
	if base < 0 || base+4 > len(img) {
		return nil, layout.Fail(where, "object at %s starts outside the image", layout.Hex(base))
	}
	word := func(at int) int { return int(binary.LittleEndian.Uint16(img[at:])) }
	size := word(base)
	objStart, objCount := int(img[base+2]), int(img[base+3])
	bytes := 4 * (objStart + objCount)
	if objStart < 1 || bytes > size || base+size > len(img) {
		return nil, layout.Fail(where, "object at %s has size %d and tables of %d bytes, in an image that ends %d bytes on",
			layout.Hex(base), size, bytes, len(img)-base)
	}
	t := &layout.Tables{}
	methods := make([]layout.Method, 0, objStart-1)
	for i := 1; i < objStart; i++ {
		methods = append(methods, layout.Method{Index: i, Offset: word(base + 4*i)})
	}
	for i := range objCount {
		at := base + 4*(objStart+i)
		p := layout.SlotPair{Code: word(at), Vars: word(at + 2)}
		if p.Code < size || base+p.Code >= len(img) {
			return nil, layout.Fail(where, "slot %d code offset %s from %s is outside the image", i, layout.Hex(p.Code), layout.Hex(base))
		}
		t.Slots = append(t.Slots, p)
	}
	t.Image = &layout.Image{Base: base, Size: size, HeaderBytes: bytes, Methods: methods}
	return t, nil
}

// Open checks the compile's record of obj against the image's tables, and
// returns what the record says of it.
func (reader) Open(obj *Object, t *layout.Tables, own, extent int, where string) (layout.Facts, error) {
	declared := 0
	for _, d := range obj.Names.Objects {
		declared += d.Count
	}
	if declared != len(t.Slots) {
		return layout.Facts{}, layout.Fail(where, "declares %d child instances but its image header has %d", declared, len(t.Slots))
	}
	if own < 0 || own > extent || own%4 != 0 {
		return layout.Facts{}, layout.Fail(where, "own VAR size %d is not a multiple of 4 within the extent of %d", own, extent)
	}
	vars, err := varSymbols(obj.Names.Vars, where)
	if err != nil {
		return layout.Facts{}, err
	}
	return layout.Facts{File: obj.Name, VarSymbols: vars, Declarations: len(obj.Names.Objects)}, nil
}

// Declaration returns the i-th OBJ declaration of obj.
func (reader) Declaration(obj *Object, i int, where string) (layout.Declared[*Object], error) {
	d := obj.Names.Objects[i]
	if d.File >= len(obj.Children) || d.File >= len(obj.ChildFiles) {
		return layout.Declared[*Object]{}, layout.Fail(where, "OBJ %s names the file numbered %d, which the object links no object for", d.Name, d.File)
	}
	return layout.Declared[*Object]{
		Name:   d.Name,
		First:  d.First,
		Count:  d.Count,
		Array:  d.Array,
		Source: obj.ChildFiles[d.File],
		Child:  obj.Children[d.File],
	}, nil
}

// Symbols are the named places of the image of obj, whose tables are t: its
// methods, found in the method table by their entry's number, and its DAT
// labels. A local label has no name a user gave it, and is left out.
func (reader) Symbols(obj *Object, t *layout.Tables, where string) (layout.Symbols, error) {
	methods := t.Image.Methods
	var s layout.Symbols
	for _, m := range obj.Methods {
		if m.Index == 0 {
			continue
		}
		if m.Index > len(methods) {
			return layout.Symbols{}, layout.Fail(where, "method %s is entry %d of a method table of %d", m.Key(), m.Index, len(methods))
		}
		s.Methods = append(s.Methods, layout.MethodSymbol{Name: m.Key(), Index: m.Index, Offset: methods[m.Index-1].Offset})
	}
	for _, l := range obj.Names.Labels {
		if isLocal(l.Name) {
			continue
		}
		switch {
		case l.Org && l.Orgx:
			s.Pasm = append(s.Pasm, layout.CogLabel{Name: l.Name, Hub: true, Offset: l.Offset})
		case l.Org || l.Type == symbols.DatLongRes:
			s.Pasm = append(s.Pasm, layout.CogLabel{Name: l.Name, Cog: l.Cog, Offset: l.Offset})
		default:
			name, ok := datTypeName(l.Type)
			if !ok {
				return layout.Symbols{}, layout.Fail(where, "DAT label %s has the symbol type %d, which is not data", l.Name, l.Type)
			}
			s.Dat = append(s.Dat, layout.DatSymbol{Name: l.Name, Type: name, Offset: l.Offset})
		}
	}
	return s.Normalized(), nil
}

// dataSizes are the sizes of a variable or DAT item, by size: the name the
// layout gives the size, and the type of a DAT label of that size.
var dataSizes = [...]struct {
	name string
	dat  symbols.Type
}{
	symbols.SizeByte: {"BYTE", symbols.DatByte},
	symbols.SizeWord: {"WORD", symbols.DatWord},
	symbols.SizeLong: {"LONG", symbols.DatLong},
}

// sizeName is the name of a size of a variable or DAT item.
func sizeName(size int32) (string, bool) {
	if size < 0 || int(size) >= len(dataSizes) {
		return "", false
	}
	return dataSizes[size].name, true
}

// datTypeName is the name of the size of a DAT label that is data.
func datTypeName(t symbols.Type) (string, bool) {
	for _, s := range dataSizes {
		if s.dat == t {
			return s.name, true
		}
	}
	return "", false
}

// varSymbols are an object's variables as the layout has them: by offset, then
// name. A variable that takes no room has a size of 0.
func varSymbols(vars []compile.VarDecl, where string) ([]layout.VarSymbol, error) {
	rows := make([]layout.VarSymbol, len(vars))
	for i, v := range vars {
		name, ok := sizeName(v.Size)
		if !ok {
			return nil, layout.Fail(where, "VAR %s has the size %d, which is not BYTE, WORD or LONG", v.Name, v.Size)
		}
		rows[i] = layout.VarSymbol{Name: v.Name, Type: name, Offset: v.Offset, Size: max(v.Bytes(), 0)}
	}
	slices.SortStableFunc(rows, func(a, b layout.VarSymbol) int {
		return cmp.Or(cmp.Compare(a.Offset, b.Offset), strings.Compare(a.Name, b.Name))
	})
	return rows, nil
}

// isLocal reports whether the name is a local label's: the compiler adds bytes
// below a space to it, which no name a user writes has.
func isLocal(name string) bool {
	return strings.ContainsFunc(name, func(c rune) bool { return c < ' ' })
}
