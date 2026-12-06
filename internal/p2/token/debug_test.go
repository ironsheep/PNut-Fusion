package token

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// TestDebugTickStrings holds DEBUG backtick strings to pnut-ts 1.55.12's
// element report (--regression element) for the same file, token by token.
// What each line shows:
//
//  2. after DEBUG( and a backtick, the text up to the next backtick is a
//     string; the parentheses of the command after it nest, and after the
//     command closes, the text up to the ')' is a string again, with its
//     leading space;
//  3. a continuation keeps the state: line 4 goes on inside the command;
//  5. a command left open at the end of the line ...
//  6. ... does not carry over: a new line leaves the DEBUG statement, so F
//     is a name;
//  7. a DEBUG that does not start its line has no strings;
//  8. DEBUG[1]( has them;
//  9. a single character between backticks.
func TestDebugTickStrings(t *testing.T) {
	got := lex(t,
		"PUB main() | x",
		"  debug(`a `(x,(x)) b)",
		"  debug(`c `(x, ...",
		"  x) d`)",
		"  debug(`e `(x",
		"  x := 1 `f`",
		"  x debug(`g`)",
		"  debug[1](`h`)",
		"  debug(`i`(x)",
		"",
	)
	check(t, got, []tok{
		// (0) -- Ln#1(0) type_block, block_pub COL(1-3) [PUB]
		{1, 0, spin2.TypeBlock, int64(spin2.BlockPub), 1, 3, false},
		{1, 4, undef, 0, 5, 4, false},
		{1, 8, left, 0, 9, 1, false},
		{1, 9, right, 0, 10, 1, false},
		{1, 11, op, 0xA91041D, 12, 1, false},
		{1, 13, undef, 0, 14, 1, false},
		{1, 14, end, 0, 16, 0, false},

		// (7) -- Ln#2(2) type_debug, (0) COL(3-7) [DEBUG]
		{2, 2, debugT, 0, 3, 5, false},
		{2, 7, left, 0, 8, 1, false},
		{2, 8, tick, 0, 9, 1, false},
		{2, 9, conInt, 'a', 10, 0, false},
		{2, 9, comma, 0, 10, 0, true},
		{2, 10, conInt, ' ', 11, 0, false},
		{2, 11, tick, 0, 12, 1, false},
		{2, 12, left, 0, 13, 1, false},
		{2, 13, undef, 0, 14, 1, false},
		{2, 14, comma, 0, 15, 1, false},
		{2, 15, left, 0, 16, 1, false},
		{2, 16, undef, 0, 17, 1, false},
		{2, 17, right, 0, 18, 1, false},
		{2, 18, right, 0, 19, 1, false},
		// (21) -- Ln#2(19) type_con_int, " " COL(20)
		{2, 19, conInt, ' ', 20, 0, false},
		{2, 19, comma, 0, 20, 0, true},
		{2, 20, conInt, 'b', 21, 0, false},
		{2, 21, right, 0, 22, 1, false},
		{2, 22, end, 0, 24, 0, false},

		// (26) -- Ln#3(2) type_debug, (0) COL(3-7) [DEBUG]
		{3, 2, debugT, 0, 3, 5, false},
		{3, 7, left, 0, 8, 1, false},
		{3, 8, tick, 0, 9, 1, false},
		{3, 9, conInt, 'c', 10, 0, false},
		{3, 9, comma, 0, 10, 0, true},
		{3, 10, conInt, ' ', 11, 0, false},
		{3, 11, tick, 0, 12, 1, false},
		{3, 12, left, 0, 13, 1, false},
		{3, 13, undef, 0, 14, 1, false},
		{3, 14, comma, 0, 15, 1, false},
		// (36) -- Ln#4(2) type_undefined, "X" COL(3) [X]
		{4, 2, undef, 0, 3, 1, false},
		{4, 3, right, 0, 4, 1, false},
		// (38) -- Ln#4(4) type_con_int, " " COL(5)
		{4, 4, conInt, ' ', 5, 0, false},
		{4, 4, comma, 0, 5, 0, true},
		{4, 5, conInt, 'd', 6, 0, false},
		{4, 6, tick, 0, 7, 1, false},
		{4, 7, right, 0, 8, 1, false},
		{4, 8, end, 0, 10, 0, false},

		// (44) -- Ln#5(2) type_debug, (0) COL(3-7) [DEBUG]
		{5, 2, debugT, 0, 3, 5, false},
		{5, 7, left, 0, 8, 1, false},
		{5, 8, tick, 0, 9, 1, false},
		{5, 9, conInt, 'e', 10, 0, false},
		{5, 9, comma, 0, 10, 0, true},
		{5, 10, conInt, ' ', 11, 0, false},
		{5, 11, tick, 0, 12, 1, false},
		{5, 12, left, 0, 13, 1, false},
		{5, 13, undef, 0, 14, 1, false},
		{5, 14, end, 0, 16, 0, false},

		// (54) -- Ln#6(2) type_undefined, "X" COL(3) [X]
		{6, 2, undef, 0, 3, 1, false},
		{6, 4, spin2.TypeAssign, 0, 5, 2, false},
		{6, 7, conInt, 1, 8, 1, false},
		{6, 9, tick, 0, 10, 1, false},
		// (58) -- Ln#6(10) type_undefined, "F" COL(11) [F]
		{6, 10, undef, 0, 11, 1, false},
		{6, 11, tick, 0, 12, 1, false},
		{6, 12, end, 0, 14, 0, false},

		// (61) -- Ln#7(2) type_undefined, "X" COL(3) [X]
		{7, 2, undef, 0, 3, 1, false},
		{7, 4, debugT, 0, 5, 5, false},
		{7, 9, left, 0, 10, 1, false},
		{7, 10, tick, 0, 11, 1, false},
		// (65) -- Ln#7(11) type_undefined, "G" COL(12) [G]
		{7, 11, undef, 0, 12, 1, false},
		{7, 12, tick, 0, 13, 1, false},
		{7, 13, right, 0, 14, 1, false},
		{7, 14, end, 0, 16, 0, false},

		// (69) -- Ln#8(2) type_debug, (0) COL(3-7) [DEBUG]
		{8, 2, debugT, 0, 3, 5, false},
		{8, 7, spin2.TypeLeftb, 0, 8, 1, false},
		{8, 8, conInt, 1, 9, 1, false},
		{8, 9, spin2.TypeRightb, 0, 10, 1, false},
		{8, 10, left, 0, 11, 1, false},
		{8, 11, tick, 0, 12, 1, false},
		// (75) -- Ln#8(12) type_con_int, "h" COL(13)
		{8, 12, conInt, 'h', 13, 0, false},
		{8, 13, tick, 0, 14, 1, false},
		{8, 14, right, 0, 15, 1, false},
		{8, 15, end, 0, 17, 0, false},

		// (79) -- Ln#9(2) type_debug, (0) COL(3-7) [DEBUG]
		{9, 2, debugT, 0, 3, 5, false},
		{9, 7, left, 0, 8, 1, false},
		{9, 8, tick, 0, 9, 1, false},
		{9, 9, conInt, 'i', 10, 0, false},
		{9, 10, tick, 0, 11, 1, false},
		{9, 11, left, 0, 12, 1, false},
		{9, 12, undef, 0, 13, 1, false},
		{9, 13, right, 0, 14, 1, false},
		{9, 14, end, 0, 16, 0, false},

		// (88) -- Ln#10(0) type_end_file COL(1)
		{10, 0, endFile, 0, 1, 0, false},
	})
}

