package regress

import (
	"path/filepath"
	"strings"
)

// PNut-Fusion's own command line reports a P1 error OpenSpin finds in OpenSpin's
// words and at its place, but for two corrections: a text with a mistake of
// spelling or grammar is put right, and an error OpenSpin reports away from the
// mistake is reported at it. The goldens stay OpenSpin's. These tables are the
// corrections, written by hand from the corpus's sources and never from the
// compiler's output, and the harness expects of a compile the golden's error
// with them applied. `--openspin` is held to the goldens as they are.

// p1Wordings are the corrected texts, by OpenSpin's.
var p1Wordings = map[string]string{
	`"}" must be preceeded by "{" to form a comment`: `"}" must be preceded by "{" to form a comment`,
	`Blocknest stack overflow`:                       `Blocks are nested too deeply`,
	`Expected "=" "[" "," or end of line`:            `Expected "=", "[", ",", or end of line`,
	`Invalid filename, use "FilenameInQuotes"`:       `Invalid filename; use "FilenameInQuotes"`,
	`Filename too long`:                              `Filename is too long`,
	`Illegal Circular Reference`:                     `Illegal circular reference`,
	`Object Heap Overflow.`:                          `Object heap overflow`,
	`Object nesting exceeds limit of 16 levels.`:     `Object nesting exceeds limit of 16 levels`,
	`Object files exceed 128k.`:                      `Object files exceed 128k`,
	`DAT files exceed 128k.`:                         `DAT files exceed 128k`,

	// An article, a verb or a conjunction left out, and "long" for long-aligned.
	`Address is not long`:                                                        `Address is not long-aligned`,
	`?_RET address is not long`:                                                  `?_RET address is not long-aligned`,
	`Block designator must be in first column`:                                   `Block designator must be in the first column`,
	`Cannot compute square root of negative floating-point number`:               `Cannot compute the square root of a negative floating-point number`,
	`_CLKFREQ/_XINFREQ not allowed with RCFAST/RCSLOW`:                           `_CLKFREQ and _XINFREQ are not allowed with RCFAST or RCSLOW`,
	`_CLKFREQ/_XINFREQ specified without _CLKMODE`:                               `_CLKFREQ or _XINFREQ is specified without _CLKMODE`,
	`Symbols _CLKMODE, _CLKFREQ, _XINFREQ can only be used as integer constants`: `Symbols _CLKMODE, _CLKFREQ, and _XINFREQ can only be used as integer constants`,
	`Floating-point not allowed in integer expression`:                           `Floating-point is not allowed in an integer expression`,
	`Integer not allowed in floating-point expression`:                           `An integer is not allowed in a floating-point expression`,
	`Integer operator not allowed in floating-point expression`:                  `An integer operator is not allowed in a floating-point expression`,
	`OTHER must be last case`:                                                    `OTHER must be the last case`,
	`STRING not allowed here`:                                                    `STRING is not allowed here`,
}

// p1Move is an error of a case that OpenSpin reports away from the mistake:
// the file and line of the golden, its line 0 when it has none; those of the
// mistake; and the text there that the error blames.
type p1Move struct {
	golden, own string
	goldenLine  int
	ownLine     int
	item        string
	// text is the message, for an error whose golden says another thing than
	// what is wrong; "" when it is the golden's, corrected.
	text string
}

// p1NoTerm is the message for a value missing from a constant expression.
const p1NoTerm = `Expected a constant, unary operator, or "("`

