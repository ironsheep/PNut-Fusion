package prunetree

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cli"
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	dceprune "github.com/ironsheep/PNut-Fusion/internal/dce/prune"
)

// image compiles the top source of the folder dir with the options args and
// returns the image the build writes, which it keeps out of dir.
func image(t *testing.T, dir, top string, args ...string) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), "image")
	argv := append([]string{"-q", "-o", out}, args...)
	argv = append(argv, top)
	var stdout, stderr bytes.Buffer
	code := cli.Run(argv, cli.Env{Stdout: &stdout, Stderr: &stderr, Version: "test", WorkDir: dir, Clock: time.Now})
	if code != 0 {
		t.Fatalf("compile %s in %s with %v: exit %d\n%s%s", top, dir, args, code, stdout.String(), stderr.String())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// pruneCase prunes the program of cfg into a folder of its own, and compiles
// the original under removal and the written program without it, each with the
// options args. It returns what was written and the two images.
func pruneCase(t *testing.T, cfg Config, args ...string) (res *Result, removal, written []byte) {
	t.Helper()
	cfg.Out = filepath.Join(t.TempDir(), "pruned")
	res, err := Prune(cfg)
	if err != nil {
		t.Fatalf("prune %s: %v", cfg.Top, err)
	}
	if res.Off != "" {
		t.Fatalf("removal not applied to %s: %s", cfg.Top, res.Off)
	}
	top := filepath.Base(cfg.Top)
	removalArgs := []string{"-u"}
	for _, dir := range cfg.Includes {
		removalArgs = append(removalArgs, "-I", dir)
	}
	removal = image(t, filepath.Dir(cfg.Top), top, append(removalArgs, args...)...)
	written = image(t, cfg.Out, top, append(append([]string{}, res.Args...), args...)...)
	return res, removal, written
}

// kinds counts the removals written by kind.
func kinds(res *Result) map[string]int {
	n := make(map[string]int)
	for _, it := range res.Removed {
		n[it.Node.Kind.String()]++
	}
	return n
}

// tree writes files to a new folder and returns the path of its file top.
func tree(t *testing.T, top string, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, top)
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const corpus = "../../../../testdata"

// TestPrunedProgramMakesTheBytesOfRemoval: on programs of the corpus that drop
// an object, a method and a VAR statement, the written program compiled without
// removal is the original compiled with it, byte for byte.
func TestPrunedProgramMakesTheBytesOfRemoval(t *testing.T) {
	lib := filepath.Join(corpus, "p1/PROGRAMS/lib")
	for _, c := range []struct {
		name string
		cfg  Config
	}{
		{"P2 OctoSerial", Config{Top: filepath.Join(corpus, "p2/LARGE-tests/OctoSerial/demo_octoSystem.spin2")}},
		{"P2 HUB75", Config{Top: filepath.Join(corpus, "p2/LARGE-tests/HUB75/demo_hub75_7seg.spin2")}},
		{"P2 PnlLtMeas", Config{Top: filepath.Join(corpus, "p2/LARGE-tests/PnlLtMeas/isp_hub75_panel.spin2")}},
		{"P1 LRFCam", Config{Top: filepath.Join(corpus, "p1/PROGRAMS/LRFCam_LRF_Game_Boy_Printer__LRFCam_OVM7690_1.0/LRFCam_OVM7690.spin"), Includes: []string{lib}}},
		{"P1 JET", Config{Top: filepath.Join(corpus, "p1/PROGRAMS/JET_Engine_Tile_Sprite_driver__JETENGN2/JET_v02.spin"), Includes: []string{lib}}},
		{"P1 PropBOE", Config{Top: filepath.Join(corpus, "p1/PROGRAMS/Servos_and_Encoders_Calibration/PropBOE MicroSD.spin"), Includes: []string{lib}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, removal, written := pruneCase(t, c.cfg)
			n := kinds(res)
			for _, kind := range []string{"object", "method", "VAR statement"} {
				if n[kind] == 0 {
					t.Errorf("the program drops no %s: %v", kind, n)
				}
			}
			if !bytes.Equal(removal, written) {
				t.Errorf("the written program makes %d bytes, the original under removal %d, and they differ", len(written), len(removal))
			}
		})
	}
}

const p2Top = `{Spin2_v45}
CON
  _clkfreq = 160_000_000
  LIMIT = dead.BIGNUM + 1

OBJ
  dead : "dead"
  live : "live"

VAR
  long used, unused1, unused2[4]
  byte flag, spare
  dead.point pt

DAT
  org 0
    nop
  pad  long 0

PUB main() | v
  used := LIMIT + live.twice(2)
  v := dead.FRACT
  flag := 1
  v := dead.MINUS
  v := dead.THIRD
  v := sizeof(dead.point)
  debug("hi")

PRI neverCalled()
  used := 7
  live.twice(1)

PUB alsoNever(x) : r
  r := x
`

const p2Dead = `{Spin2_v45}
CON
  DOWNLOAD_BAUD = 115_200
  BIGNUM = 41
  FRACT = 3.14159
  MINUS = -2.5
  THIRD = 1.0 /. 3.0
  STRUCT inner(word a, byte b[2])
  STRUCT point(long x, inner pair[2], byte y[3], word z.lo[3..0].hi[7])

PUB nothing() : r
  r := 1
`

const p2Live = `PUB twice(n) : r
  r := n * 2

PUB unusedHere() : r
  r := 0
`

// TestPrunedP2Constants: what a dropped P2 object supplied is written into the
// object that declared it, so the program makes the bytes of removal: an
// integer, floats to their exact bits (one of them a quotient no literal
// reads as), a structure of nested structures, arrays and bitfields, the
// DOWNLOAD_BAUD, and a VAR line of several names split.
func TestPrunedP2Constants(t *testing.T) {
	top := tree(t, "top.spin2", map[string]string{"top.spin2": p2Top, "dead.spin2": p2Dead, "live.spin2": p2Live})
	for _, args := range [][]string{nil, {"-d"}} {
		res, removal, written := pruneCase(t, Config{Top: top}, args...)
		if !bytes.Equal(removal, written) {
			t.Errorf("with %v the written program makes %d bytes, removal %d, and they differ", args, len(written), len(removal))
		}
		_ = res
	}
	cfg := Config{Top: top, Out: filepath.Join(t.TempDir(), "pruned")}
	if _, err := Prune(cfg); err != nil {
		t.Fatal(err)
	}
	got := read(t, cfg.Out, "top.spin2")
	for _, want := range []string{
		"  BIGNUM = 41\n",
		"  FRACT = 3.14159e+00\n",
		"  MINUS = -2.5e+00\n",
		"  DOWNLOAD_BAUD = 115200\n",
		"STRUCT POINT(",
		"\n  long used\n  byte flag\n",
		"LIMIT = BIGNUM + 1",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the written top.spin2 lacks %q:\n%s", want, got)
		}
	}
	for _, gone := range []string{"unused1", "spare", "dead.", "neverCalled", "alsoNever", "DAT"} {
		if strings.Contains(got, gone) {
			t.Errorf("the written top.spin2 still holds %q:\n%s", gone, got)
		}
	}
}

