// Package errtext holds the texts of the Spin2 compiler's error messages,
// each written once.
//
// A text is the message exactly as the compiler prints it after
// "file:line:error:". Where PNut numbers the site that raises a message, the
// number is part of the text as a "(mNNN)" suffix, so one message raised at
// two sites is two texts: "Divide by zero (m145)" for / and "Divide by zero
// (m141)" for +/.
package errtext

import "strconv"

// Error is the text of a compile error. A stage returns it as its error,
// and the compiler gives it the position of the token it was found at.
type Error string

func (e Error) Error() string { return string(e) }

// Texts of a token list the compiler cannot walk. The lexer always ends
// the list with the end of the file, so a compile never meets them.
const (
	// NoTokens is a token list with no tokens.
	NoTokens Error = "NO Elements"
	// NoEndOfFile is a token list that does not end with the end of the
	// file, which a walk would run off.
	NoEndOfFile Error = "Off end of Element List"
)

// Texts of the constant evaluator.
const (
	// ExpectedTerm is an expression term that is not a constant, a unary
	// operator or a parenthesis, outside a method.
	ExpectedTerm Error = `Expected a constant, unary operator, or "("`
	// IntOperatorInFloat is an operator with no float form in a float
	// expression.
	IntOperatorInFloat Error = "Integer operator not allowed in floating-point expression"
	// FloatInInt is a float constant, or FLOAT, in an integer expression.
	FloatInInt Error = "Floating-point not allowed in integer expression"
	// IntInFloat is an integer constant, a symbol address, $, a register,
	// SIZEOF, OFFSETOF, TRUNC or ROUND in a float expression.
	IntInFloat Error = "Integer not allowed in floating-point expression"
	// FloatOverflowConvert is a TRUNC or ROUND of a float too large for an
	// integer.
	FloatOverflowConvert Error = "Floating-point overflow (m344)"
	// ExpectedRegister is a # in a method's expression not followed by a
	// register or a cog DAT symbol.
	ExpectedRegister Error = "Expected a register symbol"
	// SizeofOnlyIn is a SIZEOF in a CON or OBJ block.
	SizeofOnlyIn Error = "SIZEOF() is only allowed in DAT, VAR, PUB, and PRI blocks"
	// OffsetofOnlyIn is an OFFSETOF in a CON or OBJ block.
	OffsetofOnlyIn Error = "OFFSETOF() is only allowed in DAT, VAR, PUB, and PRI blocks"
	// DollarOnlyInDat is a $ in a CON or OBJ block.
	DollarOnlyInDat Error = `"$" (DAT origin) is only allowed in DAT blocks`
	// DittoIndexOnlyInDitto is a $$ outside a DITTO block's instructions.
	DittoIndexOnlyInDitto Error = `"$$" (DITTO index) is only allowed within a DITTO block, inside a DAT block`
	// RegisterNotAllowed is a register outside a CON block and a PASM2
	// operand.
	RegisterNotAllowed Error = "Register is not allowed here"
	// InlineLocalNotLong is a byte or word local used by inline PASM2.
	InlineLocalNotLong Error = "For access via inline assembly, a local variable must be either a long, a structure, or a pointer, and be both within the first 16 longs and long-aligned (m450)"
	// InlineLocalOutOfReach is a long local inline PASM2 cannot reach: not
	// long-aligned, or past the first 16 longs.
	InlineLocalOutOfReach Error = "For access via inline assembly, a local variable must be either a long, a structure, or a pointer, and be both within the first 16 longs and long-aligned (m451)"
	// ExpectedDatSymbol is an @ in a constant not followed by a DAT symbol.
	ExpectedDatSymbol Error = "Expected a DAT symbol"
	// ExpectedObjectMember is an obj.NAME whose NAME the object does not
	// define.
	ExpectedObjectMember Error = "Expected an object constant, structure, or method"
	// ExpectedConstantName is an undefined name followed by a dot and no
	// name.
	ExpectedConstantName Error = "Expected a constant name (m081)"
	// UndefinedSymbol is a name no table holds, where a value is required.
	UndefinedSymbol Error = "Undefined symbol"
)

// Texts of the punctuation the compiler requires.
const (
	ExpectedLeftParen  Error = `Expected "("`
	ExpectedRightParen Error = `Expected ")" (m301)`
	ExpectedRightBrack Error = `Expected "]" (m311)`
	ExpectedColon      Error = `Expected ":"`
	ExpectedCommaOrEnd Error = `Expected "," or end of line`
)

