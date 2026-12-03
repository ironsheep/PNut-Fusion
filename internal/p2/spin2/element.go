package spin2

import "strconv"

// ElementType is PNut's type of a token, and of the symbol a name stands for
// once it is defined: a built-in keyword, an operator, a constant, a
// variable, a method. The lexer gives every token one, and the symbol tables
// give one to every name they hold.
//
// The numbers are PNut's and their order is part of the language: the
// compiler does arithmetic on them, so each of these runs is contiguous and
// in this order.
//
//	TypeConInt ... TypeConStruct                  constants
//	TypeLocByte ... TypeLocStructPtrVal           locals: byte, word, long, struct, then pointers, then pointer values
//	TypeVarByte ... TypeVarStructPtrVal           VAR variables, in the same order
//	TypeDatByte ... TypeDatStruct                 DAT data
//	TypeHubByte ... TypeHubLong                   hub variables
//	TypeObjConInt ... TypeObjConStruct            an object's constants
//
// TypeUndefined, a name no table holds, is zero.
type ElementType uint8

// Element types.
const (
	TypeUndefined ElementType = iota
	TypePreCommand
	TypePreSymbol
	TypeLeft
	TypeRight
	TypeLeftb
	TypeRightb
	TypeComma
	TypeEqual
	TypePound
	TypeColon
	TypeBack
	TypeUnder
	TypeTick
	TypeDollar
	TypeDollar2
	TypePercent
	TypeDot
	TypeDotdot
	TypeAt
	TypeAtat
	TypeUpat
	TypeTil
	TypeTiltil
	TypeInc
	TypeDec
	TypeRnd
	TypeAssign
	TypeSwap
	TypeOp
	TypeFloat
	TypeRound
	TypeTrunc
	TypeConstr
	TypeConlstr
	TypeBlock
	TypeField
	TypeStruct
	TypeSizeof
	TypeOffsetof
	TypeSize
	TypeSizeFit
	TypeFvar
	TypeFile
	TypeIf
	TypeIfnot
	TypeElseif
	TypeElseifnot
	TypeElse
	TypeCase
	TypeCaseFast
	TypeOther
	TypeRepeat
	TypeRepeatVar
	TypeRepeatCount
	TypeRepeatCountVar
	TypeWhile
	TypeUntil
	TypeFrom
	TypeTo
	TypeStep
	TypeWith
	TypeINextQuit
	TypeIReturn
	TypeIAbort
	TypeILook
	TypeICogspin
	TypeITaskspin
	TypeIFlex
	TypeRecv
	TypeSend
	TypeDebug
	TypeDebugCmd
	TypeAsmEnd
	TypeAsmDir
	TypeAsmCond
	TypeAsmInst
	TypeAsmEffect
	TypeAsmEffect2
	TypeReg
	TypeConInt
	TypeConFloat
	TypeConStruct
	TypeRegister
	TypeLocByte
	TypeLocWord
	TypeLocLong
	TypeLocStruct
	TypeLocBytePtr
	TypeLocWordPtr
	TypeLocLongPtr
	TypeLocStructPtr
	TypeLocBytePtrVal
	TypeLocWordPtrVal
	TypeLocLongPtrVal
	TypeLocStructPtrVal
	TypeVarByte
	TypeVarWord
	TypeVarLong
	TypeVarStruct
	TypeVarBytePtr
	TypeVarWordPtr
	TypeVarLongPtr
	TypeVarStructPtr
	TypeVarBytePtrVal
	TypeVarWordPtrVal
	TypeVarLongPtrVal
	TypeVarStructPtrVal
	TypeDatByte
	TypeDatWord
	TypeDatLong
	TypeDatStruct
	TypeDatLongRes
	TypeHubByte
	TypeHubWord
	TypeHubLong
	TypeObj
	TypeObjConInt
	TypeObjConFloat
	TypeObjConStruct
	TypeObjPub
	TypeMethod
	TypeEnd
	TypeEndFile
)

