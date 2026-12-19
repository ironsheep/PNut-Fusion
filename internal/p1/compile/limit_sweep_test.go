package compile

import (
	"slices"
	"strconv"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// toldWithLimit compiles src, lexed past the errors of its elements, as a compile
// does that goes on past errors and is let tell limit of them (0 for no limit),
// and returns the errors it told, each as its line and text, and the error the
// compile ended with.
func toldWithLimit(t *testing.T, src string, limit int) (told []string, end *token.Error) {
	t.Helper()
	text := token.LexAll("top.spin", token.FromUTF8(src))
	o := &Object{Text: text, Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, &linetable.Table{}), Doc: 1}
	if err := o.Image.Reserve(4); err != nil {
		t.Fatal(err)
	}
	o.Report = func(err *token.Error) bool {
		if limit > 0 && len(told) == limit {
			return false
		}
		told = append(told, strconv.Itoa(err.Pos.Line)+":"+string(err.Msg))
		return true
	}
	return told, runStages(o)
}

// Wherever in a method the image's limit falls, the compile ends with the error
// of the limit: in the pop, the jump and the address of a QUIT, in a change of a
// variable, and in the rest.
func TestTheImagesLimitFallsAnywhereInAMethod(t *testing.T) {
	const src = "VAR\n  long v[4]\nPUB main | t\n  repeat\n    case t\n      1: quit\n      2: next\n    v[t]++\n    t := v[1]--\n"
	compileIn := func(limit int) (int, *token.Error) {
		img := NewImage(limit, &linetable.Table{})
		if err := img.Reserve(4); err != nil {
			t.Fatal(err)
		}
		err := runStages(&Object{Text: lexText(src), Symbols: symbols.NewTable(), Image: img, Doc: 1})
		return len(img.Bytes()), err
	}
	size, err := compileIn(defaultLimit)
	if err != nil {
		t.Fatalf("the compile failed: %s at line %d", err.Msg, err.Pos.Line)
	}
	for limit := 4; limit < size; limit++ {
		if _, err := compileIn(limit); err == nil || !errtext.IsLimit(err.Msg) {
			t.Errorf("a limit of %d bytes for an image of %d: error %v", limit, size, err)
		}
	}
	if _, err := compileIn(size); err != nil {
		t.Errorf("an image of its limit's size, %d: %v", size, err)
	}
}

// However many errors a compile is let tell, it tells the first of the errors it
// tells with no limit, wherever in the source the limit falls: in a definition
// that failed, a name that is missing, an OBJ line, a method's header or its
// locals, a line of DAT, or an element the lexer went on past.
func TestTheLimitFallsAnywhereInARecoveredCompile(t *testing.T) {
	sources := map[string]string{
		"failed constants": "CON\n  A = 5 +\n  B = A * +\n  C = (3 + , D\n  E = D\n  #0, RED, GREEN +, BLUE\n  F = 1 2, G = 3\n" +
			"VAR\n  long v +\n  long v\n  byte w[3 +], x\n  word y[X1], z\n" +
			"PUB main | t\n  t := B\n  t := nosuch\n  t := t +\n",
		"failed methods":   "PUB main | t, t\n  t := f(1 +\nPUB\nPUB 3\nPUB g(a b)\nPRI f(a) | x\n  x := 1 +\n  x := nosuch + nosuch2\n",
		"duplicate locals": "CON\n  K = 1\nPUB main(a, a) | t\n  t := 1 +\nPRI f | K\n  K := 2\n",
		"failed children": "CON\n  A = 1\nOBJ\n  k \"kid\"\n  m[3 : \"kid\"\n  A : \"kid\"\n" +
			"PUB main | t\n  t := k#C2 + m#C3\n  k.go(1 +\n  k.go 3\n  t := m[1].go(1, 2) + k.go(t)\n  t := t +\n",
		"missing names": "CON\n  A = X1 + 1\nVAR\n  long v[X1]\nPUB main | t, loc[X1]\n  t := X1\n  t := nosuch\n  nosuch := 2\n" +
			"  nosuch()\n  t := 10 / X1\n  t := t +\nDAT\n  org 0\n  mov t, #X1\n  fit X1\n  long 1[X1]\n  long 2 +\n",
		"lexical": "PUB main | t\n  %%5\n  t := %%5\n  99999999999\n  t := 1 +\n" +
			"DAT\n  %%5\n  long 1 +\n  99999999999\n",
		"blocks": "PUB main | t\n  repeat\n    if t +\n      t := 1\n  t := 3\n  if t +\n\n    t := 4\n\n  else\n    t := 5\n  t := 6 +\n  case t +\n    1: t := 2\n",
	}
	for name, src := range sources {
		t.Run(name, func(t *testing.T) {
			all, end := toldWithLimit(t, src, 0)
			if end != nil {
				t.Fatalf("the compile ended with no limit: %s at line %d", end.Msg, end.Pos.Line)
			}
			for limit := 1; limit <= len(all)+1; limit++ {
				got, _ := toldWithLimit(t, src, limit)
				if want := all[:min(limit, len(all))]; !slices.Equal(got, want) {
					t.Errorf("limit %d: errors %q, want %q", limit, got, want)
				}
			}
		})
	}
}
