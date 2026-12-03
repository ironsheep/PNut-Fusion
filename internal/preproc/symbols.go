package preproc

import (
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// symbols are the symbols one document's preprocessing has defined. Every
// symbol is known by its upper-case name and is present; some also stand for
// text, which replaces the name wherever it appears in a line.
type symbols struct {
	present map[string]bool
	// text is in the order the symbols were defined, which decides which of
	// two names that begin at one place in a line is the one replaced.
	text []textSymbol
}

type textSymbol struct {
	name, value string
}

func newSymbols() *symbols {
	return &symbols{present: make(map[string]bool)}
}

// exists reports whether a symbol of this name is defined, whatever its case.
func (s *symbols) exists(name string) bool {
	return s.present[jsstr.ToUpper(name)]
}

// define adds the symbol unless one of that name is defined already, in
// which case the first definition stands and nothing is said. A symbol with
// substitute set also stands for value in the text.
func (s *symbols) define(name, value string, substitute bool) {
	key := jsstr.ToUpper(name)
	if s.present[key] {
		return
	}
	s.present[key] = true
	if substitute {
		s.text = append(s.text, textSymbol{key, value})
	}
}

// remove deletes the symbol and reports whether there was one. A symbol
// defined again afterwards is last in order.
func (s *symbols) remove(name string) bool {
	key := jsstr.ToUpper(name)
	found := s.present[key]
	delete(s.present, key)
	for i, t := range s.text {
		if t.name == key {
			s.text = append(s.text[:i], s.text[i+1:]...)
			found = true
			break
		}
	}
	return found
}

// substitute replaces the names of text symbols in line with their values.
// It is one pass from left to right: at each place the first symbol, in the
// order defined, whose name is found there is replaced, and the text put in
// is not searched again. There are no word boundaries and the match is
// case-sensitive against the upper-case names, so with ONE defined as 5,
// "NONE" becomes "N5" and "one" is left alone.
func (s *symbols) substitute(line string) string {
	if len(s.text) == 0 {
		return line
	}
	var out strings.Builder
	for i := 0; i < len(line); {
		replaced := false
		for _, t := range s.text {
			if strings.HasPrefix(line[i:], t.name) {
				out.WriteString(t.value)
				i += len(t.name)
				replaced = true
				break
			}
		}
		if !replaced {
			out.WriteByte(line[i])
			i++
		}
	}
	return out.String()
}