// elementTypeNames are PNut's names of the element types.
var elementTypeNames = [...]string{
	TypeUndefined:       "type_undefined",
	TypePreCommand:      "type_pre_command",
	TypePreSymbol:       "type_pre_symbol",
	TypeLeft:            "type_left",
	TypeRight:           "type_right",
	TypeLeftb:           "type_leftb",
	TypeRightb:          "type_rightb",
	TypeComma:           "type_comma",
	TypeEqual:           "type_equal",
	TypePound:           "type_pound",
	TypeColon:           "type_colon",
	TypeBack:            "type_back",
	TypeUnder:           "type_under",
	TypeTick:            "type_tick",
	TypeDollar:          "type_dollar",
	TypeDollar2:         "type_dollar2",
	TypePercent:         "type_percent",
	TypeDot:             "type_dot",
	TypeDotdot:          "type_dotdot",
	TypeAt:              "type_at",
	TypeAtat:            "type_atat",
	TypeUpat:            "type_upat",
	TypeTil:             "type_til",
	TypeTiltil:          "type_tiltil",
	TypeInc:             "type_inc",
	TypeDec:             "type_dec",
	TypeRnd:             "type_rnd",
	TypeAssign:          "type_assign",
	TypeSwap:            "type_swap",
	TypeOp:              "type_op",
	TypeFloat:           "type_float",
	TypeRound:           "type_round",
	TypeTrunc:           "type_trunc",
	TypeConstr:          "type_constr",
	TypeConlstr:         "type_conlstr",
	TypeBlock:           "type_block",
	TypeField:           "type_field",
	TypeStruct:          "type_struct",
	TypeSizeof:          "type_sizeof",
	TypeOffsetof:        "type_offsetof",
	TypeSize:            "type_size",
	TypeSizeFit:         "type_size_fit",
	TypeFvar:            "type_fvar",
	TypeFile:            "type_file",
	TypeIf:              "type_if",
	TypeIfnot:           "type_ifnot",
	TypeElseif:          "type_elseif",
	TypeElseifnot:       "type_elseifnot",
	TypeElse:            "type_else",
	TypeCase:            "type_case",
	TypeCaseFast:        "type_case_fast",
	TypeOther:           "type_other",
	TypeRepeat:          "type_repeat",
	TypeRepeatVar:       "type_repeat_var",
	TypeRepeatCount:     "type_repeat_count",
	TypeRepeatCountVar:  "type_repeat_count_var",
	TypeWhile:           "type_while",
	TypeUntil:           "type_until",
	TypeFrom:            "type_from",
	TypeTo:              "type_to",
	TypeStep:            "type_step",
	TypeWith:            "type_with",
	TypeINextQuit:       "type_i_next_quit",
	TypeIReturn:         "type_i_return",
	TypeIAbort:          "type_i_abort",
	TypeILook:           "type_i_look",
	TypeICogspin:        "type_i_cogspin",
	TypeITaskspin:       "type_i_taskspin",
	TypeIFlex:           "type_i_flex",
	TypeRecv:            "type_recv",
	TypeSend:            "type_send",
	TypeDebug:           "type_debug",
	TypeDebugCmd:        "type_debug_cmd",
	TypeAsmEnd:          "type_asm_end",
	TypeAsmDir:          "type_asm_dir",
	TypeAsmCond:         "type_asm_cond",
	TypeAsmInst:         "type_asm_inst",
	TypeAsmEffect:       "type_asm_effect",
	TypeAsmEffect2:      "type_asm_effect2",
	TypeReg:             "type_reg",
	TypeConInt:          "type_con_int",
	TypeConFloat:        "type_con_float",
	TypeConStruct:       "type_con_struct",
	TypeRegister:        "type_register",
	TypeLocByte:         "type_loc_byte",
	TypeLocWord:         "type_loc_word",
	TypeLocLong:         "type_loc_long",
	TypeLocStruct:       "type_loc_struct",
	TypeLocBytePtr:      "type_loc_byte_ptr",
	TypeLocWordPtr:      "type_loc_word_ptr",
	TypeLocLongPtr:      "type_loc_long_ptr",
	TypeLocStructPtr:    "type_loc_struct_ptr",
	TypeLocBytePtrVal:   "type_loc_byte_ptr_val",
	TypeLocWordPtrVal:   "type_loc_word_ptr_val",
	TypeLocLongPtrVal:   "type_loc_long_ptr_val",
	TypeLocStructPtrVal: "type_loc_struct_ptr_val",
	TypeVarByte:         "type_var_byte",
	TypeVarWord:         "type_var_word",
	TypeVarLong:         "type_var_long",
	TypeVarStruct:       "type_var_struct",
	TypeVarBytePtr:      "type_var_byte_ptr",
	TypeVarWordPtr:      "type_var_word_ptr",
	TypeVarLongPtr:      "type_var_long_ptr",
	TypeVarStructPtr:    "type_var_struct_ptr",
	TypeVarBytePtrVal:   "type_var_byte_ptr_val",
	TypeVarWordPtrVal:   "type_var_word_ptr_val",
	TypeVarLongPtrVal:   "type_var_long_ptr_val",
	TypeVarStructPtrVal: "type_var_struct_ptr_val",
	TypeDatByte:         "type_dat_byte",
	TypeDatWord:         "type_dat_word",
	TypeDatLong:         "type_dat_long",
	TypeDatStruct:       "type_dat_struct",
	TypeDatLongRes:      "type_dat_long_res",
	TypeHubByte:         "type_hub_byte",
	TypeHubWord:         "type_hub_word",
	TypeHubLong:         "type_hub_long",
	TypeObj:             "type_obj",
	TypeObjConInt:       "type_obj_con_int",
	TypeObjConFloat:     "type_obj_con_float",
	TypeObjConStruct:    "type_obj_con_struct",
	TypeObjPub:          "type_obj_pub",
	TypeMethod:          "type_method",
	TypeEnd:             "type_end",
	TypeEndFile:         "type_end_file",
}

// String is PNut's name of the type, such as "type_con_int".
func (t ElementType) String() string {
	if int(t) < len(elementTypeNames) {
		return elementTypeNames[t]
	}
	return "ElementType(" + strconv.Itoa(int(t)) + ")"
}
