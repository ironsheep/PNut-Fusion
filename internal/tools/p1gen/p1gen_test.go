package p1gen

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// corpusRoot is the P1 corpus, relative to this package's folder.
const corpusRoot = "../../../testdata/p1"

// loadAreas returns the manifest of every area directory of the corpus, by
// area name. A corpus without one fails the test.
func loadAreas(t *testing.T) map[string]*p1corpus.Manifest {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join(corpusRoot, "*-tests"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatalf("no area directory under %s", corpusRoot)
	}
	areas := make(map[string]*p1corpus.Manifest)
	for _, dir := range dirs {
		m, err := p1corpus.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		areas[filepath.Base(dir)] = m
	}
	return areas
}

// TestP1Generated regenerates every generated input the manifests name and
// compares its sha256 with the manifest's.
func TestP1Generated(t *testing.T) {
	areas := loadAreas(t)
	total := 0
	for _, name := range slices.Sorted(maps.Keys(areas)) {
		n, err := Verify(name, areas[name])
		if err != nil {
			t.Error(err)
		}
		total += n
	}
	if total == 0 {
		t.Fatal("the manifests name no generated input")
	}
	t.Logf("%d generated inputs checked", total)
}

// flipFirst writes what it is given with the first byte changed.
type flipFirst struct {
	w       io.Writer
	flipped bool
}

func (f *flipFirst) Write(p []byte) (int, error) {
	if !f.flipped && len(p) > 0 {
		f.flipped = true
		q := slices.Clone(p)
		q[0] ^= 1
		return f.w.Write(q)
	}
	return f.w.Write(p)
}

// TestVerifyDetectsChange holds Verify to naming the case whose generator
// output or manifest digest is one byte or one digit off.
func TestVerifyDetectsChange(t *testing.T) {
	areas := loadAreas(t)
	m := areas["DAT-PASM-tests"]
	if m == nil || len(m.Cases) == 0 {
		t.Fatal("DAT-PASM-tests has no cases")
	}
	var c p1corpus.Case
	for _, cc := range m.Cases {
		if len(cc.Generated) > 0 && cc.Generated[0].Generator == "zero-bytes" {
			c = cc
			break
		}
	}
	if c.Name == "" {
		t.Fatal("no zero-bytes case in DAT-PASM-tests")
	}
	only := &p1corpus.Manifest{Name: m.Name, Cases: []p1corpus.Case{c}}
	if _, err := verify(generators, "DAT-PASM-tests", only); err != nil {
		t.Fatalf("the unchanged case fails: %v", err)
	}
	want := "DAT-PASM-tests/" + c.Name + "/" + c.Generated[0].Path

	t.Run("generator output one byte off", func(t *testing.T) {
		gens := maps.Clone(generators)
		orig := gens["zero-bytes"]
		gens["zero-bytes"] = generator{orig.args, func(w io.Writer, n []int) error {
			return orig.emit(&flipFirst{w: w}, n)
		}}
		_, err := verify(gens, "DAT-PASM-tests", only)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("got %v, want a failure naming %s", err, want)
		}
	})

	t.Run("manifest digest one digit off", func(t *testing.T) {
		g := c.Generated[0]
		g.SHA256 = flipLast(g.SHA256)
		mut := c
		mut.Generated = []p1corpus.Generated{g}
		_, err := verify(generators, "DAT-PASM-tests", &p1corpus.Manifest{Cases: []p1corpus.Case{mut}})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("got %v, want a failure naming %s", err, want)
		}
	})
}

func flipLast(hexDigest string) string {
	last := byte('0')
	if hexDigest[len(hexDigest)-1] == '0' {
		last = '1'
	}
	return hexDigest[:len(hexDigest)-1] + string(last)
}

// TestWrite writes the binary and the text inputs to disk and checks the files
// byte for byte against the manifest digests.
func TestWrite(t *testing.T) {
	areas := loadAreas(t)
	seen := make(map[string]bool)
	for _, name := range slices.Sorted(maps.Keys(areas)) {
		for _, c := range areas[name].Cases {
			for _, g := range c.Generated {
				if g.Generator != "zero-bytes" && g.Generator != "var-list" || seen[g.Generator] {
					continue
				}
				seen[g.Generator] = true
				dir := filepath.Join(t.TempDir(), c.Name)
				if err := WriteCase(dir, c); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(g.Path)))
				if err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256(data)
				if got := hex.EncodeToString(sum[:]); got != g.SHA256 {
					t.Errorf("%s/%s/%s: written file has sha256 %s, manifest has %s", name, c.Name, g.Path, got, g.SHA256)
				}
				if g.Generator == "zero-bytes" && len(data) != 131073 {
					t.Errorf("%s/%s/%s: %d bytes, want 131073", name, c.Name, g.Path, len(data))
				}
				if err := Write(dir, g); err == nil {
					t.Errorf("%s/%s/%s: a second write replaced the file", name, c.Name, g.Path)
				}
			}
		}
	}
	if len(seen) != 2 {
		t.Fatalf("exercised generators %v, want zero-bytes and var-list", slices.Sorted(maps.Keys(seen)))
	}
}

// TestGenerateErrors holds Generate to refusing a manifest line it cannot
// make.
func TestGenerateErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		g    p1corpus.Generated
		want string
	}{
		{"unknown generator", p1corpus.Generated{Generator: "nope"}, "unknown generator"},
		{"wrong argument count", p1corpus.Generated{Generator: "list-fill", Args: []string{"3"}}, "takes 2 argument"},
		{"not a number", p1corpus.Generated{Generator: "zero-bytes", Args: []string{"x"}}, "not a non-negative integer"},
		{"negative", p1corpus.Generated{Generator: "zero-bytes", Args: []string{"-1"}}, "not a non-negative integer"},
		{"empty last label", p1corpus.Generated{Generator: "list-fill", Args: []string{"3", "0"}}, "at least 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Generate(io.Discard, tc.g)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want an error containing %q", err, tc.want)
			}
		})
	}
}
