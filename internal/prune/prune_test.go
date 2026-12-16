package prune_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
)

// fake is a program whose compiles are scripted: Analyze records what record
// does and returns facts, or analyzeErr; Emit and Plain return their names, or
// their errors. It counts the calls of each.
type fake struct {
	record     func(g *dce.Graph)
	facts      prune.Facts
	analyzeErr error
	emitErr    error
	plainErr   error
	deferred   error

	analyzed, emitted, plained int
	emitUsed                   *dce.Result
}

func (f *fake) Analyze(g *dce.Graph) (prune.Facts, error) {
	f.analyzed++
	if f.analyzeErr != nil {
		return prune.Facts{}, f.analyzeErr
	}
	if f.record != nil {
		f.record(g)
	}
	return f.facts, nil
}

func (f *fake) Emit(used *dce.Result) (string, error) {
	f.emitted++
	f.emitUsed = used
	if f.emitErr != nil {
		return "", f.emitErr
	}
	return "emit", nil
}

func (f *fake) Plain() (string, error) {
	f.plained++
	if f.plainErr != nil {
		return "", f.plainErr
	}
	return "plain", nil
}

func (f *fake) Deferred(err error) bool { return f.deferred != nil && errors.Is(err, f.deferred) }

var span = dce.Span{File: "top", Line: 1, End: 2}

// unchanged reports whether err is cause as it was given: not wrapped, so its
// message is the cause's own.
func unchanged(err, cause error) bool {
	return errors.Is(err, cause) && err.Error() == cause.Error()
}

// rooted records a program of one object, K, whose root MAIN calls nothing,
// and a method DEAD nothing calls.
func rooted(g *dce.Graph) {
	g.DeclareMethod("K", "MAIN", span)
	g.DeclareMethod("K", "DEAD", dce.Span{File: "top", Line: 3, End: 4})
	g.SetRoot(dce.MethodNode("K", "MAIN"))
}

var sizes = prune.Bytes{Program: 40, Variables: 8}

// TestRunApplied: a program with a root and no guard is marked, and compiled
// once more with what the mark keeps; the outcome holds the mark and the
// sizes of the analysis.
func TestRunApplied(t *testing.T) {
	f := &fake{record: rooted, facts: prune.Facts{Root: true, Bytes: sizes}}
	out, err := prune.Run(f)
	if err != nil {
		t.Fatal(err)
	}
	if out.Off != prune.Applied || out.Result != "emit" || out.Used == nil || out.Used != f.emitUsed {
		t.Fatalf("outcome %+v, want applied with the emit result and the mark Emit was given", out)
	}
	if f.analyzed != 1 || f.emitted != 1 || f.plained != 0 {
		t.Errorf("analyzed %d, emitted %d, plained %d: want 1, 1, 0", f.analyzed, f.emitted, f.plained)
	}
	if kept, ok := out.Used.Kept(dce.MethodNode("K", "DEAD")); !ok || kept {
		t.Errorf("DEAD kept %t, declared %t: want removed", kept, ok)
	}
	if out.Bytes != sizes {
		t.Errorf("bytes %+v, want the analysis's %+v", out.Bytes, sizes)
	}
}

// TestRunNotApplied: a program with no root, and one with a guard, are
// compiled plain, and not marked or emitted.
func TestRunNotApplied(t *testing.T) {
	guards := []dce.Pos{{File: "top", Line: 7}, {File: "kid", Line: 2}}
	for _, tc := range []struct {
		name   string
		facts  prune.Facts
		off    prune.Off
		guards []dce.Pos
	}{
		{"no root", prune.Facts{Bytes: sizes}, prune.NoRoot, nil},
		{"no root and a guard", prune.Facts{Guards: guards, Bytes: sizes}, prune.NoRoot, nil},
		{"a guard", prune.Facts{Root: true, Guards: guards, Bytes: sizes}, prune.Guarded, guards},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fake{record: rooted, facts: tc.facts}
			out, err := prune.Run(f)
			if err != nil {
				t.Fatal(err)
			}
			if out.Off != tc.off || out.Result != "plain" || out.Used != nil || !slices.Equal(out.Guards, tc.guards) {
				t.Errorf("outcome %+v, want off %d, the plain result, no mark, guards %v", out, tc.off, tc.guards)
			}
			if f.emitted != 0 || f.plained != 1 {
				t.Errorf("emitted %d, plained %d: want 0, 1", f.emitted, f.plained)
			}
			if out.Bytes != sizes {
				t.Errorf("bytes %+v, want %+v", out.Bytes, sizes)
			}
		})
	}
}

