package layout

import (
	"strings"
	"testing"
)

// A row is one row whatever list it came from, and the same row twice is kept
// once.
func TestSymbolsAreDistinctAndOrdered(t *testing.T) {
	s := Symbols{
		Dat: []DatSymbol{
			{Name: "B", Type: "BYTE", Offset: 8}, {Name: "A", Type: "LONG", Offset: 8}, {Name: "A", Type: "LONG", Offset: 8},
			{Name: "A", Type: "BYTE", Offset: 8}, {Name: "C", Type: "BYTE", Offset: 2},
		},
		Inline: []CogLabel{{Name: "L", Hub: true, Offset: 4}, {Name: "L", Cog: 0, Offset: 4}},
	}.Normalized()
	var names []string
	for _, d := range s.Dat {
		names = append(names, d.Name+d.Type)
	}
	if got := strings.Join(names, ","); got != "CBYTE,ABYTE,ALONG,BBYTE" {
		t.Errorf("DAT order %s", got)
	}
	// A row with a cog sorts before a hub row of the same name and offset.
	if len(s.Inline) != 2 || s.Inline[0].Hub || !s.Inline[1].Hub {
		t.Errorf("inline rows %+v", s.Inline)
	}
}

// Instances compiled to the same symbols share a variant, and the image's
// symbols are every variant's rows once.
func TestVariantsJoinBySymbols(t *testing.T) {
	a, b, c := &Instance{Path: "A"}, &Instance{Path: "B"}, &Instance{Path: "C"}
	same := Symbols{Dat: []DatSymbol{{Name: "X", Type: "LONG", Offset: 4}}}
	other := Symbols{Dat: []DatSymbol{{Name: "Y", Type: "LONG", Offset: 4}}}
	img := &Image{}
	img.AddVariant(a, same)
	img.AddVariant(b, other)
	img.AddVariant(c, same)
	if len(img.Variants) != 2 || len(img.Variants[0].Users) != 2 || img.Variants[0].Users[1] != c {
		t.Fatalf("variants %+v", img.Variants)
	}
	img.MergeVariants()
	if len(img.Symbols.Dat) != 2 || img.Symbols.Dat[0].Name != "X" || img.Symbols.Dat[1].Name != "Y" {
		t.Errorf("symbols %+v", img.Symbols.Dat)
	}
}

// Images are numbered by address, and must tile the image they lie in.
func TestNumberChecksTheTiling(t *testing.T) {
	// tile lays images of the sizes end to end, each padded to a long, and
	// numbers them in the reverse of their order.
	tile := func(total int, sizes ...int) error {
		var images []*Image
		base := 0
		for _, size := range sizes {
			images = append([]*Image{{Base: base, Size: size}}, images...)
			base += alignLong(size)
		}
		return Number(images, total)
	}
	if err := tile(12, 5, 3); err != nil {
		t.Errorf("a tiled image: %v", err)
	}
	if err := tile(16, 5, 3); err == nil || !strings.Contains(err.Error(), "images end at $0000C but the image is 16 bytes") {
		t.Errorf("an image longer than its images: %v", err)
	}
	images := []*Image{{Base: 8, Size: 4}, {Base: 0, Size: 4}}
	if err := Number(images, 12); err == nil || !strings.Contains(err.Error(), "image #2: starts at $00008 but the previous image ends (padded) at $00004") {
		t.Errorf("a gap: %v", err)
	}
	if images[0].Number != 1 || images[0].Base != 0 {
		t.Errorf("images not ordered by address: %+v %+v", images[0], images[1])
	}
}
