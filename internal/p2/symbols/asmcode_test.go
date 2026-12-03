package symbols

import "testing"

// TestAsmcodeValues packs every row of the instruction table from its parts
// and holds it to the value the reference computes, row by row, and checks
// that the parts come back out of the packed value unchanged.
func TestAsmcodeValues(t *testing.T) {
	rows := readOracle(t, "asmcode.txt", 2)
	if len(rows) != int(asmcodeCount) || len(asmcodePins) != int(asmcodeCount) {
		t.Fatalf("oracle has %d rows and %d pins, the table %d", len(rows), len(asmcodePins), asmcodeCount)
	}
	for i, pin := range asmcodePins {
		if pin.code != Asmcode(i) {
			t.Fatalf("pin %d (%s) is Asmcode %d", i, pin.name, pin.code)
		}
		if rows[i][0] != pin.name {
			t.Fatalf("oracle row %d is %s, the pin %s", i, rows[i][0], pin.name)
		}
		want := number(t, rows[i][1])
		if got := pin.code.Value(); got != want {
			t.Errorf("%s packs to %#08x, want %#08x", pin.name, got, want)
		}
		if got := UnpackAsm(want); got != pin.code.Info() {
			t.Errorf("UnpackAsm(%#08x) = %+v, want %+v", want, got, pin.code.Info())
		}
	}
}

// TestAsmPackFields moves each part alone, so a part packed into the wrong
// bits fails by name.
func TestAsmPackFields(t *testing.T) {
	tests := []struct {
		name string
		info AsmInfo
		want uint32
	}{
		{"code", AsmInfo{Code: 0x1FF}, 0x1FF},
		{"cz", AsmInfo{CZ: 3}, 0x600},
		{"operand", AsmInfo{Operand: 0x1F}, 0x1F << 11},
	}
	for _, tt := range tests {
		if got := tt.info.Pack(); got != tt.want {
			t.Errorf("%s: Pack() = %#08x, want %#08x", tt.name, got, tt.want)
		}
		if got := UnpackAsm(tt.want); got != tt.info {
			t.Errorf("%s: UnpackAsm(%#08x) = %+v, want %+v", tt.name, tt.want, got, tt.info)
		}
	}
}
