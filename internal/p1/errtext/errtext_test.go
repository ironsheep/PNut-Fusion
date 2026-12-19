package errtext

import "testing"

// texts is every text in OpenSpin's order, each beside the string OpenSpin
// d1991aa PropellerCompiler/ErrorStrings.cpp:15-132 holds at its index, but
// for the three limits that are not OpenSpin's: names of 30 characters where it
// says 256, 1024 DAT symbols where it says 1,048,576, and 8192 local variables
// where it says 4096.
var texts = []struct {
	got  Error
	want string
}{
	{AddressNotLong, "Address is not long"},
	{AddressOutOfRange, "Address is out of range"},
	{StrayClosingBrace, "\"}\" must be preceeded by \"{\" to form a comment"},
	{BlockNotInFirstColumn, "Block designator must be in first column"},
	{BlockNestOverflow, "Blocknest stack overflow"},
	{SqrtOfNegative, "Cannot compute square root of negative floating-point number"},
	{ConstantTooBig, "Constant exceeds 32 bits"},
	{ClkFreqRequired, "_CLKFREQ or _XINFREQ must be specified"},
	{CallSymbolTooLong, "CALL symbol must not exceed 252 characters"},
	{ClkFreqWithRC, "_CLKFREQ/_XINFREQ not allowed with RCFAST/RCSLOW"},
	{ClkFreqWithoutClkMode, "_CLKFREQ/_XINFREQ specified without _CLKMODE"},
	{DivideByZero, "Divide by zero"},
	{DestinationTooBig, "Destination register cannot exceed $1FF"},
	{ExpectedEffectOrEnd, "Expected an assembly effect or end of line"},
	{ExpectedEffect, "Expected an assembly effect"},
	{ExpectedInstruction, "Expected an assembly instruction"},
	{ExpectedBinaryOrRightParen, "Expected a binary operator or \")\""},
	{ExpectedConstantName, "Expected a constant name"},
	{ExpectedTerm, "Expected a constant, unary operator, or \"(\""},
	{ExpectedDatSymbol, "Expected a DAT symbol"},
	{ExpectedExpressionTerm, "Expected an expression term"},
	{ExpectedInstructionOrVariable, "Expected an instruction or variable"},
	{ExpectedLocalSymbol, "Expected a local symbol"},
	{ExpectedMemoryAfterAt, "Expected a memory variable after \"@\""},
	{ExpectedSubroutineName, "Expected a subroutine name"},
	{ExpectedSubroutineOrObject, "Expected a subroutine or object name"},
	{NoClosingQuote, "Expected a terminating quote"},
	{ExpectedUniqueObjectName, "Expected a unique object name"},
	{ExpectedVariable, "Expected a variable"},
	{ExpectedUniqueConstantName, "Expected a unique constant name or \"#\""},
	{ExpectedUniqueDatName, "Expected a unique name, BYTE, WORD, LONG, or assembly instruction"},
	{ExpectedUniqueParameterName, "Expected a unique parameter name"},
	{ExpectedUniqueResultName, "Expected a unique result name"},
	{ExpectedUniqueSubroutineName, "Expected a unique subroutine name"},
	{ExpectedUniqueVariableName, "Expected a unique variable name"},
	{ExpectedSize, "Expected BYTE, WORD, or LONG"},
	{ExpectedCommaOrEnd, "Expected \",\" or end of line"},
	{ExpectedColon, "Expected \":\""},
	{ExpectedComma, "Expected \",\""},
	{ExpectedCommaOrRightParen, "Expected \",\" or \")\""},
	{ClkFreqAndXinFreq, "Either _CLKFREQ or _XINFREQ must be specified, but not both"},
	{ExpectedDot, "Expected \".\""},
	{ExpectedEnd, "Expected end of line"},
	{ExpectedConItemEnd, "Expected \"=\" \"[\" \",\" or end of line"},
	{ExpectedFrom, "Expected FROM"},
	{ExpressionTooComplex, "Expression is too complex"},
	{ExpectedLeftParen, "Expected \"(\""},
	{ExpectedLeftBracket, "Expected \"[\""},
	{ExpectedPrecompileOrArchive, "Expected PRECOMPILE or ARCHIVE"},
	{ExpectedPipeOrEnd, "Expected \"|\" or end of line"},
	{ExpectedPound, "Expected \"#\""},
	{NoClosingBrace, "Expected \"}\""},
	{NoClosingDocBrace, "Expected \"}}\""},
	{ExpectedRightParen, "Expected \")\""},
	{ExpectedRightBracket, "Expected \"]\""},
	{EmptyString, "Empty string"},
	{ExpectedStepOrEnd, "Expected STEP or end of line"},
	{ExpectedTo, "Expected TO"},
	{FilenameTooLong, "Filename too long"},
	{FloatOutOfRange, "Floating-point constant must be within +/- 3.4e+38"},
	{FloatInInteger, "Floating-point not allowed in integer expression"},
	{FloatOverflow, "Floating-point overflow"},
	{BadBinary, "Invalid binary number"},
	{BadClkMode, "Invalid _CLKMODE specified"},
	{BadDoubleBinary, "Invalid double-binary number"},
	{DatFileNotFound, "Internal DAT file not found"},
	{BadFilenameChar, "Invalid filename character"},
	{FilenameNotQuoted, "Invalid filename, use \"FilenameInQuotes\""},
	{IntegerInFloat, "Integer not allowed in floating-point expression"},
	{Internal, "Internal"},
	{IntegerOperatorInFloat, "Integer operator not allowed in floating-point expression"},
	{TooManyCases, "Limit of 64 cases exceeded"},
	{TooManyNestedBlocks, "Limit of 8 nested blocks exceeded"},
	{TooManyObjects, "Limit of 32 unique objects exceeded"},
	{TooManyDatFiles, "Limit of 32 unique DAT files exceeded"},
	{TooManyPrecompileFiles, "Limit of 32 unique PRECOMPILE files exceeded"},
	{TooManyArchiveFiles, "Limit of 32 unique ARCHIVE files exceeded"},
	{ListTooLarge, "List is too large"},
	{TooManyDatSymbols, "Limit of 1024 DAT symbols exceeded"},
	{TooManyElseIfs, "Limit of 16 ELSEIFs exceeded"},
	{TooManyLocals, "Limit of 8192 local variables exceeded"},
	{TooManyParameters, "Limit of 15 parameters exceeded"},
	{TooManySubroutines, "Limit of 256 subroutines + objects exceeded"},
	{MemoryInstructionEffect, "Memory instructions cannot use WR/NR"},
	{NoCases, "No cases encountered"},
	{NoPubMethods, "No PUB routines found"},
	{BadObjectCount, "Object count must be from 1 to 255"},
	{DistillerOverflow, "Object distiller overflow"},
	{OriginExceedsFit, "Origin exceeds FIT limit"},
	{ObjectTooBig, "Object exceeds 128k (before distilling)"},
	{OriginTooBig, "Origin exceeds $1F0 limit"},
	{DollarNotAllowed, "\"$\" is not allowed here"},
	{OtherNotLast, "OTHER must be last case"},
	{PubConListOverflow, "PUB/CON list overflow"},
	{RetNotLong, "?_RET address is not long"},
	{RetOutOfRange, "?_RET address is out of range"},
	{RegisterNotAllowed, "Register is not allowed here"},
	{ResInOrgx, "RES is not allowed in ORGX mode"},
	{StackFreeTooBig, "_STACK and _FREE must sum to under 8k"},
	{ClockSymbolNotInteger, "Symbols _CLKMODE, _CLKFREQ, _XINFREQ can only be used as integer constants"},
	{StringCharRange, "String characters must range from 1 to 255"},
	{DebugSymbolNotInteger, "Symbol _DEBUG can only be used as an integer constant"},
	{SymbolTooLong, "Symbol exceeds 30 characters"},
	{SymbolDefined, "Symbol is already defined"},
	{StringNotAllowed, "STRING not allowed here"},
	{SizeOverrideLarger, "Size override must be larger"},
	{SizeOverrideSmaller, "Size override must be smaller"},
	{SourceTooBig, "Source register/constant cannot exceed $1FF"},
	{StackFreeNotInteger, "Symbols _STACK and _FREE can only be used as integer constants"},
	{SymbolTableFull, "Symbol table is full"},
	{NotInRepeat, "This instruction is only allowed within a REPEAT block"},
	{TooManyStrings, "Too many string constants"},
	{TooManyStringChars, "Too many string constant characters"},
	{TooMuchVariableSpace, "Too much variable space is declared"},
	{UnrecognizedChar, "Unrecognized character"},
	{UndefinedRet, "Undefined ?_RET symbol"},
	{UndefinedSymbol, "Undefined symbol"},
	{VariableNeedsOperator, "Variable needs an operator"},
}

