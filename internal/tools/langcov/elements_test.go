package langcov

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

// What the list does not have is reported, be it a name or a form, and an
// element of one chip is none of the other's.
func TestUnlisted(t *testing.T) {
	elements, err := Elements(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	all := make([]Item, len(elements))
	for i, k := range elements {
		all[i].Key = k
		if parsed, err := langform.Parse(k.String()); err != nil || parsed != k {
			t.Errorf("%v reads back as %v: %v", k, parsed, err)
		}
	}
	if got := Unlisted(all, elements); len(got) > 0 {
		t.Errorf("on the list and reported: %v", got)
	}
	key := func(chip langform.Chip, name, form string) langform.Key {
		return langform.Key{Chip: chip, Kind: langform.Instruction, Name: name, Form: form}
	}
	items := []Item{
		{Key: key(langform.P1, "HUBOP", "")},
		{Key: key(langform.P1, "GETCT", "")},
		{Key: key(langform.P2, "GETCT", "")},
		{Key: key(langform.P2, "ADD", "S register")},
		{Key: key(langform.P2, "ADD", "S nowhere")},
	}
	if got, want := Unlisted(items, elements), []langform.Key{items[1].Key, items[4].Key}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
