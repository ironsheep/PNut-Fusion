package layout

import (
	"encoding/binary"
	"strings"
	"testing"

	shared "github.com/ironsheep/PNut-Fusion/internal/layout"
)

// longs is the little-endian bytes of the longs.
func longs(v ...uint32) []byte {
	b := make([]byte, 4*len(v))
	for i, x := range v {
		binary.LittleEndian.PutUint32(b[4*i:], x)
	}
	return b
}

// A method's long: bit 31, then the entry in the low 20 bits.
const method = bit31

func TestReadHeader(t *testing.T) {
	for _, tc := range []struct {
		name string
		img  []byte
		want string // part of the error, or empty for none
	}{
		{"one method and no children", longs(method|0x10, 0x14, 0, 0, 0), ""},
		{"a table that never ends", longs(1, 2, 3, 4), "object table at $00000 runs past the image end"},
		{"a pair with no second long", longs(8, 0, 12), "object table pair at $00008 runs past the image end"},
		{"a method table that never ends", longs(method | 0x10), "method table at $00000 runs past the image end"},
		{"a size inside the tables", longs(method|0x10, 0x04, 0, 0), "has size 4"},
		{"a size past the image", longs(method|0x10, 0x400), "has size 1024"},
		{"a child at the object's own start", longs(0, 4, method|0x10, 0x10, 0, 0), "slot 0 code offset $00000"},
		{"a child past the image", longs(0x400, 4, method|0x10, 0x14, 0), "slot 0 code offset $00400"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := reader{image: tc.img}.Tables(0, "(top)")
			switch {
			case tc.want == "" && err != nil:
				t.Errorf("unexpected error %v", err)
			case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
				t.Errorf("error %v, want one containing %q", err, tc.want)
			case err != nil && !strings.HasPrefix(err.Error(), "Internal error: ObjectLayout: (top): "):
				t.Errorf("error %q has no prefix", err)
			}
		})
	}
}

func TestReadHeaderTables(t *testing.T) {
	// One child, two methods, a size of 0x20.
	img := longs(0x20, 0x04, method|1<<24|2<<20|0x14, method|0x18, 0x20, 0, 0, 0, 0, 0)
	h, err := reader{image: img}.Tables(0, "(top)")
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Slots) != 1 || h.Slots[0] != (shared.SlotPair{Code: 0x20, Vars: 4}) {
		t.Errorf("slots %+v", h.Slots)
	}
	want := []shared.Method{{Index: 0, Offset: 0x14, Params: 1, Results: 2}, {Index: 1, Offset: 0x18}}
	if len(h.Image.Methods) != 2 || h.Image.Methods[0] != want[0] || h.Image.Methods[1] != want[1] {
		t.Errorf("methods %+v, want %+v", h.Image.Methods, want)
	}
	if h.Image.Size != 0x20 || h.Image.HeaderBytes != 20 {
		t.Errorf("size %d, header bytes %d", h.Image.Size, h.Image.HeaderBytes)
	}
}

func TestBuildRejectsWhatItCannotRead(t *testing.T) {
	top := &Node{Source: "top.spin2", Elements: 1, Position: -1, Variant: Variant{OwnVar: 4}}
	for _, tc := range []struct {
		name string
		in   Input
		want string
	}{
		{"no top object", Input{}, "no compiled variant recorded for the top object"},
		{"an image that is not long-aligned", Input{Image: make([]byte, 6), Top: top}, "image length 6 is not long-aligned"},
		{"an image with no tables", Input{Image: make([]byte, 8), Top: top}, "object table at $00000 runs past the image end"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Build(tc.in)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want one containing %q", err, tc.want)
			}
		})
	}
}

func TestSymbolsOfAMethodOutsideTheTable(t *testing.T) {
	v := &Variant{Symbols: []Symbol{{Name: "GO", Kind: KindMethod, Value: 9}}}
	h := &shared.Tables{Image: &shared.Image{Methods: []shared.Method{{Index: 0, Offset: 8}}}}
	if _, err := decodeSymbols(v, h, "image #1"); err == nil || !strings.Contains(err.Error(), "method GO indexes header long 9") {
		t.Errorf("error %v", err)
	}
}

func TestVarWithNoRecordedSize(t *testing.T) {
	v := &Variant{Symbols: []Symbol{{Name: "X", Kind: KindVar, Type: "LONG", Value: 4}}}
	if _, err := decodeVars(v, "A"); err == nil || !strings.Contains(err.Error(), "VAR X has no recorded size") {
		t.Errorf("error %v", err)
	}
}
