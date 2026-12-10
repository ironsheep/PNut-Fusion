package layout

import (
	"encoding/binary"

	shared "github.com/ironsheep/PNut-Fusion/internal/layout"
)

// bit31 marks a method's long in an object's tables, and ends the table of
// child instances.
const bit31 = 0x80000000

func long(img []byte, at int) (uint32, bool) {
	if at < 0 || at+4 > len(img) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(img[at:]), true
}

// reader reads the tables of the image and the records of the compile, for the
// walk of the tree.
type reader struct {
	image []byte
}

// Tables reads the tables of the object that starts at base.
func (r reader) Tables(base int, where string) (*shared.Tables, error) {
	t := &shared.Tables{}
	var methods []shared.Method
	size := 0
	at := base
	for {
		first, ok := long(r.image, at)
		if !ok {
			return nil, shared.Fail(where, "object table at %s runs past the image end", shared.Hex(base))
		}
		if first&bit31 != 0 {
			break
		}
		second, ok := long(r.image, at+4)
		if !ok {
			return nil, shared.Fail(where, "object table pair at %s runs past the image end", shared.Hex(at))
		}
		t.Slots = append(t.Slots, shared.SlotPair{Code: int(first), Vars: int(second)})
		at += 8
	}
	for {
		raw, ok := long(r.image, at)
		if !ok {
			return nil, shared.Fail(where, "method table at %s runs past the image end", shared.Hex(base))
		}
		at += 4
		if raw&bit31 == 0 {
			size = int(raw)
			break
		}
		methods = append(methods, shared.Method{
			Index:   len(methods),
			Offset:  int(raw & 0xFFFFF),
			Params:  int(raw >> 24 & 0x7F),
			Results: int(raw >> 20 & 0x0F),
		})
	}
	bytes := at - base
	if size < bytes || base+size > len(r.image) {
		return nil, shared.Fail(where, "object at %s has size %d, outside [%d, image end %d]", shared.Hex(base), size, bytes, len(r.image)-base)
	}
	for i, p := range t.Slots {
		if p.Code == 0 || base+p.Code >= len(r.image) {
			return nil, shared.Fail(where, "slot %d code offset %s from %s is outside the image", i, shared.Hex(p.Code), shared.Hex(base))
		}
	}
	t.Image = &shared.Image{Base: base, Size: size, HeaderBytes: bytes, Methods: methods}
	return t, nil
}

// Open checks the compile's record of n against the image's tables, and returns
// what the record says of it.
func (reader) Open(n *Node, t *shared.Tables, own, _ int, where string) (shared.Facts, error) {
	if n.Variant.OwnVar != own {
		return shared.Facts{}, shared.Fail(where, "compiled own VAR size %d but the image header gives %d", n.Variant.OwnVar, own)
	}
	vars, err := decodeVars(&n.Variant, where)
	if err != nil {
		return shared.Facts{}, err
	}
	declared := 0
	for _, c := range n.Children {
		declared += c.Elements
	}
	if declared != len(t.Slots) {
		return shared.Facts{}, shared.Fail(where, "declares %d slots but its image header has %d", declared, len(t.Slots))
	}
	for i, c := range n.Children {
		if c.Position != i {
			return shared.Facts{}, shared.Fail(where, "recorded declaration positions are not 0..%d (found %d at %d)", len(n.Children)-1, c.Position, i)
		}
	}
	return shared.Facts{File: n.Source, Overrides: n.Overrides, VarSymbols: vars, Declarations: len(n.Children)}, nil
}

// Declaration returns the i-th OBJ declaration of n, named by the object's OBJ
// symbol.
func (reader) Declaration(n *Node, i int, where string) (shared.Declared[*Node], error) {
	child := n.Children[i]
	sym, ok := objSymbol(&n.Variant, child.Position)
	if !ok {
		return shared.Declared[*Node]{}, shared.Fail(where, "no OBJ symbol for declaration %d (%s)", child.Position, child.Source)
	}
	return shared.Declared[*Node]{
		Name:   sym.Name,
		First:  int(sym.Value & 0xFFFFFF),
		Count:  child.Elements,
		Array:  child.Array,
		Source: child.Source,
		Child:  child,
	}, nil
}

// Symbols reads the names of n's methods and labels.
func (reader) Symbols(n *Node, t *shared.Tables, where string) (shared.Symbols, error) {
	return decodeSymbols(&n.Variant, t, where)
}

// Build reads the layout of the program in. It depends on nothing but in. The
// recorded declarations attach to the image's slots by expansion, and every
// count that must agree is checked: a record that disagrees with the image is
// an error, never a guess.
func Build(in Input) (*shared.Layout, error) {
	if in.Top == nil {
		return nil, shared.Fail("(top)", "no compiled variant recorded for the top object")
	}
	l := &shared.Layout{
		Pasm:        in.Pasm,
		Overrides:   true,
		ReservedVar: true,
		TopSource:   in.Top.Source,
		ImageBytes:  len(in.Image),
		HubBase:     in.HubBase,
	}
	if in.Pasm {
		return buildPasm(l, in)
	}
	if len(in.Image)%4 != 0 {
		return nil, shared.Fail("(top)", "image length %d is not long-aligned", len(in.Image))
	}
	walked, err := shared.Tree[*Node]{
		Reader:     reader{image: in.Image},
		Top:        in.Top,
		TopSource:  in.Top.Source,
		ImageBytes: len(in.Image),
		VarBytes:   in.VarBytes,
		MinExtent:  4,
	}.Walk()
	if err != nil {
		return nil, err
	}
	l.Declarations = walked.Declarations
	l.VarBytes = in.VarBytes
	l.TopVarBase = len(in.Image)
	l.Images = walked.Images
	l.Instances = walked.Instances
	return l, nil
}

func buildPasm(l *shared.Layout, in Input) (*shared.Layout, error) {
	syms, err := decodeSymbols(&in.Top.Variant, &shared.Tables{Image: &shared.Image{}}, "(top)")
	if err != nil {
		return nil, err
	}
	l.Declarations = countDeclarations(in.Top)
	l.TopVarBase = len(in.Image)
	l.Images = []*shared.Image{{
		Number:   1,
		Size:     len(in.Image),
		Sources:  []string{l.TopSource},
		Variants: []shared.SymbolVariant{{Symbols: syms}},
		Symbols:  syms,
	}}
	return l, nil
}

// countDeclarations is the OBJ declarations a PASM program's sources hold,
// which have no instances to count: the names declared in each distinct file,
// summed over the files.
func countDeclarations(top *Node) int {
	names := make(map[string]map[string]bool)
	var walk func(n *Node)
	walk = func(n *Node) {
		set := names[n.Source]
		if set == nil {
			set = make(map[string]bool)
			names[n.Source] = set
		}
		for _, s := range n.Variant.Symbols {
			if s.Kind == KindObj {
				set[s.Name] = true
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(top)
	total := 0
	for _, set := range names {
		total += len(set)
	}
	return total
}

// objSymbol finds the OBJ symbol of the declaration at position.
func objSymbol(v *Variant, position int) (Symbol, bool) {
	for _, s := range v.Symbols {
		if s.Kind == KindObj && int(s.Value>>24) == position {
			return s, true
		}
	}
	return Symbol{}, false
}
