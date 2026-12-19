// Package errtext holds the texts of the Spin1 compiler's error messages,
// each written once.
//
// A text is the message exactly as the compiler prints it after
// "file(line:column) : error : ". The texts are OpenSpin's 118, in OpenSpin's
// order, from OpenSpin d1991aa PropellerCompiler/ErrorStrings.cpp; the line of
// that file is given beside each one. Three of them state a limit the compiler
// does not have, and say the one it has instead (SymbolTooLong,
// TooManyDatSymbols, TooManyLocals). The functions after them make the texts
// that name a size or a file.
package errtext

import (
	"strconv"
	"strings"
)

// Error is the text of a compile error. A stage returns it as its error, and
// the compiler gives it the place in the source it blames.
type Error string

func (e Error) Error() string { return string(e) }

// The texts, in OpenSpin's order.
const (
	AddressNotLong                Error = "Address is not long"                                                        // ErrorStrings.cpp:15
	AddressOutOfRange             Error = "Address is out of range"                                                    // ErrorStrings.cpp:16
	StrayClosingBrace             Error = `"}" must be preceeded by "{" to form a comment`                             // ErrorStrings.cpp:17
	BlockNotInFirstColumn         Error = "Block designator must be in first column"                                   // ErrorStrings.cpp:18
	BlockNestOverflow             Error = "Blocknest stack overflow"                                                   // ErrorStrings.cpp:19
	SqrtOfNegative                Error = "Cannot compute square root of negative floating-point number"               // ErrorStrings.cpp:20
	ConstantTooBig                Error = "Constant exceeds 32 bits"                                                   // ErrorStrings.cpp:21
	ClkFreqRequired               Error = "_CLKFREQ or _XINFREQ must be specified"                                     // ErrorStrings.cpp:22
	CallSymbolTooLong             Error = "CALL symbol must not exceed 252 characters"                                 // ErrorStrings.cpp:23
	ClkFreqWithRC                 Error = "_CLKFREQ/_XINFREQ not allowed with RCFAST/RCSLOW"                           // ErrorStrings.cpp:24
	ClkFreqWithoutClkMode         Error = "_CLKFREQ/_XINFREQ specified without _CLKMODE"                               // ErrorStrings.cpp:25
	DivideByZero                  Error = "Divide by zero"                                                             // ErrorStrings.cpp:26
	DestinationTooBig             Error = "Destination register cannot exceed $1FF"                                    // ErrorStrings.cpp:27
	ExpectedEffectOrEnd           Error = "Expected an assembly effect or end of line"                                 // ErrorStrings.cpp:28
	ExpectedEffect                Error = "Expected an assembly effect"                                                // ErrorStrings.cpp:29
	ExpectedInstruction           Error = "Expected an assembly instruction"                                           // ErrorStrings.cpp:30
	ExpectedBinaryOrRightParen    Error = `Expected a binary operator or ")"`                                          // ErrorStrings.cpp:31
	ExpectedConstantName          Error = "Expected a constant name"                                                   // ErrorStrings.cpp:32
	ExpectedTerm                  Error = `Expected a constant, unary operator, or "("`                                // ErrorStrings.cpp:33
	ExpectedDatSymbol             Error = "Expected a DAT symbol"                                                      // ErrorStrings.cpp:34
	ExpectedExpressionTerm        Error = "Expected an expression term"                                                // ErrorStrings.cpp:35
	ExpectedInstructionOrVariable Error = "Expected an instruction or variable"                                        // ErrorStrings.cpp:36
	ExpectedLocalSymbol           Error = "Expected a local symbol"                                                    // ErrorStrings.cpp:37
	ExpectedMemoryAfterAt         Error = `Expected a memory variable after "@"`                                       // ErrorStrings.cpp:38
	ExpectedSubroutineName        Error = "Expected a subroutine name"                                                 // ErrorStrings.cpp:39
	ExpectedSubroutineOrObject    Error = "Expected a subroutine or object name"                                       // ErrorStrings.cpp:40
	NoClosingQuote                Error = "Expected a terminating quote"                                               // ErrorStrings.cpp:41
	ExpectedUniqueObjectName      Error = "Expected a unique object name"                                              // ErrorStrings.cpp:42
	ExpectedVariable              Error = "Expected a variable"                                                        // ErrorStrings.cpp:43
	ExpectedUniqueConstantName    Error = `Expected a unique constant name or "#"`                                     // ErrorStrings.cpp:44
	ExpectedUniqueDatName         Error = "Expected a unique name, BYTE, WORD, LONG, or assembly instruction"          // ErrorStrings.cpp:45
	ExpectedUniqueParameterName   Error = "Expected a unique parameter name"                                           // ErrorStrings.cpp:46
	ExpectedUniqueResultName      Error = "Expected a unique result name"                                              // ErrorStrings.cpp:47
	ExpectedUniqueSubroutineName  Error = "Expected a unique subroutine name"                                          // ErrorStrings.cpp:48
	ExpectedUniqueVariableName    Error = "Expected a unique variable name"                                            // ErrorStrings.cpp:49
	ExpectedSize                  Error = "Expected BYTE, WORD, or LONG"                                               // ErrorStrings.cpp:50
	ExpectedCommaOrEnd            Error = `Expected "," or end of line`                                                // ErrorStrings.cpp:51
	ExpectedColon                 Error = `Expected ":"`                                                               // ErrorStrings.cpp:52
	ExpectedComma                 Error = `Expected ","`                                                               // ErrorStrings.cpp:53
	ExpectedCommaOrRightParen     Error = `Expected "," or ")"`                                                        // ErrorStrings.cpp:54
	ClkFreqAndXinFreq             Error = "Either _CLKFREQ or _XINFREQ must be specified, but not both"                // ErrorStrings.cpp:55
	ExpectedDot                   Error = `Expected "."`                                                               // ErrorStrings.cpp:56
	ExpectedEnd                   Error = "Expected end of line"                                                       // ErrorStrings.cpp:57
	ExpectedConItemEnd            Error = `Expected "=" "[" "," or end of line`                                        // ErrorStrings.cpp:58
	ExpectedFrom                  Error = "Expected FROM"                                                              // ErrorStrings.cpp:59
	ExpressionTooComplex          Error = "Expression is too complex"                                                  // ErrorStrings.cpp:60
	ExpectedLeftParen             Error = `Expected "("`                                                               // ErrorStrings.cpp:61
	ExpectedLeftBracket           Error = `Expected "["`                                                               // ErrorStrings.cpp:62
	ExpectedPrecompileOrArchive   Error = "Expected PRECOMPILE or ARCHIVE"                                             // ErrorStrings.cpp:63
	ExpectedPipeOrEnd             Error = `Expected "|" or end of line`                                                // ErrorStrings.cpp:64
	ExpectedPound                 Error = `Expected "#"`                                                               // ErrorStrings.cpp:65
	NoClosingBrace                Error = `Expected "}"`                                                               // ErrorStrings.cpp:66
	NoClosingDocBrace             Error = `Expected "}}"`                                                              // ErrorStrings.cpp:67
	ExpectedRightParen            Error = `Expected ")"`                                                               // ErrorStrings.cpp:68
	ExpectedRightBracket          Error = `Expected "]"`                                                               // ErrorStrings.cpp:69
	EmptyString                   Error = "Empty string"                                                               // ErrorStrings.cpp:70
	ExpectedStepOrEnd             Error = "Expected STEP or end of line"                                               // ErrorStrings.cpp:71
	ExpectedTo                    Error = "Expected TO"                                                                // ErrorStrings.cpp:72
	FilenameTooLong               Error = "Filename too long"                                                          // ErrorStrings.cpp:73
	FloatOutOfRange               Error = "Floating-point constant must be within +/- 3.4e+38"                         // ErrorStrings.cpp:74
	FloatInInteger                Error = "Floating-point not allowed in integer expression"                           // ErrorStrings.cpp:75
	FloatOverflow                 Error = "Floating-point overflow"                                                    // ErrorStrings.cpp:76
	BadBinary                     Error = "Invalid binary number"                                                      // ErrorStrings.cpp:77
	BadClkMode                    Error = "Invalid _CLKMODE specified"                                                 // ErrorStrings.cpp:78
	BadDoubleBinary               Error = "Invalid double-binary number"                                               // ErrorStrings.cpp:79
	DatFileNotFound               Error = "Internal DAT file not found"                                                // ErrorStrings.cpp:80
	BadFilenameChar               Error = "Invalid filename character"                                                 // ErrorStrings.cpp:81
	FilenameNotQuoted             Error = `Invalid filename, use "FilenameInQuotes"`                                   // ErrorStrings.cpp:82
	IntegerInFloat                Error = "Integer not allowed in floating-point expression"                           // ErrorStrings.cpp:83
	Internal                      Error = "Internal"                                                                   // ErrorStrings.cpp:84
	IntegerOperatorInFloat        Error = "Integer operator not allowed in floating-point expression"                  // ErrorStrings.cpp:85
	TooManyCases                  Error = "Limit of 64 cases exceeded"                                                 // ErrorStrings.cpp:86
	TooManyNestedBlocks           Error = "Limit of 8 nested blocks exceeded"                                          // ErrorStrings.cpp:87
	TooManyObjects                Error = "Limit of 32 unique objects exceeded"                                        // ErrorStrings.cpp:88
	TooManyDatFiles               Error = "Limit of 32 unique DAT files exceeded"                                      // ErrorStrings.cpp:89
	TooManyPrecompileFiles        Error = "Limit of 32 unique PRECOMPILE files exceeded"                               // ErrorStrings.cpp:90
	TooManyArchiveFiles           Error = "Limit of 32 unique ARCHIVE files exceeded"                                  // ErrorStrings.cpp:91
	ListTooLarge                  Error = "List is too large"                                                          // ErrorStrings.cpp:92
	TooManyDatSymbols             Error = "Limit of 1024 DAT symbols exceeded"                                         // ErrorStrings.cpp:93, which says 1,048,576
	TooManyElseIfs                Error = "Limit of 16 ELSEIFs exceeded"                                               // ErrorStrings.cpp:94
	TooManyLocals                 Error = "Limit of 8192 local variables exceeded"                                     // ErrorStrings.cpp:95, which says 4096
	TooManyParameters             Error = "Limit of 15 parameters exceeded"                                            // ErrorStrings.cpp:96
	TooManySubroutines            Error = "Limit of 256 subroutines + objects exceeded"                                // ErrorStrings.cpp:97
	MemoryInstructionEffect       Error = "Memory instructions cannot use WR/NR"                                       // ErrorStrings.cpp:98
	NoCases                       Error = "No cases encountered"                                                       // ErrorStrings.cpp:99
	NoPubMethods                  Error = "No PUB routines found"                                                      // ErrorStrings.cpp:100
	BadObjectCount                Error = "Object count must be from 1 to 255"                                         // ErrorStrings.cpp:101
	DistillerOverflow             Error = "Object distiller overflow"                                                  // ErrorStrings.cpp:102
	OriginExceedsFit              Error = "Origin exceeds FIT limit"                                                   // ErrorStrings.cpp:103
	ObjectTooBig                  Error = "Object exceeds 128k (before distilling)"                                    // ErrorStrings.cpp:104
	OriginTooBig                  Error = "Origin exceeds $1F0 limit"                                                  // ErrorStrings.cpp:105
	DollarNotAllowed              Error = `"$" is not allowed here`                                                    // ErrorStrings.cpp:106
	OtherNotLast                  Error = "OTHER must be last case"                                                    // ErrorStrings.cpp:107
	PubConListOverflow            Error = "PUB/CON list overflow"                                                      // ErrorStrings.cpp:108
	RetNotLong                    Error = "?_RET address is not long"                                                  // ErrorStrings.cpp:109
	RetOutOfRange                 Error = "?_RET address is out of range"                                              // ErrorStrings.cpp:110
	RegisterNotAllowed            Error = "Register is not allowed here"                                               // ErrorStrings.cpp:111
	ResInOrgx                     Error = "RES is not allowed in ORGX mode"                                            // ErrorStrings.cpp:112
	StackFreeTooBig               Error = "_STACK and _FREE must sum to under 8k"                                      // ErrorStrings.cpp:113
	ClockSymbolNotInteger         Error = "Symbols _CLKMODE, _CLKFREQ, _XINFREQ can only be used as integer constants" // ErrorStrings.cpp:114
	StringCharRange               Error = "String characters must range from 1 to 255"                                 // ErrorStrings.cpp:115
	DebugSymbolNotInteger         Error = "Symbol _DEBUG can only be used as an integer constant"                      // ErrorStrings.cpp:116
	SymbolTooLong                 Error = "Symbol exceeds 30 characters"                                               // ErrorStrings.cpp:117, which says 256
	SymbolDefined                 Error = "Symbol is already defined"                                                  // ErrorStrings.cpp:118
	StringNotAllowed              Error = "STRING not allowed here"                                                    // ErrorStrings.cpp:119
	SizeOverrideLarger            Error = "Size override must be larger"                                               // ErrorStrings.cpp:120
	SizeOverrideSmaller           Error = "Size override must be smaller"                                              // ErrorStrings.cpp:121
	SourceTooBig                  Error = "Source register/constant cannot exceed $1FF"                                // ErrorStrings.cpp:122
	StackFreeNotInteger           Error = "Symbols _STACK and _FREE can only be used as integer constants"             // ErrorStrings.cpp:123
	SymbolTableFull               Error = "Symbol table is full"                                                       // ErrorStrings.cpp:124
	NotInRepeat                   Error = "This instruction is only allowed within a REPEAT block"                     // ErrorStrings.cpp:125
	TooManyStrings                Error = "Too many string constants"                                                  // ErrorStrings.cpp:126
	TooManyStringChars            Error = "Too many string constant characters"                                        // ErrorStrings.cpp:127
	TooMuchVariableSpace          Error = "Too much variable space is declared"                                        // ErrorStrings.cpp:128
	UnrecognizedChar              Error = "Unrecognized character"                                                     // ErrorStrings.cpp:129
	UndefinedRet                  Error = "Undefined ?_RET symbol"                                                     // ErrorStrings.cpp:130
	UndefinedSymbol               Error = "Undefined symbol"                                                           // ErrorStrings.cpp:131
	VariableNeedsOperator         Error = "Variable needs an operator"                                                 // ErrorStrings.cpp:132
)

