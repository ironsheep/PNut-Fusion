package layout

import (
	"cmp"
	"slices"
	"strings"

	shared "github.com/ironsheep/PNut-Fusion/internal/layout"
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
func decodeSymbols(v *Variant, t *shared.Tables, where string) (shared.Symbols, error) {
	var s shared.Symbols
	methods := t.Image.Methods
	for _, sym := range v.Symbols {
		switch sym.Kind {
		case KindMethod:
			index := int(sym.Value&0xFFFF) - 2*len(t.Slots)
			if index < 0 || index >= len(methods) {
				return shared.Symbols{}, shared.Fail(where, "method %s indexes header long %d, outside the method table", sym.Name, sym.Value&0xFFFF)
			}
			s.Methods = append(s.Methods, shared.MethodSymbol{Name: sym.Name, Index: index, Offset: methods[index].Offset})
		case KindDat:
			offset := int(sym.Value & offsetMask)
			switch {
			case sym.Value>>20 == hubLabel || sym.Type == "STRUCT":
				if sym.Inline {
					s.Inline = append(s.Inline, shared.CogLabel{Name: sym.Name, Hub: true, Offset: offset})
				} else {
					s.Dat = append(s.Dat, shared.DatSymbol{Name: sym.Name, Type: sym.Type, Offset: offset})
				}
			case sym.Inline:
				s.Inline = append(s.Inline, shared.CogLabel{Name: sym.Name, Cog: int(sym.Value >> 20), Offset: offset})
			default:
				s.Pasm = append(s.Pasm, shared.CogLabel{Name: sym.Name, Cog: int(sym.Value >> 20), Offset: offset})
			}
		}
	}
	return s.Normalized(), nil
}

// decodeVars reads an instance's variables from the symbols its compile
// recorded, ordered by offset and then name.
func decodeVars(v *Variant, where string) ([]shared.VarSymbol, error) {
	var rows []shared.VarSymbol
	for _, sym := range v.Symbols {
		if sym.Kind != KindVar {
			continue
		}
		size, ok := v.VarSizes[sym.Name]
		if !ok {
			return nil, shared.Fail(where, "VAR %s has no recorded size", sym.Name)
		}
		rows = append(rows, shared.VarSymbol{Name: sym.Name, Type: sym.Type, Offset: int(sym.Value & offsetMask), Size: size})
	}
	slices.SortStableFunc(rows, func(a, b shared.VarSymbol) int {
		return cmp.Or(cmp.Compare(a.Offset, b.Offset), strings.Compare(a.Name, b.Name))
	})
	return rows, nil
}
