package jsstr

import (
	"runtime"
	"testing"
)

// The expected values are what Node's path.posix and path.win32 return for
// each input; the Win32 ones were taken from Node v24.23.0's path.win32.
// Both flavors are tested on every platform.

func TestPosixExt(t *testing.T) {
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
		`C:\a\b.SPIN2`:  `.SPIN2`,
		`a\b.c\d`:       `.c\d`,
	} {
		if got := Posix.Ext(in); got != want {
			t.Errorf("Posix.Ext(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPosixBase(t *testing.T) {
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
		if got := Posix.Base(tc.in, tc.suffix); got != tc.want {
			t.Errorf("Posix.Base(%q, %q) = %q, want %q", tc.in, tc.suffix, got, tc.want)
		}
	}
}

func TestPosixJoin(t *testing.T) {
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
		if got := Posix.Join(tc.elem...); got != tc.want {
			t.Errorf("Posix.Join(%q) = %q, want %q", tc.elem, got, tc.want)
		}
	}
}

func TestPosixDirAndIsAbs(t *testing.T) {
	for _, tc := range []struct {
		in, dir string
		abs     bool
	}{
		{"", ".", false},
		{"a", ".", false},
		{"/", "/", true},
		{"//", "/", true},
		{"///", "/", true},
		{"a/b", "a", false},
		{"a/b/", "a", false},
		{"/a", "/", true},
		{"/a/b", "/a", true},
		{"//a", "//", true},
		{"a//b", "a/", false},
		{"./a", ".", false},
		{"../a", "..", false},
		{"ok.spin2", ".", false},
		{"sub/ok.spin2", "sub", false},
		{"x.spin2dir/ok.spin2", "x.spin2dir", false},
		{`C:\x\y.spin2`, ".", false},
	} {
		if got := Posix.Dir(tc.in); got != tc.dir {
			t.Errorf("Posix.Dir(%q) = %q, want %q", tc.in, got, tc.dir)
		}
		if got := Posix.IsAbs(tc.in); got != tc.abs {
			t.Errorf("Posix.IsAbs(%q) = %v, want %v", tc.in, got, tc.abs)
		}
	}
}

