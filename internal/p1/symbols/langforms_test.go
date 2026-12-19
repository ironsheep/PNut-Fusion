package symbols

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

// Each form is on the list once, in order, and reads back from its line of text.
func TestLanguageForms(t *testing.T) {
	forms := LanguageForms()
	for i, k := range forms {
		if i > 0 && langform.Compare(forms[i-1], k) >= 0 {
			t.Errorf("%q is not after %q", k, forms[i-1])
		}
		if k.Form == "" || k.Name == "" {
			t.Errorf("%+v names no form", k)
		}
		if got, err := langform.Parse(k.String()); err != nil || got != k {
			t.Errorf("%q reads back as %q, %v", k, got, err)
		}
	}
}

// A name added to the table adds its forms to the list.
func TestLanguageFormsFollowTheTable(t *testing.T) {
	key := func(kind langform.Kind, name string, forms ...string) []langform.Key {
		var keys []langform.Key
		for _, form := range forms {
			keys = append(keys, langform.Key{Chip: langform.P1, Kind: kind, Name: name, Form: form})
		}
		return keys
	}
	for _, tc := range []struct {
		entry Entry
		want  []langform.Key
	}{
		{Entry{Name: "NEWNAME", Type: AsmInst}, key(langform.Instruction, "NEWNAME", SImmediate, SRegister)},
		{Entry{Name: "NEWNAME", Type: MayReturn, Asm: 4 + 0x80, Dual: true}, append(key(langform.Instruction, "NEWNAME", DRegister),
			key(langform.Method, "NEWNAME", AsTerm, AsStatement)...)},
		{Entry{Name: "NEWNAME", Type: Look}, key(langform.Method, "NEWNAME", LookRange, LookValue)},
	} {
		more := append(slices.Clone(builtins[:]), tc.entry)
		if got := langform.Except(languageForms(more), LanguageForms()); !slices.Equal(got, tc.want) {
			t.Errorf("%+v adds %q, want %q", tc.entry, got, tc.want)
		}
	}
}

// Every operation on a variable the bytecode can name is on the list, or is the
// step of a REPEAT, which no operator writes.
func TestChangeForms(t *testing.T) {
	forms := LanguageForms()
	for b := range 0x60 {
		for _, push := range []byte{0, changePush} {
			b := byte(b) | push
			name, form := ChangeForm(b)
			if name == "" {
				continue
			}
			if !slices.Contains(forms, langform.Key{Chip: langform.P1, Kind: langform.Operator, Name: name, Form: form}) &&
				(push == 0 || form != UnaryStatement) {
				t.Errorf("%#02x is %q %q, which is not on the list", b, name, form)
			}
		}
	}
	for _, tc := range []struct {
		b    byte
		want string
	}{
		{0x00, ""}, {0x80, ":= in an expression"}, {0x02, ""}, {0x06, ""},
		{0x08, "? before, statement"}, {0x8C, "? after, in an expression"},
		{0x22, "++ before, statement"}, {0xAE, "++ after, in an expression"},
		{0x30, "-- before, statement"}, {0x3C, "-- after, statement"},
		{0x18, "~ after, statement"}, {0x94, "~~ before, in an expression"},
		{0x40 | byte(OpSub), "- assigned, statement"}, {0xC0 | byte(OpLogAnd), "AND assigned, in an expression"},
		{0x40 | byte(OpNeg), "-x before a variable, statement"},
	} {
		name, form := ChangeForm(tc.b)
		if got := strings.TrimSpace(name + " " + form); got != tc.want {
			t.Errorf("%#02x: got %q, want %q", tc.b, got, tc.want)
		}
	}
}

// Every operator has a spelling of its own.
func TestSpelling(t *testing.T) {
	seen := map[string]Operator{}
	for op := OpRor; op <= OpLogNot; op++ {
		name := Spelling(op)
		if other, ok := seen[name]; name == "" || ok {
			t.Errorf("operator %d is written %q, as operator %d is", op, name, other)
		}
		seen[name] = op
	}
}
