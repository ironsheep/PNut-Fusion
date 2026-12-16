package dce

import (
	"cmp"
	"strconv"
	"strings"
)

// Key is an object's compile key, in the form the back end that compiled
// the object gives it. Objects with one key compile to the same bytes, so the
// analysis takes them as one object. The package reads nothing into a key but
// equality and order.
type Key string

// Kind is the kind of a node.
type Kind uint8

// The kinds of node.
const (
	// Method is a PUB or PRI method, named by its name.
	Method Kind = iota + 1
	// Instance is an OBJ declaration, one object or an array of them, named
	// by its symbol. It is a node of the object that declares it.
	Instance
	// VarStatement is a VAR statement, by its ordinal among the object's VAR
	// statements.
	VarStatement
	// Variable is a variable of a VAR statement, named by its name.
	Variable
	// DatRegion is a DAT region, by its ordinal among the object's regions.
	DatRegion
)

var kindNames = [...]string{
	Method:       "method",
	Instance:     "object",
	VarStatement: "VAR statement",
	Variable:     "variable",
	DatRegion:    "DAT region",
}

func (k Kind) String() string {
	if int(k) < len(kindNames) && kindNames[k] != "" {
		return kindNames[k]
	}
	return "kind " + strconv.Itoa(int(k))
}

// named reports whether a node of kind k is named by Name, not by Ordinal.
func (k Kind) named() bool { return k == Method || k == Instance || k == Variable }

// Node is one unit the analysis keeps or removes: its object's key and a
// name that is the same on every compile of the object.
type Node struct {
	Key  Key
	Kind Kind
	// Name names a method, an instance or a variable, in the one case the
	// back end gives every use of the name.
	Name string
	// Ordinal numbers a VAR statement among its object's VAR statements, or a
	// DAT region among its object's regions, from 0 in source order.
	Ordinal int
}

// MethodNode is the method name of the object key.
func MethodNode(key Key, name string) Node { return Node{Key: key, Kind: Method, Name: name} }

// InstanceNode is the OBJ declaration name of the object key.
func InstanceNode(key Key, name string) Node { return Node{Key: key, Kind: Instance, Name: name} }

// VarStatementNode is VAR statement ordinal of the object key.
func VarStatementNode(key Key, ordinal int) Node {
	return Node{Key: key, Kind: VarStatement, Ordinal: ordinal}
}

// VariableNode is the variable name of the object key.
func VariableNode(key Key, name string) Node { return Node{Key: key, Kind: Variable, Name: name} }

// DatRegionNode is DAT region ordinal of the object key.
func DatRegionNode(key Key, ordinal int) Node {
	return Node{Key: key, Kind: DatRegion, Ordinal: ordinal}
}

func (n Node) String() string {
	if n.Kind.named() {
		return string(n.Key) + ": " + n.Kind.String() + " " + n.Name
	}
	return string(n.Key) + ": " + n.Kind.String() + " " + strconv.Itoa(n.Ordinal)
}

// Compare orders nodes by key, kind, ordinal and name.
func Compare(a, b Node) int {
	return cmp.Or(
		strings.Compare(string(a.Key), string(b.Key)),
		cmp.Compare(a.Kind, b.Kind),
		cmp.Compare(a.Ordinal, b.Ordinal),
		strings.Compare(a.Name, b.Name),
	)
}

// Pos is a place in the source: a file, as the back end names it in its
// messages, and a line from 1.
type Pos struct {
	File string
	Line int
}

// IsValid reports whether p names a file and a line.
func (p Pos) IsValid() bool { return p.File != "" && p.Line > 0 }

func (p Pos) String() string { return p.File + ":" + strconv.Itoa(p.Line) }

// Span is the lines a declared item takes in a file, Line to End.
type Span struct {
	File      string
	Line, End int
}

// Pos is the first line of s.
func (s Span) Pos() Pos { return Pos{File: s.File, Line: s.Line} }
