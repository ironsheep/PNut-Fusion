package layout

import (
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
)

// Layout is the memory layout of a compiled program.
type Layout struct {
	// Pasm is set for a program of PASM alone: one image, no instances.
	Pasm bool
	// TopSource is the name of the top object's file.
	TopSource string
	// ImageBytes is the length of the image, every object and its padding.
	ImageBytes int
	// VarBytes is the variable space of every instance together.
	VarBytes int
	// TopVarBase is where the variables start: just past the image.
	TopVarBase int
	// HubBase is where the image starts in the downloaded program.
	HubBase int
	// Images are the distinct objects of the image, by ascending address.
	Images []*Image
	// Instances are the top object and everything below it, in tree order:
	// depth first, children in slot order. It is empty for PASM.
	Instances []*Instance
	// Declarations is the count of OBJ declarations the sources hold: the names
	// declared in each distinct file, summed over the files.
	Declarations int
}

// Image is one compiled object in the image. Everything in it is bytes of the
// image, so it is the same for every instance that uses it, except the symbols,
// whose names the image does not hold.
type Image struct {
	// Number counts the images from 1 in ascending address order.
	Number int
	// Base is the offset of the image's first byte, from the start of the top
	// object.
	Base int
	// Size is the object's own bytes, without the padding to a long after them
	// and without its children's. For PASM it is the length of the program.
	Size int
	// HeaderBytes is the length of the object's tables.
	HeaderBytes int
	// Methods is the object's table of methods.
	Methods []Method
	// Slots is the object's table of child instances.
	Slots []Slot
	// Users are the instances that run the image, in tree order.
	Users []*Instance
	// Sources are the distinct names of the files the users came from, in
	// ordinal order.
	Sources []string
	// Variants are the distinct sets of symbol names compiled into these bytes,
	// in the order their first users come.
	Variants []SymbolVariant
	// Symbols are the rows of every variant, each distinct row once.
	Symbols Symbols
}

// Method is an entry of an object's table of methods.
type Method struct {
	Index int
	// Offset is the entry point, from the image's base.
	Offset  int
	Params  int
	Results int
}

// Slot is an entry of an object's table of child instances.
type Slot struct {
	Index int
	// CodeOffset is where the child's code starts, from the object's base.
	CodeOffset int
	// VarOffset is where the child's variables start, from the object's own.
	VarOffset int
	// Image is the child's image.
	Image *Image
	// Names are the distinct names the declarations of the slot's instances
	// gave it, in ordinal order.
	Names []string
}

// SymbolVariant is a set of symbols the image holds the bytes of, and the
// instances that were compiled to have them.
type SymbolVariant struct {
	Symbols Symbols
	Users   []*Instance
}

// Symbols are the named places of an image: its methods and its labels.
type Symbols struct {
	Methods []MethodSymbol
	Dat     []DatSymbol
	// Pasm are the labels of cog-mode DAT, after an ORG.
	Pasm []CogLabel
	// Inline are the labels of inline PASM blocks.
	Inline []CogLabel
}

// MethodSymbol is a method's name and where its entry is.
type MethodSymbol struct {
	Name   string
	Index  int
	Offset int
}

// DatSymbol is a label of hub DAT.
type DatSymbol struct {
	Name string
	// Type is BYTE, WORD, LONG or STRUCT.
	Type   string
	Offset int
}

// CogLabel is a label assembled for a cog.
type CogLabel struct {
	Name string
	// Cog is the cog address the label was assembled at. A label of an inline
	// ORGH block runs from the hub and has none: Hub is set.
	Cog    int
	Hub    bool
	Offset int
}

// Declaration is the OBJ declaration an instance came from.
type Declaration struct {
	Name     string
	Position int
	// FirstSlot is the slot of the declaration's first element.
	FirstSlot int
	Elements  int
	Array     bool
	// Element is the instance's index within the declaration.
	Element int
}

// VarSymbol is a variable of an instance.
type VarSymbol struct {
	Name string
	// Type is BYTE, WORD, LONG or STRUCT, with a ^ before it for a pointer.
	Type   string
	Offset int
	Size   int
}

