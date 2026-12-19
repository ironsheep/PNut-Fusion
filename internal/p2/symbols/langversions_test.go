package symbols

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// A bytecode that no operator of a change writes has no form.
func TestChangeFormOfAnotherBytecode(t *testing.T) {
	if name, form := ChangeForm(spin2.BcVarSwap, false); name != "" || form != "" {
		t.Errorf("a swap is %q, %q", name, form)
	}
}

// Each version that adds a name has both forms, and the names it adds have them
// as theirs. A name every version has, or none, has neither.
func TestLanguageVersions(t *testing.T) {
	listed := make(map[langform.Key]bool)
	for _, k := range LanguageVersions() {
		listed[k] = true
	}
	if want := 2 * len(versionedNames); len(listed) != want {
		t.Errorf("%d forms, want %d", len(listed), want)
	}
	for _, v := range versionedNames {
		for _, r := range v.names {
			for _, form := range []string{VersionUsed, VersionRefused} {
				k, ok := VersionForm(r.name, form)
				if !ok || !listed[k] || k != versionKey(v.since, form) {
					t.Errorf("%s, %s: %v, %v", r.name, form, k, ok)
				}
			}
		}
	}
	for _, name := range []string{"WAITMS", "NO_SUCH_NAME", ""} {
		if k, ok := VersionForm(name, VersionUsed); ok {
			t.Errorf("%q is of %v", name, k)
		}
	}
	if k, _ := VersionForm("BYTESWAP", VersionRefused); k.String() != "p2 version v44 a name it adds, refused below it" {
		t.Errorf("BYTESWAP is of %q", k)
	}
}
