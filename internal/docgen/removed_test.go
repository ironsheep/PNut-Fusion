package docgen_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/docgen"
)

// A method the program leaves out is not listed and states none of its doc
// comments, the first PUB included: the comments under it are not the top
// comments of the file, and none of them is read as a later method's.
func TestRemovedMethodsAreNotDocumented(t *testing.T) {
	const text = "'' The object.\n\nPUB first()\n'' First doc.\n\nPUB second()\n'' Second doc.\n\nPRI third()\n'' Third doc.\n"
	both := docgen.Generate("top", text, docgen.Facts{})
	for _, want := range []string{"PUB first()", "First doc.", "PUB second()", "Second doc."} {
		if !strings.Contains(string(both), want) {
			t.Errorf("the document lacks %q:\n%s", want, both)
		}
	}
	gone := docgen.Generate("top", text, docgen.Facts{Removed: func(n int) bool { return n == 3 }})
	for _, absent := range []string{"first", "First doc."} {
		if strings.Contains(string(gone), absent) {
			t.Errorf("the document holds %q:\n%s", absent, gone)
		}
	}
	for _, want := range []string{"The object.", "PUB second()", "Second doc."} {
		if !strings.Contains(string(gone), want) {
			t.Errorf("the document lacks %q:\n%s", want, gone)
		}
	}
	none := docgen.Generate("top", text, docgen.Facts{Removed: func(n int) bool { return n == 3 || n == 6 }})
	if strings.Contains(string(none), "Public Methods") || strings.Contains(string(none), "Method Details") {
		t.Errorf("a document of no methods has a method section:\n%s", none)
	}
}
