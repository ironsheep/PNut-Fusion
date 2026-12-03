// Package spin2 holds facts about the Spin2 language that more than one
// compiler stage needs: the range of language versions, and PNut's numbering
// of element types, operations, blocks, interpreter bytecodes and the small
// value groups of the assembler and DEBUG. The numbers are PNut's own,
// because they reach the object code or the compiler does arithmetic on
// them.
package spin2

// MinVersion and MaxVersion are the lowest and highest Spin2 language
// versions a source can select with a {Spin2_vNN} directive. A source
// that selects none is compiled as MinVersion.
const (
	MinVersion = 41
	MaxVersion = 55
)