func TestWin32ExtDirIsAbs(t *testing.T) {
	for _, tc := range []struct {
		in, ext, dir string
		abs          bool
	}{
		{`C:\a\b.SPIN2`, `.SPIN2`, `C:\a`, true},
		{`\\srv\share\x.spin2`, `.spin2`, `\\srv\share\`, true},
		{`C:`, ``, `C:`, false},
		{`C:x.spin2`, `.spin2`, `C:`, false},
		{`C:\`, ``, `C:\`, true},
		{`c:/a/b.spin2`, `.spin2`, `c:/a`, true},
		{`a\b/c.lst`, `.lst`, `a\b`, false},
		{`\\srv\share`, ``, `\\srv\share`, true},
		{`\\srv\share\`, ``, `\\srv\share\`, true},
		{`\\srv`, ``, `\`, true},
		{`\\.\PHYSICALDRIVE0`, ``, `\\.\PHYSICALDRIVE0`, true},
		{`x.spin2dir\ok.spin2`, `.spin2`, `x.spin2dir`, false},
		{`..\a`, ``, `..`, false},
		{`a\..\..\b`, ``, `a\..\..`, false},
		{`CON:`, ``, `.`, false},
		{`NULL`, ``, `.`, false},
		{`C:\a\..\..`, ``, `C:\a\..`, true},
		{`/a/b`, ``, `/a`, true},
		{`a:b`, ``, `a:`, false},
		{`foo\`, ``, `.`, false},
		{`\`, ``, `\`, true},
		{`/`, ``, `/`, true},
		{`\\`, ``, `\`, true},
		{`.hidden`, ``, `.`, false},
		{`a\.hidden`, ``, `a`, false},
		{`C:.hidden`, ``, `C:`, false},
		{`C:..`, ``, `C:`, false},
		{`ok.spin2`, `.spin2`, `.`, false},
		{`sub\..\ok.spin2`, `.spin2`, `sub\..`, false},
		{`a.b.c\`, `.c`, `.`, false},
		{`C:\a.b\`, `.b`, `C:\`, true},
		{``, ``, `.`, false},
		{`C:\x\y.spin2`, `.spin2`, `C:\x`, true},
	} {
		if got := Win32.Ext(tc.in); got != tc.ext {
			t.Errorf("Win32.Ext(%q) = %q, want %q", tc.in, got, tc.ext)
		}
		if got := Win32.Dir(tc.in); got != tc.dir {
			t.Errorf("Win32.Dir(%q) = %q, want %q", tc.in, got, tc.dir)
		}
		if got := Win32.IsAbs(tc.in); got != tc.abs {
			t.Errorf("Win32.IsAbs(%q) = %v, want %v", tc.in, got, tc.abs)
		}
	}
}

func TestWin32Base(t *testing.T) {
	for _, tc := range []struct{ in, suffix, want string }{
		{`C:\a\b.SPIN2`, `.spin2`, `b.SPIN2`},
		{`C:\a\b.SPIN2`, `.SPIN2`, `b`},
		{`\\srv\share\x.spin2`, `.spin2`, `x`},
		{`C:x.spin2`, `.spin2`, `x`},
		{`C:`, ``, ``},
		{`C:\`, ``, ``},
		{`a/b\c.spin2\`, `.spin2`, `c`},
		{`\\srv\share`, ``, `share`},
		{`C:\x\y.spin2`, `.spin2`, `y`},
		{`x`, `x`, ``},
		{`C:.spin2`, `.spin2`, `.spin2`},
	} {
		if got := Win32.Base(tc.in, tc.suffix); got != tc.want {
			t.Errorf("Win32.Base(%q, %q) = %q, want %q", tc.in, tc.suffix, got, tc.want)
		}
	}
}

func TestWin32Join(t *testing.T) {
	for _, tc := range []struct {
		elem []string
		want string
	}{
		{[]string{`C:\a`, `b.bin`}, `C:\a\b.bin`},
		{[]string{`\\srv\share`, `x.bin`}, `\\srv\share\x.bin`},
		{[]string{`C:\a\b`, `..\c.bin`}, `C:\a\c.bin`},
		{[]string{`.`, `x.bin`}, `x.bin`},
		{[]string{`sub`, `x.bin`}, `sub\x.bin`},
		{[]string{`a/b`, `c`}, `a\b\c`},
		{[]string{`//a`, `b`}, `\\a\b\`},
		{[]string{`\\\a`, `b`}, `\a\b`},
		{[]string{`a`, `..\..\b`}, `..\b`},
		{[]string{`C:`, `x`}, `C:\x`},
		{[]string{`c:\`, `..`}, `c:\`},
		{[]string{`a`, `CON:`}, `a\CON:`},
		{[]string{`com1:`, `x`}, `com1:\x`},
		{[]string{`a:b`, `c`}, `a:b\c`},
		{[]string{`x`, `y:`}, `.\x\y:`},
		{[]string{`\\.\pipe`, `x`}, `\\.\pipe\x`},
		{[]string{`\\?\COM1:`, `x`}, `\\?\COM1:\x`},
		{[]string{`a`, ``, `b\`}, `a\b\`},
		{[]string{}, `.`},
		{[]string{``}, `.`},
		{[]string{`NULL`}, `.\NULL`},
		{[]string{`a`, `nul`}, `a\nul`},
		{[]string{`//server`, `share`}, `\\server\share\`},
		{[]string{`/`, `..`}, `\`},
		{[]string{`C:\a\`, `\\b`}, `C:\a\b`},
		{[]string{`x.spin2dir`, `ok.bin`}, `x.spin2dir\ok.bin`},
		{[]string{`a\.\b`, `.`}, `a\b`},
		{[]string{`..`, `..`, `a`}, `..\..\a`},
		{[]string{`C:a`, `..\..`}, `C:..`},
		{[]string{`\\srv\share\a`, `..\..`}, `\\srv\share\`},
	} {
		if got := Win32.Join(tc.elem...); got != tc.want {
			t.Errorf("Win32.Join(%q) = %q, want %q", tc.elem, got, tc.want)
		}
	}
}

func TestNativeFollowsPlatform(t *testing.T) {
	want := Posix
	if runtime.GOOS == "windows" {
		want = Win32
	}
	if got := Native(); got != want {
		t.Errorf("Native() = %v on %s, want %v", got, runtime.GOOS, want)
	}
	const p = `C:\a\b.spin2`
	if Ext(p) != want.Ext(p) || Base(p, ".spin2") != want.Base(p, ".spin2") || Dir(p) != want.Dir(p) ||
		IsAbs(p) != want.IsAbs(p) || Join(p, "x") != want.Join(p, "x") {
		t.Errorf("the package functions do not use the native flavor for %q", p)
	}
}
