package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Where a cached build could differ from the reference compiler's, these cases
// quote what the reference prints. Each want was measured on pnut-ts v1.55.13
// with the same files, and the cached build must print it.

func removeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
}

// errorLine is the first compile error line of the output, or "(no error)".
func errorLine(output string) string {
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, ":error:") {
			return strings.TrimRight(line, "\r")
		}
	}
	return "(no error)"
}

// childrenOver writes a parent that declares count distinct children of dataBytes
// each, the last of lastBytes, into a fresh folder.
func childrenOver(t *testing.T, count int, dataBytes, lastBytes string) string {
	t.Helper()
	files := testkit.Files{}
	parent := "OBJ\n"
	for i := range count {
		name := fmt.Sprintf("c%02d", i)
		parent += fmt.Sprintf("  o%s : \"%s\"\n", name, name)
		size := dataBytes
		if i == count-1 {
			size = lastBytes
		}
		files[name+".spin2"] = fmt.Sprintf("DAT\n  byte %d\n  byte 0[%s]\nPUB go()\n  return\n", i, size)
	}
	files["parent.spin2"] = parent + "PUB main()\n  return\n"
	return testkit.Dir(t, files)
}

// With a cache, a limit on the object files that the cold build meets at one
// child is met at the same child, with the same error, by the warm build that
// replays the children before it as hits. The reference reported it against
// whichever file had compiled last, as m690, in v1.55.12; v1.55.13 compiles the
// child whose replay would cross the limit, and reports what an uncached build
// reports. Measured on the reference: both builds print the line quoted.
func TestAHitThatWouldCrossTheObjectLimitGivesTheUncachedError(t *testing.T) {
	for _, c := range []struct {
		name       string
		count      int
		data, last string
		want       string
	}{
		// 27 distinct children of about 960 KB each: the cold build stores each as
		// it compiles and stops at the limit on the 26th, c25.
		{"m691", 27, "$F0000", "$F0000", "c25.spin2:6:error:OBJ data exceeds 24576k limit (m691)"},
		// 25 children of $F0000 data bytes and a last of 589120, which ends within
		// 62 bytes of the cap.
		{"m490", 26, "$F0000", "589120", "c25.spin2:6:error:Child Object exceeds 24576KB (m490)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := childrenOver(t, c.count, c.data, c.last)
			args := []string{"-q", "--cache", "--cache-dir", filepath.Join(dir, "cache"), "parent.spin2"}
			cold := testkit.Run(dir, args...)
			if cold.Code != 1 {
				t.Fatalf("cold: exit %d\n%s%s", cold.Code, cold.Stdout, cold.Stderr)
			}
			warm := testkit.Run(dir, args...)
			if warm.Code != 1 {
				t.Fatalf("warm: exit %d\n%s%s", warm.Code, warm.Stdout, warm.Stderr)
			}
			if got := errorLine(cold.Stderr); got != c.want {
				t.Errorf("cold: %q, want %q", got, c.want)
			}
			if got := errorLine(warm.Stderr); got != c.want {
				t.Errorf("warm: %q, want %q", got, c.want)
			}
		})
	}
}

// An error of the cache found between the compiles of objects is reported where
// the compile last was, as the reference reports it: after a sibling that
// compiled, at the end of that sibling's file; after hits only, at the end of
// the parent's. The file named is not the one at fault; the reference's
// behaviour is reproduced until its owner rules on it.
func TestACacheErrorIsReportedAgainstWhicheverFileCompiledLast(t *testing.T) {
	files := testkit.Files{
		"parent.spin2": "OBJ\n  a : \"c1\"\n  b : \"c2\"\nPUB main()\n  a.go()\n  b.go()\n",
		"c1.spin2":     "CON\n  X = 1\nVAR\n  long v\nPUB go()\n  v := X\n  return\n",
		"c2.spin2":     "PUB go()\n  return\n",
	}
	key := regexp.MustCompile(`\(key=[0-9a-f]{12}\.\.\.\)`)
	damage := func(t *testing.T, dir, source string) {
		t.Helper()
		var found string
		for _, meta := range testkit.NewCacheTree(t, dir).Entries(filepath.Join(dir, "cc"), ".meta") {
			if strings.Contains(string(readFile(t, filepath.Dir(meta), filepath.Base(meta))), `"source": "`+source+`"`) {
				found = strings.TrimSuffix(meta, ".meta")
			}
		}
		if found == "" {
			t.Fatalf("no entry for %s", source)
		}
		removeFile(t, found+".sym")
	}
	run := func(dir string) string {
		return errorLine(testkit.Run(dir, "-q", "--cache", "--cache-dir", filepath.Join(dir, "cc"), "parent.spin2").Stderr)
	}

	t.Run("after hits only, at the end of the parent", func(t *testing.T) {
		dir := testkit.Dir(t, files)
		run(dir)
		damage(t, dir, "c2.spin2")
		got := key.ReplaceAllString(run(dir), "(key=K)")
		want := "parent.spin2:7:error:Object cache: .sym sidecar does not match its manifest for [c2.spin2] (key=K). Run with --cache-clear to rebuild."
		if got != want {
			t.Errorf("%q, want %q", got, want)
		}
	})

	t.Run("after a sibling that compiled, at the end of that sibling's file", func(t *testing.T) {
		dir := testkit.Dir(t, files)
		run(dir)
		damage(t, dir, "c2.spin2")
		testkit.Write(t, dir, testkit.Files{"c1.spin2": strings.Replace(files["c1.spin2"], "X = 1", "X = 2", 1)})
		got := key.ReplaceAllString(run(dir), "(key=K)")
		want := "c1.spin2:8:error:Object cache: .sym sidecar does not match its manifest for [c2.spin2] (key=K). Run with --cache-clear to rebuild."
		if got != want {
			t.Errorf("%q, want %q", got, want)
		}
	})
}

