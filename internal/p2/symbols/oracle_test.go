package symbols

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// readOracle returns the rows of a file under testdata, each split into
// exactly fields space-separated fields. Blank lines and lines starting
// with '#' are skipped.
func readOracle(t *testing.T, name string, fields int) [][]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != fields {
			t.Fatalf("%s:%d: %d fields, want %d: %q", name, i+1, len(f), fields, line)
		}
		rows = append(rows, f)
	}
	return rows
}

// number parses an oracle field written in decimal or with a 0x prefix.
func number(t *testing.T, s string) uint32 {
	t.Helper()
	v, err := strconv.ParseUint(s, 0, 32)
	if err != nil {
		t.Fatalf("oracle value %q: %v", s, err)
	}
	return uint32(v)
}
