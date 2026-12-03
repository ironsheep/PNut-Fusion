package symbols

import (
	"strconv"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// TestBuiltinNames holds every built-in name to the reference: its type and
// value, the first version that has it, and the version the reference says
// a source must declare to use it.
func TestBuiltinNames(t *testing.T) {
	rows := readOracle(t, "builtins.txt", 5)
	if len(rows) != len(builtins) {
		t.Errorf("oracle has %d names, the tables %d", len(rows), len(builtins))
	}
	for _, r := range rows {
		name, typ := r[0], r[3]
		table, err := strconv.Atoi(r[1])
		if err != nil {
			t.Fatal(err)
		}
		required, err := strconv.Atoi(r[2])
		if err != nil {
			t.Fatal(err)
		}
		value := number(t, r[4])
		since := max(table, spin2.MinVersion)

		b, ok := Lookup(name, since)
		switch {
		case !ok:
			t.Errorf("%s: not found at version %d", name, since)
			continue
		case b.Type.String() != typ || b.Value != value:
			t.Errorf("%s = %s %#08x, want %s %#08x", name, b.Type, b.Value, typ, value)
		case b.Since != since:
			t.Errorf("%s: Since = %d, want %d", name, b.Since, since)
		}
		if _, ok := Lookup(name, spin2.MaxVersion); !ok {
			t.Errorf("%s: not found at version %d", name, spin2.MaxVersion)
		}
		if _, ok := Lookup(name, since-1); ok {
			t.Errorf("%s: found at version %d, before the version that adds it", name, since-1)
		}
		if got := RequiredVersion(name); got != required {
			t.Errorf("RequiredVersion(%s) = %d, want %d", name, got, required)
		}
	}
}

// TestBuiltinLookupNeedsUpperCase: the tables hold upper-case names only,
// and a name nobody defines is not found and needs no version.
func TestBuiltinLookupNeedsUpperCase(t *testing.T) {
	if _, ok := Lookup("abs", spin2.MaxVersion); ok {
		t.Error(`Lookup("abs") found a name; the caller upper-cases first`)
	}
	if _, ok := Lookup("NOT_A_BUILTIN", spin2.MaxVersion); ok {
		t.Error("Lookup found an undefined name")
	}
	if got := RequiredVersion("NOT_A_BUILTIN"); got != 0 {
		t.Errorf("RequiredVersion of an undefined name = %d, want 0", got)
	}
}

// TestBuiltinTablesAreDisjoint: no name is in two tables, and the
// versioned tables run in increasing version order, so a later version
// only ever adds names.
func TestBuiltinTablesAreDisjoint(t *testing.T) {
	n := len(baseNames)
	last := spin2.MinVersion
	for _, v := range versionedNames {
		if v.since <= last || v.since > spin2.MaxVersion {
			t.Errorf("versioned table %d follows %d or is past version %d", v.since, last, spin2.MaxVersion)
		}
		last = v.since
		n += len(v.names)
	}
	if n != len(builtins) {
		t.Errorf("the tables hold %d rows but %d names: a name is defined twice", n, len(builtins))
	}
}

// TestRequiredVersionSkips44 reproduces PNut-TS leaving version 44 out of
// requiredVersionForSymbol (S9 in planning/studies/pnut-suspicions.md).
// Measured on pnut-ts 1.55.12 with the CON line `  byteswap 5`, then
// `  sizeof 5`, each in a file that declares {Spin2_v43}:
//
//	s9_v44.spin2:3:error:Expected "=", "[" ",", or end of line
//	s9_v45.spin2:3:error:"SIZEOF" requires {Spin2_v45} or later
//
// A version-44 name gets the generic message; every other later name names
// its version.
func TestRequiredVersionSkips44(t *testing.T) {
	for _, name := range []string{"BYTESWAP", "BYTECOMP", "WORDSWAP", "WORDCOMP", "LONGSWAP", "LONGCOMP", "BOOL", "BOOL_"} {
		if got := RequiredVersion(name); got != 0 {
			t.Errorf("RequiredVersion(%s) = %d, want 0 as PNut-TS gives", name, got)
		}
		if b, _ := Lookup(name, spin2.MaxVersion); b.Since != 44 {
			t.Errorf("%s: Since = %d, want 44", name, b.Since)
		}
		if _, ok := Lookup(name, 43); ok {
			t.Errorf("%s: found at version 43", name)
		}
	}
	for name, want := range map[string]int{"LSTRING": 43, "SIZEOF": 45, "C_Z": 46, "NEWTASK": 47, "DITTO": 50, "POW": 51, "ENDIANL": 52, "OFFSETOF": 53} {
		if got := RequiredVersion(name); got != want {
			t.Errorf("RequiredVersion(%s) = %d, want %d", name, got, want)
		}
	}
}
