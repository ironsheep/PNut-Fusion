package cache

import "testing"

// Every Windows code a cache folder meets is named as a Node.js program names
// it, whatever system the test runs on.
func TestWindowsErrorNames(t *testing.T) {
	for _, c := range []struct {
		code uintptr
		want string
	}{
		{1, "EISDIR"},
		{2, "ENOENT"},
		{3, "ENOENT"},
		{4, "EMFILE"},
		{5, "EPERM"},
		{15, "ENOENT"},
		{19, "EROFS"},
		{32, "EBUSY"},
		{33, "EBUSY"},
		{39, "ENOSPC"},
		{80, "EEXIST"},
		{82, "ENOSPC"},
		{111, "ENAMETOOLONG"},
		{112, "ENOSPC"},
		{123, "ENOENT"},
		{126, "ENOENT"},
		{145, "ENOTEMPTY"},
		{161, "ENOENT"},
		{183, "EEXIST"},
		{203, "ENOENT"},
		{206, "ENAMETOOLONG"},
		{231, "EBUSY"},
		{267, "ENOENT"},
		{277, "ENOSPC"},
		{740, "EACCES"},
		{1100, "ENOSPC"},
		{1314, "EPERM"},
		{1920, "EACCES"},
		{1921, "ELOOP"},
		{4392, "ENOENT"},
	} {
		if got, ok := windowsName("write", c.code); !ok || got != c.want {
			t.Errorf("code %d: got %q, %v; want %q", c.code, got, ok, c.want)
		}
	}
	if n := len(windowsErrorNames); n != 30 {
		t.Errorf("%d codes named, want 30", n)
	}
}

// Creating a folder whose name the system refuses, or whose path runs through
// a file, is EINVAL; any other action names those codes ENOENT.
func TestWindowsCreateNames(t *testing.T) {
	for _, code := range []uintptr{errorInvalidName, errorDirectory} {
		if got, _ := windowsName("create", code); got != "EINVAL" {
			t.Errorf("create, code %d: got %q, want EINVAL", code, got)
		}
		for _, action := range []string{"clear", "write"} {
			if got, _ := windowsName(action, code); got != "ENOENT" {
				t.Errorf("%s, code %d: got %q, want ENOENT", action, code, got)
			}
		}
	}
	if got, _ := windowsName("create", 5); got != "EPERM" {
		t.Errorf("create, code 5: got %q, want EPERM", got)
	}
}

// A Windows code with no name leaves the error's own text to be shown.
func TestWindowsUnnamedCode(t *testing.T) {
	for _, code := range []uintptr{0, 6, 87, 1392} {
		if name, ok := windowsName("create", code); ok {
			t.Errorf("code %d: named %q, want no name", code, name)
		}
	}
}
