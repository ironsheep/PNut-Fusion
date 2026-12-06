package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// The memory map names what the image does not hold: its symbols, the sizes of
// its variables and the constants each OBJ line overrides. The compile keeps
// that for every object it compiles, each as its own variant, and a parent
// joins its children's records to its own. Result.Record is the top object's.

// variant is what the object's compile produced that the map names.
func (o *object) variant() layout.Variant {
	v := layout.Variant{VarSizes: o.varSizes, OwnVar: o.ownVar}
	for sym := range o.main.All() {
		if sym.Object != symbols.Own {
			continue
		}
		if r, ok := recordedSymbol(sym.Name, sym.Value, false); ok {
			v.Symbols = append(v.Symbols, r)
		}
	}
	// The labels of inline blocks are in the listing's names, which keep every
	// one entered.
	for _, l := range o.listingLocal {
		if r, ok := recordedSymbol(l.sym.Name, symbol{Type: l.sym.Type, Value: l.sym.Value}, true); ok && r.Kind == layout.KindDat {
			v.Symbols = append(v.Symbols, r)
		}
	}
	return v
}

// recordedSymbol is the map's record of a symbol, if the map names symbols of
// its type.
func recordedSymbol(name string, s symbol, inline bool) (layout.Symbol, bool) {
	r := layout.Symbol{Name: name, Value: s.Value, Inline: inline}
	switch s.Type {
	case spin2.TypeMethod:
		r.Kind = layout.KindMethod
	case spin2.TypeObj:
		r.Kind = layout.KindObj
	case spin2.TypeDatByte, spin2.TypeDatWord, spin2.TypeDatLong, spin2.TypeDatLongRes, spin2.TypeDatStruct:
		r.Kind = layout.KindDat
		r.Type = datTypeNames[s.Type]
	case spin2.TypeVarByte, spin2.TypeVarWord, spin2.TypeVarLong, spin2.TypeVarStruct,
		spin2.TypeVarBytePtr, spin2.TypeVarWordPtr, spin2.TypeVarLongPtr, spin2.TypeVarStructPtr:
		r.Kind = layout.KindVar
		r.Type = varTypeNames[s.Type]
	default:
		return layout.Symbol{}, false
	}
	return r, true
}

var datTypeNames = map[spin2.ElementType]string{
	spin2.TypeDatByte:    "BYTE",
	spin2.TypeDatWord:    "WORD",
	spin2.TypeDatLong:    "LONG",
	spin2.TypeDatLongRes: "LONG",
	spin2.TypeDatStruct:  "STRUCT",
}

var varTypeNames = map[spin2.ElementType]string{
	spin2.TypeVarByte:      "BYTE",
	spin2.TypeVarWord:      "WORD",
	spin2.TypeVarLong:      "LONG",
	spin2.TypeVarStruct:    "STRUCT",
	spin2.TypeVarBytePtr:   "^BYTE",
	spin2.TypeVarWordPtr:   "^WORD",
	spin2.TypeVarLongPtr:   "^LONG",
	spin2.TypeVarStructPtr: "^STRUCT",
}

// node is the record of a compiled child as its parent's declaration d made
// it: position is the declaration's place among the parent's.
func (d objDecl) node(position int, c *built) *layout.Node {
	n := &layout.Node{
		Source:   c.o.name,
		Position: position,
		Elements: d.count,
		Array:    d.array,
		Variant:  c.variant,
		Children: c.kids,
	}
	if d.overrides != nil {
		for sym := range d.overrides.All() {
			n.Overrides = append(n.Overrides, layout.Override{
				Name:  sym.Name,
				Bits:  sym.Value.Value,
				Float: sym.Value.Type == spin2.TypeConFloat,
			})
		}
	}
	return n
}
