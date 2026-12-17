package p1corpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTree writes files (slash path to content) under dir.
func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const areaManifest = `case alpha
	file top.spin
	file sub/child.spin
	file lib/inc.spin
	gen big.bin 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef fill-bytes 9
	run top.spin quiet include=lib include=../_shared/kids
	run dir=sub child.spin
	run raw: -q -o {out} top.spin

case beta
	file top.spin
	run top.spin unused

shared _shared/kids
	file kid.spin
`

// goodArea returns a fresh area directory that Verify accepts.
func goodArea(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "AREA-tests")
	writeTree(t, dir, map[string]string{
		ManifestName:              areaManifest,
		"alpha/top.spin":          "PUB main\n",
		"alpha/sub/child.spin":    "PUB go\n",
		"alpha/lib/inc.spin":      "PUB inc\n",
		"alpha/top.binary.GOLD":   "\x00",
		"alpha/.DS_Store":         "host clutter",
		"beta/top.spin":           "PUB main\n",
		"_shared/kids/kid.spin":   "PUB kid\n",
		".hidden/anything.binary": "x",
	})
	return dir
}

func TestLoadAcceptsAConformingArea(t *testing.T) {
	m, err := Load(goodArea(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Cases) != 2 || m.RunCount() != 4 {
		t.Errorf("got %d cases and %d runs, want 2 and 4", len(m.Cases), m.RunCount())
	}
}

// A stub a file step adds is named by its step, in the case's StubDir: present,
// the area loads; missing, the step is named.
func TestVerifyHoldsTheStubs(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "MULTI-ERROR-tests")
	writeTree(t, dir, map[string]string{
		ManifestName:                 "case m\n\tfile top.spin\n\trun top.spin quiet\n\tstep top.spin:2 file kid.spin\n",
		"m/top.spin":                 "OBJ\n  k : \"kid\"\n",
		"m/" + StubDir + "/kid.spin": "PUB go\n",
		"m/top.errlist.GOLD":         "top.spin:2:error:x\n",
	})
	if _, err := Load(dir); err != nil {
		t.Fatal(err)
	}
	removeAll(t, filepath.Join(dir, "m", StubDir))
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "m/stubs/kid.spin: stub of the step on line 4 is missing") {
		t.Errorf("a missing stub: %v", err)
	}
}

// TestVerifyRejects mutates a conforming area once per rule; each mutation
// must fail with a message holding the given text, which names the path.
func TestVerifyRejects(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(t *testing.T, dir string)
		want   string
	}{
		{"case folder without an entry", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"gamma/top.spin": "PUB main\n"})
		}, "AREA-tests/gamma: folder has no manifest entry"},
		{"case without a folder", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "beta"))
		}, "AREA-tests/beta: case folder is missing"},
		{"named file missing", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "alpha", "sub", "child.spin"))
		}, "AREA-tests/alpha/sub/child.spin: named file is missing"},
		{"named file present only in another letter case", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "beta", "top.spin"))
			writeTree(t, dir, map[string]string{"beta/Top.spin": "PUB main\n"})
		}, "AREA-tests/beta/top.spin: named file is missing"},
		{"file not named", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"alpha/top.binary": "\x00"})
		}, "AREA-tests/alpha/top.binary: file is not named by the manifest"},
		{"file not named at the root", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"README": "x"})
		}, "AREA-tests/README: file is not named by the manifest"},
		{"golden outside a case", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"_shared/kids/kid.binary.GOLD": "x"})
		}, "AREA-tests/_shared/kids/kid.binary.GOLD: file is not named"},
		{"generated input committed", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"alpha/big.bin": "123456789"})
		}, "AREA-tests/alpha/big.bin: generated input is present; it is made by fill-bytes"},
		{"working folder missing", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "alpha", "sub"))
		}, "AREA-tests/alpha/sub: working folder of the run on line 7 is missing"},
		{"include folder missing", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "alpha", "lib"))
		}, "AREA-tests/alpha/lib: include folder of the run on line 6 is missing"},
		{"shared folder missing", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "_shared"))
		}, "AREA-tests/_shared/kids: shared folder is missing"},
		{"include into another case", func(t *testing.T, dir string) {
			rewriteManifest(t, dir, "include=lib include=../_shared/kids", "include=../beta")
		}, "AREA-tests/beta: include folder of case alpha (line 6) is neither in the case nor a shared folder"},
		{"include leaving the area", func(t *testing.T, dir string) {
			rewriteManifest(t, dir, "include=lib include=../_shared/kids", "include=../../elsewhere")
		}, "include ../../elsewhere of the run on line 6 leaves the area directory"},
		{"raw host path", func(t *testing.T, dir string) {
			rewriteManifest(t, dir, "-o {out}", "-o /tmp/claude-1000/s/x/fc-out.bin")
		}, `raw argument "/tmp/claude-1000/s/x/fc-out.bin": a host path`},
		{"symbolic link", func(t *testing.T, dir string) {
			if err := os.Symlink("top.spin", filepath.Join(dir, "beta", "link.spin")); err != nil {
				t.Skipf("cannot make a symbolic link here: %v", err)
			}
		}, "AREA-tests/beta/link.spin: symbolic link"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := goodArea(t)
			tc.mutate(t, dir)
			_, err := Load(dir)
			if err == nil {
				t.Fatal("Load accepted the mutated area")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not hold %q", err, tc.want)
			}
		})
	}
}

// TestVerifyCaseFolders requires the folder of a case that names a file, and
// accepts a case whose inputs are all generated without one: git holds no
// empty folder, so such a case has none in a checkout.
func TestVerifyCaseFolders(t *testing.T) {
	const genOnly = "case big\n" +
		"\tgen top.spin 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef doc-fill 0\n" +
		"\trun top.spin quiet doc\n"
	t.Run("gen-only case without a folder passes", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "AREA-tests")
		writeTree(t, dir, map[string]string{ManifestName: genOnly})
		m, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Cases) != 1 || len(m.Cases[0].Generated) != 1 {
			t.Errorf("got %d cases, want the one gen-only case", len(m.Cases))
		}
	})
	t.Run("case with a file but no folder fails", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "AREA-tests")
		writeTree(t, dir, map[string]string{
			ManifestName: genOnly + "\ncase small\n\tfile top.spin\n\trun top.spin quiet\n",
		})
		_, err := Load(dir)
		if err == nil {
			t.Fatal("Load accepted a case whose folder is missing")
		}
		if want := "AREA-tests/small: case folder is missing"; !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not hold %q", err, want)
		}
		if strings.Contains(err.Error(), "AREA-tests/big") {
			t.Errorf("error %q names the gen-only case", err)
		}
	})
}

func removeAll(t *testing.T, p string) {
	t.Helper()
	if err := os.RemoveAll(p); err != nil {
		t.Fatal(err)
	}
}

// rewriteManifest replaces the one occurrence of old in dir's manifest.
func rewriteManifest(t *testing.T, dir, old, replacement string) {
	t.Helper()
	p := filepath.Join(dir, ManifestName)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), old) != 1 {
		t.Fatalf("manifest holds %q %d times, want once", old, strings.Count(string(data), old))
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), old, replacement, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}
