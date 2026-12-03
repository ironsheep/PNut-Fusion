package symbols

import "github.com/ironsheep/PNut-Fusion/internal/p2/spin2"

// Asmcode names one row of PNut's PASM2 instruction table: what the
// assembler needs to encode an instruction.
type Asmcode uint16

// AsmInfo is one row of the instruction table, field by field.
type AsmInfo struct {
	// Code is the instruction's 9-bit opcode field, or the sub-code its
	// operand class encodes it by (the D field of a one-operand
	// instruction, the index of a translated alias such as RET).
	Code uint16
	// CZ says which flag effects the instruction takes: bit 1 for WC, bit 0
	// for WZ.
	CZ uint8
	// Operand is the instruction's operand class.
	Operand spin2.Operand
}

// Pack returns the row as PNut packs it into a 32-bit value: the code in
// bits 0-8, the flag effects in bits 9-10 and the operand class from bit
// 11. A TypeAsmInst token carries this value.
func (a AsmInfo) Pack() uint32 {
	return uint32(a.Operand)<<11 + uint32(a.CZ)<<9 + uint32(a.Code)
}

// UnpackAsm returns the fields of a packed instruction value.
func UnpackAsm(v uint32) AsmInfo {
	return AsmInfo{Code: uint16(v & 0x1FF), CZ: uint8(v >> 9 & 3), Operand: spin2.Operand(v >> 11)}
}

// Info returns the row of the instruction table for a.
func (a Asmcode) Info() AsmInfo { return asmcodes[a] }

// Value returns the packed value of the row for a.
func (a Asmcode) Value() uint32 { return asmcodes[a].Pack() }

// Instruction table rows. An instruction that is also a Spin2 operator or
// built-in method (ROR, COGINIT, ...) is named by its Spin2 kind; the
// assembler maps the name to its row here.
const (
	AcRor Asmcode = iota
	AcRol
	AcShr
	AcShl
	AcRcr
	AcRcl
	AcSar
	AcSal
	AcAdd
	AcAddx
	AcAdds
	AcAddsx
	AcSub
	AcSubx
	AcSubs
	AcSubsx
	AcCmp
	AcCmpx
	AcCmps
	AcCmpsx
	AcCmpr
	AcCmpm
	AcSubr
	AcCmpsub
	AcFge
	AcFle
	AcFges
	AcFles
	AcSumc
	AcSumnc
	AcSumz
	AcSumnz
	AcBitl
	AcBith
	AcBitc
	AcBitnc
	AcBitz
	AcBitnz
	AcBitrnd
	AcBitnot
	AcTestb
	AcTestbn
	AcAnd
	AcAndn
	AcOr
	AcXor
	AcMuxc
	AcMuxnc
	AcMuxz
	AcMuxnz
	AcMov
	AcNot
	AcAbs
	AcNeg
	AcNegc
	AcNegnc
	AcNegz
	AcNegnz
	AcIncmod
	AcDecmod
	AcZerox
	AcSignx
	AcEncod
	AcOnes
	AcTest
	AcTestn
	AcSetnib
	AcGetnib
	AcRolnib
	AcSetbyte
	AcGetbyte
	AcRolbyte
	AcSetword
	AcGetword
	AcRolword
	AcAltsn
	AcAltgn
	AcAltsb
	AcAltgb
	AcAltsw
	AcAltgw
	AcAltr
	AcAltd
	AcAlts
	AcAltb
	AcAlti
	AcSetr
	AcSetd
	AcSets
	AcDecod
	AcBmask
	AcCrcbit
	AcCrcnib
	AcMuxnits
	AcMuxnibs
	AcMuxq
	AcMovbyts
	AcMul
	AcMuls
	AcSca
	AcScas
	AcAddpix
	AcMulpix
	AcBlnpix
	AcMixpix
	AcAddct1
	AcAddct2
	AcAddct3
	AcWmlong
	AcRqpin
	AcRdpin
	AcRdlut
	AcRdbyte
	AcRdword
	AcRdlong
	AcCallpa
	AcCallpb
	AcDjz
	AcDjnz
	AcDjf
	AcDjnf
	AcIjz
	AcIjnz
	AcTjz
	AcTjnz
	AcTjf
	AcTjnf
	AcTjs
	AcTjns
	AcTjv
	AcJint
	AcJct1
	AcJct2
	AcJct3
	AcJse1
	AcJse2
	AcJse3
	AcJse4
	AcJpat
	AcJfbw
	AcJxmt
	AcJxfi
	AcJxro
	AcJxrl
	AcJatn
	AcJqmt
	AcJnint
	AcJnct1
	AcJnct2
	AcJnct3
	AcJnse1
	AcJnse2
	AcJnse3
	AcJnse4
	AcJnpat
	AcJnfbw
	AcJnxmt
	AcJnxfi
	AcJnxro
	AcJnxrl
	AcJnatn
	AcJnqmt
	AcSetpat
	AcWrpin
	AcWxpin
	AcWypin
	AcWrlut
	AcWrbyte
	AcWrword
	AcWrlong
	AcRdfast
	AcWrfast
	AcFblock
	AcXinit
	AcXzero
	AcXcont
	AcRep
	AcCoginit
	AcQmul
	AcQdiv
	AcQfrac
	AcQsqrt
	AcQrotate
	AcQvector
	AcHubset
	AcCogid
	AcCogstop
	AcLocknew
	AcLockret
	AcLocktry
	AcLockrel
	AcQlog
	AcQexp
	AcRfbyte
	AcRfword
	AcRflong
	AcRfvar
	AcRfvars
	AcWfbyte
	AcWfword
	AcWflong
	AcGetqx
	AcGetqy
	AcGetct
	AcGetrnd
	AcSetdacs
	AcSetxfrq
	AcGetxacc
	AcWaitx
	AcSetse1
	AcSetse2
	AcSetse3
	AcSetse4
	AcPollint
	AcPollct1
	AcPollct2
	AcPollct3
	AcPollse1
	AcPollse2
	AcPollse3
	AcPollse4
	AcPollpat
	AcPollfbw
	AcPollxmt
	AcPollxfi
	AcPollxro
	AcPollxrl
	AcPollatn
	AcPollqmt
	AcWaitint
	AcWaitct1
	AcWaitct2
	AcWaitct3
	AcWaitse1
	AcWaitse2
	AcWaitse3
	AcWaitse4
	AcWaitpat
	AcWaitfbw
	AcWaitxmt
	AcWaitxfi
	AcWaitxro
	AcWaitxrl
	AcWaitatn
	AcAllowi
	AcStalli
	AcTrgint1
	AcTrgint2
	AcTrgint3
	AcNixint1
	AcNixint2
	AcNixint3
	AcSetint1
	AcSetint2
	AcSetint3
	AcSetq
	AcSetq2
	AcPush
	AcPop
	AcJmprel
	AcSkip
	AcSkipf
	AcExecf
	AcGetptr
	AcGetbrk
	AcCogbrk
	AcBrk
	AcSetluts
	AcSetcy
	AcSetci
	AcSetcq
	AcSetcfrq
	AcSetcmod
	AcSetpiv
	AcSetpix
	AcCogatn
	AcTestp
	AcTestpn
	AcDirl
	AcDirh
	AcDirc
	AcDirnc
	AcDirz
	AcDirnz
	AcDirrnd
	AcDirnot
	AcOutl
	AcOuth
	AcOutc
	AcOutnc
	AcOutz
	AcOutnz
	AcOutrnd
	AcOutnot
	AcFltl
	AcFlth
	AcFltc
	AcFltnc
	AcFltz
	AcFltnz
	AcFltrnd
	AcFltnot
	AcDrvl
	AcDrvh
	AcDrvc
	AcDrvnc
	AcDrvz
	AcDrvnz
	AcDrvrnd
	AcDrvnot
	AcSplitb
	AcMergeb
	AcSplitw
	AcMergew
	AcSeussf
	AcSeussr
	AcRgbsqz
	AcRgbexp
	AcXoro32
	AcRev
	AcRczr
	AcRczl
	AcWrc
	AcWrnc
	AcWrz
	AcWrnz
	AcModcz
	AcModc
	AcModz
	AcSetscp
	AcGetscp
	AcJmp
	AcCall
	AcCalla
	AcCallb
	AcCalld
	AcLoc
	AcAugs
	AcAugd
	AcPusha
	AcPushb
	AcPopa
	AcPopb
	AcRet
	AcReta
	AcRetb
	AcReti0
	AcReti1
	AcReti2
	AcReti3
	AcResi0
	AcResi1
	AcResi2
	AcResi3
	AcXstop
	AcAkpin
	AcAsmclk
	AcNop
	AcDebug
	asmcodeCount
)

