// Package layout is the memory layout of a compiled program, for either
// Propeller: which objects the image holds, where each lies, which instances of
// the program run which object, and where every instance keeps its variables.
//
// A target reads its layout from its own final image and from what its compiler
// recorded and the image does not hold, such as the names of symbols
// (internal/p2/layout, internal/p1/program), and gives the result to the memory
// map writer (internal/mapfile), which is the same for both.
package layout

import (
	"fmt"
	"slices"
)

// Layout is the memory layout of a compiled program.
type Layout struct {
	// Pasm is set for a program of PASM alone: one image, no instances.
	Pasm bool
	// Overrides is set when an OBJ declaration can set constants in the object
	// it declares, which the map's tree then shows.
	Overrides bool
	// ReservedVar is set when the first long of each VAR block is reserved for
	// the runtime, so that the block's own symbols start after it.
	ReservedVar bool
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
	// Stack is the room the runtime leaves for its stack, for a target whose
	// image places it, and nil for one that does not.
	Stack *Stack
	// Images are the distinct objects of the image, by ascending address.
	Images []*Image
	// Instances are the top object and everything below it, in tree order:
	// depth first, children in slot order. It is empty for PASM.
	Instances []*Instance
	// Declarations is the count of OBJ declarations the sources hold: the names
	// declared in each distinct file, summed over the files.
	Declarations int
}

// Stack is the room reserved for the runtime's stack.
type Stack struct {
	// Base is where the stack starts, from the start of the image.
	Base int
	// Bytes is the room reserved for it. It is 0 or less when the program asks
	// for none.
	Bytes int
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

	// variantAt is the place in Variants of the variant with each key.
	variantAt map[string]int
}

// AddVariant records that the instance u was compiled to have the symbols
// syms: u joins the variant of the same symbols, or starts a new one.
func (img *Image) AddVariant(u *Instance, syms Symbols) {
	key := syms.Key()
	if i, ok := img.variantAt[key]; ok {
		img.Variants[i].Users = append(img.Variants[i].Users, u)
		return
	}
	if img.variantAt == nil {
		img.variantAt = make(map[string]int)
	}
	img.variantAt[key] = len(img.Variants)
	img.Variants = append(img.Variants, SymbolVariant{Symbols: syms, Users: []*Instance{u}})
}

// MergeVariants sets Symbols to the rows of every variant, each distinct row
// once and in order.
func (img *Image) MergeVariants() {
	var all Symbols
	for _, v := range img.Variants {
		all.Methods = append(all.Methods, v.Symbols.Methods...)
		all.Dat = append(all.Dat, v.Symbols.Dat...)
		all.Pasm = append(all.Pasm, v.Symbols.Pasm...)
		all.Inline = append(all.Inline, v.Symbols.Inline...)
	}
	img.Symbols = all.Normalized()
}

// Method is an entry of an object's table of methods.
type Method struct {
	// Index is the entry's number in the table, which counts from 0 for a P2
	// object and from 1 for a P1 object, whose first long is not an entry.
	Index int
	// Offset is the entry point, from the image's base.
	Offset int
	// Params and Results are what the entry holds of the method's parameters and
	// results, which for a target whose table holds neither are 0.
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
	// Cog is the cog address the label was assembled at. A label that runs from
	// the hub has none: Hub is set.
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

// Override is a constant an OBJ line sets in the object it declares.
type Override struct {
	Name string
	// Bits is the constant as stored. A float is its single-precision bits.
	Bits  uint32
	Float bool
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

// Fail returns the Error of a record at where that does not agree with the
// image.
func Fail(where, what string, args ...any) *Error {
	return &Error{Where: where, What: fmt.Sprintf(what, args...)}
}

// Hex writes an address as the errors of a layout do,// and the map does: five digits at least, and a negative value as the 32 bits
// it is in the image.
func Hex(v int) string { return fmt.Sprintf("$%05X", uint32(v)) }

// alignLong is n rounded up to a long.
func alignLong(n int) int { return (n + 3) &^ 3 }

// Number orders images by address, numbers them from 1 and checks that they
// tile an image of total bytes: each starts where the previous one, padded to
// a long, ends, and the last ends at total.
func Number(images []*Image, total int) error {
	slices.SortFunc(images, func(x, y *Image) int { return x.Base - y.Base })
	next := 0
	for i, img := range images {
		img.Number = i + 1
		if img.Base != next {
			return Fail(fmt.Sprintf("image #%d", img.Number),
				"starts at %s but the previous image ends (padded) at %s", Hex(img.Base), Hex(next))
		}
		next = img.Base + alignLong(img.Size)
	}
	if next != total {
		return Fail("(top)", "images end at %s but the image is %d bytes", Hex(next), total)
	}
	return nil
}

// Distinct returns the distinct values key gives for users, in ordinal order.
func Distinct(users []*Instance, key func(*Instance) string) []string {
	var out []string
	for _, u := range users {
		if k := key(u); !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}
