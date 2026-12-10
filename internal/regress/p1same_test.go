package regress

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/listing"
)

// openSpinListingText is the part of the stdout of OpenSpin's -v that holds
// the listing: symbols (a float constant, an object symbol named with the
// byte of its file, a method), the distiller's count, the object's size, the
// clock and the dump.
const openSpinListingText = "Program size is 76 bytes\n" +
	"TYPE: 43   VALUE: 0000002A (00000000)   NAME: K\n" +
	"TYPE: 44   VALUE: 3FC00000 (00000000)   NAME: F\n" +
	"TYPE: 50   VALUE: 00000101 (00000000)   NAME: GO\x01\n" +
	"TYPE: 53   VALUE: 00000201 (00000004)   NAME: MAIN\n" +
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
			{Type: "OBJ_PUB", Value: 0x101, Name: "GO\x01"},
			{Type: "METHOD", Value: 0x201, Name: "MAIN"},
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

// TestSameRemovalFindsWhatIsMissing proves the same-information check of -u
// passes a report that has every name and count of OpenSpin's block, and fails
// one that lacks a name, a count, or a second occurrence of a name.
func TestSameRemovalFindsWhatIsMissing(t *testing.T) {
	block := "Unused Method Elimination:\nUnused Objects:\nc.spin\nUnused Methods:\nc.go\nc.go\n" +
		"---------------\n    2 methods removed\n    1 objects removed\n   40 bytes saved\n" + strings.Repeat("-", 26) + "\n"
	report := func(lines ...string) []byte {
		return []byte("Wrote top.binary\r\n" + strings.Join(lines, "\r\n") + "\r\npnut-fusion: Done\r\n")
	}
	full := []string{"Unused Method Elimination:", "Unused Objects:", "c.spin", "Unused Methods:", "c.go", "c.go",
		strings.Repeat("-", 15), "    2 methods removed", "    1 objects removed", "   40 bytes saved", strings.Repeat("-", 26)}
	if got := sameRemoval([]byte(block), report(full...)); len(got) != 0 {
		t.Fatalf("the right report: %q", got)
	}
	for name, lines := range map[string][]string{
		"no lists":      {"Unused Method Elimination:", "    2 methods removed", "    1 objects removed", "   40 bytes saved"},
		"one go only":   {"c.spin", "c.go", "    2 methods removed", "    1 objects removed", "   40 bytes saved"},
		"another count": {"c.spin", "c.go", "c.go", "    2 methods removed", "    1 objects removed", "   41 bytes saved"},
	} {
		if got := sameRemoval([]byte(block), report(lines...)); len(got) == 0 {
			t.Errorf("%s: the report passed", name)
		}
	}
}