// Instance is the top object or one element of an OBJ declaration. Each has a
// variable block of its own, whatever image it runs.
type Instance struct {
	// Path names the instance by the declared names, as (top), A, A.LEAF or
	// D[1].
	Path string
	// SlotPath is the slot taken at each level to reach the instance.
	SlotPath []int
	Depth    int
	// Children are the instance's children, one for each slot.
	Children    []*Instance
	Declaration *Declaration
	// Source is the name of the file the instance was compiled from.
	Source    string
	Overrides []Override
	Image     *Image
	CodeBase  int
	// VarBase is where the instance's variable block starts, from the start of
	// the image.
	VarBase int
	// VarOffset is VarBase from the top instance's.
	VarOffset int
	// VarBytes is the size of the instance's own block.
	VarBytes int
	// VarExtent is the size of the block and of its children's.
	VarExtent int
	// VarSymbols are the instance's variables, by offset.
	VarSymbols []VarSymbol

	variant *Variant
}

// Error is a record that does not agree with the image: the compiler's
// bookkeeping, or the image, is wrong.
type Error struct {
	// Where names the instance, image or record at fault.
	Where string
	What  string
}

func (e *Error) Error() string {
	return "Internal error: ObjectLayout: " + e.Where + ": " + e.What
}

func fail(where, what string, args ...any) *Error {
	return &Error{Where: where, What: fmt.Sprintf(what, args...)}
}

func hex(v int) string { return fmt.Sprintf("$%05X", v) }

// bit31 marks a method's long in an object's tables, and ends the table of
// child instances.
const bit31 = 0x80000000

// header is an object's tables as the image holds them.
type header struct {
	slots   []slotPair
	methods []Method
	size    int
	bytes   int
}

type slotPair struct{ code, vars int }

func long(img []byte, at int) (uint32, bool) {
	if at < 0 || at+4 > len(img) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(img[at:]), true
}

// readHeader reads the tables of the object that starts at base.
func readHeader(img []byte, base int, where string) (*header, error) {
	h := &header{}
	at := base
	for {
		first, ok := long(img, at)
		if !ok {
			return nil, fail(where, "object table at %s runs past the image end", hex(base))
		}
		if first&bit31 != 0 {
			break
		}
		second, ok := long(img, at+4)
		if !ok {
			return nil, fail(where, "object table pair at %s runs past the image end", hex(at))
		}
		h.slots = append(h.slots, slotPair{code: int(first), vars: int(second)})
		at += 8
	}
	for {
		raw, ok := long(img, at)
		if !ok {
			return nil, fail(where, "method table at %s runs past the image end", hex(base))
		}
		at += 4
		if raw&bit31 == 0 {
			h.size = int(raw)
			break
		}
		h.methods = append(h.methods, Method{
			Index:   len(h.methods),
			Offset:  int(raw & 0xFFFFF),
			Params:  int(raw >> 24 & 0x7F),
			Results: int(raw >> 20 & 0x0F),
		})
	}
	h.bytes = at - base
	if h.size < h.bytes || base+h.size > len(img) {
		return nil, fail(where, "object at %s has size %d, outside [%d, image end %d]", hex(base), h.size, h.bytes, len(img)-base)
	}
	for i, p := range h.slots {
		if p.code == 0 || base+p.code >= len(img) {
			return nil, fail(where, "slot %d code offset %s from %s is outside the image", i, hex(p.code), hex(base))
		}
	}
	return h, nil
}

func alignLong(n int) int { return (n + 3) &^ 3 }

// builder holds what Build has found while it walks the tree.
type builder struct {
	in         Input
	topVarBase int
	headers    map[int]*header
	images     map[int]*Image
	instances  []*Instance
}

