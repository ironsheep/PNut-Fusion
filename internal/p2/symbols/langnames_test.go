package symbols

import (
	"maps"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// The list holds every built-in name and every operator symbol, as many of each
// type as the tables have rows of it, and a name's second role as well.
func TestLanguageNames(t *testing.T) {
	rows := make(map[spin2.ElementType]int)
	for _, r := range baseNames {
		rows[r.typ]++
	}
	for _, v := range versionedNames {
		for _, r := range v.names {
			rows[r.typ]++
		}
	}
	for _, table := range [][]Operator{operators3, operators2, operators1} {
		for _, op := range table {
			rows[op.Type]++
		}
	}
	want := make(map[langform.Kind]int)
	for typ, n := range rows {
		kind, ok := NameKind(typ)
		if !ok {
			t.Errorf("type %v of %d names has no kind", typ, n)
		}
		want[kind] += n
	}
	// The second roles: the operators, methods and DEBUG that are instructions,
	// and the IF and IFNOT of a DEBUG statement.
	want[langform.Instruction] += len(operatorInstructions) + len(nameOperatorInstructions) + len(flexInstructions) + 1
	want[langform.DebugCommand] += 2

	got := make(map[langform.Kind]int)
	list := LanguageNames()
	for i, k := range list {
		got[k.Kind]++
		if i > 0 && langform.Compare(list[i-1], k) >= 0 {
			t.Errorf("%v follows %v", k, list[i-1])
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("names by kind %v, want %v", got, want)
	}
	if got[langform.Separator] != 11 {
		t.Errorf("%d separators, want 11", got[langform.Separator])
	}
}

// A name the program defines, or has not defined, is no element of the language.
func TestNameKindOfAUsersName(t *testing.T) {
	if kind, ok := NameKind(spin2.TypeUndefined); ok {
		t.Errorf("an undefined name is a %v", kind)
	}
}

// A name added to the tables is one more name that nothing covers, and a name
// taken from them leaves one that is recorded and not on the list.
func TestLanguageNamesFollowTheTables(t *testing.T) {
	operators := slices.Concat(operators3, operators2, operators1)
	full := languageNames(builtins, operators)
	more := maps.Clone(builtins)
	more["NEWNAME"] = Builtin{Type: spin2.TypeAsmInst, Since: spin2.MaxVersion}
	extra := []langform.Key{{Chip: langform.P2, Kind: langform.Instruction, Name: "NEWNAME"}}
	if got := langform.Except(languageNames(more, operators), full); !slices.Equal(got, extra) {
		t.Errorf("one name added: %v not covered, want %v", got, extra)
	}

	fewer := maps.Clone(builtins)
	delete(fewer, "ADDCT1")
	missing := []langform.Key{{Chip: langform.P2, Kind: langform.Instruction, Name: "ADDCT1"}}
	if got := langform.Except(full, languageNames(fewer, operators)); !slices.Equal(got, missing) {
		t.Errorf("one name removed: %v not on the list, want %v", got, missing)
	}
}

func TestInstructionFor(t *testing.T) {
	for _, tc := range []struct {
		name string
		want Asmcode
		ok   bool
	}{
		{"ADD", AcAdd, true},
		{"ABS", AcAbs, true},
		{"NOT", AcNot, true},
		{"COGINIT", AcCoginit, true},
		{"DEBUG", AcDebug, true},
		{"SQRT", 0, false},
		{"PINWRITE", 0, false},
		{"ORG", 0, false},
	} {
		b := builtins[tc.name]
		got, ok := InstructionFor(b.Type, b.Value)
		if ok != tc.ok || ok && got != tc.want.Info() {
			t.Errorf("%s: %+v, %v; want %v", tc.name, got, ok, tc.ok)
		}
	}
	if _, ok := InstructionFor(spin2.TypeOp, OcLogand.Value()); ok {
		t.Error("&& names an instruction; only AND does")
	}
}

func TestSameCondition(t *testing.T) {
	codes := make(map[uint32]int)
	names := 0
	for name, b := range builtins {
		if b.Type != spin2.TypeAsmCond {
			continue
		}
		names++
		codes[b.Value]++
		for _, other := range SameCondition(name) {
			if other == name || builtins[other].Type != b.Type || builtins[other].Value != b.Value {
				t.Errorf("SameCondition(%s) has %s", name, other)
			}
		}
	}
	for name, b := range builtins {
		if b.Type == spin2.TypeAsmCond && len(SameCondition(name)) != codes[b.Value]-1 {
			t.Errorf("SameCondition(%s) = %q, want %d names", name, SameCondition(name), codes[b.Value]-1)
		}
	}
	if len(codes) != 16 || names != 66 {
		t.Errorf("%d conditions by %d names, want 16 by 66", len(codes), names)
	}
	if got := SameCondition("ADD"); got != nil {
		t.Errorf("SameCondition(ADD) = %q, want none", got)
	}
}
