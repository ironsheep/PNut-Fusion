package symbols

import (
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// The forms of a version of the language that adds names.
const (
	// VersionUsed is a name the version adds, in a program that declares the
	// version or a later one.
	VersionUsed = "a name it adds, used"
	// VersionRefused is such a name in a program that declares an earlier
	// version, refused with the error that says which version it requires. The
	// compiler gives it where it expects a name; elsewhere the name is one it
	// does not know, and the error is that of any such name.
	VersionRefused = "a name it adds, refused below it"
)

// LanguageVersions are the forms of the versions that add names to the
// language, in order.
func LanguageVersions() []langform.Key {
	var keys []langform.Key
	for _, v := range versionedNames {
		keys = append(keys, versionKey(v.since, VersionUsed), versionKey(v.since, VersionRefused))
	}
	return langform.Union(keys)
}

// VersionForm is the key of the given form of the version that adds the built-in
// name to the language, and false for a name every version has or none does.
func VersionForm(name, form string) (langform.Key, bool) {
	b, ok := builtins[name]
	if !ok || b.Since <= spin2.MinVersion {
		return langform.Key{}, false
	}
	return versionKey(b.Since, form), true
}

func versionKey(version int, form string) langform.Key {
	return langform.Key{Chip: langform.P2, Kind: langform.Version, Name: "v" + strconv.Itoa(version), Form: form}
}
