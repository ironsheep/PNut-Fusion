# Test coverage, 0.4.2

[All releases](../README.md) · **Summary** · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

## What changed since 0.4.1

Names and forms of the two languages covered now and not at 0.4.1: **987**.

|  | Figure | 0.4.1 | 0.4.2 | Change |
| --- | --- | ---: | ---: | ---: |
| Propeller 1 | Golden cases | 679 | 684 | **+5** |
| Propeller 1 | Language names | 271 of 271 | 271 of 271 |  |
| Propeller 1 | Language forms | 628 of 677 | 677 of 677 | **+49** |
| Propeller 1 | P1 compiler code | 97.9% | 97.9% |  |
| Propeller 1 | OpenSpin's code | 97.4% | 97.4% |  |
| Propeller 2 | Golden cases | 893 | 964 | **+71** |
| Propeller 2 | Language names | 858 of 1070 | 1070 of 1070 | **+212** |
| Propeller 2 | Language forms | 2007 of 2733 | 2733 of 2733 | **+726** |
| Propeller 2 | P2 compiler code | 93.9% | 94.0% | **+0.1** |
| Both chips | All code | 95.8% | 95.9% | **+0.1** |
| Both chips | Shared code | 97.1% | 97.1% |  |
| Both chips | Blocks with no test yet | 336 | 335 | **−1** |

## The P1 language

