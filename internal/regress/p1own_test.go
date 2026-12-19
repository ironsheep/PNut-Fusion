package regress

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every correction of a place answers an error a golden or an expected file of
// its case holds, and the text it blames stands on the line it gives.
func TestP1MovesMatchTheCorpus(t *testing.T) {
	for name, moves := range p1Moves {
		dir := filepath.Join(p1CorpusRoot(t), filepath.FromSlash(name))
		var held []listError
		err := filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(path, ".GOLD") && !strings.HasSuffix(path, ".EXPECT") {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if e, ok := parseOpenSpinError(data); ok {
				held = append(held, e)
			}
			if strings.Contains(string(data), openSpinNoDatFile) {
				held = append(held, listError{Text: string(data)})
			}
			for line := range strings.Lines(string(data)) {
				if e, ok := parseDiagnostic(strings.TrimRight(line, "\n")); ok {
					held = append(held, e)
				}
			}
			return nil
		})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, m := range moves {
			found := false
			for _, e := range held {
				found = found || e.File == m.golden && e.Line == m.goldenLine
			}
			if !found {
				t.Errorf("%s: no golden has an error at %s line %d", name, m.golden, m.goldenLine)
			}
			if m.ownLine == 0 {
				continue
			}
			src, err := findSource(dir, m.own)
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
			if m.ownLine > len(lines) || !strings.Contains(lines[m.ownLine-1], m.item) {
				t.Errorf("%s: %s line %d does not hold %q", name, m.own, m.ownLine, m.item)
			}
		}
	}
}

// findSource reads the file name of a case, in its folder or one below it.
func findSource(dir, name string) ([]byte, error) {
	var found string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == name && found == "" {
			found = path
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if found == "" {
		return nil, os.ErrNotExist
	}
	return os.ReadFile(found)
}

// An error the tables do not name is expected as the golden has it, and one
// they name with its text and its place corrected.
func TestOwnP1Error(t *testing.T) {
	for _, tc := range []struct {
		area, name string
		e, want    listError
		item       string
	}{
		{"EXCEPT-tests", "ge_left", listError{"top.spin", 2, `Expected "("`}, listError{"top.spin", 2, `Expected "("`}, ""},
		{"EXCEPT-tests", "lex_stray_brace", listError{"top.spin", 2, `"}" must be preceeded by "{" to form a comment`},
			listError{"top.spin", 2, `"}" must be preceded by "{" to form a comment`}, ""},
		{"x/EXCEPT-tests", "missing_obj", listError{"nosuchobj.spin", 0, "Can not find/open file."},
			listError{"top.spin", 2, "Cannot find nosuchobj.spin"}, `"nosuchobj"`},
		{"EXCEPT-tests", "runtime_limit", listError{"top.spin", 0, "Object exceeds runtime memory limit by 332 longs."},
			listError{"top.spin", 0, "Object exceeds runtime memory limit by 332 longs"}, ""},
		{"DAT-PASM-tests", "dat_file_missing", listError{Text: "Cannot find/open dat file: nofile.bin"},
			listError{"top.spin", 5, "Cannot find nofile.bin"}, `"nofile.bin"`},
	} {
		if got, item := ownP1Error(tc.area, tc.name, tc.e); got != tc.want || item != tc.item {
			t.Errorf("%s/%s: %v blaming %q, want %v blaming %q", tc.area, tc.name, got, item, tc.want, tc.item)
		}
	}
}
