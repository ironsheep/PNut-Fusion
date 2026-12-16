package cli

import "testing"

// A file the compile loads again keeps its place in the list, with the text of
// its last load.
func TestP1IntermediatesKeepAReloadedFileInPlace(t *testing.T) {
	var m p1Intermediates
	m.add("a.spin", []byte("first"))
	m.add("b.spin", []byte("other"))
	m.add("a.spin", []byte("second"))
	if len(m) != 2 {
		t.Fatalf("%d entries, want 2", len(m))
	}
	if m[0].path != "a.spin" || string(m[0].text) != "second" {
		t.Errorf("first entry = %q %q, want a.spin with the second load's text", m[0].path, m[0].text)
	}
	if m[1].path != "b.spin" || string(m[1].text) != "other" {
		t.Errorf("second entry = %q %q, want b.spin unchanged", m[1].path, m[1].text)
	}
}