| Kind | Names covered | % | Forms covered | % | Change |
| --- | ---: | ---: | ---: | ---: | ---: |
| [Instructions](p1.md#instructions) | 83 of 83 | 100.0% | 153 of 153 | 100.0% | none |
| [Conditions](p1.md#conditions) | 32 of 32 | 100.0% | – | – | none |
| [Operators](p1.md#operators) | 40 of 40 | 100.0% | 163 of 163 | 100.0% | +22 |
| [Constants](p1.md#constants) | 16 of 16 | 100.0% | 13 of 13 | 100.0% | +2 |
| [Variables](p1.md#variables) | 4 of 4 | 100.0% | 64 of 64 | 100.0% | +3 |
| [Flag effects](p1.md#flag-effects) | 4 of 4 | 100.0% | 14 of 14 | 100.0% | +1 |
| [Assembly directives](p1.md#assembly-directives) | 4 of 4 | 100.0% | 6 of 6 | 100.0% | none |
| [Registers](p1.md#registers) | 16 of 16 | 100.0% | – | – | none |
| [Methods](p1.md#methods) | 31 of 31 | 100.0% | 33 of 33 | 100.0% | +3 |
| [Keywords](p1.md#keywords) | 31 of 31 | 100.0% | 44 of 44 | 100.0% | +5 |
| [Separators](p1.md#separators) | 10 of 10 | 100.0% | – | – | none |
| [Assembly operands](p1.md#assembly-operands) | – | – | 5 of 5 | 100.0% | none |
| [Numbers and strings](p1.md#numbers-and-strings) | – | – | 46 of 46 | 100.0% | +8 |
| [Declarations](p1.md#declarations) | – | – | 22 of 22 | 100.0% | +1 |
| [Error messages](p1.md#error-messages) | – | – | 114 of 114 | 100.0% | +4 |
| **Total** | **271 of 271** | **100.0%** | **677 of 677** | **100.0%** | **+49** |

## The P2 language

| Kind | Names covered | % | Forms covered | % | Change |
| --- | ---: | ---: | ---: | ---: | ---: |
| [Instructions](p2-instructions.md) | 359 of 359 | 100.0% | 1706 of 1706 | 100.0% | +559 |
| [Conditions](p2-conditions.md) | 66 of 66 | 100.0% | 1 of 1 | 100.0% | +31 |
| [Operators](p2-operators.md) | 84 of 84 | 100.0% | 268 of 268 | 100.0% | +76 |
| [Constants](p2-constants.md) | 258 of 258 | 100.0% | 28 of 28 | 100.0% | +84 |
| [Variables](p2-variables.md) | 5 of 5 | 100.0% | 121 of 121 | 100.0% | +30 |
| [Flag effects](p2-flag-effects.md) | 9 of 9 | 100.0% | – | – | +1 |
| [Assembly directives](p2-assembly-directives.md) | 8 of 8 | 100.0% | 23 of 23 | 100.0% | +1 |
| [Registers](p2-registers.md) | 25 of 25 | 100.0% | – | – | +10 |
| [Methods](p2-methods.md) | 92 of 92 | 100.0% | 48 of 48 | 100.0% | +21 |
| [Keywords](p2-keywords.md) | 39 of 39 | 100.0% | 123 of 123 | 100.0% | +13 |
| [DEBUG commands](p2-debug-commands.md) | 114 of 114 | 100.0% | – | – | +77 |
| [Separators](p2-separators.md) | 11 of 11 | 100.0% | 4 of 4 | 100.0% | none |
| [Assembly operands](p2-assembly-operands.md) | – | – | 56 of 56 | 100.0% | +9 |
| [Numbers and strings](p2-numbers-and-strings.md) | – | – | 49 of 49 | 100.0% | +7 |
| [Declarations](p2-declarations.md) | – | – | 60 of 60 | 100.0% | +5 |
| [Language versions](p2-language-versions.md) | – | – | 18 of 18 | 100.0% | +8 |
| [Error messages](p2-error-messages.md) | – | – | 228 of 228 | 100.0% | +6 |
| **Total** | **1070 of 1070** | **100.0%** | **2733 of 2733** | **100.0%** | **+938** |

## The compiler's own code

Go measures statements, not lines. [The code no test runs](gaps.md) is listed with the reason for each piece.

| Part | Statements covered | % | Functions reached | Functions fully covered |
| --- | ---: | ---: | ---: | ---: |
| P1 compiler | 6098 of 6230 | 97.9% | 728 of 728 | 644 of 728 |
| P2 compiler | 9715 of 10339 | 94.0% | 1009 of 1014 | 761 of 1014 |
| Shared code | 5492 of 5655 | 97.1% | 704 of 708 | 636 of 708 |
| Total | 21305 of 22224 | 95.9% | 2441 of 2450 | 2041 of 2450 |

## What no reference compiler can judge

These are in no figure.

| Name or form | Why |
| --- | --- |
| P1 Error messages: CALL symbol must not exceed 252 characters | OpenSpin's text. Parallax's limit of 30 characters for a name refuses the name first, so PNut-Fusion does not print it (entry 20 of testdata/p1/OPENSPIN-DEFECTS.md). |
| P1 Error messages: Expected a binary operator or ")" | OpenSpin has the text and no code that prints it. |
| P1 Error messages: Integer not allowed in floating-point expression | OpenSpin's text. Parallax's compiler reports every mix of an integer and a float as "Floating-point not allowed in integer expression", and PNut-Fusion does as it does (entry 23 of testdata/p1/OPENSPIN-DEFECTS.md). |
| P1 Error messages: Internal | OpenSpin's guard against a kind of block or variable it does not have. PNut-Fusion has no such place. |
| P1 Error messages: Internal DAT file not found | A guard: every file the FILE lines name is read, and a missing one refused, before the DAT blocks are assembled. |
| P1 Error messages: Symbol table is full | OpenSpin has the text and no code that prints it. |
| P2 Instructions: CALLD, #address with an effect | The chip has CALLD D,#address with WC, WZ or WCZ. PNut v55 and pnut-ts 1.55.13 refuse it with "This effect is not allowed for this instruction", and PNut-Fusion refuses it as they do, so no expected output exists. |
| P2 Error messages: DAT file not found \[…\] | A guard: the files of all FILE lines are looked for before the DAT blocks are assembled, and a missing one is refused there, with "(preload)" after this text. |
| P2 Error messages: ERROR: couldn't find existing structure RCD#… | A guard: a structure's number is one the compiler gave it, and always has its record. |
| P2 Error messages: ERROR\[INTERNAL\] file \[…\] missing from mid-pass list of data files | A guard: the file was entered in the list just before it is looked up there. |
| P2 Error messages: ERROR\[INTERNAL\]: failed to decode object symbol type (…) for \[…\] | A guard: the interface of a child object is the one the compiler wrote in the same run. |
| P2 Error messages: Expected ".." | A guard: a pin field is compiled as a range only after its ".." was seen. |
| P2 Error messages: Expected "=", or "(" | A guard: the first pass over the CON blocks refuses such a STRUCT line, with "Expected "(" or "="". |
| P2 Error messages: Expected BYTE/WORD/LONG | A guard: a variable is compiled with a size override only after the size was read. |
| P2 Error messages: Expected WITH | A guard: REPEAT count WITH variable is compiled as that only after its WITH was seen. |
| P2 Error messages: Expected integer constant | A guard: a bitfield is compiled as a constant one only after its bounds were read as constants. |
| P2 Error messages: Internal error! - ci\_next\_quit() | A guard: the blocks a NEXT or QUIT leaves are of the kinds the compiler opened. |
| P2 Error messages: Internal error! - optimizeBlock() replay differs from a real compile | The compiler's check of itself: it is printed only for a defect of the compiler. |
| P2 Error messages: Invalid object image found for file: … | A guard: the image of a child object is the one the compiler wrote in the same run. |
| P2 Error messages: LOOP EXCEEDED EMPTY BUFFER | A guard: the table of objects and methods the compiler writes always has an end. |
| P2 Error messages: NO Elements | A guard: the elements of a source always have the end of the file, so there is one at least. |
| P2 Error messages: ORG/ORGH inline block is empty | A guard: the END of an inline block is assembled as a RET, so no block is empty. |
| P2 Error messages: Off end of Element List | A guard: the elements of a source always end with the end of the file. |
| P2 Error messages: \[CODE\] unknown built-in method bytecode | A guard: every built-in method is in the table it is looked up in. |
| P2 Error messages: this operation NOT YET IMPLEMENTED | A guard: every operator of the language has its computation. |