// defaultObjectLimit is the size, in bytes, ObjectTooBig names.
const defaultObjectLimit = 0x20000

// IsLimit reports whether msg is the text of a limit the program goes past: an
// object image, the string constants, the variable space, the distiller's
// table or the listing outgrowing what OpenSpin keeps room for. Such an error
// measures the whole program, which is not complete once an error is found.
func IsLimit(msg Error) bool {
	switch msg {
	case ObjectTooBig, TooManyStrings, TooManyStringChars, TooMuchVariableSpace, DistillerOverflow, ListTooLarge:
		return true
	}
	return strings.HasPrefix(string(msg), "Object exceeds ") && strings.HasSuffix(string(msg), " bytes (before distilling)")
}

// PerItem reports whether msg is the error of the one definition that has it, a
// CON item, a VAR item, an OBJ line or a method header, which the compile can
// pass over. It is not for a limit, nor for the error of a table that is full,
// which every definition after it meets again.
func PerItem(msg Error) bool {
	switch msg {
	case PubConListOverflow, TooManyObjects, TooManySubroutines, SymbolTableFull:
		return false
	}
	return !IsLimit(msg)
}

// ObjectExceeds is the text for an object image that outgrows limit bytes,
// the most it may hold: ObjectTooBig for the default limit, of 128 KiB, and
// otherwise a text that names the limit, which OpenSpin's does not.
func ObjectExceeds(limit int) Error {
	if limit == defaultObjectLimit {
		return ObjectTooBig
	}
	return Error("Object exceeds " + strconv.Itoa(limit) + " bytes (before distilling)")
}

// InvalidObjectFile is the text for the child object name, whose object file a
// parent cannot use. OpenSpin prints it with no place, and with the wrong name
// for a child that is not the first (OpenSpin d1991aa
// PropellerCompiler.cpp:913-922).
func InvalidObjectFile(name string) Error {
	return Error("Invalid object file " + name + ".OBJ")
}