const p1Top = `CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000
  LIMIT = dead#BIGNUM + 1

OBJ
  dead : "dead"
  live : "live"

VAR
  long used, unused1, unused2[4]
  byte flag, spare

DAT
  org 0
  start  mov a, b
  a      long 0
  b      long 0

PUB main | v
  used := LIMIT + live.twice(2)
  v := dead#FRACT
  flag := 1
  v := dead#MINUS
  v := dead#NEGINT
  v := dead#THIRD

PRI neverCalled
  used := 7
  live.twice(1)

PUB alsoNever(x)
  return x
`

const p1Dead = `CON
  BIGNUM = 41
  FRACT = 3.14159
  MINUS = -2.5
  NEGINT = -7
  THIRD = 1.0 / 3.0

PUB nothing
  return 1
`

const p1Live = `PUB twice(n)
  return n * 2

PUB unusedHere
  return 0
`

// TestPrunedP1Constants: the same for P1: integers, one of them negative,
// floats to their exact bits, and a VAR line of several names split.
func TestPrunedP1Constants(t *testing.T) {
	top := tree(t, "top.spin", map[string]string{"top.spin": p1Top, "dead.spin": p1Dead, "live.spin": p1Live})
	_, removal, written := pruneCase(t, Config{Top: top})
	if !bytes.Equal(removal, written) {
		t.Errorf("the written program makes %d bytes, removal %d, and they differ", len(written), len(removal))
	}
	cfg := Config{Top: top, Out: filepath.Join(t.TempDir(), "pruned")}
	if _, err := Prune(cfg); err != nil {
		t.Fatal(err)
	}
	got := read(t, cfg.Out, "top.spin")
	for _, want := range []string{"  FRACT = 3.14159e+00\n", "  MINUS = -2.5e+00\n", "  NEGINT = $FFFFFFF9\n", "\n  long used\n  byte flag\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the written top.spin lacks %q:\n%s", want, got)
		}
	}
}

// TestPruneRefusesAnUnwritableConstruct: a removal the tool has no source form
// for stops with an error that names the construct, and writes nothing.
func TestPruneRefusesAnUnwritableConstruct(t *testing.T) {
	top := tree(t, "top.spin2", map[string]string{
		"top.spin2": "VAR\n  long used, ...\n       spare\n\nPUB main()\n  used := 1\n",
	})
	out := filepath.Join(t.TempDir(), "pruned")
	res, err := Prune(Config{Top: top, Out: out})
	var u *dceprune.UnwritableError
	if !errors.As(err, &u) {
		t.Fatalf("prune: %v (result %v), want an *UnwritableError", err, res)
	}
	if !strings.Contains(u.Construct, "SPARE") || !strings.Contains(err.Error(), "top.spin2:3") {
		t.Errorf("the error does not name the variable and its place: %v", err)
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Errorf("the output holds %d entries after the refusal", len(entries))
	}
}

