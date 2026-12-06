package trace_test

import (
	"bytes"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/trace"
)

func TestLinesAreTaggedAndEndWithCRLF(t *testing.T) {
	var out bytes.Buffer
	tr := trace.New(&out, trace.Parser, trace.PreProcessor)
	tr.Printf(trace.Parser, "object %s has %d blocks", "main", 3)
	tr.Printf(trace.PreProcessor, "done")
	want := "parser: object main has 3 blocks\r\npreproc: done\r\n"
	if got := out.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAnAreaThatIsOffWritesNothing(t *testing.T) {
	var out bytes.Buffer
	tr := trace.New(&out, trace.Parser)
	for a := trace.Outline; a <= trace.PreProcessor; a++ {
		if a == trace.Parser {
			continue
		}
		if tr.On(a) {
			t.Errorf("%v is on", a)
		}
		tr.Printf(a, "never %d", 1)
	}
	if out.Len() != 0 {
		t.Errorf("wrote %q", out.String())
	}
}

func TestTheNilTracerTracesNothing(t *testing.T) {
	var tr *trace.Tracer
	if tr.On(trace.Outline) {
		t.Error("nil tracer has Outline on")
	}
	tr.Printf(trace.Outline, "never")
}

// A guarded call on an area that is off allocates nothing.
func TestAnOffAreaAllocatesNothing(t *testing.T) {
	tr := trace.New(&bytes.Buffer{}, trace.Parser)
	n := 7
	allocs := testing.AllocsPerRun(100, func() {
		if tr.On(trace.Compile) {
			tr.Printf(trace.Compile, "size %d", n)
		}
	})
	if allocs != 0 {
		t.Errorf("%v allocations", allocs)
	}
}

func TestAreaTags(t *testing.T) {
	for a, want := range map[trace.Area]string{
		trace.Outline: "outline", trace.Distiller: "distiller", trace.Elementizer: "elementizer",
		trace.Parser: "parser", trace.Compile: "compile", trace.Resolver: "resolver", trace.PreProcessor: "preproc",
	} {
		if got := a.String(); got != want {
			t.Errorf("area %d: %q, want %q", a, got, want)
		}
	}
}
