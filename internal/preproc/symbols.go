package preproc

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// defines are the symbols a compile's preprocessing has defined. A file and
// the files it #includes share one, since an include is text in its includer:
// a define made on either side is seen by the other from then on.
//
// Every symbol is known by its upper-case name and is present; some also stand
// for text, which replaces the name wherever it appears as a whole word.
type defines struct {
	present map[string]bool
	text    map[string]string
	// builtin holds the names of the predefined symbols, which neither #undef
	// nor #define changes.
	builtin map[string]bool
	// cmdLine holds the symbols defined with -D, and exported those another
	// file's #pragma exportdef defined, so that a conditional on one can say
	// where it came from.
	cmdLine, exported []string
}

func newDefines() *defines {
	return &defines{
		present: make(map[string]bool),
		text:    make(map[string]string),
		builtin: make(map[string]bool),
	}
}

// exists reports whether a symbol of this name is defined, whatever its case.
func (d *defines) exists(name string) bool {
	return d.present[jsstr.ToUpper(name)]
}

// define adds the symbol unless one of that name is defined already, which
// is left as it is. A symbol with substitute set also stands for value in the
// text.
func (d *defines) define(name, value string, substitute bool) {
	key := jsstr.ToUpper(name)
	if d.present[key] {
		return
	}
	d.present[key] = true
	if substitute {
		d.text[key] = value
	}
}

// remove deletes the symbol and reports whether there was one.
func (d *defines) remove(name string) bool {
	key := jsstr.ToUpper(name)
	found := d.present[key]
	delete(d.present, key)
	if _, ok := d.text[key]; ok {
		delete(d.text, key)
		found = true
	}
	return found
}

// redefinition is what defining a symbol from a #define line did.
type redefinition int

const (
	// defined is a symbol that was not defined before.
	defined redefinition = iota
	// unchanged is a symbol redefined with the value it has.
	unchanged
	// replaced is a symbol whose different value was replaced.
	replaced
	// keptBuiltin is a predefined symbol, which keeps its value.
	keptBuiltin
)

// set defines the symbol from a #define line, with the value that stands for
// it in the text. A symbol that exists is settled as a C compiler does:
//   - a predefined symbol keeps its value;
//   - a symbol given without a value, by -D or an export, takes the value
//     silently;
//   - a different value replaces the old one from here on, and the same
//     value changes nothing.
//
// The old value is returned when it was replaced.
func (d *defines) set(name, value string) (redefinition, string) {
	key := jsstr.ToUpper(name)
	if !d.present[key] {
		d.define(name, value, true)
		return defined, ""
	}
	if d.builtin[key] {
		return keptBuiltin, ""
	}
	old, hasText := d.text[key]
	if hasText && old == value {
		return unchanged, ""
	}
	d.present[key] = true
	d.text[key] = value
	if hasText {
		return replaced, old
	}
	return defined, ""
}

// fromCommandLine reports whether -D defined the symbol.
func (d *defines) fromCommandLine(name string) bool { return slices.Contains(d.cmdLine, name) }

// fromExport reports whether another file's #pragma exportdef defined it.
func (d *defines) fromExport(name string) bool { return slices.Contains(d.exported, name) }
