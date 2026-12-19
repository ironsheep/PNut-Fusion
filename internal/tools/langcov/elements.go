package langcov

import (
	"fmt"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	p1symbols "github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	p2symbols "github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// Elements are the names and forms of both languages, the list a record is held
// to. The errors among them are read from the source of the repository at root.
func Elements(root string) ([]langform.Key, error) {
	keys := slices.Concat(p1symbols.LanguageNames(), p1symbols.LanguageForms(),
		p2symbols.LanguageNames(), p2symbols.LanguageForms(), p2symbols.LanguageVersions())
	for _, chip := range []langform.Chip{langform.P1, langform.P2} {
		texts, err := ReadErrorTexts(root, chip)
		if err != nil {
			return nil, fmt.Errorf("the errors of the compiler: %w", err)
		}
		keys = append(keys, texts.Keys()...)
	}
	return keys, nil
}

// SameCode are the other names that give the same code as the name k, in order.
// Only conditions have any: IF_C, IF_B and IF_LT are one condition of P2.
func SameCode(k langform.Key) []langform.Key {
	if k.Kind != langform.Condition || k.Form != "" {
		return nil
	}
	names := p2symbols.SameCondition
	if k.Chip == langform.P1 {
		names = p1symbols.SameCondition
	}
	var same []langform.Key
	for _, name := range names(k.Name) {
		k.Name = name
		same = append(same, k)
	}
	return same
}

// Unlisted are the keys of items that elements does not have, each once, in
// order. A record has none, unless the compiler or the list is wrong, or the
// record is of another tree.
func Unlisted(items []Item, elements []langform.Key) []langform.Key {
	keys := make([]langform.Key, len(items))
	for i, it := range items {
		keys[i] = it.Key
	}
	return langform.Except(keys, elements)
}