// TestPruneKeptListsWhatTheProgramKeeps: the result lists the root and every
// method, object, variable and DAT region kept, apart from VAR statements, and
// what a pin alone keeps carries its cause.
func TestPruneKeptListsWhatTheProgramKeeps(t *testing.T) {
	top := tree(t, "top.spin2", map[string]string{
		"top.spin2":  "VAR\n  long first, second\nVAR\n  long unused\n\nOBJ\n  live : \"live\"\n\nPUB main() | i\n  i := @first\n  live.go()\n\nPRI dead()\n  second := 1\n",
		"live.spin2": "PUB go()\n",
	})
	res, err := Prune(Config{Top: top, Out: filepath.Join(t.TempDir(), "pruned")})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, k := range res.Kept {
		got = append(got, k.Node.Kind.String()+" "+k.Node.Name)
		if k.Node == res.Root && len(k.By) != 0 {
			t.Errorf("the root is kept by %v", k.By)
		}
	}
	want := []string{"method MAIN", "object LIVE", "variable FIRST", "variable SECOND", "method GO"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("kept %q, want %q", got, want)
	}
	if res.Root.Kind != dce.Method || res.Root.Name != "MAIN" {
		t.Errorf("the root is %v", res.Root)
	}
	for _, k := range res.Kept {
		if k.Node.Name == "SECOND" && len(k.By) == 0 {
			t.Error("the variable the pin on its neighbour keeps is listed as kept by code")
		}
	}
}

// TestPruneWithoutDeletesOneMoreItem: a node named in Without is deleted as well,
// together with what only it kept, and the tree written then lacks what the code
// that uses it names. With Unpinned a pin that keeps it whole beside another no
// longer keeps it.
func TestPruneWithoutDeletesOneMoreItem(t *testing.T) {
	top := tree(t, "top.spin2", map[string]string{
		"top.spin2": "VAR\n  long first, second\n\nPUB main() | i\n  i := @first\n  second := i\n",
	})
	root := func() dce.Node {
		res, err := Prune(Config{Top: top, Out: filepath.Join(t.TempDir(), "pruned")})
		if err != nil {
			t.Fatal(err)
		}
		return res.Root
	}()
	second := dce.VariableNode(root.Key, "SECOND")

	res, err := Prune(Config{Top: top, Out: filepath.Join(t.TempDir(), "tight"), Without: &second})
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(res.Removed, func(it dce.Item) bool { return it.Node == second }) {
		t.Error("the pin on FIRST keeps SECOND, and it is deleted")
	}

	out := filepath.Join(t.TempDir(), "loose")
	res, err = Prune(Config{Top: top, Out: out, Without: &second, Unpinned: true})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(res.Removed, func(it dce.Item) bool { return it.Node == second }) {
		t.Fatalf("SECOND is not deleted: %+v", res.Removed)
	}
	got := read(t, out, "top.spin2")
	if strings.Contains(got, "long first, second") || !strings.Contains(got, "second := i") {
		t.Errorf("the tree is %q: the declaration should lose SECOND and the code still name it", got)
	}
}

// TestPruneAdjustAddsARecord: a record added through Adjust keeps what it names,
// and is held to Without as the compile's own are.
func TestPruneAdjustAddsARecord(t *testing.T) {
	top := tree(t, "top.spin2", map[string]string{"top.spin2": "PUB main()\n\nPRI idle()\n"})
	adjust := func(add Recorder, root dce.Node) {
		add.AddEdge(dce.Edge{Kind: dce.Call, From: root, To: dce.MethodNode(root.Key, "IDLE")})
	}
	res, err := Prune(Config{Top: top, Out: filepath.Join(t.TempDir(), "kept"), Adjust: adjust})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 0 {
		t.Errorf("removed %+v, though a record names IDLE", res.Removed)
	}
	idle := dce.MethodNode(res.Root.Key, "IDLE")
	res, err = Prune(Config{Top: top, Out: filepath.Join(t.TempDir(), "without"), Adjust: adjust, Without: &idle})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 1 || res.Removed[0].Node != idle {
		t.Errorf("removed %+v, want IDLE", res.Removed)
	}
}

// TestPruneCopiesAProgramRemovalDoesNotApplyTo: a program with no method to
// start from is written as it is.
func TestPruneCopiesAProgramRemovalDoesNotApplyTo(t *testing.T) {
	top := tree(t, "top.spin2", map[string]string{"top.spin2": "DAT\n  org 0\n  nop\n"})
	out := filepath.Join(t.TempDir(), "pruned")
	res, err := Prune(Config{Top: top, Out: out})
	if err != nil {
		t.Fatal(err)
	}
	if res.Off == "" || len(res.Files) != 0 {
		t.Errorf("result %+v, want removal off and no file written", res)
	}
	if got := read(t, out, "top.spin2"); got != "DAT\n  org 0\n  nop\n" {
		t.Errorf("the copy is %q", got)
	}
}
