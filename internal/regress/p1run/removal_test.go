package p1run

import (
	"errors"
	"testing"
)

func TestRemovalBlock(t *testing.T) {
	const (
		dashes26 = "--------------------------\n"
		lists    = "Unused Method Elimination:\nUnused Objects:\nlib/Old\nUnused Methods:\nDemo.spare\n" +
			"---------------\n    1 methods removed\n    1 objects removed\n   24 bytes saved\n" + dashes26
		nothing = "Unused Method Elimination:\nNothing removed.\n" + dashes26
		around  = "Compiling...\nDemo.spin\nDone.\n"
		after   = "Program size is 520 bytes\nOBJ listing...\n" + dashes26
	)
	for _, tc := range []struct{ name, stdout, want string }{
		{"lists", around + lists + after, lists},
		{"nothing removed", around + nothing + after, nothing},
		{"crlf kept", "Unused Method Elimination:\r\nNothing removed.\r\n--------------------------\r\nx\n",
			"Unused Method Elimination:\r\nNothing removed.\r\n--------------------------\r\n"},
	} {
		got, err := RemovalBlock([]byte(tc.stdout))
		if err != nil || string(got) != tc.want {
			t.Errorf("%s: got %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
	if _, err := RemovalBlock([]byte(around + "Program size is 520 bytes\n")); !errors.Is(err, ErrNoRemovalBlock) {
		t.Errorf("no block: %v, want ErrNoRemovalBlock", err)
	}
	if _, err := RemovalBlock([]byte("Unused Method Elimination:\nNothing removed.\n---------------\n")); err == nil || errors.Is(err, ErrNoRemovalBlock) {
		t.Errorf("an unclosed block: %v, want an error that is not ErrNoRemovalBlock", err)
	}
}
