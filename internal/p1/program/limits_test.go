package program

import (
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// The errors of the lexer, which come before any a later stage finds, are
// reported up to the limit, and the compile ends at the first one past it.
func TestTheLimitFallsInTheLexicalErrors(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "PUB main | t\n  t := %%5\n  t := %%7\n  t := %%9\n  t := 1 +\n",
	})
	_, err := compileIn(dir, "top.spin", Config{Errors: &errlist.Policy{Max: 2}})
	l, ok := errors.AsType[*errlist.List](err)
	if !ok || len(l.Errs) != 2 || !l.More {
		t.Fatalf("error %v, want a list of two errors with more past them", err)
	}
}

// The files a program names that are not found are reported up to the limit,
// and the compile ends at the first one past it.
func TestTheLimitFallsInTheMissingFiles(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "OBJ\n  a : \"g1\"\n  b : \"g2\"\n  c : \"g3\"\nPUB main\n  a.go\n  b.go\n  c.go\n",
	})
	_, err := compileIn(dir, "top.spin", Config{Errors: &errlist.Policy{Max: 2}})
	l, ok := errors.AsType[*errlist.List](err)
	if !ok || len(l.Errs) != 2 || !l.More {
		t.Fatalf("error %v, want a list of two errors with more past them", err)
	}
}

// The limits of the files and the heap a program's objects are kept in are
// limits of the program, as the limits of an object are.
func TestTheLimitsOfTheProgramAreLimits(t *testing.T) {
	for _, msg := range []string{msgObjFilesBig, msgDatFilesBig, msgHeapOverflow} {
		if e := (&Error{Msg: msg}); !e.limit() {
			t.Errorf("%q is not a limit", msg)
		}
	}
	if e := (&Error{Msg: "Expected an expression term"}); e.limit() {
		t.Errorf("a syntax error is a limit")
	}
}

// A program compiled for the object cache, which removal does not use, ends at
// its first error, whatever list of errors its configuration holds.
func TestPlainEndsAtTheFirstError(t *testing.T) {
	good := writeFiles(t, map[string]string{"top.spin": "PUB main\n"})
	cfg := Config{Top: "top.spin", Files: source.Tree{Root: good}, EepromSize: DefaultEepromSize, Errors: &errlist.Policy{}}
	if res, err := NewProgram(cfg).Plain(); err != nil || res == nil {
		t.Errorf("a program that compiles: result %v, error %v", res, err)
	}
	bad := writeFiles(t, map[string]string{"top.spin": "PUB main | t\n  t := 1 +\n  t := 2 +\n"})
	cfg.Files = source.Tree{Root: bad}
	_, err := NewProgram(cfg).Plain()
	if e, ok := errors.AsType[*Error](err); !ok || e.Detail().Line != 2 {
		t.Errorf("a program with two errors: error %v (%T), want the first, at line 2", err, err)
	}
}
