package program

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// programIn is the program top of the folder dir, compiled as OpenSpin
// compiles it, with each child file the walk reaches told to reached.
func programIn(dir string, reached *[]string) *Program {
	return NewProgram(Config{
		Top: "top.spin", Files: source.Tree{Root: dir}, EepromSize: DefaultEepromSize, ReloadParents: true,
		Reached: func(level int, file string) { *reached = append(*reached, fmt.Sprintf("%d %s", level, file)) },
	})
}

// droppedDefines is a program whose first child, which the program uses for
// a constant alone, defines a symbol that its second child tests: OpenSpin's
// preprocessor hands the first child's defines on to the second.
var droppedDefines = map[string]string{
	"top.spin": "OBJ\n  a : \"a\"\n  b : \"b\"\nPUB main | x\n  x := b.get + a#K\n",
	"a.spin":   "#define FAST\n#info a defines FAST\nCON\n  K = 5\nVAR\n  long v\nPUB go\n  v := 1\n",
	"b.spin":   "PUB get\n#ifdef FAST\n  return 1\n#else\n  return 2\n#endif\n",
}

// TestPruneDroppedChildDefinesForASibling: a child the program drops is not
// compiled, but what its load left is: the symbol it defines, which a later
// sibling tests, so the sibling compiles as by default; the preprocessor's
// messages, once each, as by default; and the files it opened. The child
// files it reached are not told of: the tree is the program that is left.
func TestPruneDroppedChildDefinesForASibling(t *testing.T) {
	dir := writeFiles(t, droppedDefines)
	var defReached, reached []string
	def, err := compileIn(dir, "top.spin", Config{
		ReloadParents: true,
		Reached:       func(level int, file string) { defReached = append(defReached, fmt.Sprintf("%d %s", level, file)) },
	})
	if err != nil {
		t.Fatalf("the default compile: %v", err)
	}
	out, err := prune.Run(programIn(dir, &reached))
	if err != nil {
		t.Fatalf("the compile under removal: %v", err)
	}
	if out.Off != prune.Applied {
		t.Fatalf("removal not applied: %d", out.Off)
	}
	if dropped := out.Used.Dropped(); len(dropped) != 1 || dropped[0].Name != "A" {
		t.Fatalf("dropped %v, want the OBJ line a", dropped)
	}
	got := out.Result
	if len(got.Top.Children) != 1 || len(def.Top.Children) != 2 {
		t.Fatalf("%d children linked, %d by default: want 1 and 2", len(got.Top.Children), len(def.Top.Children))
	}
	if !bytes.Equal(got.Top.Children[0].Bytes, def.Top.Children[1].Bytes) {
		t.Errorf("b.spin compiles to % x under removal, % x by default", got.Top.Children[0].Bytes, def.Top.Children[1].Bytes)
	}
	if !reflect.DeepEqual(got.Messages, def.Messages) {
		t.Errorf("messages %v, by default %v", got.Messages, def.Messages)
	}
	if n := strings.Count(fmt.Sprint(got.Messages), "a defines FAST"); n != 1 {
		t.Errorf("the dropped child's message is given %d times, want once", n)
	}
	if !reflect.DeepEqual(got.Opened, def.Opened) {
		t.Errorf("opened %q, by default %q", got.Opened, def.Opened)
	}
	// The tree of the program that is left does not name the dropped child.
	if want := slices.DeleteFunc(slices.Clone(defReached), func(r string) bool { return strings.HasSuffix(r, " a.spin") }); !reflect.DeepEqual(reached, want) || len(want) == len(defReached) {
		t.Errorf("reached %q, want the default's %q less the dropped child", reached, defReached)
	}
	if want := (prune.Bytes{Program: len(def.Top.File.Program), Variables: def.Top.File.VarSize}); out.Bytes != want {
		t.Errorf("the sizes without removal are %+v, the default build's %+v", out.Bytes, want)
	}
	if len(got.Image) >= len(def.Image) {
		t.Errorf("the image is %d bytes under removal, %d by default: nothing removed", len(got.Image), len(def.Image))
	}
}

