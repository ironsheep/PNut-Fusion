package symbols

import "github.com/ironsheep/PNut-Fusion/internal/p2/spin2"

// Builtin is a name the language defines: its element type, its value, and
// the first language version that has it.
type Builtin struct {
	Type  spin2.ElementType
	Value uint32
	Since int
}

// nameRow is one row of the built-in name tables.
type nameRow struct {
	name  string
	typ   spin2.ElementType
	value uint32
}

// reportedAsVersion is the language version a source must declare to use a
// name that version 44 adds. The directive {Spin2_v44} itself is refused, so
// version 45 is the first that enables those names, and the message names it.
const (
	removedVersion    = 44
	reportedAsVersion = 45
)

// builtins holds every built-in name, by its upper-case spelling.
var builtins = func() map[string]Builtin {
	m := make(map[string]Builtin, len(baseNames)+64)
	add := func(rows []nameRow, since int) {
		for _, r := range rows {
			if _, dup := m[r.name]; dup {
				panic("symbols: built-in name " + r.name + " is defined twice")
			}
			m[r.name] = Builtin{Type: r.typ, Value: r.value, Since: since}
		}
	}
	add(baseNames, spin2.MinVersion)
	for _, v := range versionedNames {
		add(v.names, v.since)
	}
	return m
}()

// Lookup returns the built-in name as the given language version defines
// it. The name must already be upper-case; a name a later version adds is
// not found.
func Lookup(name string, version int) (Builtin, bool) {
	b, ok := builtins[name]
	if !ok || version < b.Since {
		return Builtin{}, false
	}
	return b, true
}

// RequiredVersion returns the language version a source must declare to
// use the built-in name, or 0 when every version has it or it is not a
// built-in name. A name that version 44 adds needs version 45.
func RequiredVersion(name string) int {
	b, ok := builtins[name]
	if !ok || b.Since <= spin2.MinVersion {
		return 0
	}
	if b.Since == removedVersion {
		return reportedAsVersion
	}
	return b.Since
}
