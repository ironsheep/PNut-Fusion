package errtext

import "strings"

// corrected are the texts of OpenSpin that hold a mistake of spelling, grammar
// or punctuation, or a word only its authors know, each with the text
// PNut-Fusion's own command line prints in its place.
var corrected = map[Error]Error{
	AddressNotLong:         "Address is not long-aligned",
	RetNotLong:             "?_RET address is not long-aligned",
	StrayClosingBrace:      `"}" must be preceded by "{" to form a comment`,
	BlockNotInFirstColumn:  "Block designator must be in the first column",
	BlockNestOverflow:      "Blocks are nested too deeply",
	SqrtOfNegative:         "Cannot compute the square root of a negative floating-point number",
	ClkFreqWithRC:          "_CLKFREQ and _XINFREQ are not allowed with RCFAST or RCSLOW",
	ClkFreqWithoutClkMode:  "_CLKFREQ or _XINFREQ is specified without _CLKMODE",
	ClockSymbolNotInteger:  "Symbols _CLKMODE, _CLKFREQ, and _XINFREQ can only be used as integer constants",
	ExpectedConItemEnd:     `Expected "=", "[", ",", or end of line`,
	FloatInInteger:         "Floating-point is not allowed in an integer expression",
	IntegerInFloat:         "An integer is not allowed in a floating-point expression",
	IntegerOperatorInFloat: "An integer operator is not allowed in a floating-point expression",
	FilenameNotQuoted:      `Invalid filename; use "FilenameInQuotes"`,
	FilenameTooLong:        "Filename is too long",
	OtherNotLast:           "OTHER must be the last case",
	StringNotAllowed:       "STRING is not allowed here",
}

// IsMissing reports whether msg is about something that is not there, and not
// about what is: an error of this kind at the end of a line is the end's own,
// and one of any other kind is of what the line ends with.
func IsMissing(msg Error) bool {
	return strings.HasPrefix(string(msg), "Expected ") || msg == FilenameNotQuoted
}

// Corrected returns msg as PNut-Fusion's own command line prints it: with
// OpenSpin's mistakes of spelling and grammar put right. The command line that
// reads as OpenSpin's prints msg itself.
func Corrected(msg Error) Error {
	if c, ok := corrected[msg]; ok {
		return c
	}
	return msg
}
