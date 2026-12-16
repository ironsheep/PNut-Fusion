package compile_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
)

// pruned compiles top.spin2 of the folder dir under dead-code removal, with
// the options of the plain build unless set changes them.
func pruned(t *testing.T, dir string, set ...func(*compile.Options)) (prune.Outcome[*compile.Result], error) {
	t.Helper()
	return prune.Run(compile.NewProgram(topIn(t, dir, set...)))
}

// samePruned fails the test unless the compile of orig under dead-code
// removal applies it, and makes the bytes the default compile of the
// hand-pruned program pruned does.
func samePruned(t *testing.T, orig, hand files, set ...func(*compile.Options)) prune.Outcome[*compile.Result] {
	t.Helper()
	out, err := pruned(t, treeIn(t, orig), set...)
	if err != nil {
		t.Fatalf("the compile under removal: %v", err)
	}
	if out.Off != prune.Applied {
		t.Fatalf("removal not applied: %d", out.Off)
	}
	want, err := plain(t, hand, set...)
	if err != nil {
		t.Fatalf("compile of the pruned source: %v", err)
	}
	if got := out.Result; !bytes.Equal(got.Object(), want.Object()) || !bytes.Equal(got.Image, want.Image) {
		t.Errorf("object file %d bytes and image %d, the pruned source's %d and %d\n got % x\nwant % x",
			len(got.Object()), len(got.Image), len(want.Object()), len(want.Image), got.Object(), want.Object())
	}
	return out
}

// programBytes are the sizes of a program with methods, from its object file.
func programBytes(t *testing.T, res *compile.Result) prune.Bytes {
	t.Helper()
	f, err := objfile.Parse(res.Object())
	if err != nil {
		t.Fatal(err)
	}
	return prune.Bytes{Program: len(f.Program), Variables: int(f.VarSize)}
}

// TestPruneDroppedChildLeavesDownloadBaud: a child the program drops still
// leaves its DOWNLOAD_BAUD to the objects compiled after it, so the parent's
// DEBUG baud, bytes $148 to $14A of a DEBUG build's image, is the default
// build's: 00 C2 01 (115,200), as pnut-ts 1.55.13 builds the default
// (TestChildDownloadBaudIsTheParentsDebugBaud in internal/cli).
func TestPruneDroppedChildLeavesDownloadBaud(t *testing.T) {
	dir := treeIn(t, files{
		"top.spin2":   debugClock + "OBJ\n  c : \"child\"\n\nPUB main()\n  debug(\"parent\")\n",
		"child.spin2": "CON\n  DOWNLOAD_BAUD = 115_200\n\nPUB go()\n  debug(\"child\")\n",
	})
	def, err := compileIn(t, dir, withDebug)
	if err != nil {
		t.Fatalf("the default compile: %v", err)
	}
	out, err := pruned(t, dir, withDebug)
	if err != nil {
		t.Fatalf("the compile under removal: %v", err)
	}
	if out.Off != prune.Applied {
		t.Fatalf("removal not applied: %d", out.Off)
	}
	dropped := out.Used.Dropped()
	if len(dropped) != 1 || dropped[0].Kind != dce.Instance || dropped[0].Name != "C" {
		t.Fatalf("dropped %v, want the OBJ line c", dropped)
	}
	want := []byte{0x00, 0xC2, 0x01}
	if got := def.Image[0x148:0x14B]; !bytes.Equal(got, want) {
		t.Fatalf("the default build's bytes $148 to $14A are % X, want % X", got, want)
	}
	if got := out.Result.Image[0x148:0x14B]; !bytes.Equal(got, want) {
		t.Errorf("bytes $148 to $14A are % X under removal, % X by default", got, want)
	}
	if len(out.Result.Image) >= len(def.Image) {
		t.Errorf("the image is %d bytes under removal, %d by default: the child's code is still in it",
			len(out.Result.Image), len(def.Image))
	}
	if want := programBytes(t, def); out.Bytes != want {
		t.Errorf("the sizes without removal are %+v, the default build's %+v", out.Bytes, want)
	}
}

// TestPruneKeyMismatch: an object to which the emit compile gives another key
// than the analysis compile gave it stops the compile with an internal error
// naming the object, and nothing of the compile is kept.
func TestPruneKeyMismatch(t *testing.T) {
	dir := treeIn(t, files{
		"top.spin2":   "OBJ\n  c : \"child\"\nPUB main() : r\n  r := c.go()\n",
		"child.spin2": "PUB go() : r\n  r := 1\nPUB spare() : r\n  r := 2\n",
	})
	p := compile.NewProgram(topIn(t, dir))
	p.SetRekey(func(name string, key dce.Key) dce.Key {
		if name == "child.spin2" {
			return "f00d" + key
		}
		return key
	})
	out, err := prune.Run(p)
	if _, ok := errors.AsType[*prune.InternalError](err); !ok {
		t.Fatalf("error %v, want an internal error", err)
	}
	if msg := err.Error(); !strings.Contains(msg, "the emit compile gave object child.spin2 the key f00d") ||
		!strings.Contains(msg, ", the analysis compile ") {
		t.Errorf("message %q does not name the object and the two keys", msg)
	}
	if out.Result != nil || out.Used != nil {
		t.Errorf("the outcome %+v is kept after the error", out)
	}
}

