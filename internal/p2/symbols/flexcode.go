package symbols

import "github.com/ironsheep/PNut-Fusion/internal/p2/spin2"

// Flexcode names one row of PNut's table of the built-in methods the
// interpreter runs by a single bytecode (COGINIT, PINWRITE, BYTEMOVE, ...):
// how the compiler calls each of them.
type Flexcode uint8

// FlexInfo is one row of the built-in method table, field by field.
type FlexInfo struct {
	ByteCode spin2.ByteCode // the method's bytecode, in the hub table when Hub is set
	Params   uint8          // the number of parameters, 0 to 7
	Results  uint8          // the number of results, 0 to 7
	PinField bool           // the first parameter is a pin field
	Hub      bool           // ByteCode is in the hub table
}

// Pack returns the row as PNut packs it into a 32-bit value: the bytecode
// in bits 0-7, the parameters in bits 8-10, the results in bits 11-13, then
// one bit for the pin field and one for the hub table. A TypeIFlex token
// carries this value.
func (f FlexInfo) Pack() uint32 {
	v := uint32(f.ByteCode) + uint32(f.Params&7)<<8 + uint32(f.Results&7)<<11
	if f.PinField {
		v += 1 << 14
	}
	if f.Hub {
		v += 1 << 15
	}
	return v
}

// UnpackFlex returns the fields of a packed method value.
func UnpackFlex(v uint32) FlexInfo {
	return FlexInfo{
		ByteCode: spin2.ByteCode(v),
		Params:   uint8(v >> 8 & 7),
		Results:  uint8(v >> 11 & 7),
		PinField: v>>14&1 != 0,
		Hub:      v>>15&1 != 0,
	}
}

// Info returns the row of the built-in method table for f.
func (f Flexcode) Info() FlexInfo { return flexcodes[f] }

// Value returns the packed value of the row for f.
func (f Flexcode) Value() uint32 { return flexcodes[f].Pack() }

// FlexcodeFor returns the built-in method whose bytecode is bc. No two
// methods share a bytecode, whichever table it is in.
func FlexcodeFor(bc spin2.ByteCode) (Flexcode, bool) {
	f, ok := flexByByteCode[bc]
	return f, ok
}

var flexByByteCode = func() map[spin2.ByteCode]Flexcode {
	m := make(map[spin2.ByteCode]Flexcode, len(flexcodes))
	for f, info := range flexcodes {
		m[info.ByteCode] = Flexcode(f)
	}
	return m
}()

// Built-in method table rows.
const (
	FcCoginit Flexcode = iota
	FcCoginitPush
	FcCogstop
	FcCogid
	FcCogchk
	FcGetrnd
	FcGetct
	FcPollct
	FcWaitct
	FcPinlow
	FcPinhigh
	FcPintoggle
	FcPinfloat
	FcPinread
	FcPinwrite
	FcPinstart
	FcPinclear
	FcWrpin
	FcWxpin
	FcWypin
	FcAkpin
	FcRdpin
	FcRqpin
	FcLocknew
	FcLockret
	FcLocktry
	FcLockrel
	FcLockchk
	FcCogatn
	FcPollatn
	FcWaitatn
	FcHubset
	FcClkset
	FcRegexec
	FcRegload
	FcCall
	FcGetregs
	FcSetregs
	FcBytefill
	FcBytemove
	FcByteswap
	FcBytecomp
	FcWordfill
	FcWordmove
	FcWordswap
	FcWordcomp
	FcLongfill
	FcLongmove
	FcLongswap
	FcLongcomp
	FcStrsize
	FcStrcomp
	FcStrcopy
	FcGetcrc
	FcWaitus
	FcWaitms
	FcGetms
	FcGetsec
	FcMuldiv64
	FcQsin
	FcQcos
	FcRotxy
	FcPolxy
	FcXypol
	FcMovbyts
	FcEndianl
	FcEndianw
	FcNan
	FcRound
	FcTrunc
	FcFloat
	FcTasknext
	FcTaskstop
	FcTaskhalt
	FcTaskcont
	FcTaskchk
	FcTaskid
	flexcodeCount
)