// p1Moves are the errors reported away from the mistake, by area and case.
var p1Moves = map[string][]p1Move{
	// A comment that is never closed, reported at the end of the text: the
	// brace that opens it.
	"EXCEPT-tests/lex_brace_eof":    {{"top.spin", "top.spin", 8, 7, "{", ""}},
	"EXCEPT-tests/lex_docbrace_eof": {{"top.spin", "top.spin", 8, 7, "{{", ""}},

	// A constant defined twice, reported at the first definition: the second.
	"EXCEPT-tests/con_dup_forward":    {{"top.spin", "top.spin", 2, 4, "a", ""}},
	"EXCEPT-tests/con_siad_mismatch":  {{"top.spin", "top.spin", 2, 3, "a", ""}},
	"EXCEPT-tests/con_enuma_mismatch": {{"top.spin", "top.spin", 3, 6, "a", ""}},
	"EXCEPT-tests/con_enumx_mismatch": {{"top.spin", "top.spin", 3, 6, "a", ""}},

	// A string that is never closed, reported at the end of its line or after
	// its last character: the quote that opens it. All four are on its line.
	"EXCEPT-tests/lex_string_cr_cont":   {{"top.spin", "top.spin", 2, 2, `"`, ""}},
	"EXCEPT-tests/lex_string_cr_first":  {{"top.spin", "top.spin", 2, 2, `"`, ""}},
	"EXCEPT-tests/lex_string_eof_cont":  {{"top.spin", "top.spin", 5, 5, `"`, ""}},
	"EXCEPT-tests/lex_string_eof_first": {{"top.spin", "top.spin", 5, 5, `"`, ""}},

	// A "#" with no value after it, reported at the name after the comma.
	"EXCEPT-tests/con_pound_bad": {{"top.spin", "top.spin", 2, 2, ",", p1NoTerm}},

	// A line that ends where a value is missing, reported at the next line, which
	// OpenSpin reads on into: the end of the line.
	"MULTI-ERROR-tests/con_run_on":         {{"top.spin", "top.spin", 3, 2, "", p1NoTerm}},
	"MULTI-ERROR-tests/dat_run_on":         {{"top.spin", "top.spin", 7, 6, "", p1NoTerm}},
	"MULTI-ERROR-tests/lexical_before_con": {{"top.spin", "top.spin", 3, 2, "", p1NoTerm}},

	// A clock, stack or debug setting, reported at the first CON block or at
	// the end of the text: the constant to change.
	"EXCEPT-tests/clk_both_freqs":           {{"top.spin", "top.spin", 1, 4, "_xinfreq", ""}},
	"EXCEPT-tests/clk_freq_float":           {{"top.spin", "top.spin", 1, 3, "_clkfreq", ""}},
	"EXCEPT-tests/clk_freq_without_mode":    {{"top.spin", "top.spin", 1, 2, "_clkfreq", ""}},
	"EXCEPT-tests/clk_mode_float":           {{"top.spin", "top.spin", 1, 2, "_clkmode", ""}},
	"EXCEPT-tests/clk_mode_zero":            {{"top.spin", "top.spin", 1, 2, "_clkmode", ""}},
	"EXCEPT-tests/clk_rc_with_freq":         {{"top.spin", "top.spin", 1, 3, "_clkfreq", ""}},
	"EXCEPT-tests/clk_two_plls":             {{"top.spin", "top.spin", 1, 2, "_clkmode", ""}},
	"EXCEPT-tests/clk_two_xtals":            {{"top.spin", "top.spin", 1, 2, "_clkmode", ""}},
	"EXCEPT-tests/clk_xinfreq_float":        {{"top.spin", "top.spin", 1, 3, "_xinfreq", ""}},
	"EXCEPT-tests/clk_xinfreq_without_mode": {{"top.spin", "top.spin", 3, 4, "_XINFREQ", ""}},
	"EXCEPT-tests/clk_xtal_without_freq":    {{"top.spin", "top.spin", 1, 2, "_clkmode", ""}},
	"EXCEPT-tests/stack_too_big":            {{"top.spin", "top.spin", 1, 2, "_stack", ""}},
	"EXCEPT-tests/stack_not_const":          {{"top.spin", "top.spin", 6, 2, "_stack", ""}},
	"EXCEPT-tests/free_not_const":           {{"top.spin", "top.spin", 6, 4, "_free", ""}},
	"EXCEPT-tests/debug_not_const":          {{"top.spin", "top.spin", 6, 2, "_debug", ""}},
	"CON-tests/stack_negative":              {{"top.spin", "top.spin", 1, 2, "_stack", ""}},

	// Variables and images over their limits, reported at the end of the text:
	// the VAR block, or the OBJ line whose instances go past the limit.
	"EXCEPT-tests/var_total_overflow": {{"top.spin", "top.spin", 7, 1, "VAR", ""}},
	"EXCEPT-tests/obj_var_overflow":   {{"top.spin", "top.spin", 6, 2, `"child"`, ""}},

	// A file the source names that cannot be used, reported with no place: the
	// OBJ, FILE or #include line that names it.
	"EXCEPT-tests/self_include":       {{"top.spin", "top.spin", 0, 2, "", ""}},
	"EXCEPT-tests/missing_obj":        {{"nosuchobj.spin", "top.spin", 0, 2, `"nosuchobj"`, ""}},
	"EXCEPT-tests/circular_self":      {{"top.spin", "top.spin", 0, 2, `"top"`, ""}},
	"EXCEPT-tests/dat_file_missing":   {{"", "top.spin", 0, 5, `"nothere.bin"`, ""}},
	"EXCEPT-tests/dat_file_too_big":   {{"top.spin", "top.spin", 0, 5, `"big.bin"`, ""}},
	"DAT-PASM-tests/dat_file_missing": {{"", "top.spin", 0, 5, `"nofile.bin"`, ""}},
	"DAT-PASM-tests/dat_file_big":     {{"top.spin", "top.spin", 0, 5, `"big.bin"`, ""}},
	"DAT-PASM-tests/filename_253_ok":  {{"", "top.spin", 0, 5, `"aaa`, ""}},
	"OBJ-tests/nest_limit":            {{"c17.spin", "c16.spin", 0, 2, `"c17"`, ""}},
	"OBJ-tests/obj_over_128k":         {{"top.spin", "top.spin", 0, 6, `"big5"`, ""}},
	"EXCEPT-tests/obj_image_overflow": {{"top.spin", "top.spin", 10, 4, `"c3"`, ""}},
	"CLI-tests/include_path":          {{"inc_only.spin", "top.spin", 0, 2, `"inc_only"`, ""}},
	"CLI-tests/top_in_subdir":         {{"selfref.spin", "selfref.spin", 0, 2, `"selfref"`, ""}},
	"MULTI-ERROR-tests/two_missing_objects": {
		{"gone1.spin", "top.spin", 0, 2, `"gone1"`, ""},
		{"gone2.spin", "top.spin", 0, 3, `"gone2"`, ""},
	},

	// A file that is there but holds nothing, or text of no encoding the
	// compiler reads, where OpenSpin says it cannot be found.
	"EXCEPT-tests/empty_top": {{"top.spin", "top.spin", 0, 0, "", "Cannot compile top.spin; the file is empty"}},
	"CLI-tests/enc_utf16_be": {{"top.spin", "top.spin", 0, 0, "", "Cannot read the text of top.spin; save it as UTF-8"}},
}