// TestPruneLimitsStillExceeded: a program that removal does not bring within
// a limit the analysis leaves unchecked fails as the default compile of what
// it keeps does, with that compile's message, not an internal error.
func TestPruneLimitsStillExceeded(t *testing.T) {
	many := numbered("  debug(\"record %d\")\n", 0, 300)
	for _, tc := range []struct {
		name       string
		orig, hand files
		set        []func(*compile.Options)
		want       string
	}{
		{"the hub", files{"top.spin2": "PUB main() | a\n  a := @big\nDAT\n" + hubTable + "DAT\ndead    long 5\n"},
			files{"top.spin2": "PUB main() | a\n  a := @big\nDAT\n" + hubTable}, nil, "exceeds 512KB hub RAM"},
		{"the DEBUG data", files{"top.spin2": debugClock + "PUB main()\n  all()\nPRI all()\n" + many + "PRI dead()\n  debug(\"gone\")\n"},
			files{"top.spin2": debugClock + "PUB main()\n  all()\nPRI all()\n" + many},
			[]func(*compile.Options){withDebug}, "DEBUG data is too long"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, want := plain(t, tc.hand, tc.set...)
			if want == nil || !strings.Contains(want.Error(), tc.want) {
				t.Fatalf("the pruned source: %v, want %q", want, tc.want)
			}
			out, err := pruned(t, treeIn(t, tc.orig), tc.set...)
			if _, internal := errors.AsType[*prune.InternalError](err); internal || err == nil || err.Error() != want.Error() {
				t.Errorf("error %v, want %q as the program's own", err, want)
			}
			if out.Result != nil {
				t.Error("a result is kept after the error")
			}
		})
	}
}

// TestPruneDeferred: the limits the analysis leaves unchecked are the ones
// the emit compile defers, and no other error is.
func TestPruneDeferred(t *testing.T) {
	p := compile.NewProgram(compile.Options{}, nil)
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{&compile.Error{Msg: string(errtext.HubExceeded(1))}, true},
		{&compile.Error{Msg: string(errtext.HubExceeded(70000))}, true},
		{errtext.HubExceeded(9), true},
		{&compile.Error{Msg: string(errtext.DebugDataFull)}, true},
		{&compile.Error{Msg: string(errtext.DebugRecordsFull)}, true},
		{&compile.Error{Msg: string(errtext.DebugDataTooLong)}, true},
		{&compile.Error{Msg: string(errtext.DebugStackTooLong)}, false},
		{&compile.Error{Msg: string(errtext.HubExceeded(1)) + "!"}, false},
		{&compile.Error{Msg: "Program requirement exceeds 512KB hub RAM by many bytes"}, false},
		{&compile.Error{Msg: string(errtext.ObjectVarSpace)}, false},
		{errors.New(string(errtext.DebugDataFull)), false},
	} {
		if got := p.Deferred(tc.err); got != tc.want {
			t.Errorf("Deferred(%q) = %t, want %t", tc.err, got, tc.want)
		}
	}
}

// TestPruneAnalysisError: a program that does not compile fails under
// removal as it does by default, with the default compile's error.
func TestPruneAnalysisError(t *testing.T) {
	dir := treeIn(t, files{"top.spin2": "PUB main()\n  nosuch := 1\n"})
	_, want := compileIn(t, dir)
	if want == nil {
		t.Fatal("the default compile compiled")
	}
	out, err := pruned(t, dir)
	if _, ok := errors.AsType[*compile.Error](err); !ok || err.Error() != want.Error() {
		t.Errorf("error %v, want the default compile's %v", err, want)
	}
	if out.Result != nil {
		t.Error("a result is kept after the error")
	}
}

