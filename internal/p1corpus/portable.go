package p1corpus

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxPathLen is the longest committed path allowed, in characters, counted
// from the repository root. It leaves room under Windows' 260-character
// MAX_PATH for a checkout folder of up to 59 characters.
const MaxPathLen = 200

// windowsDevices are the names Windows reserves for devices, with or without
// an extension.
var windowsDevices = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// CheckPortable reports every path that a checkout on Windows, macOS or Linux
// could not hold faithfully. paths are slash-separated, relative to the
// repository root, as git lists them. A path fails when:
//   - it, or a folder on it, equals another path under case folding;
//   - a component ends in a dot or a space;
//   - a component is a Windows device name, with or without an extension;
//   - it holds one of <>:"|?* or a control character;
//   - it is longer than MaxPathLen characters.
//
// Each problem names the path.
func CheckPortable(paths []string) error {
	var errs []error
	spellings := map[string]map[string]bool{} // fold key -> distinct spellings
	for _, p := range paths {
		if n := utf8.RuneCountInString(p); n > MaxPathLen {
			errs = append(errs, fmt.Errorf("%s: %d characters, over %d", p, n, MaxPathLen))
		}
		if i := strings.IndexFunc(p, forbiddenRune); i >= 0 {
			r, _ := utf8.DecodeRuneInString(p[i:])
			errs = append(errs, fmt.Errorf("%q: holds %q, which Windows forbids in a name", p, r))
		}
		comps := strings.Split(p, "/")
		for i, comp := range comps {
			if strings.HasSuffix(comp, ".") || strings.HasSuffix(comp, " ") {
				errs = append(errs, fmt.Errorf("%q: component %q ends in a dot or a space", p, comp))
			}
			base, _, _ := strings.Cut(comp, ".")
			if windowsDevices[strings.ToUpper(base)] {
				errs = append(errs, fmt.Errorf("%s: component %q is a Windows device name", p, comp))
			}
			prefix := strings.Join(comps[:i+1], "/")
			key := fold(prefix)
			if spellings[key] == nil {
				spellings[key] = map[string]bool{}
			}
			spellings[key][prefix] = true
		}
	}
	keys := make([]string, 0, len(spellings))
	for k, s := range spellings {
		if len(s) > 1 {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		names := sortedKeys(spellings[k])
		errs = append(errs, fmt.Errorf("%s: equal under case folding, so one checkout on macOS or Windows cannot hold them", strings.Join(names, " and ")))
	}
	return errors.Join(errs...)
}

func forbiddenRune(r rune) bool {
	return strings.ContainsRune(`<>:"|?*`, r) || unicode.IsControl(r)
}

// fold maps s to a key that two strings share exactly when they are equal
// under Unicode simple case folding: each rune becomes the least rune of its
// folding orbit.
func fold(s string) string {
	var b strings.Builder
	for _, r := range s {
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < least {
				least = f
			}
		}
		b.WriteRune(least)
	}
	return b.String()
}
