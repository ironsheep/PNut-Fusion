package layout_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	model "github.com/ironsheep/PNut-Fusion/internal/layout"
	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// The layout the compiler builds from the final image and its record, checked
// against the independent decode of the same image (mapcheck) and against the
// shape each program was built to have. The layout comes from the compile
// itself, in process: Result.Layout.

const (
	shapesRel = "p2/MAP-tests/shapes"
	specRel   = "p2/MAP-tests/spec-example"
)

var specFiles = []string{"map_demo.spin2", "demo_led.spin2", "demo_motor.spin2", "demo_buf.spin2"}

// run is a program compiled, with its layout and what the independent decode
// reads of its listing.
type run struct {
	c      *testkit.Compiled
	input  layout.Input
	layout *model.Layout
	raw    mapcheck.RawImage
}

func compileIn(t testing.TB, dir, top string, debug bool) run {
	t.Helper()
	c := testkit.Compile(t, dir, top, debug)
	l, err := c.Result.Layout()
	if err != nil {
		t.Fatalf("%s: %v", top, err)
	}
	// The layout depends on nothing but its input.
	again, err := layout.Build(c.Result.Record)
	if err != nil || !reflect.DeepEqual(l, again) {
		t.Fatalf("%s: building the layout twice gives two layouts (error %v)", top, err)
	}
	raw, err := mapcheck.ParseListingImage(c.Listing())
	if err != nil {
		t.Fatalf("%s: %v", top, err)
	}
	return run{c: c, input: c.Result.Record, layout: l, raw: raw}
}

func loadShapes(t testing.TB) []*mapcheck.Shape {
	t.Helper()
	shapes, err := mapcheck.LoadShapes(testkit.Corpus(t, shapesRel))
	if err != nil {
		t.Fatal(err)
	}
	return shapes
}