// Inside a backtick string a "'" is a character, not a comment, and no
// whitespace is skipped after a command; a string that starts at its end
// is empty and gives no tokens. pnut-ts 1.55.12 gives the same tokens on
// these lines, after a PUB line:
//
//	(12) -- Ln#2(11) type_con_int, "'" COL(12)
//	(20) -- Ln#3(8) type_tick COL(9) [`]
//	(21) -- Ln#3(9) type_tick COL(10) [`]
func TestDebugTickStringEdges(t *testing.T) {
	check(t, lex(t, "  debug(`it's`)"), []tok{
		{1, 2, debugT, 0, 3, 5, false},
		{1, 7, left, 0, 8, 1, false},
		{1, 8, tick, 0, 9, 1, false},
		{1, 9, conInt, 'i', 10, 0, false},
		{1, 9, comma, 0, 10, 0, true},
		{1, 10, conInt, 't', 11, 0, false},
		{1, 10, comma, 0, 11, 0, true},
		{1, 11, conInt, '\'', 12, 0, false},
		{1, 11, comma, 0, 12, 0, true},
		{1, 12, conInt, 's', 13, 0, false},
		{1, 13, tick, 0, 14, 1, false},
		{1, 14, right, 0, 15, 1, false},
		{1, 15, end, 0, 17, 0, false},
		{1, 15, endFile, 0, 16, 0, false},
	})
	check(t, lex(t, "  debug(``)"), []tok{
		{1, 2, debugT, 0, 3, 5, false},
		{1, 7, left, 0, 8, 1, false},
		{1, 8, tick, 0, 9, 1, false},
		{1, 9, tick, 0, 10, 1, false},
		{1, 10, right, 0, 11, 1, false},
		{1, 11, end, 0, 13, 0, false},
		{1, 11, endFile, 0, 12, 0, false},
	})
}

// The braces in the text of a backtick string are checked as PNut's reader
// sees them: a comment closed within the text is text, a tick ends the check,
// a "}" with no "{" is an error, and a comment nothing closes is the
// unclosed-comment error. Measured on PNut v55 through pnut-ts 1.55.13:
// "`a {c} d", "`{c} d", "`a {{c}} d" and "`don't { x" build; "`a { b" with no
// close and "`a } b" fail.
func TestDebugTickStringBraces(t *testing.T) {
	for _, text := range []string{"`a {c} d", "`{c} d", "`a {{c}} d", "`don't { x", "`a {b {c} d} e"} {
		if _, err := Lex(doc("PUB main() | x", "  debug("+text+")", "  x := 1", "")); err != nil {
			t.Errorf("debug(%s) failed: %v", text, err)
		}
	}
	for _, tc := range []struct {
		text, msg string
		line      int
	}{
		{"`a } b", `"}" must be preceeded by "{" to form a comment`, 2},
		{"`a }} b", `"}" must be preceeded by "{" to form a comment`, 2},
		{"`a { b", `Expected "}"`, 4},
		{"`a {{ b", `Expected "}}"`, 4},
	} {
		e := lexErr(t, "PUB main() | x", "  debug("+tc.text+")", "  x := 1", "")
		if e.Msg != tc.msg || e.Line != tc.line {
			t.Errorf("debug(%s): %q at line %d, want %q at line %d", tc.text, e.Msg, e.Line, tc.msg, tc.line)
		}
	}
}