// asmcodes is the instruction table: code, flag effects, operand class,
// and the instruction's syntax.
var asmcodes = [asmcodeCount]AsmInfo{
	AcRor:     {0b000000000, 0b11, spin2.OperandDs},       // ROR D,S/#
	AcRol:     {0b000000100, 0b11, spin2.OperandDs},       // ROL D,S/#
	AcShr:     {0b000001000, 0b11, spin2.OperandDs},       // SHR D,S/#
	AcShl:     {0b000001100, 0b11, spin2.OperandDs},       // SHL D,S/#
	AcRcr:     {0b000010000, 0b11, spin2.OperandDs},       // RCR D,S/#
	AcRcl:     {0b000010100, 0b11, spin2.OperandDs},       // RCL D,S/#
	AcSar:     {0b000011000, 0b11, spin2.OperandDs},       // SAR D,S/#
	AcSal:     {0b000011100, 0b11, spin2.OperandDs},       // SAL D,S/#
	AcAdd:     {0b000100000, 0b11, spin2.OperandDs},       // ADD D,S/#
	AcAddx:    {0b000100100, 0b11, spin2.OperandDs},       // ADDX D,S/#
	AcAdds:    {0b000101000, 0b11, spin2.OperandDs},       // ADDS D,S/#
	AcAddsx:   {0b000101100, 0b11, spin2.OperandDs},       // ADDSX D,S/#
	AcSub:     {0b000110000, 0b11, spin2.OperandDs},       // SUB D,S/#
	AcSubx:    {0b000110100, 0b11, spin2.OperandDs},       // SUBX D,S/#
	AcSubs:    {0b000111000, 0b11, spin2.OperandDs},       // SUBS D,S/#
	AcSubsx:   {0b000111100, 0b11, spin2.OperandDs},       // SUBSX D,S/#
	AcCmp:     {0b001000000, 0b11, spin2.OperandDs},       // CMP D,S/#
	AcCmpx:    {0b001000100, 0b11, spin2.OperandDs},       // CMPX D,S/#
	AcCmps:    {0b001001000, 0b11, spin2.OperandDs},       // CMPS D,S/#
	AcCmpsx:   {0b001001100, 0b11, spin2.OperandDs},       // CMPSX D,S/#
	AcCmpr:    {0b001010000, 0b11, spin2.OperandDs},       // CMPR D,S/#
	AcCmpm:    {0b001010100, 0b11, spin2.OperandDs},       // CMPM D,S/#
	AcSubr:    {0b001011000, 0b11, spin2.OperandDs},       // SUBR D,S/#
	AcCmpsub:  {0b001011100, 0b11, spin2.OperandDs},       // CMPSUB D,S/#
	AcFge:     {0b001100000, 0b11, spin2.OperandDs},       // FGE D,S/#
	AcFle:     {0b001100100, 0b11, spin2.OperandDs},       // FLE D,S/#
	AcFges:    {0b001101000, 0b11, spin2.OperandDs},       // FGES D,S/#
	AcFles:    {0b001101100, 0b11, spin2.OperandDs},       // FLES D,S/#
	AcSumc:    {0b001110000, 0b11, spin2.OperandDs},       // SUMC D,S/#
	AcSumnc:   {0b001110100, 0b11, spin2.OperandDs},       // SUMNC D,S/#
	AcSumz:    {0b001111000, 0b11, spin2.OperandDs},       // SUMZ D,S/#
	AcSumnz:   {0b001111100, 0b11, spin2.OperandDs},       // SUMNZ D,S/#
	AcBitl:    {0b010000000, 0b00, spin2.OperandBitx},     // BITL D,S/#
	AcBith:    {0b010000100, 0b00, spin2.OperandBitx},     // BITH D,S/#
	AcBitc:    {0b010001000, 0b00, spin2.OperandBitx},     // BITC D,S/#
	AcBitnc:   {0b010001100, 0b00, spin2.OperandBitx},     // BITNC D,S/#
	AcBitz:    {0b010010000, 0b00, spin2.OperandBitx},     // BITZ D,S/#
	AcBitnz:   {0b010010100, 0b00, spin2.OperandBitx},     // BITNZ D,S/#
	AcBitrnd:  {0b010011000, 0b00, spin2.OperandBitx},     // BITRND D,S/#
	AcBitnot:  {0b010011100, 0b00, spin2.OperandBitx},     // BITNOT D,S/#
	AcTestb:   {0b010000000, 0b00, spin2.OperandTestb},    // TESTB D,S/#
	AcTestbn:  {0b010000100, 0b00, spin2.OperandTestb},    // TESTBN D,S/#
	AcAnd:     {0b010100000, 0b11, spin2.OperandDs},       // AND D,S/#
	AcAndn:    {0b010100100, 0b11, spin2.OperandDs},       // ANDN D,S/#
	AcOr:      {0b010101000, 0b11, spin2.OperandDs},       // OR D,S/#
	AcXor:     {0b010101100, 0b11, spin2.OperandDs},       // XOR D,S/#
	AcMuxc:    {0b010110000, 0b11, spin2.OperandDs},       // MUXC D,S/#
	AcMuxnc:   {0b010110100, 0b11, spin2.OperandDs},       // MUXNC D,S/#
	AcMuxz:    {0b010111000, 0b11, spin2.OperandDs},       // MUXZ D,S/#
	AcMuxnz:   {0b010111100, 0b11, spin2.OperandDs},       // MUXNZ D,S/#
	AcMov:     {0b011000000, 0b11, spin2.OperandDs},       // MOV D,S/#
	AcNot:     {0b011000100, 0b11, spin2.OperandDu},       // NOT D{,S/#}
	AcAbs:     {0b011001000, 0b11, spin2.OperandDu},       // ABS D{,S/#}
	AcNeg:     {0b011001100, 0b11, spin2.OperandDu},       // NEG D{,S/#}
	AcNegc:    {0b011010000, 0b11, spin2.OperandDu},       // NEGC D{,S/#}
	AcNegnc:   {0b011010100, 0b11, spin2.OperandDu},       // NEGNC D{,S/#}
	AcNegz:    {0b011011000, 0b11, spin2.OperandDu},       // NEGZ D{,S/#}
	AcNegnz:   {0b011011100, 0b11, spin2.OperandDu},       // NEGNZ D{,S/#}
	AcIncmod:  {0b011100000, 0b11, spin2.OperandDs},       // INCMOD D,S/#
	AcDecmod:  {0b011100100, 0b11, spin2.OperandDs},       // DECMOD D,S/#
	AcZerox:   {0b011101000, 0b11, spin2.OperandDs},       // ZEROX D,S/#
	AcSignx:   {0b011101100, 0b11, spin2.OperandDs},       // SIGNX D,S/#
	AcEncod:   {0b011110000, 0b11, spin2.OperandDu},       // ENCOD D{,S/#}
	AcOnes:    {0b011110100, 0b11, spin2.OperandDu},       // ONES D{,S/#}
	AcTest:    {0b011111000, 0b11, spin2.OperandDu},       // TEST D,{S/#}
	AcTestn:   {0b011111100, 0b11, spin2.OperandDs},       // TESTN D,S/#
	AcSetnib:  {0b100000000, 0b00, spin2.OperandDs3set},   // SETNIB {D,}S/#{,#0..7}
	AcGetnib:  {0b100001000, 0b00, spin2.OperandDs3get},   // GETNIB D{,S/#,#0..7}
	AcRolnib:  {0b100010000, 0b00, spin2.OperandDs3get},   // ROLNIB D{,S/#,#0..7}
	AcSetbyte: {0b100011000, 0b00, spin2.OperandDs2set},   // SETBYTE {D,}S/#{,#0..3}
	AcGetbyte: {0b100011100, 0b00, spin2.OperandDs2get},   // GETBYTE D{,S/#,#0..3}
	AcRolbyte: {0b100100000, 0b00, spin2.OperandDs2get},   // ROLBYTE D{,S/#,#0..3}
	AcSetword: {0b100100100, 0b00, spin2.OperandDs1set},   // SETWORD {D,}S/#{,#0..1}
	AcGetword: {0b100100110, 0b00, spin2.OperandDs1get},   // GETWORD D{,S/#,#0..1}
	AcRolword: {0b100101000, 0b00, spin2.OperandDs1get},   // ROLWORD D{,S/#,#0..1}
	AcAltsn:   {0b100101010, 0b00, spin2.OperandDuiz},     // ALTSN D{,S/#}
	AcAltgn:   {0b100101011, 0b00, spin2.OperandDuiz},     // ALTGN D{,S/#}
	AcAltsb:   {0b100101100, 0b00, spin2.OperandDuiz},     // ALTSB D{,S/#}
	AcAltgb:   {0b100101101, 0b00, spin2.OperandDuiz},     // ALTGB D{,S/#}
	AcAltsw:   {0b100101110, 0b00, spin2.OperandDuiz},     // ALTSW D{,S/#}
	AcAltgw:   {0b100101111, 0b00, spin2.OperandDuiz},     // ALTGW D{,S/#}
	AcAltr:    {0b100110000, 0b00, spin2.OperandDuiz},     // ALTR D{,S/#}
	AcAltd:    {0b100110001, 0b00, spin2.OperandDuiz},     // ALTD D{,S/#}
	AcAlts:    {0b100110010, 0b00, spin2.OperandDuiz},     // ALTS D{,S/#}
	AcAltb:    {0b100110011, 0b00, spin2.OperandDuiz},     // ALTB D{,S/#}
	AcAlti:    {0b100110100, 0b00, spin2.OperandDuii},     // ALTI D{,S/#}
	AcSetr:    {0b100110101, 0b00, spin2.OperandDs},       // SETR D,S/#
	AcSetd:    {0b100110110, 0b00, spin2.OperandDs},       // SETD D,S/#
	AcSets:    {0b100110111, 0b00, spin2.OperandDs},       // SETS D,S/#
	AcDecod:   {0b100111000, 0b00, spin2.OperandDu},       // DECOD D{,S/#}
	AcBmask:   {0b100111001, 0b00, spin2.OperandDu},       // BMASK D{,S/#}
	AcCrcbit:  {0b100111010, 0b00, spin2.OperandDs},       // CRCBIT D,S/#
	AcCrcnib:  {0b100111011, 0b00, spin2.OperandDs},       // CRCNIB D,S/#
	AcMuxnits: {0b100111100, 0b00, spin2.OperandDs},       // MUXNITS D,S/#
	AcMuxnibs: {0b100111101, 0b00, spin2.OperandDs},       // MUXNIBS D,S/#
	AcMuxq:    {0b100111110, 0b00, spin2.OperandDs},       // MUXQ D,S/#
	AcMovbyts: {0b100111111, 0b00, spin2.OperandDs},       // MOVBYTS D,S/#
	AcMul:     {0b101000000, 0b01, spin2.OperandDs},       // MUL D,S/#
	AcMuls:    {0b101000010, 0b01, spin2.OperandDs},       // MULS D,S/#
	AcSca:     {0b101000100, 0b01, spin2.OperandDs},       // SCA D,S/#
	AcScas:    {0b101000110, 0b01, spin2.OperandDs},       // SCAS D,S/#
	AcAddpix:  {0b101001000, 0b00, spin2.OperandDs},       // ADDPIX D,S/#
	AcMulpix:  {0b101001001, 0b00, spin2.OperandDs},       // MULPIX D,S/#
	AcBlnpix:  {0b101001010, 0b00, spin2.OperandDs},       // BLNPIX D,S/#
	AcMixpix:  {0b101001011, 0b00, spin2.OperandDs},       // MIXPIX D,S/#
	AcAddct1:  {0b101001100, 0b00, spin2.OperandDs},       // ADDCT1 D,S/#
	AcAddct2:  {0b101001101, 0b00, spin2.OperandDs},       // ADDCT2 D,S/#
	AcAddct3:  {0b101001110, 0b00, spin2.OperandDs},       // ADDCT3 D,S/#
	AcWmlong:  {0b101001111, 0b00, spin2.OperandDsp},      // WMLONG D,S/#/PTRx
	AcRqpin:   {0b101010000, 0b10, spin2.OperandDs},       // RQPIN D,S/#
	AcRdpin:   {0b101010001, 0b10, spin2.OperandDs},       // RDPIN D,S/#
	AcRdlut:   {0b101010100, 0b11, spin2.OperandDsp},      // RDLUT D,S/#/PTRx
	AcRdbyte:  {0b101011000, 0b11, spin2.OperandDsp},      // RDBYTE D,S/#/PTRx
	AcRdword:  {0b101011100, 0b11, spin2.OperandDsp},      // RDWORD D,S/#/PTRx
	AcRdlong:  {0b101100000, 0b11, spin2.OperandDsp},      // RDLONG D,S/#/PTRx
	AcCallpa:  {0b101101000, 0b00, spin2.OperandLsj},      // CALLPA D/#,S/#
	AcCallpb:  {0b101101010, 0b00, spin2.OperandLsj},      // CALLPB D/#,S/#
	AcDjz:     {0b101101100, 0b00, spin2.OperandDsj},      // DJZ D,S/#
	AcDjnz:    {0b101101101, 0b00, spin2.OperandDsj},      // DJNZ D,S/#
	AcDjf:     {0b101101110, 0b00, spin2.OperandDsj},      // DJF D,S/#
	AcDjnf:    {0b101101111, 0b00, spin2.OperandDsj},      // DJNF D,S/#
	AcIjz:     {0b101110000, 0b00, spin2.OperandDsj},      // IJZ D,S/#
	AcIjnz:    {0b101110001, 0b00, spin2.OperandDsj},      // IJNZ D,S/#
	AcTjz:     {0b101110010, 0b00, spin2.OperandDsj},      // TJZ D,S/#
	AcTjnz:    {0b101110011, 0b00, spin2.OperandDsj},      // TJNZ D,S/#
	AcTjf:     {0b101110100, 0b00, spin2.OperandDsj},      // TJF D,S/#
	AcTjnf:    {0b101110101, 0b00, spin2.OperandDsj},      // TJNF D,S/#
	AcTjs:     {0b101110110, 0b00, spin2.OperandDsj},      // TJS D,S/#
	AcTjns:    {0b101110111, 0b00, spin2.OperandDsj},      // TJNS D,S/#
	AcTjv:     {0b101111000, 0b00, spin2.OperandDsj},      // TJV D,S/#
	AcJint:    {0b000000000, 0b00, spin2.OperandJpoll},    // JINT S/#
	AcJct1:    {0b000000001, 0b00, spin2.OperandJpoll},    // JCT1 S/#
	AcJct2:    {0b000000010, 0b00, spin2.OperandJpoll},    // JCT2 S/#
	AcJct3:    {0b000000011, 0b00, spin2.OperandJpoll},    // JCT3 S/#
	AcJse1:    {0b000000100, 0b00, spin2.OperandJpoll},    // JSE1 S/#
	AcJse2:    {0b000000101, 0b00, spin2.OperandJpoll},    // JSE2 S/#
	AcJse3:    {0b000000110, 0b00, spin2.OperandJpoll},    // JSE3 S/#
	AcJse4:    {0b000000111, 0b00, spin2.OperandJpoll},    // JSE4 S/#
	AcJpat:    {0b000001000, 0b00, spin2.OperandJpoll},    // JPAT S/#
	AcJfbw:    {0b000001001, 0b00, spin2.OperandJpoll},    // JFBW S/#
	AcJxmt:    {0b000001010, 0b00, spin2.OperandJpoll},    // JXMT S/#
	AcJxfi:    {0b000001011, 0b00, spin2.OperandJpoll},    // JXFI S/#
	AcJxro:    {0b000001100, 0b00, spin2.OperandJpoll},    // JXRO S/#
	AcJxrl:    {0b000001101, 0b00, spin2.OperandJpoll},    // JXRL S/#
	AcJatn:    {0b000001110, 0b00, spin2.OperandJpoll},    // JATN S/#
	AcJqmt:    {0b000001111, 0b00, spin2.OperandJpoll},    // JQMT S/#
	AcJnint:   {0b000010000, 0b00, spin2.OperandJpoll},    // JNINT S/#
	AcJnct1:   {0b000010001, 0b00, spin2.OperandJpoll},    // JNCT1 S/#
	AcJnct2:   {0b000010010, 0b00, spin2.OperandJpoll},    // JNCT2 S/#
	AcJnct3:   {0b000010011, 0b00, spin2.OperandJpoll},    // JNCT3 S/#
	AcJnse1:   {0b000010100, 0b00, spin2.OperandJpoll},    // JNSE1 S/#
	AcJnse2:   {0b000010101, 0b00, spin2.OperandJpoll},    // JNSE2 S/#
	AcJnse3:   {0b000010110, 0b00, spin2.OperandJpoll},    // JNSE3 S/#
	AcJnse4:   {0b000010111, 0b00, spin2.OperandJpoll},    // JNSE4 S/#
	AcJnpat:   {0b000011000, 0b00, spin2.OperandJpoll},    // JNPAT S/#
	AcJnfbw:   {0b000011001, 0b00, spin2.OperandJpoll},    // JNFBW S/#
	AcJnxmt:   {0b000011010, 0b00, spin2.OperandJpoll},    // JNXMT S/#
	AcJnxfi:   {0b000011011, 0b00, spin2.OperandJpoll},    // JNXFI S/#
	AcJnxro:   {0b000011100, 0b00, spin2.OperandJpoll},    // JNXRO S/#
	AcJnxrl:   {0b000011101, 0b00, spin2.OperandJpoll},    // JNXRL S/#
	AcJnatn:   {0b000011110, 0b00, spin2.OperandJpoll},    // JNATN S/#
	AcJnqmt:   {0b000011111, 0b00, spin2.OperandJpoll},    // JNQMT S/#
	AcSetpat:  {0b101111110, 0b00, spin2.OperandLs},       // SETPAT D/#,S/#
	AcWrpin:   {0b110000000, 0b00, spin2.OperandLs},       // WRPIN D/#,S/#
	AcWxpin:   {0b110000010, 0b00, spin2.OperandLs},       // WXPIN D/#,S/#
	AcWypin:   {0b110000100, 0b00, spin2.OperandLs},       // WYPIN D/#,S/#
	AcWrlut:   {0b110000110, 0b00, spin2.OperandLsp},      // WRLUT D/#,S/#/PTRx
	AcWrbyte:  {0b110001000, 0b00, spin2.OperandLsp},      // WRBYTE D/#,S/#/PTRx
	AcWrword:  {0b110001010, 0b00, spin2.OperandLsp},      // WRWORD D/#,S/#/PTRx
	AcWrlong:  {0b110001100, 0b00, spin2.OperandLsp},      // WRLONG D/#,S/#/PTRx
	AcRdfast:  {0b110001110, 0b00, spin2.OperandLs},       // RDFAST D/#,S/#
	AcWrfast:  {0b110010000, 0b00, spin2.OperandLs},       // WRFAST D/#,S/#
	AcFblock:  {0b110010010, 0b00, spin2.OperandLs},       // FBLOCK D/#,S/#
	AcXinit:   {0b110010100, 0b00, spin2.OperandLs},       // XINIT D/#,S/#
	AcXzero:   {0b110010110, 0b00, spin2.OperandLs},       // XZERO D/#,S/#
	AcXcont:   {0b110011000, 0b00, spin2.OperandLs},       // XCONT D/#,S/#
	AcRep:     {0b110011010, 0b00, spin2.OperandRep},      // REP D/#/@,S/#
	AcCoginit: {0b110011100, 0b10, spin2.OperandLs},       // COGINIT D/#,S/#
	AcQmul:    {0b110100000, 0b00, spin2.OperandLs},       // QMUL D/#,S/#
	AcQdiv:    {0b110100010, 0b00, spin2.OperandLs},       // QDIV D/#,S/#
	AcQfrac:   {0b110100100, 0b00, spin2.OperandLs},       // QFRAC D/#,S/#
	AcQsqrt:   {0b110100110, 0b00, spin2.OperandLs},       // QSQRT D/#,S/#
	AcQrotate: {0b110101000, 0b00, spin2.OperandLs},       // QROTATE D/#,S/#
	AcQvector: {0b110101010, 0b00, spin2.OperandLs},       // QVECTOR D/#,S/#
	AcHubset:  {0b000000000, 0b00, spin2.OperandL},        // HUBSET D/#
	AcCogid:   {0b000000001, 0b10, spin2.OperandL},        // COGID D/#
	AcCogstop: {0b000000011, 0b00, spin2.OperandL},        // COGSTOP D/#
	AcLocknew: {0b000000100, 0b10, spin2.OperandD},        // LOCKNEW D
	AcLockret: {0b000000101, 0b00, spin2.OperandL},        // LOCKRET D/#
	AcLocktry: {0b000000110, 0b10, spin2.OperandL},        // LOCKTRY D/#
	AcLockrel: {0b000000111, 0b10, spin2.OperandL},        // LOCKREL D/#
	AcQlog:    {0b000001110, 0b00, spin2.OperandL},        // QLOG D/#
	AcQexp:    {0b000001111, 0b00, spin2.OperandL},        // QEXP D/#
	AcRfbyte:  {0b000010000, 0b11, spin2.OperandD},        // RFBYTE D
	AcRfword:  {0b000010001, 0b11, spin2.OperandD},        // RFWORD D
	AcRflong:  {0b000010010, 0b11, spin2.OperandD},        // RFLONG D
	AcRfvar:   {0b000010011, 0b11, spin2.OperandD},        // RFVAR D
	AcRfvars:  {0b000010100, 0b11, spin2.OperandD},        // RFVARS D
	AcWfbyte:  {0b000010101, 0b00, spin2.OperandL},        // WFBYTE D/#
	AcWfword:  {0b000010110, 0b00, spin2.OperandL},        // WFWORD D/#
	AcWflong:  {0b000010111, 0b00, spin2.OperandL},        // WFLONG D/#
	AcGetqx:   {0b000011000, 0b11, spin2.OperandD},        // GETQX D
	AcGetqy:   {0b000011001, 0b11, spin2.OperandD},        // GETQY D
	AcGetct:   {0b000011010, 0b10, spin2.OperandD},        // GETCT D
	AcGetrnd:  {0b000011011, 0b11, spin2.OperandDe},       // GETRND D
	AcSetdacs: {0b000011100, 0b00, spin2.OperandL},        // SETDACS D/#
	AcSetxfrq: {0b000011101, 0b00, spin2.OperandL},        // SETXFRQ D/#
	AcGetxacc: {0b000011110, 0b00, spin2.OperandD},        // GETXACC D
	AcWaitx:   {0b000011111, 0b11, spin2.OperandL},        // WAITX D/#
	AcSetse1:  {0b000100000, 0b00, spin2.OperandL},        // SETSE1 D/#
	AcSetse2:  {0b000100001, 0b00, spin2.OperandL},        // SETSE2 D/#
	AcSetse3:  {0b000100010, 0b00, spin2.OperandL},        // SETSE3 D/#
	AcSetse4:  {0b000100011, 0b00, spin2.OperandL},        // SETSE4 D/#
	AcPollint: {0b000000000, 0b11, spin2.OperandPollwait}, // POLLINT
	AcPollct1: {0b000000001, 0b11, spin2.OperandPollwait}, // POLLCT1
	AcPollct2: {0b000000010, 0b11, spin2.OperandPollwait}, // POLLCT2
	AcPollct3: {0b000000011, 0b11, spin2.OperandPollwait}, // POLLCT3
	AcPollse1: {0b000000100, 0b11, spin2.OperandPollwait}, // POLLSE1
	AcPollse2: {0b000000101, 0b11, spin2.OperandPollwait}, // POLLSE2
	AcPollse3: {0b000000110, 0b11, spin2.OperandPollwait}, // POLLSE3
	AcPollse4: {0b000000111, 0b11, spin2.OperandPollwait}, // POLLSE4
	AcPollpat: {0b000001000, 0b11, spin2.OperandPollwait}, // POLLPAT
	AcPollfbw: {0b000001001, 0b11, spin2.OperandPollwait}, // POLLFBW
	AcPollxmt: {0b000001010, 0b11, spin2.OperandPollwait}, // POLLXMT
	AcPollxfi: {0b000001011, 0b11, spin2.OperandPollwait}, // POLLXFI
	AcPollxro: {0b000001100, 0b11, spin2.OperandPollwait}, // POLLXRO
	AcPollxrl: {0b000001101, 0b11, spin2.OperandPollwait}, // POLLXRL
	AcPollatn: {0b000001110, 0b11, spin2.OperandPollwait}, // POLLATN
	AcPollqmt: {0b000001111, 0b11, spin2.OperandPollwait}, // POLLQMT
	AcWaitint: {0b000010000, 0b11, spin2.OperandPollwait}, // WAITINT
	AcWaitct1: {0b000010001, 0b11, spin2.OperandPollwait}, // WAITCT1
	AcWaitct2: {0b000010010, 0b11, spin2.OperandPollwait}, // WAITCT2
	AcWaitct3: {0b000010011, 0b11, spin2.OperandPollwait}, // WAITCT3
	AcWaitse1: {0b000010100, 0b11, spin2.OperandPollwait}, // WAITSE1
	AcWaitse2: {0b000010101, 0b11, spin2.OperandPollwait}, // WAITSE2
	AcWaitse3: {0b000010110, 0b11, spin2.OperandPollwait}, // WAITSE3
	AcWaitse4: {0b000010111, 0b11, spin2.OperandPollwait}, // WAITSE4
	AcWaitpat: {0b000011000, 0b11, spin2.OperandPollwait}, // WAITPAT
	AcWaitfbw: {0b000011001, 0b11, spin2.OperandPollwait}, // WAITFBW
	AcWaitxmt: {0b000011010, 0b11, spin2.OperandPollwait}, // WAITXMT
	AcWaitxfi: {0b000011011, 0b11, spin2.OperandPollwait}, // WAITXFI
	AcWaitxro: {0b000011100, 0b11, spin2.OperandPollwait}, // WAITXRO
	AcWaitxrl: {0b000011101, 0b11, spin2.OperandPollwait}, // WAITXRL
	AcWaitatn: {0b000011110, 0b11, spin2.OperandPollwait}, // WAITATN
	AcAllowi:  {0b000100000, 0b00, spin2.OperandPollwait}, // ALLOWI
	AcStalli:  {0b000100001, 0b00, spin2.OperandPollwait}, // STALLI
	AcTrgint1: {0b000100010, 0b00, spin2.OperandPollwait}, // TRGINT1
	AcTrgint2: {0b000100011, 0b00, spin2.OperandPollwait}, // TRGINT2
	AcTrgint3: {0b000100100, 0b00, spin2.OperandPollwait}, // TRGINT3
	AcNixint1: {0b000100101, 0b00, spin2.OperandPollwait}, // NIXINT1
	AcNixint2: {0b000100110, 0b00, spin2.OperandPollwait}, // NIXINT2
	AcNixint3: {0b000100111, 0b00, spin2.OperandPollwait}, // NIXINT3
	AcSetint1: {0b000100101, 0b00, spin2.OperandL},        // SETINT1 D/#
	AcSetint2: {0b000100110, 0b00, spin2.OperandL},        // SETINT2 D/#
	AcSetint3: {0b000100111, 0b00, spin2.OperandL},        // SETINT3 D/#
	AcSetq:    {0b000101000, 0b00, spin2.OperandL},        // SETQ D/#
	AcSetq2:   {0b000101001, 0b00, spin2.OperandL},        // SETQ2 D/#
	AcPush:    {0b000101010, 0b00, spin2.OperandL},        // PUSH D/#
	AcPop:     {0b000101011, 0b11, spin2.OperandD},        // POP D
	AcJmprel:  {0b000110000, 0b00, spin2.OperandL},        // JMPREL D/#
	AcSkip:    {0b000110001, 0b00, spin2.OperandL},        // SKIP D/#
	AcSkipf:   {0b000110010, 0b00, spin2.OperandL},        // SKIPF D/#
	AcExecf:   {0b000110011, 0b00, spin2.OperandL},        // EXECF D/#
	AcGetptr:  {0b000110100, 0b00, spin2.OperandD},        // GETPTR D
	AcGetbrk:  {0b000110101, 0b11, spin2.OperandGetbrk},   // GETBRK D
	AcCogbrk:  {0b000110101, 0b00, spin2.OperandL},        // COGBRK D/#
	AcBrk:     {0b000110110, 0b00, spin2.OperandL},        // BRK D/#
	AcSetluts: {0b000110111, 0b00, spin2.OperandL},        // SETLUTS D/#
	AcSetcy:   {0b000111000, 0b00, spin2.OperandL},        // SETCY D/#
	AcSetci:   {0b000111001, 0b00, spin2.OperandL},        // SETCI D/#
	AcSetcq:   {0b000111010, 0b00, spin2.OperandL},        // SETCQ D/#
	AcSetcfrq: {0b000111011, 0b00, spin2.OperandL},        // SETCFRQ D/#
	AcSetcmod: {0b000111100, 0b00, spin2.OperandL},        // SETCMOD D/#
	AcSetpiv:  {0b000111101, 0b00, spin2.OperandL},        // SETPIV D/#
	AcSetpix:  {0b000111110, 0b00, spin2.OperandL},        // SETPIX D/#
	AcCogatn:  {0b000111111, 0b00, spin2.OperandL},        // COGATN D/#
	AcTestp:   {0b001000000, 0b00, spin2.OperandTestp},    // TESTP D/#
	AcTestpn:  {0b001000001, 0b00, spin2.OperandTestp},    // TESTPN D/#
	AcDirl:    {0b001000000, 0b00, spin2.OperandPinop},    // DIRL D/#
	AcDirh:    {0b001000001, 0b00, spin2.OperandPinop},    // DIRH D/#
	AcDirc:    {0b001000010, 0b00, spin2.OperandPinop},    // DIRC D/#
	AcDirnc:   {0b001000011, 0b00, spin2.OperandPinop},    // DIRNC D/#
	AcDirz:    {0b001000100, 0b00, spin2.OperandPinop},    // DIRZ D/#
	AcDirnz:   {0b001000101, 0b00, spin2.OperandPinop},    // DIRNZ D/#
	AcDirrnd:  {0b001000110, 0b00, spin2.OperandPinop},    // DIRRND D/#
	AcDirnot:  {0b001000111, 0b00, spin2.OperandPinop},    // DIRNOT D/#
	AcOutl:    {0b001001000, 0b00, spin2.OperandPinop},    // OUTL D/#
	AcOuth:    {0b001001001, 0b00, spin2.OperandPinop},    // OUTH D/#
	AcOutc:    {0b001001010, 0b00, spin2.OperandPinop},    // OUTC D/#
	AcOutnc:   {0b001001011, 0b00, spin2.OperandPinop},    // OUTNC D/#
	AcOutz:    {0b001001100, 0b00, spin2.OperandPinop},    // OUTZ D/#
	AcOutnz:   {0b001001101, 0b00, spin2.OperandPinop},    // OUTNZ D/#
	AcOutrnd:  {0b001001110, 0b00, spin2.OperandPinop},    // OUTRND D/#
	AcOutnot:  {0b001001111, 0b00, spin2.OperandPinop},    // OUTNOT D/#
	AcFltl:    {0b001010000, 0b00, spin2.OperandPinop},    // FLTL D/#
	AcFlth:    {0b001010001, 0b00, spin2.OperandPinop},    // FLTH D/#
	AcFltc:    {0b001010010, 0b00, spin2.OperandPinop},    // FLTC D/#
	AcFltnc:   {0b001010011, 0b00, spin2.OperandPinop},    // FLTNC D/#
	AcFltz:    {0b001010100, 0b00, spin2.OperandPinop},    // FLTZ D/#
	AcFltnz:   {0b001010101, 0b00, spin2.OperandPinop},    // FLTNZ D/#
	AcFltrnd:  {0b001010110, 0b00, spin2.OperandPinop},    // FLTRND D/#
	AcFltnot:  {0b001010111, 0b00, spin2.OperandPinop},    // FLTNOT D/#
	AcDrvl:    {0b001011000, 0b00, spin2.OperandPinop},    // DRVL D/#
	AcDrvh:    {0b001011001, 0b00, spin2.OperandPinop},    // DRVH D/#
	AcDrvc:    {0b001011010, 0b00, spin2.OperandPinop},    // DRVC D/#
	AcDrvnc:   {0b001011011, 0b00, spin2.OperandPinop},    // DRVNC D/#
	AcDrvz:    {0b001011100, 0b00, spin2.OperandPinop},    // DRVZ D/#
	AcDrvnz:   {0b001011101, 0b00, spin2.OperandPinop},    // DRVNZ D/#
	AcDrvrnd:  {0b001011110, 0b00, spin2.OperandPinop},    // DRVRND D/#
	AcDrvnot:  {0b001011111, 0b00, spin2.OperandPinop},    // DRVNOT D/#
	AcSplitb:  {0b001100000, 0b00, spin2.OperandD},        // SPLITB D
	AcMergeb:  {0b001100001, 0b00, spin2.OperandD},        // MERGEB D
	AcSplitw:  {0b001100010, 0b00, spin2.OperandD},        // SPLITW D
	AcMergew:  {0b001100011, 0b00, spin2.OperandD},        // MERGEW D
	AcSeussf:  {0b001100100, 0b00, spin2.OperandD},        // SEUSSF D
	AcSeussr:  {0b001100101, 0b00, spin2.OperandD},        // SEUSSR D
	AcRgbsqz:  {0b001100110, 0b00, spin2.OperandD},        // RGBSQZ D
	AcRgbexp:  {0b001100111, 0b00, spin2.OperandD},        // RGBEXP D
	AcXoro32:  {0b001101000, 0b00, spin2.OperandD},        // XORO32 D
	AcRev:     {0b001101001, 0b00, spin2.OperandD},        // REV D
	AcRczr:    {0b001101010, 0b11, spin2.OperandD},        // RCZR D
	AcRczl:    {0b001101011, 0b11, spin2.OperandD},        // RCZL D
	AcWrc:     {0b001101100, 0b00, spin2.OperandD},        // WRC D
	AcWrnc:    {0b001101101, 0b00, spin2.OperandD},        // WRNC D
	AcWrz:     {0b001101110, 0b00, spin2.OperandD},        // WRZ D
	AcWrnz:    {0b001101111, 0b00, spin2.OperandD},        // WRNZ D
	AcModcz:   {0b001101111, 0b11, spin2.OperandCz},       // MODCZ c,z
	AcModc:    {0b001101111, 0b10, spin2.OperandCz},       // MODC c
	AcModz:    {0b001101111, 0b01, spin2.OperandCz},       // MODZ z
	AcSetscp:  {0b001110000, 0b00, spin2.OperandL},        // SETSCP D/#
	AcGetscp:  {0b001110001, 0b00, spin2.OperandD},        // GETSCP D
	AcJmp:     {0b110110000, 0b00, spin2.OperandJmp},      // JMP # <or> D
	AcCall:    {0b110110100, 0b00, spin2.OperandCall},     // CALL # <or> D
	AcCalla:   {0b110111000, 0b00, spin2.OperandCall},     // CALLA # <or> D
	AcCallb:   {0b110111100, 0b00, spin2.OperandCall},     // CALLB # <or> D
	AcCalld:   {0b111000000, 0b00, spin2.OperandCalld},    // CALLD reg,# / D,S
	AcLoc:     {0b111010000, 0b00, spin2.OperandLoc},      // LOC reg,#
	AcAugs:    {0b111100000, 0b00, spin2.OperandAug},      // AUGS #
	AcAugd:    {0b111110000, 0b00, spin2.OperandAug},      // AUGD #

	// Aliases of WRLONG and RDLONG on PTRA and PTRB, coded by which alias
	// they are.
	AcPusha: {uint16(spin2.PpPusha), 0b00, spin2.OperandPushpop}, // PUSHA D/#
	AcPushb: {uint16(spin2.PpPushb), 0b00, spin2.OperandPushpop}, // PUSHB D/#
	AcPopa:  {uint16(spin2.PpPopa), 0b11, spin2.OperandPushpop},  // POPA D
	AcPopb:  {uint16(spin2.PpPopb), 0b11, spin2.OperandPushpop},  // POPB D

	AcRet:    {0, 0b11, spin2.OperandXlat},            // RET
	AcReta:   {1, 0b11, spin2.OperandXlat},            // RETA
	AcRetb:   {2, 0b11, spin2.OperandXlat},            // RETB
	AcReti0:  {3, 0b00, spin2.OperandXlat},            // RETI0
	AcReti1:  {4, 0b00, spin2.OperandXlat},            // RETI1
	AcReti2:  {5, 0b00, spin2.OperandXlat},            // RETI2
	AcReti3:  {6, 0b00, spin2.OperandXlat},            // RETI3
	AcResi0:  {7, 0b00, spin2.OperandXlat},            // RESI0
	AcResi1:  {8, 0b00, spin2.OperandXlat},            // RESI1
	AcResi2:  {9, 0b00, spin2.OperandXlat},            // RESI2
	AcResi3:  {10, 0b00, spin2.OperandXlat},           // RESI3
	AcXstop:  {11, 0b00, spin2.OperandXlat},           // XSTOP
	AcAkpin:  {0, 0b00, spin2.OperandAkpin},           // AKPIN S/#
	AcAsmclk: {0, 0b00, spin2.OperandAsmclk},          // ASMCLK
	AcNop:    {0b000000000, 0b00, spin2.OperandNop},   // NOP
	AcDebug:  {0b000110110, 0b00, spin2.OperandDebug}, // DEBUG()
}