func shape(t testing.TB, name string) *mapcheck.Shape {
	t.Helper()
	for _, s := range loadShapes(t) {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no shape %s", name)
	return nil
}

func compileShape(t testing.TB, s *mapcheck.Shape) run {
	t.Helper()
	return compileIn(t, testkit.StageFiles(t, shapesRel, s.Files...), s.Top, false)
}

func compileSpec(t testing.TB) run {
	t.Helper()
	return compileIn(t, testkit.StageFiles(t, specRel, specFiles...), "map_demo.spin2", false)
}

// compare is every disagreement between a layout and the decoder's reading of
// the same image.
func compare(l *model.Layout, p *mapcheck.Program) []string {
	var problems []string
	same := func(what string, ours, theirs any) {
		if !reflect.DeepEqual(ours, theirs) {
			problems = append(problems, fmt.Sprintf("%s: layout %v decoder %v", what, ours, theirs))
		}
	}
	same("image bytes", l.ImageBytes, p.ImageLength)
	same("top VAR base", l.TopVarBase, p.TopVarBase)
	same("VAR bytes", l.VarBytes, p.VarSize)
	var ourPaths, theirPaths [][]int
	for _, in := range l.Instances {
		ourPaths = append(ourPaths, in.SlotPath)
	}
	for _, in := range p.Instances {
		theirPaths = append(theirPaths, in.Path)
	}
	same("instance slot paths", ourPaths, theirPaths)
	for i := range min(len(l.Instances), len(p.Instances)) {
		ours, theirs := l.Instances[i], p.Instances[i]
		same(ours.Path+" code base", ours.CodeBase, theirs.CodeBase)
		same(ours.Path+" VAR base", ours.VarBase, theirs.VarBase)
		same(ours.Path+" VAR offset", ours.VarOffset, theirs.VarOffset)
		same(ours.Path+" VAR extent", ours.VarExtent, theirs.VarExtent)
		same(ours.Path+" own VAR", ours.VarBytes, theirs.OwnVar)
	}
	var ourBases, theirBases []int
	for _, img := range l.Images {
		ourBases = append(ourBases, img.Base)
	}
	for _, img := range p.Images {
		theirBases = append(theirBases, img.Base)
	}
	same("image bases", ourBases, theirBases)
	for i := range min(len(l.Images), len(p.Images)) {
		ours, theirs := l.Images[i], p.Images[i]
		name := fmt.Sprintf("image #%d", ours.Number)
		same(name+" number", ours.Number, i+1)
		same(name+" size", ours.Size, theirs.Size)
		same(name+" header bytes", ours.HeaderBytes, theirs.HeaderBytes)
		var ourSlots, theirSlots [][2]int
		for _, s := range ours.Slots {
			ourSlots = append(ourSlots, [2]int{s.CodeOffset, s.VarOffset})
		}
		for _, s := range theirs.Slots {
			theirSlots = append(theirSlots, [2]int{s.CodeOffset, s.VarOffset})
		}
		same(name+" slots", ourSlots, theirSlots)
		var ourMethods, theirMethods []int
		for _, m := range ours.Methods {
			ourMethods = append(ourMethods, m.Offset)
		}
		for _, m := range theirs.Methods {
			theirMethods = append(theirMethods, m.Offset)
		}
		same(name+" method offsets", ourMethods, theirMethods)
		var ourUsers [][]int
		for _, u := range ours.Users {
			ourUsers = append(ourUsers, u.SlotPath)
		}
		same(name+" users", ourUsers, theirs.InstancePaths)
	}
	return problems
}

func readLongAt(img []byte, at int) uint32 { return binary.LittleEndian.Uint32(img[at:]) }

// datOf is the DAT symbols of the compile this instance ran, not the image's
// union.
func datOf(in *model.Instance) []model.DatSymbol {
	for _, v := range in.Image.Variants {
		if slices.Contains(v.Users, in) {
			return v.Symbols.Dat
		}
	}
	return nil
}

// compareShape is every disagreement between a layout and a shape's
// constructed tree.
func compareShape(l *model.Layout, input layout.Input, s *mapcheck.Shape) []string {
	expected := s.Instances()
	if len(expected) != len(l.Instances) {
		return []string{fmt.Sprintf("instance count: layout %d expected %d", len(l.Instances), len(expected))}
	}
	var problems []string
	for i, want := range expected {
		got := l.Instances[i]
		label := want.Name
		if label == "" {
			label = "(top)"
		}
		check := func(what string, ours, theirs any) {
			if !reflect.DeepEqual(ours, theirs) {
				problems = append(problems, fmt.Sprintf("%s %s: layout %v expected %v", label, what, ours, theirs))
			}
		}
		check("path", got.Path, label)
		check("source", got.Source, want.Node.Source)
		var ours, theirs [][2]any
		for _, o := range got.Overrides {
			ours = append(ours, [2]any{o.Name, o.Bits})
		}
		for _, o := range want.Node.Overrides {
			theirs = append(theirs, [2]any{o.Name, o.Bits})
		}
		check("overrides", ours, theirs)
		check("own VAR", got.VarBytes, want.Node.VarOwnSize)
		check("VAR extent", got.VarExtent, want.Node.VarTotal)
		var ourVars, wantVars [][4]any
		for _, v := range got.VarSymbols {
			ourVars = append(ourVars, [4]any{v.Name, v.Type, v.Offset, v.Size})
		}
		for _, v := range want.Node.Var {
			wantVars = append(wantVars, [4]any{v.Name, strings.Fields(v.Type)[0], v.Offset, v.Size})
		}
		check("VAR symbols", ourVars, wantVars)
		for _, m := range want.Node.Dat {
			j := slices.IndexFunc(datOf(got), func(d model.DatSymbol) bool { return d.Name == m.Name })
			if j < 0 {
				problems = append(problems, fmt.Sprintf("%s DAT %s: not in this instance's symbols", label, m.Name))
				continue
			}
			at := got.Image.Base + datOf(got)[j].Offset
			if at < got.Image.Base || at+4 > got.Image.Base+got.Image.Size {
				problems = append(problems, fmt.Sprintf("%s DAT %s: address $%x outside its image", label, m.Name, at))
				continue
			}
			check("DAT "+m.Name+" value", readLongAt(input.Image, at), m.Bits())
		}
	}
	return problems
}

func TestTheMatrixHasEveryShape(t *testing.T) {
	shapes := loadShapes(t)
	if len(shapes) < 26 {
		t.Errorf("%d shapes, want at least 26", len(shapes))
	}
	spin, pasm, failing := 0, 0, 0
	for _, s := range shapes {
		switch {
		case s.CompileError != nil:
			failing++
		case s.Kind == "spin":
			spin++
		case s.Kind == "pasm":
			pasm++
		}
	}
	if spin+pasm+failing != len(shapes) {
		t.Errorf("%d spin, %d pasm and %d failing shapes of %d", spin, pasm, failing, len(shapes))
	}
}

func TestSpinShapesMatchTheDecoderAndTheTree(t *testing.T) {
	for _, s := range loadShapes(t) {
		if s.CompileError != nil || s.Kind != "spin" {
			continue
		}
		t.Run(s.Name, func(t *testing.T) {
			r := compileShape(t, s)
			p := mapcheck.Decode(r.raw)
			if len(p.Problems) > 0 {
				t.Fatalf("decode: %v", p.Problems)
			}
			problems := compare(r.layout, p)
			if len(problems) > 0 {
				problems = append(problems, p.Describe())
			}
			problems = append(problems, compareShape(r.layout, r.input, s)...)
			if len(problems) > 0 {
				t.Error(strings.Join(problems, "\n"))
			}
		})
	}
}

func TestPasmShapesAreOneImageWithTheirDatAtTheExpectedOffsets(t *testing.T) {
	for _, s := range loadShapes(t) {
		if s.CompileError != nil || s.Kind != "pasm" {
			continue
		}
		t.Run(s.Name, func(t *testing.T) {
			r := compileShape(t, s)
			l := r.layout
			if !l.Pasm || len(l.Instances) != 0 || len(l.Images) != 1 || l.ImageBytes != s.ImageLength || l.VarBytes != 0 {
				t.Fatalf("layout: pasm %v, %d instances, %d images, %d bytes, %d VAR", l.Pasm, len(l.Instances), len(l.Images), l.ImageBytes, l.VarBytes)
			}
			for _, m := range s.Dat {
				i := slices.IndexFunc(l.Images[0].Symbols.Dat, func(d model.DatSymbol) bool { return d.Name == m.Name })
				if i < 0 {
					t.Fatalf("no DAT symbol %s", m.Name)
				}
				d := l.Images[0].Symbols.Dat[i]
				if d.Offset != m.Offset || readLongAt(r.input.Image, d.Offset) != m.Bits() {
					t.Errorf("%s at %d holds %#x, want %d and %s", m.Name, d.Offset, readLongAt(r.input.Image, d.Offset), m.Offset, m.Value)
				}
			}
		})
	}
}

func TestSpecExample(t *testing.T) {
	r := compileSpec(t)
	l := r.layout
	if problems := compare(l, mapcheck.Decode(r.raw)); len(problems) > 0 {
		t.Fatal(strings.Join(problems, "\n"))
	}
	if l.Declarations != 5 || l.ImageBytes != 284 || l.VarBytes != 80 {
		t.Errorf("declarations %d, image %d, VAR %d; want 5, 284, 80", l.Declarations, l.ImageBytes, l.VarBytes)
	}

	type imageRow struct {
		Number, Base, Size int
		Sources, Users     string
	}
	var images []imageRow
	for _, img := range l.Images {
		var users []string
		for _, u := range img.Users {
			users = append(users, u.Path)
		}
		images = append(images, imageRow{img.Number, img.Base, img.Size, strings.Join(img.Sources, ","), strings.Join(users, ",")})
	}
	wantImages := []imageRow{
		{1, 0x00000, 114, "map_demo.spin2", "(top)"},
		{2, 0x00074, 31, "demo_led.spin2", "LED[0],LED[1],LED[2]"},
		{3, 0x00094, 29, "demo_motor.spin2", "LEFT,RIGHT"},
		{4, 0x000b4, 36, "demo_buf.spin2", "LEFT.LOG,RIGHT.LOG"},
		{5, 0x000d8, 65, "demo_buf.spin2", "TRACE"},
	}
	if !slices.Equal(images, wantImages) {
		t.Errorf("images %v, want %v", images, wantImages)
	}

	type instRow struct {
		Path           string
		VarBase, Bytes int
	}
	var insts []instRow
	for _, in := range l.Instances {
		insts = append(insts, instRow{in.Path, in.VarBase, in.VarBytes})
	}
	wantInsts := []instRow{
		{"(top)", 0x0011c, 8}, {"LED[0]", 0x00124, 8}, {"LED[1]", 0x0012c, 8}, {"LED[2]", 0x00134, 8},
		{"LEFT", 0x0013c, 12}, {"LEFT.LOG", 0x00148, 8}, {"RIGHT", 0x00150, 12}, {"RIGHT.LOG", 0x0015c, 8}, {"TRACE", 0x00164, 8},
	}
	if !slices.Equal(insts, wantInsts) {
		t.Errorf("instances %v, want %v", insts, wantInsts)
	}

	top, led, bufSmall, bufLarge := l.Images[0], l.Images[1], l.Images[3], l.Images[4]
	type slotRow struct {
		Names      string
		Image, Var int
	}
	var slots []slotRow
	for _, s := range top.Slots {
		slots = append(slots, slotRow{strings.Join(s.Names, ","), s.Image.Number, s.VarOffset})
	}
	wantSlots := []slotRow{{"LED[0]", 2, 0x08}, {"LED[1]", 2, 0x10}, {"LED[2]", 2, 0x18}, {"LEFT", 3, 0x20}, {"RIGHT", 3, 0x34}, {"TRACE", 5, 0x48}}
	if !slices.Equal(slots, wantSlots) {
		t.Errorf("top slots %v, want %v", slots, wantSlots)
	}
	want := model.Symbols{
		Methods: []model.MethodSymbol{{Name: "MAIN", Index: 0, Offset: 0x4a}},
		Dat:     []model.DatSymbol{{Name: "VERSION", Type: "BYTE", Offset: 0x38}},
		Pasm:    []model.CogLabel{{Name: "BLINK", Cog: 0, Offset: 0x3a}},
	}
	if !reflect.DeepEqual(top.Symbols, want) {
		t.Errorf("top symbols %+v, want %+v", top.Symbols, want)
	}
	if want := []model.CogLabel{{Name: "FLIP", Cog: 0, Offset: 0x16}}; !reflect.DeepEqual(led.Symbols.Inline, want) {
		t.Errorf("led inline %+v, want %+v", led.Symbols.Inline, want)
	}
	if want := []model.DatSymbol{{Name: "BUFFER", Type: "BYTE", Offset: 0x08}, {Name: "TAIL", Type: "LONG", Offset: 0x0c}}; !slices.Equal(bufSmall.Symbols.Dat, want) {
		t.Errorf("small buffer %+v, want %+v", bufSmall.Symbols.Dat, want)
	}
	if want := []model.DatSymbol{{Name: "BUFFER", Type: "BYTE", Offset: 0x08}, {Name: "TAIL", Type: "LONG", Offset: 0x28}}; !slices.Equal(bufLarge.Symbols.Dat, want) {
		t.Errorf("large buffer %+v, want %+v", bufLarge.Symbols.Dat, want)
	}
	if want := []model.VarSymbol{{Name: "SPEED", Type: "LONG", Offset: 4, Size: 4}, {Name: "LIMIT", Type: "WORD", Offset: 8, Size: 2}}; !slices.Equal(l.Instances[4].VarSymbols, want) {
		t.Errorf("LEFT's variables %+v, want %+v", l.Instances[4].VarSymbols, want)
	}
	if want := []model.Override{{Name: "SIZE", Bits: 32}}; !slices.Equal(l.Instances[8].Overrides, want) {
		t.Errorf("TRACE's overrides %+v, want %+v", l.Instances[8].Overrides, want)
	}
}

// Two compiles of one file with different overrides are two variants, each
// with its own offsets.
func TestSymbolsBelongToTheCompileThatProducedThem(t *testing.T) {
	t.Run("S19 SIZE fork: each TAG is read inside its own image", func(t *testing.T) {
		r := compileShape(t, shape(t, "S19_dat_layout_fork"))
		find := func(path string) *model.Instance {
			for _, in := range r.layout.Instances {
				if in.Path == path {
					return in
				}
			}
			t.Fatalf("no instance %s", path)
			return nil
		}
		a, b := find("A"), find("B")
		if a.Image == b.Image {
			t.Fatal("A and B run one image")
		}
		tag := func(in *model.Instance) model.DatSymbol {
			for _, d := range datOf(in) {
				if d.Name == "TAG" {
					return d
				}
			}
			t.Fatalf("no TAG in %s", in.Path)
			return model.DatSymbol{}
		}
		tagA, tagB := tag(a), tag(b)
		if tagA.Offset == tagB.Offset {
			t.Error("the two TAGs are at one offset")
		}
		if a.Image.Base+tagA.Offset+4 > a.Image.Base+a.Image.Size {
			t.Error("A's TAG is outside A's image")
		}
		if got := readLongAt(r.input.Image, a.Image.Base+tagA.Offset); got != 0xda7f0004 {
			t.Errorf("A's TAG holds %#x", got)
		}
		if got := readLongAt(r.input.Image, b.Image.Base+tagB.Offset); got != 0xda7f0064 {
			t.Errorf("B's TAG holds %#x", got)
		}
	})

	t.Run("one image, three symbol sets: every distinct row is kept", func(t *testing.T) {
		dir := testkit.Dir(t, testkit.Files{
			"lab.spin2":      "CON K = 1\nDAT\nl1  BYTE  0[K]\nl2  BYTE  0[4-K]\nPUB get() : head\n  head := l1\n",
			"other.spin2":    "DAT\nfirst   BYTE  0[1]\nrest    BYTE  0[3]\nPUB get() : head\n  head := first\n",
			"variants.spin2": "{Spin2_v55}\nOBJ\n  a : \"lab\" | K = 1\n  b : \"lab\" | K = 3\n  c : \"other\"\nPUB main()\n  a.get()\n",
		})
		r := compileIn(t, dir, "variants.spin2", false)
		if problems := compare(r.layout, mapcheck.Decode(r.raw)); len(problems) > 0 {
			t.Fatal(strings.Join(problems, "\n"))
		}
		if len(r.layout.Images) != 2 {
			t.Fatalf("%d images, want 2", len(r.layout.Images))
		}
		shared := r.layout.Images[1]
		var users []string
		for _, u := range shared.Users {
			users = append(users, u.Path)
		}
		if shared.Size != 18 || !slices.Equal(users, []string{"A", "B", "C"}) || !slices.Equal(shared.Sources, []string{"lab.spin2", "other.spin2"}) {
			t.Errorf("shared image: size %d, users %v, sources %v", shared.Size, users, shared.Sources)
		}
		if len(shared.Variants) != 3 {
			t.Errorf("%d symbol variants, want 3", len(shared.Variants))
		}
		want := []model.DatSymbol{
			{Name: "FIRST", Type: "BYTE", Offset: 8}, {Name: "L1", Type: "BYTE", Offset: 8}, {Name: "L2", Type: "BYTE", Offset: 9},
			{Name: "REST", Type: "BYTE", Offset: 9}, {Name: "L2", Type: "BYTE", Offset: 11},
		}
		if !slices.Equal(shared.Symbols.Dat, want) {
			t.Errorf("DAT rows %+v, want %+v", shared.Symbols.Dat, want)
		}
		if want := []model.MethodSymbol{{Name: "GET", Index: 0, Offset: shared.Methods[0].Offset}}; !slices.Equal(shared.Symbols.Methods, want) {
			t.Errorf("method rows %+v, want %+v", shared.Symbols.Methods, want)
		}
		for _, in := range r.layout.Instances {
			if in.Path != "B" {
				continue
			}
			i := slices.IndexFunc(datOf(in), func(d model.DatSymbol) bool { return d.Name == "L2" })
			if i < 0 || datOf(in)[i].Offset != 11 {
				t.Errorf("B's L2: %+v", datOf(in))
			}
		}
		// Warm: the variants come back from the cache entries unchanged.
		fill, warm := withCache(t, dir, "variants.spin2", false)
		sameLayout(t, "fill", r, fill)
		sameLayout(t, "warm", r, warm)
	})
}

// The hub base is where the image sits in the downloaded program.
func TestHubBaseIsWhereTheImageSitsInTheDownload(t *testing.T) {
	check := func(t *testing.T, r run) int {
		t.Helper()
		bin := r.c.Result.Image
		base, n := r.layout.HubBase, len(r.input.Image)
		if len(bin) < base+n || !bytes.Equal(bin[base:base+n], r.input.Image) {
			t.Fatalf("the download does not hold the image at %d", base)
		}
		return base
	}

	t.Run("Spin, plain and with -d", func(t *testing.T) {
		dir := testkit.StageFiles(t, specRel, specFiles...)
		plain := check(t, compileIn(t, dir, "map_demo.spin2", false))
		data, err := os.ReadFile(filepath.Join(dir, "map_demo.spin2"))
		if err != nil {
			t.Fatal(err)
		}
		source := strings.Replace(string(data), "VAR long ticks", "CON _clkfreq = 200_000_000\n\nVAR long ticks", 1)
		source = strings.Replace(source, "    trace.put(ticks++)", "    trace.put(ticks++)\n    debug(udec(ticks))", 1)
		if source == string(data) {
			t.Fatal("the source was not altered")
		}
		testkit.Write(t, dir, testkit.Files{"map_demo.spin2": source})
		if debug := check(t, compileIn(t, dir, "map_demo.spin2", true)); debug <= plain {
			t.Errorf("hub base %d with -d, %d without; want more", debug, plain)
		}
	})

	t.Run("PASM, plain, with a clock setter, and with -d", func(t *testing.T) {
		dir := testkit.StageFiles(t, shapesRel, "S26_pasm_only.spin2")
		if base := check(t, compileIn(t, dir, "S26_pasm_only.spin2", false)); base != 0 {
			t.Errorf("plain hub base %d, want 0", base)
		}
		data, err := os.ReadFile(filepath.Join(dir, "S26_pasm_only.spin2"))
		if err != nil {
			t.Fatal(err)
		}
		source := strings.Replace(string(data), "\nDAT\n", "\nCON _clkfreq = 20_000_000\nDAT\n", 1)
		if source == string(data) {
			t.Fatal("the source was not altered")
		}
		testkit.Write(t, dir, testkit.Files{"S26_pasm_only.spin2": source})
		if base := check(t, compileIn(t, dir, "S26_pasm_only.spin2", false)); base <= 0 {
			t.Errorf("hub base %d with a clock setter, want more than 0", base)
		}
		if base := check(t, compileIn(t, dir, "S26_pasm_only.spin2", true)); base <= 0 {
			t.Errorf("hub base %d with -d, want more than 0", base)
		}
	})
}

// A cog label keeps all 20 bits of its offset, so a label past $40000 in a
// large image is read as it is in a small one, and -m writes the map.
func TestACogLabelPast256KKeepsItsOffset(t *testing.T) {
	const source = "DAT\n  org\ncog1  nop\n  orgh\nhub1  byte 0[$40000]\n  org $10\ncog2  nop\n  orgh\nhub2  long 0\n"
	dir := testkit.Dir(t, testkit.Files{"big.spin2": source})
	r := compileIn(t, dir, "big.spin2", false)
	img := r.layout.Images[0]
	if want := []model.CogLabel{{Name: "COG1", Cog: 0x000, Offset: 0x00000}, {Name: "COG2", Cog: 0x010, Offset: 0x40004}}; !slices.Equal(img.Symbols.Pasm, want) {
		t.Errorf("PASM labels %+v, want %+v", img.Symbols.Pasm, want)
	}
	if want := []model.DatSymbol{{Name: "HUB1", Type: "BYTE", Offset: 0x00004}, {Name: "HUB2", Type: "LONG", Offset: 0x40008}}; !slices.Equal(img.Symbols.Dat, want) {
		t.Errorf("DAT rows %+v, want %+v", img.Symbols.Dat, want)
	}

	// The command line, which pnut-ts 1.55.13 answers with exactly these
	// lines: it compiles and writes the map and the binary.
	//
	//	pnut-ts: Wrote big.map
	//	pnut-ts: Wrote big.bin (262156 bytes)
	//	pnut-ts: Done
	res := testkit.Run(dir, "-m", "big.spin2")
	if res.Code != 0 {
		t.Fatalf("exit %d, stderr %s", res.Code, res.Stderr)
	}
	for _, line := range []string{"Wrote big.map\r\n", "Wrote big.bin (262156 bytes)\r\n", "Done\r\n"} {
		if !strings.Contains(res.Stdout, "pnut-fusion: "+line) {
			t.Errorf("stdout lacks %q:\n%s", line, res.Stdout)
		}
	}
	for _, name := range []string{"big.map", "big.bin"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%v", err)
		}
	}
}

