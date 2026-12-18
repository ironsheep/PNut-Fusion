package errtext

import "testing"

// A limit, and the error of a table that is full, are not the error of one
// definition: the compile does not go on past them item by item.
func TestPerItem(t *testing.T) {
	for _, msg := range []Error{PubConListOverflow, TooManyObjects, TooManySubroutines, SymbolTableFull, TooMuchVariableSpace, ObjectTooBig, ListTooLarge} {
		if PerItem(msg) {
			t.Errorf("%q is an error of one item", msg)
		}
	}
	for _, msg := range []Error{ExpectedCommaOrEnd, UndefinedSymbol, TooManyLocals, TooManyParameters, ExpectedUniqueObjectName} {
		if !PerItem(msg) {
			t.Errorf("%q is not an error of one item", msg)
		}
	}
}