// TestPruneFileNamedAgainAfterADroppedLine: a file whose first OBJ line is
// dropped, and named again by a later line that is kept, is linked after the
// files before that line, but compiled where the default compile compiles
// it: before them, so the defines it makes reach them as by default.
func TestPruneFileNamedAgainAfterADroppedLine(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "OBJ\n  a : \"x\"\n  b : \"y\"\n  c : \"x\"\nPUB main | v\n  v := a#K + b.get + c.go\n",
		"x.spin":   "#define FAST\nCON\n  K = 5\nPUB go\n  return 3\nPUB spare\n  return 4\n",
		"y.spin":   "PUB get\n#ifdef FAST\n  return 1\n#else\n  return 2\n#endif\n",
	})
	def, err := compileIn(dir, "top.spin", Config{ReloadParents: true})
	if err != nil {
		t.Fatalf("the default compile: %v", err)
	}
	var reached []string
	out, err := prune.Run(programIn(dir, &reached))
	if err != nil {
		t.Fatalf("the compile under removal: %v", err)
	}
	if dropped := out.Used.Dropped(); len(dropped) != 1 || dropped[0].Name != "A" {
		t.Fatalf("dropped %v, want the OBJ line a", dropped)
	}
	got := out.Result
	if len(got.Top.Children) != 2 || got.Top.Children[0].Name != "y.spin" || got.Top.Children[1].Name != "x.spin" {
		t.Fatalf("linked %v, want y.spin then x.spin", got.Top.ChildFiles)
	}
	if !bytes.Equal(got.Top.Children[0].Bytes, def.Top.Children[1].Bytes) {
		t.Errorf("y.spin compiles to % x under removal, % x by default", got.Top.Children[0].Bytes, def.Top.Children[1].Bytes)
	}
	if !reflect.DeepEqual(got.Opened, def.Opened) {
		t.Errorf("opened %q, by default %q", got.Opened, def.Opened)
	}
}

// TestPruneKeyMismatchStops: a dropped child to which the emit compile gives
// another key than the analysis compile did stops the compile with an
// internal error naming it, and nothing of the compile is kept.
func TestPruneKeyMismatchStops(t *testing.T) {
	var reached []string
	p := programIn(writeFiles(t, droppedDefines), &reached)
	p.rekey = func(file string, key dce.Key) dce.Key {
		if file == "a.spin" {
			return "f00d" + key
		}
		return key
	}
	out, err := prune.Run(p)
	if _, ok := errors.AsType[*prune.InternalError](err); !ok {
		t.Fatalf("error %v, want an internal error", err)
	}
	if msg := err.Error(); !strings.Contains(msg, "the emit compile gave object a.spin the key f00d") ||
		!strings.Contains(msg, ", the analysis compile ") {
		t.Errorf("message %q does not name the object and the two keys", msg)
	}
	if out.Result != nil || out.Used != nil {
		t.Errorf("the outcome %+v is kept after the error", out)
	}
}

// TestPruneObjectTooBigForItsMemory: an object too big for the memory it runs
// in is not an error of the analysis compile, which leaves the limit to the
// emit compile: a program that fits once the code nothing reaches is out
// compiles, and one that does not fit then fails with the message of the build
// without removal.
func TestPruneObjectTooBigForItsMemory(t *testing.T) {
	const big = "PUB go\n  return 1\nDAT\ntbl long 0[6000]\n"
	fits := writeFiles(t, map[string]string{
		"top.spin": "OBJ\n  b : \"big\"\nPUB main\n  return @mine\nDAT\nmine long 0[6000]\n",
		"big.spin": big,
	})
	var reached []string
	if _, err := compileIn(fits, "top.spin", Config{}); err == nil || !strings.Contains(err.Error(), "runtime memory limit") {
		t.Fatalf("the default compile: %v, want the runtime memory limit", err)
	}
	out, err := prune.Run(programIn(fits, &reached))
	if err != nil || out.Off != prune.Applied {
		t.Fatalf("the compile under removal: %v (off %d), want it to fit", err, out.Off)
	}

	over := writeFiles(t, map[string]string{
		"top.spin": "OBJ\n  b : \"big\"\nPUB main\n  return @kept\nDAT\nkept long 0[8300]\n",
		"big.spin": big,
	})
	_, want := compileIn(over, "top.spin", Config{ReloadParents: true})
	if want == nil {
		t.Fatal("the default compile of the program that stays too big compiled")
	}
	out, err = prune.Run(programIn(over, &reached))
	if err == nil || err.Error() != want.Error() {
		t.Errorf("under removal: %v, want the default compile's %v", err, want)
	}
	if _, internal := errors.AsType[*prune.InternalError](err); internal || out.Result != nil {
		t.Errorf("the program's own error is reported as internal, or a result is kept: %v", err)
	}
}

// TestPruneAnalysisErrorP1: a program that does not compile fails under
// removal as by default, and its messages are the default compile's.
func TestPruneAnalysisErrorP1(t *testing.T) {
	dir := writeFiles(t, map[string]string{"top.spin": "#info top\nPUB main\n  nosuch := 1\n"})
	def, want := compileIn(dir, "top.spin", Config{ReloadParents: true})
	if want == nil {
		t.Fatal("the default compile compiled")
	}
	var reached []string
	p := programIn(dir, &reached)
	out, err := prune.Run(p)
	if err == nil || err.Error() != want.Error() {
		t.Errorf("error %v, want the default compile's %v", err, want)
	}
	if _, internal := errors.AsType[*prune.InternalError](err); internal {
		t.Error("the program's error is reported as internal")
	}
	if out.Result != nil {
		t.Error("a result is kept after the error")
	}
	if !reflect.DeepEqual(p.Messages(), def.Messages) {
		t.Errorf("messages %v, by default %v", p.Messages(), def.Messages)
	}
}
