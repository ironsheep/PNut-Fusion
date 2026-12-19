package errtext

import "testing"

// Each text that is corrected is one of OpenSpin's, and reads as this table has
// it; every other text is printed as it is.
func TestCorrected(t *testing.T) {
	want := map[Error]string{
		AddressNotLong:         "Address is not long-aligned",
		RetNotLong:             "?_RET address is not long-aligned",
		StrayClosingBrace:      "\"}\" must be preceded by \"{\" to form a comment",
		BlockNotInFirstColumn:  "Block designator must be in the first column",
		BlockNestOverflow:      "Blocks are nested too deeply",
		SqrtOfNegative:         "Cannot compute the square root of a negative floating-point number",
		ClkFreqWithRC:          "_CLKFREQ and _XINFREQ are not allowed with RCFAST or RCSLOW",
		ClkFreqWithoutClkMode:  "_CLKFREQ or _XINFREQ is specified without _CLKMODE",
		ClockSymbolNotInteger:  "Symbols _CLKMODE, _CLKFREQ, and _XINFREQ can only be used as integer constants",
		ExpectedConItemEnd:     "Expected \"=\", \"[\", \",\", or end of line",
		FloatInInteger:         "Floating-point is not allowed in an integer expression",
		IntegerInFloat:         "An integer is not allowed in a floating-point expression",
		IntegerOperatorInFloat: "An integer operator is not allowed in a floating-point expression",
		FilenameNotQuoted:      "Invalid filename; use \"FilenameInQuotes\"",
		FilenameTooLong:        "Filename is too long",
		OtherNotLast:           "OTHER must be the last case",
		StringNotAllowed:       "STRING is not allowed here",
	}
	for _, tc := range texts {
		w, ok := want[tc.got]
		if !ok {
			w = tc.want
		}
		if got := Corrected(tc.got); string(got) != w {
			t.Errorf("Corrected(%q) = %q, want %q", tc.got, got, w)
		}
	}
}
