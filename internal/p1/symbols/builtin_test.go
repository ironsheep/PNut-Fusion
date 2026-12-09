package symbols

import (
	"math"
	"testing"
)

func TestBuiltinRowCount(t *testing.T) {
	if got := len(builtins); got != 257 {
		t.Fatalf("built-in rows = %d, want 257", got)
	}
	if got := len(builtinIndex); got != 257 {
		t.Fatalf("distinct built-in names = %d, want 257", got)
	}
}

func TestBuiltinNamesAreFolded(t *testing.T) {
	for _, e := range builtins {
		if Fold(e.Name) != e.Name {
			t.Errorf("built-in %q is not stored in upper case", e.Name)
		}
	}
}

// The built-in names have 257 different hash keys, so a look-up by name finds
// the row of that name and no other, as a map does.
func TestBuiltinHashKeysDiffer(t *testing.T) {
	seen := make(map[int32]string, len(builtins))
	for _, e := range builtins {
		k := hashKey(e.Name)
		if other, dup := seen[k]; dup {
			t.Errorf("%q and %q share the hash key %08x", other, e.Name, uint32(k))
		}
		seen[k] = e.Name
	}
}

func TestBuiltinLookup(t *testing.T) {
	tests := []struct {
		name string
		want Entry
	}{
		{"(", Entry{Name: "(", Type: Left}},
		{"\\", Entry{Name: "\\", Type: Back}},
		{"-", Entry{Name: "-", Type: Binary, Value: 5, Op: OpSub}},
		{"not", Entry{Name: "NOT", Type: Unary, Value: 8, Op: OpLogNot}},
		{"And", Entry{Name: "AND", Type: Binary, Value: 9, Op: OpLogAnd, Asm: 0x58}},
		{"or", Entry{Name: "OR", Type: Binary, Value: 10, Op: OpLogOr, Asm: 0x5A}},
		{"dev", Entry{Name: "DEV", Type: Block, Value: BlockDev}},
		{"lookdownz", Entry{Name: "LOOKDOWNZ", Type: Look, Value: 0x91}},
		{"WaitCnt", Entry{Name: "WAITCNT", Type: NoReturn, Value: 0x63, Asm: 0x7E, Dual: true}},
		{"cogid", Entry{Name: "COGID", Type: CogID, Asm: 0xC1, Dual: true}},
		{"lockset", Entry{Name: "LOCKSET", Type: MayReturn, Value: 0x6A, Asm: 0x86, Dual: true}},
		{"if_be", Entry{Name: "IF_BE", Type: AsmCond, Value: CondCOrZ}},
		{"if_never", Entry{Name: "IF_NEVER", Type: AsmCond, Value: CondNever}},
		{"add", Entry{Name: "ADD", Type: AsmInst, Value: 0x60}},
		{"cmpsx", Entry{Name: "CMPSX", Type: AsmInst, Value: 0x31}},
		{"nr", Entry{Name: "NR", Type: AsmEffect, Value: 8}},
		{"vscl", Entry{Name: "VSCL", Type: Reg, Value: 0x1F}},
		{"result", Entry{Name: "RESULT", Type: LocLong}},
		{"true", Entry{Name: "TRUE", Type: Con, Value: -1}},
		{"negx", Entry{Name: "NEGX", Type: Con, Value: math.MinInt32}},
		{"pi", Entry{Name: "PI", Type: ConFloat, Value: 0x40490FDB}},
		{"pll16x", Entry{Name: "PLL16X", Type: Con, Value: 0x400}},
	}
	for _, tc := range tests {
		got, ok := Builtin(tc.name)
		if !ok || got != tc.want {
			t.Errorf("Builtin(%q) = %+v, %v; want %+v", tc.name, got, ok, tc.want)
		}
	}
}

// Names the table does not hold: the ones the compiler looks up among the user
// symbols, a PASM AND or OR (they are the operators), and the minus sign as a
// unary operator.
func TestBuiltinAbsent(t *testing.T) {
	for _, name := range []string{"_CLKMODE", "_XINFREQ", "_STACK", "_FREE", "ZERO", "ANDN_", "*END*", "", "<=>", "KV61G1IA"} {
		if e, ok := Builtin(name); ok {
			t.Errorf("Builtin(%q) = %+v, want none", name, e)
		}
	}
}

func TestHasAsm(t *testing.T) {
	var with []string
	for _, e := range builtins {
		if e.HasAsm() {
			with = append(with, e.Name)
		}
	}
	// The twelve instructions of both Spin and PASM, and AND and OR.
	if len(with) != 14 {
		t.Errorf("built-ins with a PASM instruction = %d %v, want 14", len(with), with)
	}
}

// OpenSpin's listing prints a symbol's type as a number, so the numbers are
// pinned. A constant lists as 43, a float constant as 44, a long DAT symbol as
// 4A, a long local as 4E and a method as 53.
func TestTypeNumbers(t *testing.T) {
	for _, tc := range []struct {
		typ  Type
		want uint8
	}{
		{Undefined, 0}, {Spr, 20}, {Block, 28}, {RepeatCount, 41}, {NoReturn, 59}, {DualInst, 60},
		{AsmOrg, 61}, {Con, 0x43}, {ConFloat, 0x44}, {DatLong, 0x4A}, {DatLongRes, 0x4B},
		{LocLong, 0x4E}, {ObjCon, 81}, {Sub, 0x53}, {End, 84},
	} {
		if uint8(tc.typ) != tc.want {
			t.Errorf("type %d, want %d", tc.typ, tc.want)
		}
	}
	if OpLogNot != 31 || OpSub != 13 || OpNeg != 6 {
		t.Errorf("operators OpLogNot %d OpSub %d OpNeg %d, want 31 13 6", OpLogNot, OpSub, OpNeg)
	}
}

// CON/hash_collision is built from three pairs of names that share OpenSpin's
// hash key: two constants, two locals, and a constant and the built-in ADD.
// The built-in table tells ADD from its partner by name.
func TestHashCollisionCase(t *testing.T) {
	pairs := [][2]string{{"Q25AEA", "Q6HAAA"}, {"Q2G2DA", "Q6ZVHA"}, {"KV61G1IA", "ADD"}}
	for _, p := range pairs {
		if hashKey(p[0]) != hashKey(p[1]) {
			t.Errorf("%s and %s do not share a hash key", p[0], p[1])
		}
	}
	if e, ok := Builtin("ADD"); !ok || e.Type != AsmInst {
		t.Errorf("Builtin(ADD) = %+v, %v", e, ok)
	}
	if _, ok := Builtin("kv61g1ia"); ok {
		t.Error("Builtin(kv61g1ia) found a row")
	}
}

func TestFold(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"ABC_1", "ABC_1"},
		{"abc_z", "ABC_Z"},
		{"MiXeD09", "MIXED09"},
		{"\xC3\xA9t\xC3\xA9", "\xC3\xA9T\xC3\xA9"}, // only ASCII letters change
		{"name\x01\x20\x41\x60", "NAME\x01\x20\x41\x60"},
		{"{|}~`@[", "{|}~`@["},
	} {
		if got := Fold(tc.in); got != tc.want {
			t.Errorf("Fold(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