// Build reads the layout of the program in. It depends on nothing but in. The
// recorded declarations attach to the image's slots by expansion, and every
// count that must agree is checked: a record that disagrees with the image is
// an error, never a guess.
func Build(in Input) (*Layout, error) {
	if in.Top == nil {
		return nil, fail("(top)", "no compiled variant recorded for the top object")
	}
	l := &Layout{
		Pasm:         in.Pasm,
		TopSource:    in.Top.Source,
		ImageBytes:   len(in.Image),
		HubBase:      in.HubBase,
		Declarations: countDeclarations(in.Top),
	}
	if in.Pasm {
		return buildPasm(l, in)
	}
	if len(in.Image)%4 != 0 {
		return nil, fail("(top)", "image length %d is not long-aligned", len(in.Image))
	}
	b := &builder{
		in:         in,
		topVarBase: len(in.Image),
		headers:    make(map[int]*header),
		images:     make(map[int]*Image),
	}
	if _, err := b.visit(in.Top, visitAt{path: "(top)", top: true, varExtent: in.VarBytes}); err != nil {
		return nil, err
	}
	ordered, err := b.number()
	if err != nil {
		return nil, err
	}
	for _, img := range ordered {
		if err := b.describe(img); err != nil {
			return nil, err
		}
	}
	l.VarBytes = in.VarBytes
	l.TopVarBase = b.topVarBase
	l.Images = ordered
	l.Instances = b.instances
	return l, nil
}

func buildPasm(l *Layout, in Input) (*Layout, error) {
	syms, err := decodeSymbols(&in.Top.Variant, &header{}, "(top)")
	if err != nil {
		return nil, err
	}
	l.TopVarBase = len(in.Image)
	l.Images = []*Image{{
		Number:   1,
		Size:     len(in.Image),
		Sources:  []string{l.TopSource},
		Variants: []SymbolVariant{{Symbols: syms}},
		Symbols:  syms,
	}}
	return l, nil
}

// visitAt is where a visit is in the tree.
type visitAt struct {
	path      string
	top       bool
	slotPath  []int
	codeBase  int
	varOffset int
	varExtent int
	decl      *Declaration
}

// imageAt returns the image whose code starts at base, reading its tables the
// first time it is asked for.
func (b *builder) imageAt(base int, where string) (*header, *Image, error) {
	if h, ok := b.headers[base]; ok {
		return h, b.images[base], nil
	}
	h, err := readHeader(b.in.Image, base, where)
	if err != nil {
		return nil, nil, err
	}
	img := &Image{Base: base, Size: h.size, HeaderBytes: h.bytes, Methods: h.methods}
	b.headers[base], b.images[base] = h, img
	return h, img, nil
}