// A data file that is found but cannot be read stops the compile at the end of
// the object whose FILE statement names it, with or without the cache. The
// reference prints the same line, after a trace line of its own on stdout that
// this build does not copy.
func TestAnUnreadableDataFileIsReportedAtTheEndOfTheObjectThatNamesIt(t *testing.T) {
	files := testkit.Files{
		"parent.spin2": "OBJ\n  c : \"child\"\nPUB main()\n  c.go()\n",
		"child.spin2":  "DAT\n  blob FILE \"x.dat\"\nPUB go()\n  return\n",
	}
	const want = "child.spin2:5:error:Unable to read DAT file [x.dat]"
	for _, c := range []struct {
		name string
		make func(t *testing.T, dir string)
	}{
		{"a file that may not be read", func(t *testing.T, dir string) {
			if os.Geteuid() == 0 {
				t.Skip("running as root: a file with no permissions can still be read")
			}
			path := filepath.Join(dir, "x.dat")
			if err := os.WriteFile(path, []byte("abcd"), 0o000); err != nil {
				t.Fatal(err)
			}
		}},
		{"a folder", func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "x.dat"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		for _, cached := range []bool{false, true} {
			name := c.name + ", uncached"
			args := []string{"-q", "parent.spin2"}
			if cached {
				name = c.name + ", cached"
				args = []string{"-q", "--cache", "--cache-dir", "cc", "parent.spin2"}
			}
			t.Run(name, func(t *testing.T) {
				dir := testkit.Dir(t, files)
				c.make(t, dir)
				r := testkit.Run(dir, args...)
				if r.Code != 1 || errorLine(r.Stderr) != want {
					t.Errorf("exit %d, stderr %q, want %q", r.Code, r.Stderr, want)
				}
			})
		}
	}
}

// The listing's total of the bytes the distiller removed is the same line whether
// the objects were compiled or served. The reference printed none from a warm
// build until v1.55.13, because a hit did not compile the objects that removed
// them. Measured on the reference: the tree with a duplicate says 40 in all three builds,
// and the tree with none says nothing in all three.
func TestTheListingSaysTheSameCachedAndUncached(t *testing.T) {
	removed := regexp.MustCompile(`(?m)^Redundant OBJ bytes removed:.*$`)
	for _, c := range []struct {
		name, entry string
		files       []string
		line        string
	}{
		{"a tree with a duplicate", "ordfz_dup_primer.spin2", []string{"ordfz_dup_leaf.spin2", "ordfz_dup_holder.spin2", "ordfz_dup_primer.spin2"},
			"Redundant OBJ bytes removed:          40"},
		{"a tree with none", "nodup_top.spin2", nil, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			var tree *testkit.CacheTree
			if c.files != nil {
				tree = testkit.StageCache(t, c.files...)
			} else {
				dir := testkit.Dir(t, testkit.Files{
					"nodup_g.spin2":   "PUB go()\n  return\n",
					"nodup_a.spin2":   "OBJ\n  g : \"nodup_g\"\nPUB go()\n  g.go()\n",
					"nodup_b.spin2":   "PUB go() : r\n  r := 2\n",
					"nodup_top.spin2": "OBJ\n  a : \"nodup_a\"\n  b : \"nodup_b\"\nPUB main()\n  a.go()\n  b.go()\n",
				})
				tree = testkit.NewCacheTree(t, dir)
			}
			for name, kind := range map[string]testkit.Kind{"uncached": testkit.Uncached, "cold": testkit.Cold, "warm": testkit.Warm} {
				b := built(t, tree.Build(kind, c.entry))
				if got := strings.TrimRight(removed.FindString(string(b.Lst)), "\r"); got != c.line {
					t.Errorf("%s: %q, want %q", name, got, c.line)
				}
			}
		})
	}
}
