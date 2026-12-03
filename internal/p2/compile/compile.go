package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// Compile compiles the top object, whose tokens are toks. A compile error
// is returned as an *Error; a compile that reaches a part of the language
// not yet compiled ends with ErrUnbuilt.
func (s *Session) Compile(toks []token.Token) error {
	o, err := newObject(s, toks)
	if err != nil {
		return err
	}
	if err := o.compileCon(); err != nil {
		return err
	}
	return ErrUnbuilt
}

// compileCon runs the CON passes. The child objects and the clock setting,
// which come between the second and third passes, are not compiled yet,
// so the passes run one after another.
func (o *object) compileCon() error {
	if err := o.conFirst(); err != nil {
		return o.cur.at(err)
	}
	if err := o.conSecond(); err != nil {
		return o.cur.at(err)
	}
	return nil
}

// listingSymbols returns the object's own symbols and its children's, as
// the listing shows them: in the order they were defined.
func (o *object) listingSymbols() []listing.Symbol {
	var out []listing.Symbol
	for sym := range o.main.All() {
		out = append(out, listing.Symbol{
			Type:     sym.Value.Type,
			Value:    sym.Value.Value,
			Name:     sym.Name,
			Instance: sym.Object + 1,
		})
	}
	return out
}
