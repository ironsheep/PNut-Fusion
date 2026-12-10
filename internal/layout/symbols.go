package layout

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// Rows are compared and de-duplicated by a key that spells all of a row's
// fields, field by field in a fixed order, so that two rows are one when every
// field is the same and a tie in offset and name is broken the same way
// wherever it comes up.

func (m MethodSymbol) key() string {
	return `{"name":` + strconv.Quote(m.Name) + `,"methodIndex":` + strconv.Itoa(m.Index) + `,"offset":` + strconv.Itoa(m.Offset) + `}`
}

func (d DatSymbol) key() string {
	return `{"name":` + strconv.Quote(d.Name) + `,"type":"` + d.Type + `","offset":` + strconv.Itoa(d.Offset) + `}`
}

// key spells a label as the row it is: a hub label has no cog field.
func (c CogLabel) key() string {
	if c.Hub {
		return `{"name":` + strconv.Quote(c.Name) + `,"offset":` + strconv.Itoa(c.Offset) + `}`
	}
	return `{"name":` + strconv.Quote(c.Name) + `,"cog":` + strconv.Itoa(c.Cog) + `,"offset":` + strconv.Itoa(c.Offset) + `}`
}

// Key spells all four lists of the symbols, which two symbol sets share only
// when every row of every list is the same.
func (s Symbols) Key() string {
	var b strings.Builder
	for _, list := range [][]string{keys(s.Methods, MethodSymbol.key), keys(s.Dat, DatSymbol.key), keys(s.Pasm, CogLabel.key), keys(s.Inline, CogLabel.key)} {
		b.WriteString("[" + strings.Join(list, ",") + "]")
	}
	return b.String()
}

func keys[T any](rows []T, key func(T) string) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = key(r)
	}
	return out
}

// Normalized returns the symbols with each list's repeated rows taken out and
// the list ordered by offset, then name, then key.
func (s Symbols) Normalized() Symbols {
	return Symbols{
		Methods: normalize(s.Methods, func(r MethodSymbol) (int, string, string) { return r.Offset, r.Name, r.key() }),
		Dat:     normalize(s.Dat, func(r DatSymbol) (int, string, string) { return r.Offset, r.Name, r.key() }),
		Pasm:    normalize(s.Pasm, func(r CogLabel) (int, string, string) { return r.Offset, r.Name, r.key() }),
		Inline:  normalize(s.Inline, func(r CogLabel) (int, string, string) { return r.Offset, r.Name, r.key() }),
	}
}

func normalize[T any](rows []T, fields func(T) (offset int, name, key string)) []T {
	type keyed struct {
		row       T
		offset    int
		name, key string
	}
	seen := make(map[string]bool, len(rows))
	var distinct []keyed
	for _, r := range rows {
		offset, name, key := fields(r)
		if !seen[key] {
			seen[key] = true
			distinct = append(distinct, keyed{row: r, offset: offset, name: name, key: key})
		}
	}
	slices.SortFunc(distinct, func(a, b keyed) int {
		return cmp.Or(cmp.Compare(a.offset, b.offset), strings.Compare(a.name, b.name), strings.Compare(a.key, b.key))
	})
	var out []T
	for _, k := range distinct {
		out = append(out, k.row)
	}
	return out
}
