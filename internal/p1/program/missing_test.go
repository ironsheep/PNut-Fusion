package program

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
)

// placesOf are the places of the errors of err, which must be an *errlist.List,
// as file and line, in its order.
func placesOf(t *testing.T, err error) []place {
	t.Helper()
	l, ok := errors.AsType[*errlist.List](err)
	if !ok {
		t.Fatalf("error %v (%T), want an *errlist.List", err, err)
	}
	var out []place
	for _, e := range l.Errs {
		p, ok := errors.AsType[errlist.Placed](e)
		if !ok {
			t.Fatalf("%v (%T) is not placed", e, e)
		}
		file, line, _ := p.Place()
		out = append(out, place{file, line})
	}
	return out
}

type place struct {
	file string
	line int
}

// A child whose file is not found is reported once, where the walk reaches it,
// at the first OBJ line that names it, however many do. The walk goes on with the
// next child, and the parent is compiled past it: a method of the missing child,
// as a term, as a statement and as a parameter, and its constants, give no
// error, and the error of the parent's own line is reported after the others.
func TestAMissingChildIsReportedOnceAndTheParentGoesOn(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "OBJ\n  g1 : \"gone\"\n  g2 : \"gone\"\n  b : \"b\"\nPUB main | x\n" +
			"  x := g1.start(1, 2)\n  g2.go\n  b.go(g1.go(x))\n  x := g1#K + g2#K\n  x := 5 +\n",
		"b.spin": "PUB go(p) | y\n  y := 5 +\n",
	})
	_, err := compileIn(dir, "top.spin", Config{Errors: &errlist.Policy{}})
	want := []place{{"top.spin", 2}, {"b.spin", 2}, {"top.spin", 10}}
	if got := placesOf(t, err); !slices.Equal(got, want) {
		t.Errorf("errors at %v, want %v", got, want)
	}
	_, err = compileIn(dir, "top.spin", Config{})
	if e, ok := errors.AsType[*Error](err); !ok || e.File != "gone.spin" {
		t.Errorf("no policy: error %v (%T), want the missing file's *Error", err, err)
	}
}

// A name a missing child's parent does not define is reported once whatever
// the children are: a missing file and a missing name give one error each.
func TestAMissingChildAndAMissingNameAreReportedOnceEach(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "OBJ\n  g : \"gone\"\nCON\n  A = X1\nPUB main | x\n  x := X1 + g.start(A)\n  x := g#K / X1\n",
	})
	_, err := compileIn(dir, "top.spin", Config{Errors: &errlist.Policy{}})
	want := []place{{"top.spin", 2}, {"top.spin", 4}}
	if got := placesOf(t, err); !slices.Equal(got, want) {
		t.Errorf("errors at %v, want %v", got, want)
	}
}

// A child that exists but lacks a member is reported once per member, at its
// first use, the constant in the CON block before the method that uses it.
func TestAChildLackingAMemberIsReportedOncePerMember(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "OBJ\n  k : \"kid\"\nCON\n  A = k#NOSUCH\nPUB main | x\n  x := k#NOSUCH\n  k.nosuch(1)\n  k.other\n  k.go\n",
		"kid.spin": "PUB go\n",
	})
	_, err := compileIn(dir, "top.spin", Config{Errors: &errlist.Policy{}})
	want := []place{{"top.spin", 4}, {"top.spin", 8}}
	if got := placesOf(t, err); !slices.Equal(got, want) {
		t.Errorf("errors at %v, want %v", got, want)
	}
}
