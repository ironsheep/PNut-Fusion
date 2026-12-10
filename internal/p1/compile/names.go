package compile

import "github.com/ironsheep/PNut-Fusion/internal/p1/symbols"

// Names are what an object's source calls the places of its bytes, which the
// image does not hold: the object's children, its DAT labels and its
// variables. A memory map names its addresses by them.
type Names struct {
	// Objects are the OBJ declarations the object keeps, in the order of their
	// lines. A declaration whose child is taken as its interface only has no
	// instance and is not among them.
	Objects []ObjDecl
	// Labels are the object's DAT labels, in the order the text defines them,
	// the local labels among them.
	Labels []DatLabel
	// Vars are the object's variables, in the order the text declares them.
	Vars []VarDecl
}

// ObjDecl is an OBJ declaration: a name for one child, or for an array of
// instances of it.
type ObjDecl struct {
	// Name is the declared name, in upper case.
	Name string
	// File is the child's place among the object's ObjFiles.
	File int
	// First is the declaration's first entry in the object table, and Count the
	// entries it takes, one for each instance.
	First, Count int
	// Array is set when the declaration wrote brackets, even around 1.
	Array bool
}

// DatLabel is a label of a DAT line.
type DatLabel struct {
	// Name is the name in upper case. A local label's has bytes below a space
	// after it, which count its place in the text.
	Name string
	// Type is the type the label takes from its line: symbols.DatByte,
	// symbols.DatWord, symbols.DatLong or, for a line of RES, symbols.DatLongRes.
	Type symbols.Type
	// Offset is where the label is in the object's image.
	Offset int
	// Cog is the long address the label has in a cog, when the DAT is assembled
	// for one.
	Cog int
	// Org is set when an ORG or ORGX line stood before the label: the DAT is
	// then assembled for a cog, and Cog is the label's address in it, in the
	// ORGX case with no meaning, since the code runs from the hub.
	Org, Orgx bool
}

// VarDecl is a variable of the object.
type VarDecl struct {
	// Name is the name in upper case.
	Name string
	// Size is the size of one element: symbols.SizeByte, symbols.SizeWord or
	// symbols.SizeLong, which are the power of two the element's bytes make.
	Size int32
	// Count is the number of elements.
	Count int32
	// Offset is where the variable is in the object's variables, which hold the
	// longs first, then the words, then the bytes.
	Offset int
}

// Bytes is the room the variable takes.
func (v VarDecl) Bytes() int { return int(v.Count << v.Size) }