// TestPruneGuard: a $ read outside a DAT block, in a VAR block or in a PUB's
// local variables (pnut-ts 1.55.13 takes a $ there, and refuses one as a
// term of a method's code, m172), turns removal off: the program is compiled
// as by default, and the reads are named. A $ in a DAT block does not.
func TestPruneGuard(t *testing.T) {
	const dead = "PRI dead() : r\n  r := 9\n"
	for _, tc := range []struct {
		name string
		src  string
		at   []int
	}{
		{"VAR", "VAR\n  long buf[$ + 1]\nPUB main()\n  buf[0] := 1\n" + dead, []int{2}},
		{"PUB", "PUB main() : r | long buf[$ + 1]\n  buf[0] := 3\n  r := buf[0]\n" + dead, []int{1}},
		{"VAR and PUB", "VAR\n  long v[$ + 1]\nPUB main() : r | long buf[$ + 1]\n  r := v[0]\n" + dead, []int{2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := treeIn(t, files{"top.spin2": tc.src})
			def, err := compileIn(t, dir)
			if err != nil {
				t.Fatalf("the default compile: %v", err)
			}
			out, err := pruned(t, dir)
			if err != nil {
				t.Fatalf("the compile under removal: %v", err)
			}
			if out.Off != prune.Guarded || out.Used != nil {
				t.Fatalf("off %d, mark %v: want guarded, unmarked", out.Off, out.Used)
			}
			var want []dce.Pos
			for _, line := range tc.at {
				want = append(want, dce.Pos{File: "top.spin2", Line: line})
			}
			if !slices.Equal(out.Guards, want) {
				t.Errorf("guards %v, want %v", out.Guards, want)
			}
			if !bytes.Equal(out.Result.Object(), def.Object()) || !bytes.Equal(out.Result.Image, def.Image) {
				t.Errorf("the guarded program is not the default build: %d bytes, %d by default",
					len(out.Result.Image), len(def.Image))
			}
		})
	}

	t.Run("DAT", func(t *testing.T) {
		out := samePruned(t,
			files{"top.spin2": "PUB main() | a\n  a := @tbl\n" + dead + "DAT\ntbl     long $, $ + 4\n"},
			files{"top.spin2": "PUB main() | a\n  a := @tbl\nDAT\ntbl     long $, $ + 4\n"})
		if len(out.Guards) != 0 {
			t.Errorf("guards %v for a $ in DAT", out.Guards)
		}
	})
}

// TestPruneTwoLinesOneKey: of two OBJ lines of one object, one used for its
// constants alone and one for a method, the first is dropped and takes no
// instance, and the object of the second keeps the methods the two lines
// together use.
func TestPruneTwoLinesOneKey(t *testing.T) {
	kid := "CON\n  K = 7\nPUB go() : r\n  r := K\nPUB spare() : r\n  r := 2\n"
	out := samePruned(t, files{
		"top.spin2": "OBJ\n  a : \"kid\"\n  b : \"kid\"\nPUB main() : r\n  r := b.go() + a.K\n",
		"kid.spin2": kid,
	}, files{
		"top.spin2": "OBJ\n  b : \"kid\"\nPUB main() : r\n  r := b.go() + 7\n",
		"kid.spin2": "CON\n  K = 7\nPUB go() : r\n  r := K\n",
	})
	if dropped := out.Used.Dropped(); len(dropped) != 1 || dropped[0].Name != "A" {
		t.Errorf("dropped %v, want the line a", dropped)
	}
}

// folderObjects finds each OBJ file name in the folder the program sets for
// it, as a search of several folders finds a name in the first that holds it.
type folderObjects struct {
	*diskObjects
	at map[string]string // the file's path by the name the OBJ line gives
}

func (f folderObjects) Find(name string) (string, error) {
	if spec, ok := f.at[name]; ok {
		return spec, nil
	}
	return f.diskObjects.Find(name)
}

// TestPruneOneKeyTwoFiles: two files of one name and one text, found in two
// folders, are one object to the analysis, each declared at its own lines;
// the first file's declarations stand, and the program is marked and
// compiled with what it keeps.
func TestPruneOneKeyTwoFiles(t *testing.T) {
	kid := "PUB go() : r\n  r := 1\nPUB spare() : r\n  r := 2\n"
	dir := treeIn(t, files{
		"top.spin2":  "OBJ\n  a : \"mida\"\n  b : \"midb\"\nPUB main() : r\n  r := a.go() + b.go()\n",
		"mida.spin2": "OBJ\n  k : \"kid\"\nPUB go() : r\n  r := k.go()\n",
		"midb.spin2": "OBJ\n  k : \"kidinc\"\nPUB go() : r\n  r := k.go() + 1\n",
		"kid.spin2":  kid,
	})
	if err := os.Mkdir(filepath.Join(dir, "inc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inc", "kid.spin2"), []byte(kid), 0o644); err != nil {
		t.Fatal(err)
	}
	opts, toks := topIn(t, dir)
	disk := opts.Objects.(*diskObjects)
	opts.Objects = folderObjects{diskObjects: disk, at: map[string]string{"kidinc.spin2": "inc/kid.spin2"}}
	opts.Analysis = &compile.Analysis{FileName: func(id int) string {
		doc, _ := disk.reg.ByID(id)
		return doc.Path
	}}
	out, err := prune.Run(compile.NewProgram(opts, toks))
	if err != nil {
		t.Fatalf("the compile under removal: %v", err)
	}
	if out.Off != prune.Applied {
		t.Fatalf("removal not applied: %d", out.Off)
	}
	def, err := compileIn(t, dir, func(o *compile.Options) { o.Objects = opts.Objects })
	if err != nil {
		t.Fatalf("the default compile: %v", err)
	}
	if len(out.Result.Image) >= len(def.Image) {
		t.Errorf("the image is %d bytes under removal, %d by default: nothing removed", len(out.Result.Image), len(def.Image))
	}
}
