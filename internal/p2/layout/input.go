// Package layout reads the memory layout of a compiled P2 program from its
// final image: which objects the image holds, where each lies, which instances
// of the program run which object, and where every instance keeps its
// variables.
//
// The compiler records, as it compiles each object, what the image does not
// hold: the names of the object's symbols, the sizes of its variables and the
// constants its parent overrode. Build joins that record to the image. The
// facts about addresses all come from the image's own tables, read as the
// Spin2 interpreter reads them when it calls an object: a child's code starts
// at its parent's code plus the slot's code offset, and its variables at its
// parent's variables plus the slot's variable offset, at every depth.
//
// What Build makes is the target-neutral layout of package internal/layout.
package layout

import shared "github.com/ironsheep/PNut-Fusion/internal/layout"

// Kind is the kind of a recorded symbol.
type Kind uint8

// The kinds of symbol the layout reads; the compiler records no others.
const (
	// KindMethod is a PUB or PRI method. Its value holds the method's place in
	// the object's table of longs.
	KindMethod Kind = iota + 1
	// KindDat is a DAT label. Its type is BYTE, WORD, LONG or STRUCT, and its
	// value packs the label's address.
	KindDat
	// KindVar is a VAR variable. Its type is BYTE, WORD, LONG or STRUCT, or one
	// of those with a ^ before it for a pointer; its value holds the variable's
	// offset.
	KindVar
	// KindObj is an OBJ declaration. Its value holds the declaration's number
	// in the top byte and the number of its first slot below.
	KindObj
)

// Symbol is a user symbol of one compile of one object, as the compiler
// entered it.
type Symbol struct {
	Name string
	Kind Kind
	// Type is the data type of a Dat or Var symbol, and empty for the others.
	Type  string
	Value uint32
	// Inline is set for a label of an inline PASM block.
	Inline bool
}

// Override is a constant an OBJ line sets in the object it declares.
type Override = shared.Override

// Variant is what one compile of one object produced. It belongs to the
// declaration that caused the compile: two declarations of one file with
// different overrides are two variants, each with its own offsets.
type Variant struct {
	// Symbols are the object's user symbols, in the order they were entered.
	Symbols []Symbol
	// VarSizes holds the bytes each VAR variable takes: its size times its
	// count.
	VarSizes map[string]int
	// OwnVar is the size of the object's own variable block, padded to a long.
	OwnVar int
}

// Node is one compiled object of the tree, with the declaration that made it.
type Node struct {
	// Source is the name of the object's file.
	Source string
	// Overrides are the constants its declaration set, in the order written.
	Overrides []Override
	// Position is the declaration's place among its parent's OBJ declarations.
	Position int
	// Elements is the number of instances the declaration makes: 1, or the
	// count of an array.
	Elements int
	// Array is set when the declaration wrote brackets, even around 1.
	Array   bool
	Variant Variant
	// Children are the objects the node declares, in declaration order.
	Children []*Node
}

// Input is everything Build needs of a compile.
type Input struct {
	// Pasm is set for a program of PASM alone, which has no object tables.
	Pasm bool
	// Image is the top object's bytes: for a Spin program its code, from the
	// start of its tables, and for a PASM program all of it.
	Image []byte
	// VarBytes is the variable space of the whole program: every instance's
	// block. It is 0 for PASM.
	VarBytes int
	// HubBase is where the image starts in the program as downloaded.
	HubBase int
	// Top is the top object and, below it, the tree of objects it declares.
	Top *Node
}
