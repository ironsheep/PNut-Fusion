package cmdline

import (
	"strings"
	"testing"
)

// TestTermsAreTheOptionsHelpListsInOrder checks that Terms names one term per
// table row and that each term opens a line of the help text, in that order.
func TestTermsAreTheOptionsHelpListsInOrder(t *testing.T) {
	terms := Terms()
	if len(terms) != len(table) {
		t.Fatalf("Terms() has %d entries, the table has %d rows", len(terms), len(table))
	}
	help := Help("pnut-fusion", "0.0.0")
	at := 0
	for _, term := range terms {
		i := strings.Index(help[at:], "\n  "+term+" ")
		if i < 0 {
			t.Fatalf("term %q is not listed in the help after offset %d", term, at)
		}
		at += i + 1
	}
}
