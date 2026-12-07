package p1run

import (
	"errors"
	"strings"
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

// TestRemovalBlockGrammar holds RemovalBlock to every form OpenSpin prints
// and refuses each way a block can fail to parse.
func TestRemovalBlockGrammar(t *testing.T) {
	const (
		head   = "Unused Method Elimination:\n"
		closed = "--------------------------\n"
		list15 = "---------------\n"
		counts = "    2 methods removed\n    1 objects removed\n  120 bytes saved\n"
	)
	for _, tc := range []struct {
		name, block string
	}{
		{"nothing removed", head + "Nothing removed.\n" + closed},
		{"counts alone, without -v", head + counts + closed},
		{"both lists", head + "Unused Objects:\nlib/Old\nUnused Methods:\nA.x\nB.y\n" + list15 + counts + closed},
		{"methods only", head + "Unused Methods:\nA.x\nB.y\n" + list15 + "    2 methods removed\n    0 objects removed\n   40 bytes saved\n" + closed},
		{"objects only", head + "Unused Objects:\nlib/Old\n" + list15 + "    0 methods removed\n    1 objects removed\n   40 bytes saved\n" + closed},
		{"wide counts", head + "123456 methods removed\n    1 objects removed\n 70000 bytes saved\n" + closed},
	} {
		got, err := RemovalBlock([]byte("Done.\n" + tc.block + "Program size is 1 bytes\n"))
		if err != nil || string(got) != tc.block {
			t.Errorf("%s: got %q, %v", tc.name, got, err)
		}
	}
	for _, tc := range []struct {
		name, block, want string
	}{
		{"an empty block", head + closed, "count line is missing"},
		{"text after nothing removed", head + "Nothing removed.\nextra\n" + closed, "only the closing line"},
		{"unknown line", head + "surprise\n" + closed, `want the "methods removed" count line`},
		{"lists without their end line", head + "Unused Methods:\nA.x\n" + counts + closed, "not a name"},
		{"an empty list", head + "Unused Objects:\nUnused Methods:\nA.x\n" + list15 + counts + closed, "list is empty"},
		{"lists whose end is not 15 dashes", head + "Unused Methods:\nA.x\n---------------------------\n" + counts + closed, "not a name"},
		{"counts out of order", head + "    1 objects removed\n    2 methods removed\n  120 bytes saved\n" + closed, `want the "methods removed" count line`},
		{"a missing count", head + "    2 methods removed\n    1 objects removed\n" + closed, `"bytes saved" count line is missing`},
		{"a negative count", head + "    2 methods removed\n    1 objects removed\n   -4 bytes saved\n" + closed, `want the "bytes saved" count line`},
		{"counts that disagree with the lists", head + "Unused Objects:\nlib/Old\nUnused Methods:\nA.x\n" + list15 + counts + closed, "the lists hold 1 and 1"},
		{"text after the counts", head + counts + "extra\n" + closed, "only the closing line"},
		{"methods listed before objects", head + "Unused Methods:\nA.x\nUnused Objects:\nlib/Old\n" + list15 + counts + closed, "not a name"},
	} {
		got, err := RemovalBlock([]byte("Done.\n" + tc.block + "Program size is 1 bytes\n"))
		switch {
		case err == nil:
			t.Errorf("%s: accepted %q", tc.name, got)
		case !errors.Is(err, ErrMalformedRemovalBlock) || errors.Is(err, ErrNoRemovalBlock):
			t.Errorf("%s: %v is not ErrMalformedRemovalBlock", tc.name, err)
		case !strings.Contains(err.Error(), tc.want):
			t.Errorf("%s: %v, want it to hold %q", tc.name, err, tc.want)
		case got != nil:
			t.Errorf("%s: a block %q was returned with the error", tc.name, got)
		}
	}
}