// A hub DAT STRUCT is DAT data of type STRUCT, never a PASM label, and it
// reserves no bytes.
func TestAHubDatStructIsDatData(t *testing.T) {
	const source = "{Spin2_v55}\nCON struct pt(long x,long y)\nDAT\n  orgh\na long 1\np pt\nb long 2\nPUB main()\n  b := p.x\n"
	dir := testkit.Dir(t, testkit.Files{"ds.spin2": source})
	r := compileIn(t, dir, "ds.spin2", false)
	s := r.layout.Images[0].Symbols
	if len(s.Pasm) != 0 {
		t.Errorf("PASM labels %+v, want none", s.Pasm)
	}
	// PNut emits no data for "p pt": P and B share an offset.
	want := []model.DatSymbol{{Name: "A", Type: "LONG", Offset: 0x08}, {Name: "B", Type: "LONG", Offset: 0x0c}, {Name: "P", Type: "STRUCT", Offset: 0x0c}}
	if !slices.Equal(s.Dat, want) {
		t.Errorf("DAT rows %+v, want %+v", s.Dat, want)
	}
	res := testkit.Run(dir, "-q", "-m", "ds.spin2")
	if res.Code != 0 {
		t.Fatalf("exit %d, stderr %s", res.Code, res.Stderr)
	}
	text, err := os.ReadFile(filepath.Join(dir, "ds.map"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(text), "PASM labels") {
		t.Error("the map has a PASM labels table")
	}
	if !strings.Contains(string(text), "STRUCT  P     +$0000C") {
		t.Errorf("the map has no STRUCT row for P:\n%s", text)
	}
}

// Checks that must fail.
func TestRecordsThatDisagreeWithTheImageAreLoudErrors(t *testing.T) {
	t.Run("a declaration count that disagrees with the header", func(t *testing.T) {
		r := compileShape(t, shape(t, "S07_obj_array_obj"))
		var array *layout.Node
		for _, c := range r.input.Top.Children {
			if c.Array {
				array = c
			}
		}
		if array == nil || array.Elements != 2 {
			t.Fatalf("array declaration %+v", array)
		}
		array.Elements = 3
		_, err := layout.Build(r.input)
		const want = "Internal error: ObjectLayout: (top): declares 5 slots but its image header has 4"
		if err == nil || err.Error() != want {
			t.Errorf("error %v, want %q", err, want)
		}
	})

	t.Run("an own VAR size that disagrees with the header", func(t *testing.T) {
		r := compileShape(t, shape(t, "S21_var_size_shared"))
		r.input.Top.Children[1].Variant = r.input.Top.Children[0].Variant
		_, err := layout.Build(r.input)
		const want = "Internal error: ObjectLayout: B: compiled own VAR size 12 but the image header gives 44"
		if err == nil || err.Error() != want {
			t.Errorf("error %v, want %q", err, want)
		}
	})

	t.Run("the decoder comparison is not vacuous: S19 against the S20 image disagrees", func(t *testing.T) {
		r19 := compileShape(t, shape(t, "S19_dat_layout_fork"))
		r20 := compileShape(t, shape(t, "S20_var_size_fork"))
		if problems := compare(r19.layout, mapcheck.Decode(r20.raw)); len(problems) == 0 {
			t.Error("two different programs compare equal")
		}
	})
}