func TestTexts(t *testing.T) {
	if len(texts) != 118 {
		t.Errorf("%d texts, want 118", len(texts))
	}
	seen := make(map[Error]int)
	for i, tc := range texts {
		if string(tc.got) != tc.want {
			t.Errorf("text %d = %q, want %q", i, tc.got, tc.want)
		}
		if j, ok := seen[tc.got]; ok {
			t.Errorf("texts %d and %d are both %q", j, i, tc.got)
		}
		seen[tc.got] = i
	}
}

// The texts that name what they are of: an object over a limit other than the
// default one, and an object file a parent cannot use.
func TestOwnTexts(t *testing.T) {
	for _, tc := range []struct {
		got  Error
		want string
	}{
		{ObjectExceeds(0x20000), "Object exceeds 128k (before distilling)"},
		{ObjectExceeds(131075), "Object exceeds 131075 bytes (before distilling)"},
		{ObjectExceeds(262144), "Object exceeds 262144 bytes (before distilling)"},
		{InvalidObjectFile("child"), "Invalid object file child.OBJ"},
	} {
		if string(tc.got) != tc.want {
			t.Errorf("text %q, want %q", tc.got, tc.want)
		}
	}
	if ObjectExceeds(0x20000) != ObjectTooBig {
		t.Errorf("the default limit's text is not ObjectTooBig")
	}
}

func TestErrorMethod(t *testing.T) {
	var err error = SymbolDefined
	if err.Error() != "Symbol is already defined" {
		t.Errorf("Error() = %q", err.Error())
	}
}