// openSpinNoDatFile opens OpenSpin's message for a file of a FILE line that it
// cannot read, which it prints alone on its line, with no file and no place.
const openSpinNoDatFile = "Cannot find/open dat file: "

// ownP1Error is the error PNut-Fusion's own command line must report for the
// golden's error e of the case name in the area folder area, and the text of
// the source it blames, "" when the tables do not say.
func ownP1Error(area, name string, e listError) (own listError, item string) {
	switch text, ok := p1Wordings[e.Text]; {
	case ok:
		e.Text = text
	case strings.HasPrefix(e.Text, "Object exceeds runtime memory limit by "):
		e.Text = strings.TrimSuffix(e.Text, ".")
	case e.Text == "Can not find/open file.":
		e.Text = "Cannot find " + e.File
	case strings.HasPrefix(e.Text, openSpinNoDatFile):
		e.Text = "Cannot find " + strings.TrimPrefix(e.Text, openSpinNoDatFile)
	}
	for _, m := range p1Moves[filepath.Base(area)+"/"+name] {
		if m.golden != e.File || m.goldenLine != e.Line {
			continue
		}
		e.File, e.Line, item = m.own, m.ownLine, m.item
		if m.text != "" {
			e.Text = m.text
		}
		break
	}
	return e, item
}
