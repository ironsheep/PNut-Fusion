package program

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// The number of a child object is shown in hexadecimal at each value, those
// whose byte is a control character, a space or a printable character among
// them.
func TestSymbolNameOfAChild(t *testing.T) {
	for number, want := range map[int]string{1: "GO,01", 9: "GO,09", 12: "GO,0C", 32: "GO,20", 33: "GO,21"} {
		for _, typ := range []symbols.Type{symbols.ObjPub, symbols.ObjCon, symbols.ObjConFloat} {
			e := symbols.Entry{Name: symbols.ObjectName("GO", number-1), Type: typ}
			if got := symbolName(e); got != want {
				t.Errorf("child %d, %s: %q, want %q", number, typeName(typ), got, want)
			}
		}
	}
}

// Forty local labels of one name, one in each scope, are listed under forty
// names, and the labels that open the scopes under their own.
func TestListingNamesLocalLabels(t *testing.T) {
	const scopes = 40
	var src strings.Builder
	src.WriteString("PUB main\nDAT\n org\n")
	for i := range scopes {
		fmt.Fprintf(&src, "a%d nop\n:loop jmp #:loop\n", i)
	}
	res, err := compileIn(writeFiles(t, map[string]string{"top.spin": src.String()}), "top.spin", Config{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range res.Listing().Symbols {
		if strings.HasPrefix(s.Type, "DAT_") {
			got = append(got, s.Name)
		}
	}
	var want []string
	for i := range scopes {
		want = append(want, fmt.Sprintf("A%d", i), fmt.Sprintf("LOOP'%04d", i+1))
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("names %q\nwant %q", got, want)
	}
}