// Texts of the CON block compiler.
const (
	// ConstantDefined is a line of the first CON pass that starts with a
	// constant already defined.
	ConstantDefined Error = `Expected a unique constant name, "#", or STRUCT (m210)`
	// ExpectedConstantItem is a CON item that starts with neither a new
	// name, a constant, # nor STRUCT.
	ExpectedConstantItem Error = `Expected a unique constant name, "#", or STRUCT (m211)`
	// ExpectedAfterName is a new name in a CON block followed by neither =,
	// [, a comma nor the end of the line. The text lacks a comma after "[".
	ExpectedAfterName Error = `Expected "=", "[" ",", or end of line`
	// ExpectedStructName is a STRUCT not followed by a new name.
	ExpectedStructName Error = "Expected a unique STRUCT name"
	// ExpectedStructBody is a STRUCT name followed by neither ( nor =.
	ExpectedStructBody Error = `Expected "(" or "="`
	// StructUnclosed is a STRUCT definition whose line ends before its
	// closing parenthesis.
	StructUnclosed Error = `Expected ")" (m300)`
	// SymbolDefined is a constant a later CON pass finds defined with a
	// different type or value.
	SymbolDefined Error = "Symbol is already defined (m541)"
	// BlockNotInFirstColumn is a block keyword that does not start its line.
	BlockNotInFirstColumn Error = "Block designator must be in first column"
)

// RequiresVersion is a CON item that starts with a name the language
// defines only from a later version than the source selects.
func RequiresVersion(name string, version int) Error {
	return Error(`"` + name + `" requires {Spin2_v` + strconv.Itoa(version) + `} or later`)
}

// Texts of the clock setting, which the constants _CLKFREQ, _XTLFREQ,
// _XINFREQ, _ERRFREQ, _RCFAST, _RCSLOW and _AUTOCLK select.
const (
	// ClockNotInteger is one of the clock constants defined as anything
	// but an integer constant.
	ClockNotInteger Error = "_CLKFREQ, _XTLFREQ, _XINFREQ, _ERRFREQ, _RCFAST, _RCSLOW can only be defined as integer constants"
	// ClockSetByCompiler is CLKMODE_ or CLKFREQ_ defined by the program.
	ClockSetByCompiler Error = "CLKMODE_ and CLKFREQ_ cannot be declared, since they are set by the compiler"
	// ClockConflict is a combination of clock constants no clock setting
	// follows from.
	ClockConflict Error = "Conflicting or deficient _CLKFREQ/_XTLFREQ/_XINFREQ/_RCFAST/_RCSLOW symbols found"
	// PLLNotAchievable is a _CLKFREQ no PLL setting reaches within
	// _ERRFREQ.
	PLLNotAchievable Error = "PLL settings could not be achieved per _CLKFREQ"
	// XinFreqRange is a crystal or input frequency the PLL cannot use.
	XinFreqRange Error = "_XINFREQ must be from 250_000 to 500_000_000"
	// ClkFreqRange is a _CLKFREQ the PLL cannot make.
	ClkFreqRange Error = "_CLKFREQ must be from 3_333_333 to 500_000_000"
	// AutoClockNotInteger is an _AUTOCLK that is not an integer constant.
	AutoClockNotInteger Error = "_AUTOCLK can only be defined as an integer constant"
)

// Texts of the placement of an object in hub RAM.
const (
	// ObjectTooLargeInterpreter is a program whose interpreter-prefixed
	// image, variables and stack leave the 24 MB the object buffer holds.
	ObjectTooLargeInterpreter Error = "Program exceeds 24576KB (m492)"
	// ObjectTooLargeMove is an object that cannot be moved up in the
	// object buffer.
	ObjectTooLargeMove Error = "Program exceeds 24576KB (m493)"
	// ObjectTableUnterminated is an object table with no entry that ends it.
	ObjectTableUnterminated Error = "LOOP EXCEEDED EMPTY BUFFER"
)

// HubExceeded is a program that does not fit the 512 KB of hub RAM, by
// over bytes.
func HubExceeded(over int) Error {
	return Error("Program requirement exceeds 512KB hub RAM by " + strconv.Itoa(over) + " bytes")
}

// Texts the constant folder raises.
const (
	// DivideByZeroDiv is an integer / by zero.
	DivideByZeroDiv Error = "Divide by zero (m145)"
	// DivideByZeroDivu is +/ by zero.
	DivideByZeroDivu Error = "Divide by zero (m141)"
	// DivideByZeroRem is // by zero.
	DivideByZeroRem Error = "Divide by zero (m142)"
	// DivideByZeroRemu is +// by zero.
	DivideByZeroRemu Error = "Divide by zero (m143)"
	// DivideByZeroFrac is FRAC by zero.
	DivideByZeroFrac Error = "Divide by zero (m144)"
	// DivisionOverflow is a FRAC quotient of 2^32 or more.
	DivisionOverflow Error = "Division overflow"
	// FloatOverflowResult is a float add, subtract, multiply, divide,
	// #> or <# whose result does not fit a float.
	FloatOverflowResult Error = "Floating-point overflow (m342)"
	// FloatOverflowCompare is a float comparison whose difference does
	// not fit a float.
	FloatOverflowCompare Error = "Floating-point overflow (m343)"
	// OperationNotImplemented is an operation the folder has no rule
	// for. Every operation of an expression has one; ? : is folded by the
	// evaluator, never by the folder.
	OperationNotImplemented Error = "this operation NOT YET IMPLEMENTED"
)
