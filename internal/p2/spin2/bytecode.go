package spin2

// ByteCode is a byte of the Spin2 interpreter's code. The interpreter
// decodes a byte through one of three tables, so the same number has a
// different meaning in each:
//
//   - the main table, $00..$FF;
//   - the variable-operator table, $15..$FF, used for the byte after a
//     variable setup, where four 32-entry runs start at $80, $A0, $C0 and $E0;
//   - the hub table, the even bytes $54..$E8, used for the byte after
//     BcHubBytecode.
//
// A constant whose name ends in a range (BcConN1_14, BcSetupVar0_15, ...) is
// the first byte of a run that encodes its operand in the byte itself.
type ByteCode uint8

// Main table.
const (
	BcDrop ByteCode = iota
	BcDropPush
	BcDropTrap
	BcDropTrapPush
	BcReturnResults
	BcReturnArgs
	BcAbort0
	BcAbortArg
	BcCallObjSub
	BcCallObjiSub
	BcCallSub
	BcCallPtr
	BcCallRecv
	BcCallSend
	BcCallSendBytes
	BcMptrObjSub
	BcMptrObjiSub
	BcMptrSub
	BcJmp
	BcJz
	BcJnz
	BcTjz
	BcDjnz
	BcPop
	BcPopRfvar
	BcHubBytecode
	BcCaseFastInit
	BcCaseFastDone
	BcCaseValue
	BcCaseRange
	BcCaseDone
	BcLookupValue
	BcLookdownValue
	BcLookupRange
	BcLookdownRange
	BcLookDone
	BcAddPbase
	BcCoginit
	BcCoginitPush
	BcCogstop
	BcCogid
	BcLocknew
	BcLockret
	BcLocktry
	BcLockrel
	BcLockchk
	BcCogatn
	BcPollatn
	BcWaitatn
	BcGetrnd
	BcGetct
	BcPollct
	BcWaitct
	BcPinlow
	BcPinhigh
	BcPintoggle
	BcPinfloat
	BcWrpin
	BcWxpin
	BcWypin
	BcAkpin
	BcRdpin
	BcRqpin
	BcTasknext
	BcUnused
	BcDebug
	BcConRfbyte
	BcConRfbyteNot
	BcConRfword
	BcConRfwordNot
	BcConRflong
	BcConRfbyteDecod
	BcConRfbyteDecodNot
	BcConRfbyteBmask
	BcConRfbyteBmaskNot
	BcSetupFieldP
	BcSetupFieldPi
	BcSetupReg
	BcSetupRegPi
	BcSetupBytePbase
	BcSetupByteVbase
	BcSetupByteDbase
	BcSetupBytePbasePi
	BcSetupByteVbasePi
	BcSetupByteDbasePi
	BcSetupWordPbase
	BcSetupWordVbase
	BcSetupWordDbase
	BcSetupWordPbasePi
	BcSetupWordVbasePi
	BcSetupWordDbasePi
	BcSetupLongPbase
	BcSetupLongVbase
	BcSetupLongDbase
	BcSetupLongPbasePi
	BcSetupLongVbasePi
	BcSetupLongDbasePi
	BcSetupBytePa
	BcSetupWordPa
	BcSetupLongPa
	BcSetupBytePbPi
	BcSetupWordPbPi
	BcSetupLongPbPi
	BcSetupStructPbase
	BcSetupStructVbase
	BcSetupStructDbase
	BcSetupStructPop
	BcTernary
	BcLt
	BcLtu
	BcLte
	BcLteu
	BcE
	BcNe
	BcGte
	BcGteu
	BcGt
	BcGtu
	BcLtegt
	BcLognot
	BcBitnot
	BcNeg
	BcAbs
	BcEncod
	BcDecod
	BcBmask
	BcOnes
	BcSqrt
	BcQlog
	BcQexp
	BcShr
	BcShl
	BcSar
	BcRor
	BcRol
	BcRev
	BcZerox
	BcSignx
	BcAdd
	BcSub
	BcLogand
	BcLogxor
	BcLogor
	BcBitand
	BcBitxor
	BcBitor
	BcFge
	BcFle
	BcAddbits
	BcAddpins
	BcMul
	BcDiv
	BcDivu
	BcRem
	BcRemu
	BcSca
	BcScas
	BcFrac
	BcString
	BcBitrange
)

// Runs of the main table.
const (
	BcConN1_14        ByteCode = 0xA0
	BcSetupReg1D8_1F8 ByteCode = 0xB0
	BcSetupVar0_15    ByteCode = 0xC0
	BcSetupLocal0_15  ByteCode = 0xD0
	BcReadLocal0_15   ByteCode = 0xE0
	BcWriteLocal0_15  ByteCode = 0xF0
)

