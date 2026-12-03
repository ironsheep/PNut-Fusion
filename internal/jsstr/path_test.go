package jsstr

import "testing"

// The expected values are what Node's path.posix returns for each input.

func TestExt(t *testing.T) {
	for in, want := range map[string]string{
		"":              "",
		"a":             "",
		"a.spin2":       ".spin2",
		"a.SPIN2":       ".SPIN2",
		".hidden":       "",
		".hidden.spin2": ".spin2",
		"a.":            ".",
		"a..":           ".",
		"..":            "",
		".":             "",
		"...":           ".",
		"dir.d/file":    "",
		"dir.d/file.x":  ".x",
		"a/b.c/":        ".c",
		"a/b.c//":       ".c",
		"/":             "",
		"//":            "",
		"a.b.c":         ".c",
		"/x/.y":         "",
		"x/..":          "",
		"my.project":    ".project",
		".a.":           ".",
		"a/.":           "",
		"a/..b":         ".b",
	} {
		if got := Ext(in); got != want {
			t.Errorf("Ext(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBase(t *testing.T) {
	for _, tc := range []struct{ in, suffix, want string }{
		{"", "", ""},
		{"a/b.spin2", "", "b.spin2"},
		{"a/b.spin2", ".spin2", "b"},
		{"a/b.spin2/", ".spin2", "b"},
		{"a/b.SPIN2", ".spin2", "b.SPIN2"},
		{".spin2", ".spin2", ""},
		{"/.spin2", ".spin2", ".spin2"},
		{"a/.spin2", ".spin2", ".spin2"},
		{"b.spin2", "b.spin2", ""},
		{"a/b.spin2", "b.spin2", "b.spin2"},
		{"/", "", ""},
		{"//", "", ""},
		{"a//", "", "a"},
		{"/a/b", "", "b"},
		{"a/b", "x", "b"},
		{"a/bspin2", ".spin2", "bspin2"},
		{"spin2", ".spin2", "spin2"},
		{"a/b/", "b/", "b"},
		{"aaa/bbb", "bbb", "bbb"},
		{"aaa/bbb", "a/bbb", "bbb"},
		{"x/ab", "xab", "ab"},
		{"/a/b.c.spin2", ".spin2", "b.c"},
		{"a/b.spin2.spin2", ".spin2", "b.spin2"},
		{`C:\x\y.spin2`, ".spin2", `C:\x\y`},
	} {
		if got := Base(tc.in, tc.suffix); got != tc.want {
			t.Errorf("Base(%q, %q) = %q, want %q", tc.in, tc.suffix, got, tc.want)
		}
	}
}

func TestJoin(t *testing.T) {
	for _, tc := range []struct {
		elem []string
		want string
	}{
		{nil, "."},
		{[]string{""}, "."},
		{[]string{"", ""}, "."},
		{[]string{"a"}, "a"},
		{[]string{"a", "b"}, "a/b"},
		{[]string{"a/", "b"}, "a/b"},
		{[]string{"a", "/b"}, "a/b"},
		{[]string{"/a", "b"}, "/a/b"},
		{[]string{"./a", "./b"}, "a/b"},
		{[]string{"a", ".."}, "."},
		{[]string{"a", "../.."}, ".."},
		{[]string{"a", "../../b"}, "../b"},
		{[]string{"/a", "../.."}, "/"},
		{[]string{"a/", ""}, "a/"},
		{[]string{"a", "b/"}, "a/b/"},
		{[]string{"a", "."}, "a"},
		{[]string{"a", "./"}, "a/"},
		{[]string{".", ""}, "."},
		{[]string{"./"}, "./"},
		{[]string{"", "b"}, "b"},
		{[]string{"//a", "b"}, "/a/b"},
		{[]string{"a//b", "c"}, "a/b/c"},
		{[]string{"a", "..", "/"}, "./"},
		{[]string{"../a", "..", ".."}, "../.."},
		{[]string{"/"}, "/"},
		{[]string{"/", ".."}, "/"},
		{[]string{"sub/../ok.spin2"}, "ok.spin2"},
		{[]string{"./sub/../ok.spin2"}, "ok.spin2"},
		{[]string{"x/../y.bin"}, "y.bin"},
		{[]string{"a/b/.."}, "a"},
		{[]string{"a/b/../"}, "a/"},
		{[]string{".."}, ".."},
		{[]string{"../"}, "../"},
		{[]string{"a/.."}, "."},
		{[]string{"a/../"}, "./"},
	} {
		if got := Join(tc.elem...); got != tc.want {
			t.Errorf("Join(%q) = %q, want %q", tc.elem, got, tc.want)
		}
	}
}
