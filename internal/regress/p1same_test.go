package regress

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/listing"
)

// openSpinListingText is the part of the stdout of OpenSpin's -v that holds
// the listing: symbols (a float constant, an object symbol named with the
// byte of its file, a method, and two DAT local labels named with the bytes of
// their scopes, the second's a line feed), the distiller's count, the object's size, the
// clock and the dump.
const openSpinListingText = "Program size is 76 bytes\n" +
	"TYPE: 43   VALUE: 0000002A (00000000)   NAME: K\n" +
	"TYPE: 44   VALUE: 3FC00000 (00000000)   NAME: F\n" +
	"TYPE: 50   VALUE: 00000101 (00000000)   NAME: GO\x01\n" +
	"TYPE: 53   VALUE: 00000201 (00000004)   NAME: MAIN\n" +
	"TYPE: 4A   VALUE: 00000008 (00000000)   NAME: LOOP\x02\x03\x01\x01\n" +
	"TYPE: 4A   VALUE: 0000000C (00000004)   NAME: LOOP\n\x01\x01\x01\n" +
	"\nDistilled longs: 2\n\nOBJ bytes: 20\n\n_CLKMODE: 6F\n_CLKFREQ: 04C4B400\n\n" +
	"0000- 08 00 3C 00 28 00 03 01 18 00 04 00 25 00 00 00   ..<.(.......%...\n" +
	"0010- 28 00 04 00                                        (...\n" +
	"Top object doc line\n"

// unifiedListingFor is the unified listing that tells all that
// openSpinListingText tells.
func unifiedListingFor() listing.Listing {
	return listing.Listing{
		Symbols: []listing.Symbol{
			{Type: "CON_INT", Value: 0x2A, Name: "K"},
			{Type: "CON_FLOAT", Value: 0x3FC00000, Name: "F"},
			{Type: "OBJ_PUB", Value: 0x101, Name: "GO,01"},
			{Type: "METHOD", Value: 0x201, Name: "MAIN"},
			{Type: "DAT_LONG", Value: 0x8, Name: "LOOP'0065"},
			{Type: "DAT_LONG", Value: 0xC, Name: "LOOP'0009"},
		},
		Heading: "Spin1",
		Settings: []listing.Setting{
			{Label: "CLKMODE", Value: listing.Hex(0x6F)},
			{Label: "CLKFREQ", Value: listing.Decimal(80_000_000)},
		},
		Image:        []byte{0x08, 0x00, 0x3C, 0x00, 0x28, 0x00, 0x03, 0x01, 0x18, 0x00, 0x04, 0x00, 0x25, 0x00, 0x00, 0x00, 0x28, 0x00, 0x04, 0x00},
		RemovedBytes: 8,
	}
}

// TestSameListingFindsWhatIsMissing proves the same-information check passes a
// unified listing that tells all of OpenSpin's and fails each one that leaves
// out a fact.
func TestSameListingFindsWhatIsMissing(t *testing.T) {
	stdout := []byte(openSpinListingText)
	if got := sameListing(stdout, listing.Render(unifiedListingFor())); len(got) != 0 {
		t.Fatalf("the right listing: %q", got)
	}
	for name, change := range map[string]func(*listing.Listing){
		"a symbol dropped":    func(l *listing.Listing) { l.Symbols = l.Symbols[1:] },
		"a value changed":     func(l *listing.Listing) { l.Symbols[1].Value++ },
		"a type changed":      func(l *listing.Listing) { l.Symbols[2].Type = "OBJ" },
		"a name changed":      func(l *listing.Listing) { l.Symbols[0].Name = "L" },
		"an object's number":  func(l *listing.Listing) { l.Symbols[2].Name = "GO,02" },
		"an object's byte":    func(l *listing.Listing) { l.Symbols[2].Name = "GO\x01" },
		"a label's scope":     func(l *listing.Listing) { l.Symbols[4].Name = "LOOP'0066" },
		"a cut label's scope": func(l *listing.Listing) { l.Symbols[5].Name = "LOOP'0008" },
		"a label's bytes":     func(l *listing.Listing) { l.Symbols[4].Name = "LOOP\x02\x03\x01\x01" },
		"the clock mode":      func(l *listing.Listing) { l.Settings[0].Value = listing.Hex(0x6E) },
		"the clock frequency": func(l *listing.Listing) { l.Settings[1].Value = listing.Decimal(80_000_001) },
		"the distilled bytes": func(l *listing.Listing) { l.RemovedBytes = 0 },
		"the object size":     func(l *listing.Listing) { l.Image = l.Image[:16] },
		"a byte of the dump":  func(l *listing.Listing) { l.Image[3] = 1 },
		"distilled more":      func(l *listing.Listing) { l.RemovedBytes = 12 },
	} {
		l := unifiedListingFor()
		l.Symbols = append([]listing.Symbol(nil), l.Symbols...)
		l.Settings = append([]listing.Setting(nil), l.Settings...)
		l.Image = append([]byte(nil), l.Image...)
		change(&l)
		if got := sameListing(stdout, listing.Render(l)); len(got) == 0 {
			t.Errorf("%s: the listing passed", name)
		}
	}
	if got := sameListing(stdout, nil); len(got) == 0 {
		t.Error("no listing at all passed")
	}
	if got := sameListing([]byte("Program size is 76 bytes\n"), nil); len(got) != 0 {
		t.Errorf("a stdout with no listing asks %q of the listing", got)
	}
}
