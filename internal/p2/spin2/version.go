// Package spin2 holds facts about the Spin2 language that more than one
// compiler stage needs: the command line reports them, and the
// preprocessor and the symbol tables act on them.
package spin2

// MinVersion and MaxVersion are the lowest and highest Spin2 language
// versions a source can select with a {Spin2_vNN} directive. A source
// that selects none is compiled as MinVersion.
const (
	MinVersion = 41
	MaxVersion = 55
)