// TestRunAnalysisError: an error of the analysis compile is the program's:
// it is returned as it is, once, and nothing else is compiled.
func TestRunAnalysisError(t *testing.T) {
	cause := errors.New("t.spin2:3:error:Undefined symbol")
	f := &fake{analyzeErr: cause}
	out, err := prune.Run(f)
	if !unchanged(err, cause) {
		t.Fatalf("error %v, want the analysis's own", err)
	}
	if _, internal := errors.AsType[*prune.InternalError](err); internal {
		t.Error("the analysis's error is reported as internal")
	}
	if f.emitted != 0 || f.plained != 0 {
		t.Errorf("emitted %d, plained %d after the analysis failed", f.emitted, f.plained)
	}
	if out.Result != "" || out.Used != nil {
		t.Errorf("outcome %+v kept after an error", out)
	}
}

// TestRunPlainError: an error of the plain compile is the program's.
func TestRunPlainError(t *testing.T) {
	cause := errors.New("hub limit")
	out, err := prune.Run(&fake{facts: prune.Facts{}, plainErr: cause})
	if !unchanged(err, cause) || out.Result != "" {
		t.Errorf("error %v, result %q: want the plain compile's error and no result", err, out.Result)
	}
}

// TestRunMarkerError: a keep marker the mark refuses is the program's error,
// returned as the mark gave it; the program is not emitted.
func TestRunMarkerError(t *testing.T) {
	f := &fake{facts: prune.Facts{Root: true}, record: func(g *dce.Graph) {
		rooted(g)
		g.AddKeeps("K", dce.KeepComment{Kind: dce.KeepEnd, At: dce.Pos{File: "top", Line: 3}, Prev: 2, Next: 3})
	}}
	_, err := prune.Run(f)
	if _, ok := errors.AsType[*dce.MarkerError](err); !ok {
		t.Fatalf("error %v, want a *dce.MarkerError", err)
	}
	if _, internal := errors.AsType[*prune.InternalError](err); internal {
		t.Error("a marker error is reported as internal")
	}
	if f.emitted != 0 {
		t.Error("emitted after the mark failed")
	}
}

// TestRunMarkInternalError: a graph the mark refuses for a record the back end
// made wrongly is an internal error.
func TestRunMarkInternalError(t *testing.T) {
	f := &fake{facts: prune.Facts{Root: true}, record: func(g *dce.Graph) {
		g.SetRoot(dce.MethodNode("K", "MAIN"))
	}}
	_, err := prune.Run(f)
	if _, ok := errors.AsType[*prune.InternalError](err); !ok {
		t.Fatalf("error %v, want an *InternalError", err)
	}
	if !errors.Is(err, dce.ErrUnknownNode) && !errors.Is(err, dce.ErrRoot) {
		t.Errorf("error %v does not say what the mark refused", err)
	}
	if f.emitted != 0 {
		t.Error("emitted after the mark failed")
	}
}

// TestRunEmitError: an error of the emit compile is internal, unless the
// program defers it, when it is the program's own, as it is.
func TestRunEmitError(t *testing.T) {
	limit := errors.New("Program requirement exceeds 512KB hub RAM by 4 bytes")
	other := errors.New("the used set does not know K.MAIN")

	out, err := prune.Run(&fake{record: rooted, facts: prune.Facts{Root: true}, emitErr: other, deferred: limit})
	ie, ok := errors.AsType[*prune.InternalError](err)
	if !ok || !errors.Is(err, other) {
		t.Fatalf("error %v, want an *InternalError of the emit's", err)
	}
	if want := "internal error: dead-code removal: " + other.Error(); ie.Error() != want {
		t.Errorf("message %q, want %q", ie.Error(), want)
	}
	if out.Result != "" || out.Used != nil {
		t.Errorf("outcome %+v kept after an internal error", out)
	}

	out, err = prune.Run(&fake{record: rooted, facts: prune.Facts{Root: true}, emitErr: limit, deferred: limit})
	if !unchanged(err, limit) {
		t.Fatalf("error %v, want the deferred limit as it is", err)
	}
	if out.Result != "" || out.Used != nil {
		t.Errorf("outcome %+v kept after an error", out)
	}
}
