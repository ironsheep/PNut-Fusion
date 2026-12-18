package symbols

import (
	"maps"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

// The list holds every row of the table once, and the instructions that are
// also methods or operators a second time.
func TestLanguageNames(t *testing.T) {
	list := LanguageNames()
	got := make(map[langform.Kind]int)
	rows := make(map[string]int)
	for i, k := range list {
		got[k.Kind]++
		rows[k.Name]++
		if i > 0 && langform.Compare(list[i-1], k) >= 0 {
			t.Errorf("%v follows %v", k, list[i-1])
		}
	}
	second := 0
	for _, e := range builtins {
		want := 1
		if e.HasAsm() {
			want, second = 2, second+1
		}
		if _, ok := NameKind(e); !ok {
			t.Errorf("%s has no kind", e.Name)
		}
		if rows[e.Name] != want {
			t.Errorf("%s is on the list %d times, want %d", e.Name, rows[e.Name], want)
		}
	}
	if len(builtins) != 257 || second != 14 || len(list) != len(builtins)+second {
		t.Errorf("%d keys of %d rows, %d with a second role; want 271 of 257, 14", len(list), len(builtins), second)
	}
	want := map[langform.Kind]int{
		langform.Separator: 10, langform.Operator: 40, langform.Method: 31, langform.Keyword: 31,
		langform.Variable: 4, langform.Directive: 4, langform.Condition: 32, langform.Instruction: 83,
		langform.Effect: 4, langform.Register: 16, langform.Constant: 16,
	}
	if !maps.Equal(got, want) {
		t.Errorf("names by kind %v, want %v", got, want)
	}
}

// A name the program defines is no element of the language.
func TestNameKindOfAUsersName(t *testing.T) {
	if kind, ok := NameKind(Entry{Name: "MAIN", Type: Undefined}); ok {
		t.Errorf("a name of the program's is a %v", kind)
	}
}

// A name added to the table is one more name that nothing covers, and a name
// taken from it leaves one that is recorded and not on the list.
func TestLanguageNamesFollowTheTable(t *testing.T) {
	full := LanguageNames()
	key := func(name string) []langform.Key {
		return []langform.Key{{Chip: langform.P1, Kind: langform.Instruction, Name: name}}
	}
	more := append(slices.Clone(builtins[:]), Entry{Name: "NEWNAME", Type: AsmInst})
	if got := langform.Except(languageNames(more), full); !slices.Equal(got, key("NEWNAME")) {
		t.Errorf("one name added: %v not covered", got)
	}
	fewer := slices.DeleteFunc(slices.Clone(builtins[:]), func(e Entry) bool { return e.Name == "HUBOP" })
	if got := langform.Except(full, languageNames(fewer)); !slices.Equal(got, key("HUBOP")) {
		t.Errorf("one name removed: %v not on the list", got)
	}
}

func TestSameCondition(t *testing.T) {
	for _, tc := range []struct {
		name string
		want []string
	}{
		{"if_z", []string{"IF_E"}},
		{"IF_A", []string{"IF_NC_AND_NZ", "IF_NZ_AND_NC"}},
		{"IF_NEVER", nil},
		{"ADD", nil},
		{"NOSUCH", nil},
	} {
		if got := SameCondition(tc.name); !slices.Equal(got, tc.want) {
			t.Errorf("SameCondition(%s) = %q, want %q", tc.name, got, tc.want)
		}
	}
}
