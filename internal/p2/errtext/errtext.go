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

// Texts of the lexer.
const (
	// StrayClosingBrace is a } outside a comment.
	StrayClosingBrace Error = `"}" must be preceeded by "{" to form a comment`
	// SymbolTooLong is a name of more than 30 characters.
	SymbolTooLong Error = "Symbol exceeds 30 characters"
	// UnrecognizedCharacter is a character no element starts with.
	UnrecognizedCharacter Error = "Unrecognized character"
	// NoClosingQuote is a string the line ends before the end of.
	NoClosingQuote Error = "Expected a terminating quote"
	// EmptyString is "".
	EmptyString Error = "Empty string (m021)"
	// EmptyPacked is %"".
	EmptyPacked Error = "Empty string (m022)"
	// PackedTooLong is a %"abcd" of more than four characters.
	PackedTooLong Error = "No more than 4 characters can be packed into a long"
	// NoClosingBrace is a { comment the file ends before the end of.
	NoClosingBrace Error = `Expected "}"`
	// NoClosingDocBrace is a {{ comment the file ends before the end of.
	NoClosingDocBrace Error = `Expected "}}"`
	// BadQuaternary is a %% with no quaternary digit after it.
	BadQuaternary Error = "Invalid double-binary number"
	// IntegerTooBig is an integer that does not fit a long.
	IntegerTooBig Error = "Constant exceeds 32 bits"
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
	// ExpectedStructure is a SIZEOF of a name that is not a structure.
	ExpectedStructure Error = "Expected a structure name (m201)"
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
	// ExpectedEqualOrLeft is a STRUCT name, in the last pass, followed by
	// neither = nor (.
	ExpectedEqualOrLeft Error = `Expected "=", or "("`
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

// Texts of the download and DEBUG settings, which constants of those names
// make.
const (
	DownloadBaudNotInteger Error = "DOWNLOAD_BAUD can only be defined as an integer constant"
	DebugPinNotInteger     Error = "DEBUG_PIN can only be defined as an integer constant"
	DebugPinTxNotInteger   Error = "DEBUG_PIN_TX can only be defined as an integer constant"
	DebugPinRxNotInteger   Error = "DEBUG_PIN_RX can only be defined as an integer constant"
	DebugBaudNotInteger    Error = "DEBUG_BAUD can only be defined as an integer constant"
	DebugDisableNotInteger Error = "DEBUG_DISABLE can only be defined as an integer constant"
	DebugMaskNotInteger    Error = "DEBUG_MASK can only be defined as an integer constant"
)

// Texts of a DEBUG statement and the DEBUG data it makes.
const (
	// DebugRecordTooLong is a DEBUG record of more than 255 bytes, its
	// terminator among them.
	DebugRecordTooLong Error = "DEBUG data is too long (m150)"
	// DebugDataFull is a DEBUG record that does not fit the 16 KB of the table
	// that holds the records.
	DebugDataFull Error = "DEBUG data is too long (m151)"
	// DebugStackTooLong is a DEBUG statement that pushes more than 127 bytes
	// of values.
	DebugStackTooLong Error = "DEBUG data is too long (m152)"
	// DebugRecordsFull is a 256th distinct DEBUG record.
	DebugRecordsFull Error = "DEBUG data is too long (m153)"
	// DebugDataTooLong is DEBUG data that, collapsed with its table, is more
	// than the debugger holds.
	DebugDataTooLong Error = "DEBUG data is too long (m154)"
	// DebugMaskBit is a DEBUG[n] whose n is not a bit of the mask.
	DebugMaskBit Error = "DEBUG mask bit-number must be 0..31"
	// DebugMaskUndefined is a DEBUG[n] in a program that defines no
	// DEBUG_MASK.
	DebugMaskUndefined Error = "DEBUG_MASK symbol must be defined for DEBUG[0..31] usage"
	// DebugBackTickCommand is something after a ` that is not a DEBUG command
	// or one of the forms that stand for one.
	DebugBackTickCommand Error = `Expected "?", ".", "(", "$", "%", "#", or DEBUG command`
	// OpenString is a DEBUG string that no ` or line-ending ) ends.
	OpenString Error = "Open string"
	// DebugSimpleNoParams is a DEBUG command that shows its values as they are,
	// whose name ends in _, given none.
	DebugSimpleNoParams Error = "Expected an expression term (m171)"
	// DebugDualNoParams is the same of a command that takes its values in
	// pairs.
	DebugDualNoParams Error = "Expected an expression term (m170)"
	// DebugDualOdd is a pair command given an odd number of values.
	DebugDualOdd Error = "Expected an even number of parameters"
	// DebugRegisterRange is a register parameter of DEBUG in assembly that
	// is not a cog register.
	DebugRegisterRange Error = "Register parameter cannot exceed $3FF"
	// DebugClock is a DEBUG build whose clock is not an external one of at
	// least 10 MHz.
	DebugClock Error = "DEBUG requires at least 10 MHz of crystal/external clocking"
	// DebugCogsNotInteger and DebugDelayNotInteger are the settings the
	// debugger is patched with, defined as anything but an integer constant.
	DebugCogsNotInteger  Error = "DEBUG_COGS can only be defined as an integer constant"
	DebugDelayNotInteger Error = "DEBUG_DELAY can only be defined as an integer constant"
)

// Texts of the DAT block compiler: the line forms, the origin directives,
// FILE, DITTO and the data it enters.
const (
	// ExpectedEndOfLine is a line with more on it than its statement takes.
	ExpectedEndOfLine Error = "Expected end of line (m281)"
	// ExpectedComma and ExpectedPound are the punctuation an operand list
	// requires.
	ExpectedComma Error = `Expected ","`
	ExpectedPound Error = `Expected "#"`

	// ExpectedLocalSymbol is a . or : not followed by a name.
	ExpectedLocalSymbol Error = "Expected a local symbol"
	// TooManyDatSymbols is a DAT block that opens more than 9999 label
	// scopes.
	TooManyDatSymbols Error = "Limit of 10k DAT symbols exceeded"
	// DatSymbolDefined is a label, or a local label of its scope, that a DAT
	// line starts with when it is already defined.
	DatSymbolDefined Error = "Symbol is already defined (m540)"
	// DatStructNotHub is a DAT structure declared outside ORGH mode.
	DatStructNotHub Error = "DAT structures can only be declared in ORGH mode"
	// DatStructNoSymbol is a DAT structure declared with no name before it.
	DatStructNoSymbol Error = "DAT structure must be preceded by a symbol"
	// ExpectedDatLineStart is a DAT line that starts with none of a name,
	// BYTE, WORD, LONG, an instruction, or a directive.
	ExpectedDatLineStart Error = "Expected a unique name, BYTE, WORD, LONG, or assembly instruction"
	// ExpectedAsmInstruction is a condition not followed by an instruction.
	ExpectedAsmInstruction Error = "Expected an assembly instruction"
	// DirectiveNoSymbol is FIT, ORG, ORGH or ORGF with a name before it.
	DirectiveNoSymbol Error = "This directive cannot be preceded by a symbol"

	// ExpectedDittoEnd is a DITTO block with no END: at the end of the file,
	// at a block designator, or in an inline block.
	ExpectedDittoEndFile   Error = "Expected DITTO END (m260)"
	ExpectedDittoEndInline Error = "Expected DITTO END (m261)"
	ExpectedDittoEndBlock  Error = "Expected DITTO END (m262)"
	// ExpectedEndInline is an inline block that reaches its end with no END.
	ExpectedEndInline Error = "Expected END (m270)"
	// ExpectedEndAfterDitto is a line inside a DITTO block, at its closing
	// DITTO, that is not END.
	ExpectedEndAfterDitto Error = "Expected END (m271)"
	// ExpectedInlineLine is a line of an inline block that is none of an
	// instruction, a directive, data or END.
	ExpectedInlineLine Error = "Expected instruction, directive, BYTE/WORD/LONG, or END"
	// DittoCount is a negative DITTO count.
	DittoCount Error = "DITTO count must be a positive integer or zero"

	// FvarTooBigSigned and FvarTooBig are FVARS and FVAR values that do not
	// fit 29 bits.
	FvarTooBigSigned Error = "FVAR/FVARS data is too big (m350)"
	FvarTooBig       Error = "FVAR/FVARS data is too big (m351)"
	// ByteFit and WordFit are BYTEFIT and WORDFIT values out of range.
	ByteFit Error = "BYTEFIT values must range from -$80 to $FF"
	WordFit Error = "WORDFIT values must range from -$8000 to $FFFF"

	// HubFit and CogFit are FIT directives whose address is already passed.
	HubFit Error = "Hub address exceeds FIT limit"
	CogFit Error = "Cog address exceeds FIT limit"
	// ResInHub is RES in ORGH mode.
	ResInHub Error = "RES is not allowed in ORGH mode"
	// OrgfInHub is ORGF in ORGH mode.
	OrgfInHub Error = "ORGF is not allowed in ORGH mode"
	// OrgfBehind is ORGF to a cog address already passed.
	OrgfBehind Error = "Origin already exceeds target"
	// OrgInInline, OrghInInline and AlignInInline are directives an inline
	// block does not allow.
	OrgInInline   Error = "ORG not allowed within inline assembly code"
	OrghInInline  Error = "ORGH not allowed within inline assembly code"
	AlignInInline Error = "ALIGNW/ALIGNL not allowed within inline assembly code"
	// OrgInDitto and OrghInDitto are ORG and ORGH inside a DITTO block.
	OrgInDitto  Error = "ORG not allowed within a DITTO block"
	OrghInDitto Error = "ORGH not allowed within a DITTO block"

	// The cog address limits, by the site that checks them.
	CogLimitRes       Error = "Cog address exceeds limit (m110)"
	CogLimitOrgf      Error = "Cog address exceeds limit (m111)"
	CogLimitFile      Error = "Cog address exceeds limit (m112)"
	CogLimitData      Error = "Cog address exceeds limit (m113)"
	CogLimitResCount  Error = "Cog address exceeds limit (m114)"
	CogLimitOrgLimit  Error = "Cog address exceeds limit (m115)"
	CogCeilingOrg     Error = "Cog address exceeds $400 limit (m120)"
	CogCeilingOrgEnd  Error = "Cog address exceeds $400 limit (m121)"
	CogSymbolAligned  Error = "Cog symbol must be long-aligned"
	HubBelowCode      Error = "Hub address below $400 limit"
	HubCeilingOrgh    Error = "Hub address exceeds $100000 ceiling (m360)"
	HubCeilingOrghEnd Error = "Hub address exceeds $100000 ceiling (m361)"
	HubLimitOrgh      Error = "Hub address exceeds limit (m370)"
	HubLimitFile      Error = "Hub address exceeds limit (m371)"
	HubLimitData      Error = "Hub address exceeds limit (m372)"
	HubDecrease       Error = "Hub address cannot decrease"

	// InvalidFilename and its kin are a FILE name that is not a quoted
	// string of allowed characters.
	InvalidFilename          Error = `Invalid filename, use "FilenameInQuotes"`
	InvalidFilenameCharacter Error = "Invalid filename character"
	FilenameTooLong          Error = "Filename too long"
)

// Texts of the structure definitions of the CON blocks and of OFFSETOF.
const (
	StructLimit               Error = "Limit of 4096 data structure definitions exceeded (m622)"
	ExpectedExistingStruct    Error = "Expected an existing STRUCT name (m641)"
	ExpectedMemberName        Error = "Expected a symbol (m191)"
	ExpectedBitfieldName      Error = "Expected a symbol (m192)"
	ExpectedCommaOrRightParen Error = `Expected "," or ")"`
	ExpectedLeftBrack         Error = `Expected "["`
	InstanceCountLow          Error = "Instance count cannot be less than 1"
	InstanceCountHigh         Error = "Instance count cannot exceed $10000"
	IndexedStructSizeMember   Error = "Indexed structures cannot exceed $FFFF bytes in size (m400)"
	IndexedStructSize         Error = "Indexed structures cannot exceed $FFFF bytes in size (m402)"
	StructSizeMember          Error = "Structure exceeds hub range of $FFFFF (m530)"
	StructSize                Error = "Structure exceeds hub range of $FFFFF (m531)"
	StructSizeIndex           Error = "Structure exceeds hub range of $FFFFF (m534)"
	StructSizeOffset          Error = "Structure exceeds hub range of $FFFFF (m535)"
	BitfieldNotBWL            Error = "Bitfields are only allowed for BYTE/WORD/LONG members"
	BitNumber                 Error = "Bit number exceeds BYTE/WORD/LONG boundary (m680)"
	BitNumberOrder            Error = "Lower bit number cannot exceed upper bit number"
	// ExpectedExistingStructOffsetof, ExpectedMemberNameOffsetof and
	// MemberNotFound are the names an OFFSETOF does not find.
	ExpectedExistingStructOffsetof Error = "Expected an existing STRUCT name (m640)"
	ExpectedMemberNameOffsetof     Error = "Expected a structure member name (m650)"
	MemberNotFound                 Error = "Structure does not contain this BYTE/WORD/LONG/STRUCT name (m660)"
	StructIndex                    Error = "Structure index must be from 0 to $FFFF (m670)"
)

// Texts of the VAR block compiler.
const (
	// ExpectedVarStart is a VAR item that starts with none of a new name, a
	// size, ^, a structure name, ALIGNW or ALIGNL.
	ExpectedVarStart Error = `Expected a unique variable name, STRUCT name, BYTE, WORD, LONG, "^", ALIGNW, or ALIGNL (m240)`
	// ExpectedVarName is a variable type with no new name after it.
	ExpectedVarName Error = "Expected a unique variable name"
	// ExpectedVarPointerType is a ^ not followed by a size or a structure
	// name.
	ExpectedVarPointerType Error = "Expected BYTE, WORD, LONG, or STRUCT name"
	// PointerArray is a pointer variable given a count.
	PointerArray Error = "Pointers cannot be arrays (m480)"
	// VarSpaceCount, VarSpace and VarSpaceAlign are the VAR blocks asking for
	// more variable space than there is, by the site that finds it.
	VarSpaceCount Error = "Too much variable space is declared (m600)"
	VarSpace      Error = "Too much variable space is declared (m601)"
	VarSpaceAlign Error = "Too much variable space is declared (m602)"
)

// InvalidFilenameDefined is a FILE name that is a preprocessor symbol from
// -D or an exportdef, written where a quoted name belongs.
func InvalidFilenameDefined(name string) Error {
	return Error(`Invalid filename: "` + name + `" is a preprocessor symbol (from -D or #pragma exportdef); ` +
		`such symbols carry presence only and cannot be used as a value here -- use a quoted filename`)
}

// DatFileNotFound is a FILE whose data file no folder holds, found by the
// check before the first pass or by the assembler.
func DatFileNotFound(name string, preload bool) Error {
	if preload {
		return Error("DAT file not found [" + name + "] (preload)")
	}
	return Error("DAT file not found [" + name + "]")
}

// DatFileUnreadable is a data file found but not read, found when the entry of
// an object that holds it is stored.
func DatFileUnreadable(name string) Error { return Error("Unable to read DAT file [" + name + "]") }

// DatFileMissing is a FILE whose data file the assembler added to the
// object's data files, but whose name the list does not answer to.
func DatFileMissing(name string) Error {
	return Error("ERROR[INTERNAL] file [" + name + "] missing from mid-pass list of data files")
}

// Texts of the PASM2 instruction operands and effects.
const (
	RegisterTooBig      Error = "Register cannot exceed $1FF"
	ConstantTooBig      Error = "Constant must be from 0 to 511 (m130)"
	ConstantTooBigPtr   Error = "Constant must be from 0 to 255"
	AddressTooBigLoc    Error = "Address must not exceed $FFFFF (m000)"
	AddressTooBigBr     Error = "Address must not exceed $FFFFF (m001)"
	RelativeCrossing    Error = "Relative addresses cannot cross between cog and hub domains"
	RelativeAlignedLng  Error = "Relative address is not aligned with instruction (m500)"
	RelativeAligned     Error = "Relative address is not aligned with instruction (m501)"
	RelativeRange       Error = "Relative address is out of range"
	RepAlignment        Error = "REP block end is out of alignment"
	RepRange            Error = "REP block end is out of range"
	NopCondition        Error = "NOP cannot have a condition or _RET_"
	ExpectedWcWzWcz     Error = "Expected WC, WZ, or WCZ"
	ExpectedEffectOrEnd Error = "Expected an assembly effect or end of line"
	EffectNotAllowed    Error = "This effect is not allowed for this instruction"
	ExpectedLogicEffect Error = "Expected WC, WZ, ANDC, ANDZ, ORC, ORZ, XORC, or XORZ"
	PtrIndexRange16     Error = "PTRA/PTRB index constant must range from 1 to 16"
	PtrIndexRange6      Error = "PTRA/PTRB index constant must range from -32 to 31"

	// The CALLD, LOC and similar D registers that must name PA, PB, PTRA or
	// PTRB, by the site that checks them.
	CalldRegisterHub      Error = "D register must be PA/PB/PTRA/PTRB (m160)"
	CalldRegisterHubFar   Error = "D register must be PA/PB/PTRA/PTRB (m161)"
	CalldRegisterCog      Error = "D register must be PA/PB/PTRA/PTRB (m162)"
	CalldRegisterAbsolute Error = "D register must be PA/PB/PTRA/PTRB (m163)"
	LocRegister           Error = "D register must be PA/PB/PTRA/PTRB (m164)"

	// The selector of SETNIB, GETBYTE and the like, by the size of its range
	// and whether it is the set or the get form.
	SelectorTo1Set Error = "Selector must be 0 to 1 (m550)"
	SelectorTo1Get Error = "Selector must be 0 to 1 (m551)"
	SelectorTo3Set Error = "Selector must be 0 to 3 (m560)"
	SelectorTo3Get Error = "Selector must be 0 to 3 (m561)"
	SelectorTo7Set Error = "Selector must be 0 to 7 (m570)"
	SelectorTo7Get Error = "Selector must be 0 to 7 (m571)"
)

// Texts of the method declarations: the method table pass and the
// parameters, results and locals of the method compile.
const (
	NoPubOrDat               Error = "No PUB method or DAT block found"
	ExpectedUniqueMethodName Error = "Expected a unique method name"
	ExpectedParamName220     Error = "Expected a unique parameter name (m220)"
	ExpectedParamName221     Error = "Expected a unique parameter name (m221)"
	ExpectedResultName230    Error = "Expected a unique result name (m230)"
	ExpectedResultName231    Error = "Expected a unique result name (m231)"
	ExpectedLocalName241     Error = `Expected a unique variable name, STRUCT name, BYTE, WORD, LONG, "^", ALIGNW, or ALIGNL (m241)`
	ExpectedLocalName242     Error = `Expected a unique variable name, STRUCT name, BYTE, WORD, LONG, "^", ALIGNW, or ALIGNL (m242)`
	PointerArrayLocal        Error = "Pointers cannot be arrays (m481)"
	ParamsLimit              Error = "Limit of 127 parameters exceeded (m430)"
	ParamsLimitPtr           Error = "Limit of 127 parameters exceeded (m431)"
	ResultsLimit             Error = "Limit of 15 results exceeded (m440)"
	ResultsLimitPtr          Error = "Limit of 15 results exceeded (m441)"
	SubsLimit                Error = "Limit of 1024 PUB/PRI methods exceeded"
	LocalsLimit              Error = "Limit of 64KB of local variables exceeded"
	ExpectedPipeOrEnd        Error = `Expected "|" or end of line`
	// InterfaceOverflow is an object whose constants, structures and PUB
	// methods fill more than the 64 KB its interface may take.
	InterfaceOverflow Error = "PUB/CON list overflow"
	// ExpectedResultCount is a method pointer's :count that is neither an
	// integer constant nor a structure.
	ExpectedResultCount Error = "Expected integer constant or structure (for size)"
)

// Texts of the flow-control blocks of a method.
const (
	ElseIfLimit       Error = "Limit of 256 ELSEIF/ELSEIFNOTs exceeded"
	OtherLast470      Error = "OTHER must be last case (m470)"
	OtherLast471      Error = "OTHER must be last case (m471)"
	CaseLimit         Error = "Limit of 256 CASE elements exceeded"
	CaseFastLimit     Error = "Limit of 256 CASE_FAST elements exceeded"
	NoCases460        Error = "No cases encountered (m460)"
	NoCases461        Error = "No cases encountered (m461)"
	CaseFastNotUnique Error = "CASE_FAST index is not unique"
	CaseFastTooBig    Error = "CASE_FAST block exceeds 64KB"
	CaseFastSpan      Error = "CASE_FAST values must be within 255 of each other"
	ExpectedWith      Error = "Expected WITH"
	ExpectedFrom      Error = "Expected FROM"
	ExpectedTo        Error = "Expected TO"
	ExpectedStepOrEnd Error = "Expected STEP or end of line"
	NextQuitLevel     Error = "NEXT/QUIT level must be from 1 to 15"
	NextQuitNotNested Error = "NEXT/QUIT is not sufficiently nested within REPEAT block(s)"
	InternalNextQuit  Error = "Internal error! - ci_next_quit()"
	// InternalOptimizeBlockReplay is a kept compile of a block that differs
	// from compiling the block again, which a check of the replays finds.
	InternalOptimizeBlockReplay Error = "Internal error! - optimizeBlock() replay differs from a real compile"
)

// Texts of a method's statements.
const (
	InstructionReturnsResults     Error = "This instruction can only be used as an expression term, since it returns results"
	ExpectedInstructionOrVariable Error = "Expected an instruction or variable"
	ExpectedStructOperator        Error = `Expected ":=", ":=:", "~", or "~~"`
	VariableNeedsOperator         Error = "Variable needs an operator"
	NotAssignableUnary            Error = "This operator cannot be used for assignment (m610)"
	NotAssignableBinary           Error = "This operator cannot be used for assignment (m611)"
	NotAssignableUnaryInst        Error = "This operator cannot be used for assignment (m612)"
	SkipCount                     Error = "Constant must be from 1 to 15"
	InlineOrgStart                Error = "Inline cog address exceeds $11F limit (m380)"
	InlineOrgLimit                Error = "Inline cog address exceeds $11F limit (m381)"
	InlineEmptyOrg                Error = "ORG/ORGH inline block is empty (m410)"
	InlineEmptyOrgh               Error = "ORG/ORGH inline block is empty (m411)"
	InlineOrghTooBig              Error = "ORGH inline block exceeds $FFFF longs (including the added RET instruction)"
	ExpectedEndOfLine280          Error = "Expected end of line (m280)"
	ExpectedSendData              Error = "Expected SEND data (m140)"
	SendMultiple590               Error = "SEND parameter methods cannot return multiple values (m590)"
	SendMultiple591               Error = "SEND parameter methods cannot return multiple values (m591)"
	SendMultiple592               Error = "SEND parameter methods cannot return multiple values (m592)"
	ExpectedEqual                 Error = `Expected "="`
	ExpectedDot                   Error = `Expected "."`
	ExpectedDotDot                Error = `Expected ".."`
	ExpectedAssign                Error = `Expected ":="`
	ExpectedSize                  Error = "Expected BYTE/WORD/LONG"
)

// Texts of a method's expressions and their terms.
const (
	TermSingleResult                   Error = "Expression terms must return a single result"
	ExpectedTerm172                    Error = "Expected an expression term (m172)"
	ExpectedEqualOrNotEqual            Error = `Expected "==" or "<>"`
	PinsSamePort                       Error = "Pins must belong to the same port"
	MethodPointerLong                  Error = "Method pointers must be long variables without bitfields"
	RightBrackUnclosed                 Error = `Expected "]" (m310)`
	TooManyParameters                  Error = "Expected number of parameters exceeded"
	ObjectIndexBeforeConstant          Error = "Object index is not allowed before constants and structures"
	ExpectedMethodObjectVariable       Error = "Expected a method, object, or variable"
	ExpectedMethodName180              Error = "Expected a method name (m180)"
	ExpectedMethodName181              Error = "Expected a method name (m181)"
	ExpectedMethodName182              Error = "Expected a method name (m182)"
	ExpectedMethodOrPointer            Error = "Expected a method, object, or method pointer"
	ExpectedStringVariableMethodObject Error = "Expected a string, variable, method, or object"
	AtRegister                         Error = "@register is not allowed, use ^@ to get field pointer"
	AtBitfield                         Error = "@ is not allowed for bitfields, use ^@ to get field pointer"
	ExpectedStringChar320              Error = "Expected a string character (m320)"
	ExpectedStringChar321              Error = "Expected a string character (m321)"
	ExpectedStringChar322              Error = "Expected a string character (m322)"
	StringChar510                      Error = "STRING characters must range from 1 to 255 (m510)"
	StringChar511                      Error = "STRING characters must range from 1 to 255 (m511)"
	StringChar512                      Error = "STRING characters must range from 1 to 255 (m512)"
	StringChar513                      Error = "STRING characters must range from 1 to 255 (m513)"
	LStringChar                        Error = "LSTRING characters must range from 0 to 255"
	StringTooLong520                   Error = `@"string"/STRING/LSTRING data cannot exceed 254 bytes (m520)`
	StringTooLong521                   Error = `@"string"/STRING/LSTRING data cannot exceed 254 bytes (m521)`
	StringTooLong522                   Error = `@"string"/STRING/LSTRING data cannot exceed 254 bytes (m522)`
	ConDataTooLong                     Error = "BYTE/WORD/LONG data cannot exceed 255 bytes (m011)"
	InvalidEscape390                   Error = "Invalid escape character (m390)"
	InvalidEscape391                   Error = "Invalid escape character (m391)"
	RecvOnlyTerm                       Error = `RECV() can be used only as a term and \RECV() is not allowed`
	SendOnlyInstruction                Error = `SEND() can be used only as an instruction and \SEND() is not allowed`
	ExpectedVariable250                Error = "Expected a variable (m250)"
	MethodNoResults                    Error = "This method returns no results"
	MethodMultipleResults              Error = "This method returns multiple result longs"
	// FlexUnknown is a built-in method's bytecode with no built-in method
	// table entry. Every built-in method has one.
	FlexUnknown Error = "[CODE] unknown built-in method bytecode"
)

// Texts of a method's variables and the structures it reads and writes.
const (
	ExpectedVariable                Error = "Expected a variable (m251)"
	ExpectedPointerOrIncDec         Error = `Expected pointer variable, "++", or "--"`
	ExpectedPointer                 Error = "Expected pointer variable"
	RegisterRange                   Error = "Constant must be from 0 to 511 (m131)"
	ExpectedIntConstantBitfield     Error = "Expected integer constant (m290)"
	ExpectedIntConstantBitfieldHigh Error = "Expected integer constant (m291)"
	StructOnlyAddress               Error = "Only @ operator can be applied to a structure"
	// ExpectedStructVariable is a variable that is not a structure where
	// a structure's size is needed.
	ExpectedStructVariable     Error = "Expected a structure name (m200)"
	StructStackFit             Error = "Structures transferred on the stack must not exceed 15 longs"
	StructSameSizeCompare      Error = "Structures must be same size (m580)"
	StructSameSizeCopy         Error = "Structures must be same size (m581)"
	ExpectedMemberNameStruct   Error = "Expected a structure member name (m651)"
	StructNoSuchName           Error = "Structure does not contain this name (m661)"
	ExpectedMemberNameBitfield Error = "Expected a structure member name (m652)"
	StructNoSuchBitfield       Error = "Structure does not contain this name (m662)"
	IndexedStructSizeSetup     Error = "Indexed structures cannot exceed $FFFF bytes in size (m401)"
	StructIndexSetup           Error = "Structure index must be from 0 to $FFFF (m671)"
	StructSizeScaled           Error = "Structure exceeds hub range of $FFFFF (m532)"
	StructSizeIndexed          Error = "Structure exceeds hub range of $FFFFF (m533)"
	StructLiveIndexes          Error = "Limit of 3 runtime structure index expressions exceeded"
	// StructDefinitionsLimit is structure definitions whose records take
	// more than the 128 KB kept for them.
	StructDefinitionsLimit Error = "Data structure-definitions limit exceeded"
)

// Texts of the OBJ blocks and of linking the objects they name.
const (
	// ExpectedUniqueObjectName is an OBJ block line that starts with
	// something other than a new name.
	ExpectedUniqueObjectName Error = "Expected a unique object name"
	// ObjectCountRange is an OBJ instance count outside 1 to 255.
	ObjectCountRange Error = "Object count must be from 1 to 255"
	// ObjectInstancesLimit is the 1025th OBJ instance.
	ObjectInstancesLimit Error = "Limit of 1024 OBJ instances exceeded"
	// ObjectFilesLimit is the 256th OBJ declaration. PNut's text says 32
	// although its limit is 255.
	ObjectFilesLimit Error = "Limit of 32 unique objects exceeded"
	// ExpectedOverrideName is an OBJ constant override that does not start
	// with a new name.
	ExpectedOverrideName Error = "Expected a symbol (m190)"
	// ObjectParamsLimit is the 17th constant override of an OBJ line.
	ObjectParamsLimit Error = "Too many object parameters"
	// ObjectNesting is an object declared 16 levels below the top.
	ObjectNesting Error = "Object nesting exceeds 16 levels - illegal circular reference may exist"
	// ObjectVarSpace is the variables of an object and its child instances
	// asking for more than the variable space there is.
	ObjectVarSpace Error = "Too much variable space is declared (m603)"
	// StructImportLimit is a child's structure that has no room in the
	// parent's 4096 structure definitions.
	StructImportLimit Error = "Limit of 4096 data structure definitions exceeded (m621)"
	// ProgramTooLarge is an object image that outgrows the 24 MB buffer.
	ProgramTooLarge Error = "Program exceeds 24576KB (m491)"
	// ChildObjectsTooLarge is the child objects kept for a program, or
	// the copies a parent takes of its children, outgrowing the 24 MB
	// buffer they are kept in.
	ChildObjectsTooLarge Error = "Child Object exceeds 24576KB (m490)"
	// ObjectDataTooLarge is the distinct objects of a program adding up to
	// more than 24 MB.
	ObjectDataTooLarge Error = "OBJ data exceeds 24576k limit (m691)"
)

// CannotFind is an OBJ file that no folder searched has.
func CannotFind(name string) Error { return Error("Cannot find " + name) }

// PasmObject is an OBJ file that is a PASM file, which cannot be an object.
func PasmObject(name string) Error {
	return Error(name + " is a PASM file and cannot be used as a Spin2 object")
}

// InvalidObjectImage is an object file that does not hold what an object
// file does.
func InvalidObjectImage(name string) Error {
	return Error("Invalid object image found for file: " + name)
}

// UnknownInterfaceType is an interface entry of an object file whose type
// no entry has.
func UnknownInterfaceType(kind int, name string) Error {
	return Error("ERROR[INTERNAL]: failed to decode object symbol type (" + strconv.Itoa(kind) + ") for [" + name + "]")
}

// StructRecordMissing is a structure id with no record. Every structure
// name has one.
func StructRecordMissing(id uint32) Error {
	return Error("ERROR: couldn't find existing structure RCD#" + strconv.FormatUint(uint64(id), 10))
}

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
