package compile

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
)

// compileConCollected runs the CON passes over src, a source of the given
// language version, in a compile that goes on past its errors.
func compileConCollected(t *testing.T, version int, src string) *object {
	t.Helper()
	s := NewSession()
	s.errs = errlist.New(&errlist.Policy{})
	o, err := newObject(s, lexV(t, version, src))
	if err != nil {
		t.Fatal(err)
	}
	if err := o.compileCon(); err != nil {
		t.Fatalf("compileCon: %v", err)
	}
	return o
}

// The structures after a STRUCT whose definition failed have the ids they have
// once it is repaired.
func TestAFailedStructKeepsTheIdsAfterIt(t *testing.T) {
	const failed = "CON\n  STRUCT pt(x, y +)\n  STRUCT sz(w, h)\n  STRUCT big(sz a, sz b)\n"
	const repaired = "CON\n  STRUCT pt(x, y)\n  STRUCT sz(w, h)\n  STRUCT big(sz a, sz b)\n"
	f := compileConCollected(t, 45, failed)
	r := compileConCollected(t, 45, repaired)
	if !f.s.errs.Held() || r.s.errs.Held() {
		t.Fatalf("errors held %v and %v, want the failed source's alone", f.s.errs.Held(), r.s.errs.Held())
	}
	for _, name := range []string{"SZ", "BIG"} {
		if got, want := constant(t, f, name), constant(t, r, name); got != want {
			t.Errorf("%s is %+v, want %+v as in the repaired source", name, got, want)
		}
	}
	if len(f.structRecords) != len(r.structRecords) {
		t.Errorf("%d structures, want %d as in the repaired source", len(f.structRecords), len(r.structRecords))
	}
}
