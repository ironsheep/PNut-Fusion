package mapfile_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// These do not test the compiler. They test that the checker of fixtures_test.go
// can fail: a checker that always reports success proves nothing about the
// fixtures it guards.

// A method's address one long wrong is caught, and the failure names the
// method.
func TestWrongMethodEntryIsCaught(t *testing.T) {
	dir, f := stageFixture(t, "test1-simple")
	text := readMap(t, dir, f.top)
	good := parseMap(t, text)
	if checks := mapcheck.CheckMethodEntries(good); len(checks) == 0 || len(mapcheck.Failed(checks)) != 0 {
		t.Fatalf("the real map does not pass the check: %v", checks)
	}

	// Corrupt one method's printed address by one long, as a writer that adds
	// the image base wrongly would.
	corrupted := regexp.MustCompile(`GO {7}\+\$00014 {2}\$00014`).ReplaceAllLiteralString(text, "GO       +$00014  $00018")
	if corrupted == text {
		t.Fatal("the method row to corrupt is not in the map")
	}
	failed := mapcheck.Failed(mapcheck.CheckMethodEntries(parseMap(t, corrupted)))
	if len(failed) != 1 || !strings.Contains(failed[0].Name, "Method 'GO'") {
		t.Errorf("failed checks %+v, want exactly one naming Method 'GO'", failed)
	}
}

// An expected.json that names something the map lacks fails naming it.
func TestExpectedNamesWhatTheMapLacks(t *testing.T) {
	// alter reads the good expected.json, applies edit to it, and verifies the
	// map of a build against the result.
	alter := func(t *testing.T, edit func(map[string]any)) []mapcheck.Check {
		t.Helper()
		dir, f := stageFixture(t, "test1-simple")
		data, err := os.ReadFile(filepath.Join(testkit.Corpus(t, corpus), f.dir, "expected.json"))
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		edit(doc)
		bad, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "expected.json"), bad, 0o644); err != nil {
			t.Fatal(err)
		}
		e, err := mapcheck.ParseExpected(bad)
		if err != nil {
			t.Fatal(err)
		}
		return verify(t, dir, f, e)
	}

	t.Run("a wrong VAR name fails, naming the missing symbol", func(t *testing.T) {
		checks := alter(t, func(doc map[string]any) {
			vars := doc["instances"].([]any)[0].(map[string]any)["vars"].([]any)
			vars[0].(map[string]any)["name"] = "NOT_A_REAL_SYMBOL"
		})
		failed := mapcheck.Failed(checks)
		if !slices.ContainsFunc(failed, func(c mapcheck.Check) bool { return strings.Contains(c.Name, "NOT_A_REAL_SYMBOL") }) {
			t.Errorf("failed checks %+v name no NOT_A_REAL_SYMBOL", failed)
		}
	})

	t.Run("a wrong method name fails, naming the missing method", func(t *testing.T) {
		checks := alter(t, func(doc map[string]any) {
			methods := doc["images"].([]any)[0].(map[string]any)["methods"].([]any)
			methods[0] = "notARealMethod"
		})
		failed := mapcheck.Failed(checks)
		if !slices.ContainsFunc(failed, func(c mapcheck.Check) bool { return strings.Contains(strings.ToLower(c.Name), "notarealmethod") }) {
			t.Errorf("failed checks %+v name no notARealMethod", failed)
		}
	})
}