// visit makes the instance node stands for at where, and the instances below
// it.
func (b *builder) visit(node *Node, at visitAt) (*Instance, error) {
	h, img, err := b.imageAt(at.codeBase, at.path)
	if err != nil {
		return nil, err
	}
	own := at.varExtent
	if len(h.slots) > 0 {
		own = h.slots[0].vars
	}
	if node.Variant.OwnVar != own {
		return nil, fail(at.path, "compiled own VAR size %d but the image header gives %d", node.Variant.OwnVar, own)
	}
	vars, err := decodeVars(&node.Variant, at.path)
	if err != nil {
		return nil, err
	}
	inst := &Instance{
		Path:        at.path,
		SlotPath:    at.slotPath,
		Depth:       len(at.slotPath),
		Declaration: at.decl,
		Source:      node.Source,
		Overrides:   node.Overrides,
		Image:       img,
		CodeBase:    at.codeBase,
		VarBase:     b.topVarBase + at.varOffset,
		VarOffset:   at.varOffset,
		VarBytes:    own,
		VarExtent:   at.varExtent,
		VarSymbols:  vars,
		variant:     &node.Variant,
	}
	b.instances = append(b.instances, inst)
	img.Users = append(img.Users, inst)

	declared := 0
	for _, c := range node.Children {
		declared += c.Elements
	}
	if declared != len(h.slots) {
		return nil, fail(at.path, "declares %d slots but its image header has %d", declared, len(h.slots))
	}
	for i, c := range node.Children {
		if c.Position != i {
			return nil, fail(at.path, "recorded declaration positions are not 0..%d (found %d at %d)", len(node.Children)-1, c.Position, i)
		}
	}
	slot := 0
	for _, child := range node.Children {
		sym, ok := objSymbol(&node.Variant, child.Position)
		if !ok {
			return nil, fail(at.path, "no OBJ symbol for declaration %d (%s)", child.Position, child.Source)
		}
		first := int(sym.Value & 0xFFFFFF)
		if first != slot {
			return nil, fail(at.path, "OBJ %s starts at slot %d but its declarations place it at slot %d", sym.Name, first, slot)
		}
		if child.Elements < 1 {
			return nil, fail(at.path, "OBJ %s has element count %d", sym.Name, child.Elements)
		}
		for element := range child.Elements {
			name := sym.Name
			if child.Array {
				name = fmt.Sprintf("%s[%d]", sym.Name, element)
			}
			path := at.path + "." + name
			if at.top {
				path = name
			}
			pair := h.slots[slot]
			next := at.varExtent
			if slot+1 < len(h.slots) {
				next = h.slots[slot+1].vars
			}
			extent := next - pair.vars
			if extent < 4 || extent%4 != 0 {
				return nil, fail(path, "VAR extent %d is not a positive multiple of 4", extent)
			}
			kid, err := b.visit(child, visitAt{
				path:      path,
				slotPath:  append(slices.Clone(at.slotPath), slot),
				codeBase:  at.codeBase + pair.code,
				varOffset: at.varOffset + pair.vars,
				varExtent: extent,
				decl: &Declaration{
					Name: sym.Name, Position: child.Position, FirstSlot: first,
					Elements: child.Elements, Array: child.Array, Element: element,
				},
			})
			if err != nil {
				return nil, err
			}
			inst.Children = append(inst.Children, kid)
			slot++
		}
	}
	return inst, nil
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

// number orders the images by address, numbers them from 1 and checks that
// they tile the image.
func (b *builder) number() ([]*Image, error) {
	ordered := make([]*Image, 0, len(b.images))
	for _, img := range b.images {
		ordered = append(ordered, img)
	}
	slices.SortFunc(ordered, func(x, y *Image) int { return x.Base - y.Base })
	next := 0
	for i, img := range ordered {
		img.Number = i + 1
		if img.Base != next {
			return nil, fail(fmt.Sprintf("image #%d", img.Number),
				"starts at %s but the previous image ends (padded) at %s", hex(img.Base), hex(next))
		}
		next = img.Base + alignLong(img.Size)
	}
	if next != len(b.in.Image) {
		return nil, fail("(top)", "images end at %s but the image is %d bytes", hex(next), len(b.in.Image))
	}
	return ordered, nil
}

// describe fills in what an image's users say about it: where they came from,
// what they call their slots and the names they gave its bytes.
func (b *builder) describe(img *Image) error {
	where := fmt.Sprintf("image #%d", img.Number)
	h := b.headers[img.Base]
	img.Sources = distinct(img.Users, func(u *Instance) string { return u.Source })
	for i, pair := range h.slots {
		names := distinct(img.Users, func(u *Instance) string {
			p := u.Children[i].Path
			return p[strings.LastIndex(p, ".")+1:]
		})
		target, ok := b.images[img.Base+pair.code]
		if !ok {
			return fail(where, "slot %d points at %s, where no image is recorded", i, hex(img.Base+pair.code))
		}
		img.Slots = append(img.Slots, Slot{Index: i, CodeOffset: pair.code, VarOffset: pair.vars, Image: target, Names: names})
	}
	var all Symbols
	byKey := make(map[string]int)
	for _, u := range img.Users {
		syms, err := decodeSymbols(u.variant, h, fmt.Sprintf("%s (%s)", where, u.Path))
		if err != nil {
			return err
		}
		key := syms.key()
		if i, ok := byKey[key]; ok {
			img.Variants[i].Users = append(img.Variants[i].Users, u)
			continue
		}
		byKey[key] = len(img.Variants)
		img.Variants = append(img.Variants, SymbolVariant{Symbols: syms, Users: []*Instance{u}})
	}
	for _, v := range img.Variants {
		all.Methods = append(all.Methods, v.Symbols.Methods...)
		all.Dat = append(all.Dat, v.Symbols.Dat...)
		all.Pasm = append(all.Pasm, v.Symbols.Pasm...)
		all.Inline = append(all.Inline, v.Symbols.Inline...)
	}
	img.Symbols = all.normalized()
	return nil
}

// distinct returns the distinct values key gives for users, in ordinal order.
func distinct(users []*Instance, key func(*Instance) string) []string {
	var out []string
	for _, u := range users {
		if k := key(u); !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// countDeclarations is the OBJ declarations the sources hold: the names
// declared in each distinct file, summed over the files.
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