// flexcodes is the built-in method table.
var flexcodes = [flexcodeCount]FlexInfo{
	FcCoginit:     {ByteCode: spin2.BcCoginit, Params: 3},
	FcCoginitPush: {ByteCode: spin2.BcCoginitPush, Params: 3, Results: 1},
	FcCogstop:     {ByteCode: spin2.BcCogstop, Params: 1},
	FcCogid:       {ByteCode: spin2.BcCogid, Results: 1},
	FcCogchk:      {ByteCode: spin2.BcCogchk, Params: 1, Results: 1, Hub: true},
	FcGetrnd:      {ByteCode: spin2.BcGetrnd, Results: 1},
	FcGetct:       {ByteCode: spin2.BcGetct, Results: 1},
	FcPollct:      {ByteCode: spin2.BcPollct, Params: 1, Results: 1},
	FcWaitct:      {ByteCode: spin2.BcWaitct, Params: 1},
	FcPinlow:      {ByteCode: spin2.BcPinlow, Params: 1, PinField: true},
	FcPinhigh:     {ByteCode: spin2.BcPinhigh, Params: 1, PinField: true},
	FcPintoggle:   {ByteCode: spin2.BcPintoggle, Params: 1, PinField: true},
	FcPinfloat:    {ByteCode: spin2.BcPinfloat, Params: 1, PinField: true},
	FcPinread:     {ByteCode: spin2.BcPinread, Params: 1, Results: 1, PinField: true, Hub: true},
	FcPinwrite:    {ByteCode: spin2.BcPinwrite, Params: 2, PinField: true, Hub: true},
	FcPinstart:    {ByteCode: spin2.BcPinstart, Params: 4, PinField: true, Hub: true},
	FcPinclear:    {ByteCode: spin2.BcPinclear, Params: 1, PinField: true, Hub: true},
	FcWrpin:       {ByteCode: spin2.BcWrpin, Params: 2, PinField: true},
	FcWxpin:       {ByteCode: spin2.BcWxpin, Params: 2, PinField: true},
	FcWypin:       {ByteCode: spin2.BcWypin, Params: 2, PinField: true},
	FcAkpin:       {ByteCode: spin2.BcAkpin, Params: 1, PinField: true},
	FcRdpin:       {ByteCode: spin2.BcRdpin, Params: 1, Results: 1},
	FcRqpin:       {ByteCode: spin2.BcRqpin, Params: 1, Results: 1},
	FcLocknew:     {ByteCode: spin2.BcLocknew, Results: 1},
	FcLockret:     {ByteCode: spin2.BcLockret, Params: 1},
	FcLocktry:     {ByteCode: spin2.BcLocktry, Params: 1, Results: 1},
	FcLockrel:     {ByteCode: spin2.BcLockrel, Params: 1},
	FcLockchk:     {ByteCode: spin2.BcLockchk, Params: 1, Results: 1},
	FcCogatn:      {ByteCode: spin2.BcCogatn, Params: 1},
	FcPollatn:     {ByteCode: spin2.BcPollatn, Results: 1},
	FcWaitatn:     {ByteCode: spin2.BcWaitatn},
	FcHubset:      {ByteCode: spin2.BcHubset, Params: 1, Hub: true},
	FcClkset:      {ByteCode: spin2.BcClkset, Params: 2, Hub: true},
	FcRegexec:     {ByteCode: spin2.BcRegexec, Params: 1, Hub: true},
	FcRegload:     {ByteCode: spin2.BcRegload, Params: 1, Hub: true},
	FcCall:        {ByteCode: spin2.BcCall, Params: 1, Hub: true},
	FcGetregs:     {ByteCode: spin2.BcGetregs, Params: 3, Hub: true},
	FcSetregs:     {ByteCode: spin2.BcSetregs, Params: 3, Hub: true},
	FcBytefill:    {ByteCode: spin2.BcBytefill, Params: 3, Hub: true},
	FcBytemove:    {ByteCode: spin2.BcBytemove, Params: 3, Hub: true},
	FcByteswap:    {ByteCode: spin2.BcByteswap, Params: 3, Hub: true},
	FcBytecomp:    {ByteCode: spin2.BcBytecomp, Params: 3, Results: 1, Hub: true},
	FcWordfill:    {ByteCode: spin2.BcWordfill, Params: 3, Hub: true},
	FcWordmove:    {ByteCode: spin2.BcWordmove, Params: 3, Hub: true},
	FcWordswap:    {ByteCode: spin2.BcWordswap, Params: 3, Hub: true},
	FcWordcomp:    {ByteCode: spin2.BcWordcomp, Params: 3, Results: 1, Hub: true},
	FcLongfill:    {ByteCode: spin2.BcLongfill, Params: 3, Hub: true},
	FcLongmove:    {ByteCode: spin2.BcLongmove, Params: 3, Hub: true},
	FcLongswap:    {ByteCode: spin2.BcLongswap, Params: 3, Hub: true},
	FcLongcomp:    {ByteCode: spin2.BcLongcomp, Params: 3, Results: 1, Hub: true},
	FcStrsize:     {ByteCode: spin2.BcStrsize, Params: 1, Results: 1, Hub: true},
	FcStrcomp:     {ByteCode: spin2.BcStrcomp, Params: 2, Results: 1, Hub: true},
	FcStrcopy:     {ByteCode: spin2.BcStrcopy, Params: 3, Hub: true},
	FcGetcrc:      {ByteCode: spin2.BcGetcrc, Params: 3, Results: 1, Hub: true},
	FcWaitus:      {ByteCode: spin2.BcWaitus, Params: 1, Hub: true},
	FcWaitms:      {ByteCode: spin2.BcWaitms, Params: 1, Hub: true},
	FcGetms:       {ByteCode: spin2.BcGetms, Results: 1, Hub: true},
	FcGetsec:      {ByteCode: spin2.BcGetsec, Results: 1, Hub: true},
	FcMuldiv64:    {ByteCode: spin2.BcMuldiv64, Params: 3, Results: 1, Hub: true},
	FcQsin:        {ByteCode: spin2.BcQsin, Params: 3, Results: 1, Hub: true},
	FcQcos:        {ByteCode: spin2.BcQcos, Params: 3, Results: 1, Hub: true},
	FcRotxy:       {ByteCode: spin2.BcRotxy, Params: 3, Results: 2, Hub: true},
	FcPolxy:       {ByteCode: spin2.BcPolxy, Params: 2, Results: 2, Hub: true},
	FcXypol:       {ByteCode: spin2.BcXypol, Params: 2, Results: 2, Hub: true},
	FcMovbyts:     {ByteCode: spin2.BcMovbyts, Params: 2, Results: 1, Hub: true},
	FcEndianl:     {ByteCode: spin2.BcEndianl, Params: 1, Results: 1, Hub: true},
	FcEndianw:     {ByteCode: spin2.BcEndianw, Params: 1, Results: 1, Hub: true},
	FcNan:         {ByteCode: spin2.BcNan, Params: 1, Results: 1, Hub: true},
	FcRound:       {ByteCode: spin2.BcRound, Params: 1, Results: 1, Hub: true},
	FcTrunc:       {ByteCode: spin2.BcTrunc, Params: 1, Results: 1, Hub: true},
	FcFloat:       {ByteCode: spin2.BcFloat, Params: 1, Results: 1, Hub: true},
	FcTasknext:    {ByteCode: spin2.BcTasknext},
	FcTaskstop:    {ByteCode: spin2.BcTaskstop, Params: 1, Hub: true},
	FcTaskhalt:    {ByteCode: spin2.BcTaskhalt, Params: 1, Hub: true},
	FcTaskcont:    {ByteCode: spin2.BcTaskcont, Params: 1, Hub: true},
	FcTaskchk:     {ByteCode: spin2.BcTaskchk, Params: 1, Results: 1, Hub: true},
	FcTaskid:      {ByteCode: spin2.BcTaskid, Results: 1, Hub: true},
}
