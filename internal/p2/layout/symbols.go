package layout

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// A DAT label's long packs its address as the assembler entered it. A hub
// label has $FFF in bits 31 to 20 and the label's offset in the object in bits
// 19 to 0. A cog label has the cog's long address in bits 31 to 20, at most
// $400, and the offset in the object in bits 19 to 0. A DAT STRUCT has its
// structure's id in the top bits and is hub data only. The offset has all of
// its 20 bits: an object is below $100000 bytes.
const (
	offsetMask = 0xFFFFF
	hubLabel   = 0xFFF
)

// decodeSymbols reads the names of an image's methods and labels from the
// symbols one compile of its object recorded, against the tables of the image.
func decodeSymbols(v *Variant, h *header, where string) (Symbols, error) {
	var s Symbols
	for _, sym := range v.Symbols {
		switch sym.Kind {
		case KindMethod:
			index := int(sym.Value&0xFFFF) - 2*len(h.slots)
			if index < 0 || index >= len(h.methods) {
				return Symbols{}, fail(where, "method %s indexes header long %d, outside the method table", sym.Name, sym.Value&0xFFFF)
			}
			s.Methods = append(s.Methods, MethodSymbol{Name: sym.Name, Index: index, Offset: h.methods[index].Offset})
		case KindDat:
			offset := int(sym.Value & offsetMask)
			switch {
			case sym.Value>>20 == hubLabel || sym.Type == "STRUCT":
				if sym.Inline {
					s.Inline = append(s.Inline, CogLabel{Name: sym.Name, Hub: true, Offset: offset})
				} else {
					s.Dat = append(s.Dat, DatSymbol{Name: sym.Name, Type: sym.Type, Offset: offset})
				}
			case sym.Inline:
				s.Inline = append(s.Inline, CogLabel{Name: sym.Name, Cog: int(sym.Value >> 20), Offset: offset})
			default:
				s.Pasm = append(s.Pasm, CogLabel{Name: sym.Name, Cog: int(sym.Value >> 20), Offset: offset})
			}
		}
	}
	return s.normalized(), nil
}

// decodeVars reads an instance's variables from the symbols its compile
// recorded, ordered by offset and then name.
func decodeVars(v *Variant, where string) ([]VarSymbol, error) {
	var rows []VarSymbol
	for _, sym := range v.Symbols {
		if sym.Kind != KindVar {
			continue
		}
		size, ok := v.VarSizes[sym.Name]
		if !ok {
			return nil, fail(where, "VAR %s has no recorded size", sym.Name)
		}
		rows = append(rows, VarSymbol{Name: sym.Name, Type: sym.Type, Offset: int(sym.Value & offsetMask), Size: size})
	}
	slices.SortStableFunc(rows, func(a, b VarSymbol) int {
		return cmp.Or(cmp.Compare(a.Offset, b.Offset), strings.Compare(a.Name, b.Name))
	})
	return rows, nil
}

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

// key spells all four lists of the symbols, which two symbol sets share only
// when every row of every list is the same.
func (s Symbols) key() string {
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

// normalized returns the symbols with each list's repeated rows taken out and
// the list ordered by offset, then name, then key.
func (s Symbols) normalized() Symbols {
	return Symbols{
		Methods: normalize(s.Methods, func(r MethodSymbol) (int, string, string) { return r.Offset, r.Name, r.key() }),
		Dat:     normalize(s.Dat, func(r DatSymbol) (int, string, string) { return r.Offset, r.Name, r.key() }),
		Pasm:    normalize(s.Pasm, func(r CogLabel) (int, string, string) { return r.Offset, r.Name, r.key() }),
		Inline:  normalize(s.Inline, func(r CogLabel) (int, string, string) { return r.Offset, r.Name, r.key() }),
	}
}

func normalize[T any](rows []T, fields func(T) (offset int, name, key string)) []T {
	seen := make(map[string]bool, len(rows))
	var out []T
	for _, r := range rows {
		if _, _, k := fields(r); !seen[k] {
			seen[k] = true
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b T) int {
		ao, an, ak := fields(a)
		bo, bn, bk := fields(b)
		return cmp.Or(cmp.Compare(ao, bo), strings.Compare(an, bn), strings.Compare(ak, bk))
	})
	return out
}