// Variable-operator table.
const (
	BcSetIncdecRfvar ByteCode = 0x15 + iota
	BcRepeatVarInitN
	BcRepeatVarInit1
	BcRepeatVarInit
	BcRepeatVarLoop
	BcGetField
	BcGetAddr
	BcRead
	BcWrite
	BcWritePush
	BcVarInc
	BcVarDec
	BcVarPreincPush
	BcVarPredecPush
	BcVarPostincPush
	BcVarPostdecPush
	BcVarLognot
	BcVarLognotPush
	BcVarBitnot
	BcVarBitnotPush
	BcVarSwap
	BcVarRnd
	BcVarRndPush
	BcLognotWrite
	BcBitnotWrite
	BcNegWrite
	BcAbsWrite
	BcEncodWrite
	BcDecodWrite
	BcBmaskWrite
	BcOnesWrite
	BcSqrtWrite
	BcQlogWrite
	BcQexpWrite
	BcShrWrite
	BcShlWrite
	BcSarWrite
	BcRorWrite
	BcRolWrite
	BcRevWrite
	BcZeroxWrite
	BcSignxWrite
	BcAddWrite
	BcSubWrite
	BcLogandWrite
	BcLogxorWrite
	BcLogorWrite
	BcBitandWrite
	BcBitxorWrite
	BcBitorWrite
	BcFgeWrite
	BcFleWrite
	BcAddbitsWrite
	BcAddpinsWrite
	BcMulWrite
	BcDivWrite
	BcDivuWrite
	BcRemWrite
	BcRemuWrite
	BcScaWrite
	BcScasWrite
	BcFracWrite
	BcLognotWritePush
	BcBitnotWritePush
	BcNegWritePush
	BcAbsWritePush
	BcEncodWritePush
	BcDecodWritePush
	BcBmaskWritePush
	BcOnesWritePush
	BcSqrtWritePush
	BcQlogWritePush
	BcQexpWritePush
	BcShrWritePush
	BcShlWritePush
	BcSarWritePush
	BcRorWritePush
	BcRolWritePush
	BcRevWritePush
	BcZeroxWritePush
	BcSignxWritePush
	BcAddWritePush
	BcSubWritePush
	BcLogandWritePush
	BcLogxorWritePush
	BcLogorWritePush
	BcBitandWritePush
	BcBitxorWritePush
	BcBitorWritePush
	BcFgeWritePush
	BcFleWritePush
	BcAddbitsWritePush
	BcAddpinsWritePush
	BcMulWritePush
	BcDivWritePush
	BcDivuWritePush
	BcRemWritePush
	BcRemuWritePush
	BcScaWritePush
	BcScasWritePush
	BcFracWritePush
	BcSetupBfieldPop
	BcReadBfieldPop
	BcWriteBfieldPop
	BcSetupBfieldRfvar
	BcReadBfieldRfvar
	BcWriteBfieldRfvar
)

// Runs of the variable-operator table.
const (
	BcSetIncdec2_33   ByteCode = 0x80
	BcSetupBfield0_31 ByteCode = 0xA0
	BcReadBfield0_31  ByteCode = 0xC0
	BcWriteBfield0_31 ByteCode = 0xE0
)

// Hub table.
const (
	BcHubset ByteCode = 0x54 + 2*iota
	BcClkset
	BcCogspin
	BcCogchk
	BcOrg
	BcOrgh
	BcRegexec
	BcRegload
	BcCall
	BcGetregs
	BcSetregs
	BcBytefill
	BcBytemove
	BcByteswap
	BcBytecomp
	BcWordfill
	BcWordmove
	BcWordswap
	BcWordcomp
	BcLongfill
	BcLongmove
	BcLongswap
	BcLongcomp
	BcStrsize
	BcStrcomp
	BcStrcopy
	BcGetcrc
	BcWaitus
	BcWaitms
	BcGetms
	BcGetsec
	BcMuldiv64
	BcQsin
	BcQcos
	BcRotxy
	BcPolxy
	BcXypol
	BcPinread
	BcPinwrite
	BcPinstart
	BcPinclear
	BcFloat
	BcRound
	BcTrunc
	BcNan
	BcFneg
	BcFabs
	BcFlt
	BcFgt
	BcFne
	BcFe
	BcFlte
	BcFgte
	BcFadd
	BcFsub
	BcFmul
	BcFdiv
	BcPow
	BcLog2
	BcLog10
	BcLog
	BcExp2
	BcExp10
	BcExp
	BcFsqrt
	BcTaskspin
	BcTaskstop
	BcTaskhalt
	BcTaskcont
	BcTaskchk
	BcTaskid
	BcTaskReturn
	BcMovbyts
	BcEndianl
	BcEndianw
)
