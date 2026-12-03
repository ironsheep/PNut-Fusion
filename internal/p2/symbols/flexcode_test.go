package symbols

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// TestFlexcodeValues packs every row of the built-in method table from its
// parts and holds it to the value the reference computes, row by row, and
// checks that the parts come back out of the packed value unchanged.
func TestFlexcodeValues(t *testing.T) {
	rows := readOracle(t, "flexcode.txt", 2)
	if len(rows) != int(flexcodeCount) || len(flexcodePins) != int(flexcodeCount) {
		t.Fatalf("oracle has %d rows and %d pins, the table %d", len(rows), len(flexcodePins), flexcodeCount)
	}
	for i, pin := range flexcodePins {
		if pin.code != Flexcode(i) {
			t.Fatalf("pin %d (%s) is Flexcode %d", i, pin.name, pin.code)
		}
		if rows[i][0] != pin.name {
			t.Fatalf("oracle row %d is %s, the pin %s", i, rows[i][0], pin.name)
		}
		want := number(t, rows[i][1])
		if got := pin.code.Value(); got != want {
			t.Errorf("%s packs to %#08x, want %#08x", pin.name, got, want)
		}
		if got := UnpackFlex(want); got != pin.code.Info() {
			t.Errorf("UnpackFlex(%#08x) = %+v, want %+v", want, got, pin.code.Info())
		}
	}
}

// TestFlexPackFields moves each part alone, so a part packed into the wrong
// bits fails by name.
func TestFlexPackFields(t *testing.T) {
	tests := []struct {
		name string
		info FlexInfo
		want uint32
	}{
		{"bytecode", FlexInfo{ByteCode: 0xFF}, 0xFF},
		{"params", FlexInfo{Params: 7}, 7 << 8},
		{"results", FlexInfo{Results: 7}, 7 << 11},
		{"pinfield", FlexInfo{PinField: true}, 1 << 14},
		{"hub", FlexInfo{Hub: true}, 1 << 15},
	}
	for _, tt := range tests {
		if got := tt.info.Pack(); got != tt.want {
			t.Errorf("%s: Pack() = %#08x, want %#08x", tt.name, got, tt.want)
		}
		if got := UnpackFlex(tt.want); got != tt.info {
			t.Errorf("%s: UnpackFlex(%#08x) = %+v, want %+v", tt.name, tt.want, got, tt.info)
		}
	}
}

// TestFlexcodeFor finds every method by its bytecode, and finds nothing for
// a bytecode no method has.
func TestFlexcodeFor(t *testing.T) {
	found := 0
	for b := range 256 {
		bc := spin2.ByteCode(b)
		f, ok := FlexcodeFor(bc)
		if !ok {
			continue
		}
		found++
		if f.Info().ByteCode != bc {
			t.Errorf("FlexcodeFor(%#02x) = %d, whose bytecode is %#02x", b, f, f.Info().ByteCode)
		}
	}
	if found != int(flexcodeCount) {
		t.Errorf("%d bytecodes name a method, want one for each of the %d methods", found, flexcodeCount)
	}
	if f, ok := FlexcodeFor(spin2.BcTaskspin); ok {
		t.Errorf("FlexcodeFor(BcTaskspin) = %d, want none", f)
	}
}
