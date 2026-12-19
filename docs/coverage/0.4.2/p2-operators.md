# Coverage of the P2 language: Operators, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

84 of 84 names covered (100.0%), 268 of 268 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `!` |  | 30 | [COV/coverage\_001][1] |  |
| `!` | after, in an expression | 1 | [COV/coverage\_004][2] |  |
| `!` | after, statement | 2 | [COV/coverage\_001][1] |  |
| `!` | assigned, in an expression | 3 | [COV/coverage\_001][1] |  |
| `!` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `!` | folded | 11 | [DAT-PASM/flash\_loader][4] |  |
| `!` | run time | 18 | [COV/coverage\_001][1] |  |
| `!!` |  | 12 | [COV/coverage\_001][1] |  |
| `!!` | after, in an expression | 1 | [COV/coverage\_004][2] |  |
| `!!` | after, statement | 2 | [COV/coverage\_001][1] |  |
| `#>` |  | 60 | [COV/coverage\_004][2] |  |
| `#>` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `#>` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `#>` | folded float | 1 | [COV/coverage\_004][2] |  |
| `#>` | folded integer | 1 | [COV/coverage\_004][2] |  |
| `#>` | run time | 57 | [DBG-CROP/jm\_debug\_panel\_digits\_020][6] |  |
| `&` |  | 78 | [COV/coverage\_001][1] |  |
| `&` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `&` | assigned, statement | 25 | [LANG-FEAT/field\_operator\_modify][7] |  |
| `&` | folded | 13 | [COV/coverage\_004][2] |  |
| `&` | run time | 67 | [COV/coverage\_001][1] |  |
| `&&` |  | 41 | [COV/coverage\_004][2] |  |
| `*` |  | 98 | [COV/coverage\_001][1] |  |
| `*` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `*` | assigned, statement | 13 | [LANG/operators\_assigned\_statement][3] |  |
| `*` | folded float | 1 | [COV/coverage\_004][2] |  |
| `*` | folded integer | 61 | [CON/Snippet\_002][8] |  |
| `*` | run time | 84 | [COV/coverage\_001][1] |  |
| `*.` |  | 17 | [COV/coverage\_004][2] |  |
| `*.` | folded | 2 | [CON/gen\_cor\_con\_float\_corners][9] |  |
| `*.` | run time | 16 | [LANG/declarations\_constants][10] |  |
| `+` |  | 144 | [CON/gen\_con\_doc\_comment\_midline][11] |  |
| `+` | assigned, in an expression | 5 | [DBG/debug\_test\_017b][12] |  |
| `+` | assigned, statement | 84 | [COV/coverage\_001][1] |  |
| `+` | folded float | 1 | [COV/coverage\_004][2] |  |
| `+` | folded integer | 75 | [CON/gen\_acc\_beyond\_pnut\_expression\_depth][13] |  |
| `+` | run time | 99 | [COV/coverage\_001][1] |  |
| `++` |  | 94 | [COV/coverage\_001][1] |  |
| `++` | after, in an expression | 61 | [COV/coverage\_001][1] |  |
| `++` | after, statement | 64 | [COV/coverage\_001][1] |  |
| `++` | before, in an expression | 39 | [COV/coverage\_004][2] |  |
| `++` | before, statement | 27 | [COV/coverage\_001][1] |  |
| `+.` |  | 4 | [CON/gen\_cor\_con\_float\_corners][9] |  |
| `+.` | folded | 2 | [CON/gen\_cor\_con\_float\_corners][9] |  |
| `+.` | run time | 3 | [COV/coverage\_001][1] |  |
| `+/` |  | 35 | [COV/coverage\_004][2] |  |
| `+/` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `+/` | assigned, statement | 26 | [LANG/operators\_assigned\_statement][3] |  |
| `+/` | folded | 1 | [COV/coverage\_004][2] |  |
| `+/` | run time | 8 | [LANG/operators\_arithmetic][14] |  |
| `+//` |  | 43 | [COV/coverage\_004][2] |  |
| `+//` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `+//` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `+//` | folded | 1 | [COV/coverage\_004][2] |  |
| `+//` | run time | 40 | [LANG/operators\_arithmetic][14] |  |
| `+<` |  | 10 | [COV/coverage\_004][2] |  |
| `+<` | folded | 1 | [COV/coverage\_004][2] |  |
| `+<` | run time | 9 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][15] |  |
| `+<=` |  | 2 | [COV/coverage\_004][2] |  |
| `+<=` | folded | 1 | [COV/coverage\_004][2] |  |
| `+<=` | run time | 1 | [SPIN/spin\_op\_unsigned][16] |  |
| `+>` |  | 10 | [COV/coverage\_004][2] |  |
| `+>` | folded | 1 | [COV/coverage\_004][2] |  |
| `+>` | run time | 9 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][15] |  |
| `+>=` |  | 10 | [COV/coverage\_004][2] |  |
| `+>=` | folded | 1 | [COV/coverage\_004][2] |  |
| `+>=` | run time | 9 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][15] |  |
| `-` |  | 134 | [CON/gen\_con\_doc\_comment\_midline][11] |  |
| `-` | assigned, in an expression | 2 | [LANG-VER/Spin2\_v45\_step][17] |  |
| `-` | assigned, statement | 28 | [DBG-CROP/jm\_debug\_panel\_digits\_020][6] |  |
| `-` | folded float | 1 | [COV/coverage\_004][2] |  |
| `-` | folded integer | 72 | [CON/gen\_con\_doc\_comment\_midline][11] |  |
| `-` | run time | 78 | [COV/coverage\_001][1] |  |
| `--` |  | 54 | [COV/coverage\_001][1] |  |
| `--` | after, in an expression | 35 | [COV/coverage\_004][2] |  |
| `--` | after, statement | 31 | [COV/coverage\_001][1] |  |
| `--` | before, in an expression | 5 | [LANG-VER/Spin2\_v51\_bug\_ptrs][18] |  |
| `--` | before, statement | 27 | [COV/coverage\_001][1] |  |
| `-.` |  | 2 | [COV/coverage\_004][2] |  |
| `-.` | folded | 1 | [COV/coverage\_004][2] |  |
| `-.` | run time | 1 | [LANG/operators\_float][19] | new |
| `-.x` | folded | 1 | [COV/coverage\_004][2] |  |
| `-.x` | run time | 1 | [LANG/operators\_float][19] | new |
| `-x` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `-x` | assigned, statement | 3 | [COV/coverage\_001][1] |  |
| `-x` | folded float | 1 | [COV/coverage\_004][2] |  |
| `-x` | folded integer | 1 | [COV/coverage\_004][2] |  |
| `-x` | run time | 40 | [COV/coverage\_004][2] |  |
| `/` |  | 81 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][20] |  |
| `/` | assigned, in an expression | 3 | [LANG/operators\_assigned\_expression][5] |  |
| `/` | assigned, statement | 15 | [DBG-CROP/jm\_debug\_panel\_digits\_020][6] |  |
| `/` | folded float | 1 | [CON/contest2][21] |  |
| `/` | folded integer | 50 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][20] |  |
| `/` | run time | 61 | [LANG/operators\_arithmetic][14] |  |
| `/.` |  | 15 | [COV/coverage\_004][2] |  |
| `/.` | folded | 2 | [CON/gen\_cor\_con\_float\_corners][9] |  |
| `/.` | run time | 14 | [LANG/operators\_float][19] |  |
| `//` |  | 35 | [COV/coverage\_004][2] |  |
| `//` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `//` | assigned, statement | 15 | [LANG/operators\_assigned\_statement][3] |  |
| `//` | folded | 1 | [COV/coverage\_004][2] |  |
| `//` | run time | 30 | [DBG-CROP/jm\_debug\_panel\_digits\_020][6] |  |
| `:=` |  | 231 | [CON/gen\_cor\_con\_enum\_forward\_start][22] |  |
| `:=` | in an expression | 68 | [COV/coverage\_001][1] |  |
| `:=` | several variables | 68 | [COV/coverage\_001][1] |  |
| `:=` | statement | 229 | [CON/gen\_cor\_con\_enum\_forward\_start][22] |  |
| `:=` | structure of more than 15 longs | 2 | [LANG-VER/Spin2\_v45\_step][17] |  |
| `:=:` |  | 3 | [LANG-FEAT/struct\_operations][23] |  |
| `<` |  | 71 | [COV/coverage\_001][1] |  |
| `<` | folded float | 1 | [COV/coverage\_004][2] |  |
| `<` | folded integer | 10 | [COV/coverage\_004][2] |  |
| `<` | run time | 69 | [COV/coverage\_001][1] |  |
| `<#` |  | 59 | [COV/coverage\_004][2] |  |
| `<#` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `<#` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `<#` | folded float | 1 | [COV/coverage\_004][2] |  |
| `<#` | folded integer | 1 | [COV/coverage\_004][2] |  |
| `<#` | run time | 56 | [DBG-CROP/jm\_debug\_panel\_digits\_020][6] |  |
| `<.` |  | 3 | [COV/coverage\_004][2] |  |
| `<.` | folded | 2 | [COV/coverage\_004][2] |  |
| `<.` | run time | 1 | [LANG/operators\_float][19] | new |
| `<<` |  | 69 | [CON/const\_clock][24] |  |
| `<<` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `<<` | assigned, statement | 27 | [LANG/operators\_assigned\_statement][3] |  |
| `<<` | folded | 32 | [CON/Snippet\_002][8] |  |
| `<<` | run time | 56 | [DBG/debug\_test\_017b][12] |  |
| `<=` |  | 45 | [COV/coverage\_004][2] |  |
| `<=` | folded float | 1 | [COV/coverage\_004][2] |  |
| `<=` | folded integer | 1 | [COV/coverage\_004][2] |  |
| `<=` | run time | 44 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][15] |  |
| `<=.` |  | 3 | [COV/coverage\_004][2] |  |
| `<=.` | folded | 2 | [COV/coverage\_004][2] |  |
| `<=.` | run time | 1 | [LANG/operators\_float][19] | new |
| `<=>` |  | 2 | [COV/coverage\_004][2] |  |
| `<=>` | folded float | 1 | [COV/coverage\_004][2] |  |
| `<=>` | folded integer | 1 | [COV/coverage\_004][2] |  |
| `<=>` | run time | 1 | [SPIN/spin\_op\_unsigned][16] |  |
| `<>` |  | 53 | [COV/coverage\_004][2] |  |
| `<>` | folded float | 1 | [COV/coverage\_004][2] |  |
| `<>` | folded integer | 9 | [COV/coverage\_004][2] |  |
| `<>` | run time | 49 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `<>` | two structures | 3 | [LANG-FEAT/struct\_operations][23] |  |
| `<>.` |  | 3 | [COV/coverage\_004][2] |  |
| `<>.` | folded | 2 | [COV/coverage\_004][2] |  |
| `<>.` | run time | 1 | [LANG/operators\_float][19] | new |
| `==` |  | 84 | [COV/coverage\_001][1] |  |
| `==` | folded float | 1 | [COV/coverage\_004][2] |  |
| `==` | folded integer | 29 | [CON/Snippet\_002][8] |  |
| `==` | run time | 80 | [COV/coverage\_001][1] |  |
| `==` | two structures | 3 | [LANG-FEAT/struct\_operations][23] |  |
| `==.` |  | 3 | [COV/coverage\_004][2] |  |
| `==.` | folded | 2 | [COV/coverage\_004][2] |  |
| `==.` | run time | 1 | [LANG/operators\_float][19] | new |
| `>` |  | 68 | [COV/coverage\_004][2] |  |
| `>` | folded float | 1 | [COV/coverage\_004][2] |  |
| `>` | folded integer | 8 | [COV/coverage\_004][2] |  |
| `>` | run time | 67 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `>.` |  | 3 | [COV/coverage\_004][2] |  |
| `>.` | folded | 2 | [COV/coverage\_004][2] |  |
| `>.` | run time | 1 | [LANG/operators\_float][19] | new |
| `>=` |  | 63 | [COV/coverage\_001][1] |  |
| `>=` | folded float | 1 | [COV/coverage\_004][2] |  |
| `>=` | folded integer | 1 | [COV/coverage\_004][2] |  |
| `>=` | run time | 62 | [COV/coverage\_001][1] |  |
| `>=.` |  | 3 | [COV/coverage\_004][2] |  |
| `>=.` | folded | 2 | [COV/coverage\_004][2] |  |
| `>=.` | run time | 1 | [LANG/operators\_float][19] | new |
| `>>` |  | 73 | [DAT-PASM/spin2\_interpreter][26] |  |
| `>>` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `>>` | assigned, statement | 5 | [LANG/operators\_assigned\_statement][3] |  |
| `>>` | folded | 15 | [DAT-PASM/spin2\_interpreter][26] |  |
| `>>` | run time | 69 | [DBG/debug\_test\_017b][12] |  |
| `?` |  | 65 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `?` | folded | 10 | [CON/Snippet\_002][8] |  |
| `?` | run time | 65 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `??` |  | 3 | [COV/coverage\_001][1] |  |
| `??` | before, in an expression | 1 | [COV/coverage\_004][2] |  |
| `??` | before, statement | 2 | [COV/coverage\_001][1] |  |
| `@` |  | 139 | [COV/coverage\_001][1] |  |
| `@` | method | 20 | [COV/coverage\_001][1] |  |
| `@` | method of an object | 6 | [COV/coverage\_001][1] |  |
| `@` | method of an object of an array | 2 | [COV/coverage\_001][1] |  |
| `@` | string | 22 | [COV/coverage\_001][1] |  |
| `@` | string with \\ escapes | 3 | [LANG-VER/Spin2\_v50\_step][27] |  |
| `@` | variable | 114 | [COV/coverage\_001][1] |  |
| `@@` |  | 13 | [LARGE/HUB75/demo\_hub75\_7seg][28] |  |
| `ABS` |  | 42 | [COV/coverage\_001][1] |  |
| `ABS` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `ABS` | assigned, statement | 3 | [COV/coverage\_001][1] |  |
| `ABS` | folded float | 1 | [COV/coverage\_004][2] |  |
| `ABS` | folded integer | 1 | [COV/coverage\_004][2] |  |
| `ABS` | run time | 37 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `ADDBITS` |  | 5 | [DAT-PASM/Spin2\_debugger][29] |  |
| `ADDBITS` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `ADDBITS` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `ADDBITS` | folded | 3 | [DAT-PASM/Spin2\_debugger][29] |  |
| `ADDBITS` | run time | 1 | [LANG/operators\_bits][30] | new |
| `ADDPINS` |  | 27 | [COV/coverage\_001][1] |  |
| `ADDPINS` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `ADDPINS` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `ADDPINS` | folded | 17 | [CON/contest2][21] |  |
| `ADDPINS` | run time | 12 | [COV/coverage\_004][2] |  |
| `AND` |  | 45 | [LANG/operators\_logical][31] |  |
| `AND` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `AND` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `AND` | folded | 1 | [COV/coverage\_004][2] |  |
| `AND` | run time | 60 | [LANG/operators\_logical][31] |  |
| `BMASK` |  | 4 | [COV/coverage\_004][2] |  |
| `BMASK` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `BMASK` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `BMASK` | folded | 1 | [COV/coverage\_004][2] |  |
| `BMASK` | run time | 1 | [LANG/operators\_bits][30] | new |
| `DECOD` |  | 7 | [COV/coverage\_001][1] |  |
| `DECOD` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `DECOD` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `DECOD` | folded | 2 | [COV/coverage\_004][2] |  |
| `DECOD` | run time | 3 | [COV/coverage\_001][1] |  |
| `ENCOD` |  | 7 | [COV/coverage\_004][2] |  |
| `ENCOD` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `ENCOD` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `ENCOD` | folded | 3 | [COV/coverage\_004][2] |  |
| `ENCOD` | run time | 1 | [LANG/operators\_bits][30] | new |
| `EXP` |  | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `EXP` | folded | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `EXP` | run time | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `EXP10` |  | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `EXP10` | folded | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `EXP10` | run time | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `EXP2` |  | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `EXP2` | folded | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `EXP2` | run time | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `FABS` |  | 2 | [COV/coverage\_004][2] |  |
| `FABS` | folded | 1 | [COV/coverage\_004][2] |  |
| `FABS` | run time | 1 | [LANG/operators\_float][19] | new |
| `FRAC` |  | 7 | [COV/coverage\_004][2] |  |
| `FRAC` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `FRAC` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `FRAC` | folded | 4 | [COV/coverage\_004][2] |  |
| `FRAC` | run time | 4 | [LANG/operators\_arithmetic][14] |  |
| `FSQRT` |  | 2 | [COV/coverage\_004][2] |  |
| `FSQRT` | folded | 1 | [COV/coverage\_004][2] |  |
| `FSQRT` | run time | 1 | [LANG/operators\_float][19] | new |
| `LOG` |  | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `LOG` | folded | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `LOG` | run time | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `LOG10` |  | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `LOG10` | folded | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `LOG10` | run time | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `LOG2` |  | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `LOG2` | folded | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `LOG2` | run time | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `NOT` |  | 32 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `NOT` | assigned, in an expression | 2 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `NOT` | assigned, statement | 6 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `NOT` | folded | 1 | [COV/coverage\_004][2] |  |
| `NOT` | run time | 33 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `ONES` |  | 4 | [COV/coverage\_004][2] |  |
| `ONES` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `ONES` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `ONES` | folded | 1 | [COV/coverage\_004][2] |  |
| `ONES` | run time | 1 | [LANG/operators\_bits][30] | new |
| `OR` |  | 54 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `OR` | assigned, in an expression | 3 | [LANG/operators\_assigned\_expression][5] |  |
| `OR` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `OR` | folded | 1 | [COV/coverage\_004][2] |  |
| `OR` | run time | 59 | [DBG-CROP/jm\_debug\_panel\_digits\_020][6] |  |
| `POW` |  | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `POW` | folded | 3 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `POW` | run time | 4 | [LANG-VER/Spin2\_v51\_step][32] |  |
| `QEXP` |  | 7 | [COV/coverage\_004][2] |  |
| `QEXP` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `QEXP` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `QEXP` | folded | 2 | [COV/coverage\_004][2] |  |
| `QEXP` | run time | 3 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `QLOG` |  | 7 | [COV/coverage\_004][2] |  |
| `QLOG` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `QLOG` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `QLOG` | folded | 2 | [COV/coverage\_004][2] |  |
| `QLOG` | run time | 3 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `REV` |  | 11 | [DAT-PASM/Spin2\_debugger][29] |  |
| `REV` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `REV` | assigned, statement | 5 | [LANG/operators\_assigned\_statement][3] |  |
| `REV` | folded | 4 | [DAT-PASM/Spin2\_debugger][29] |  |
| `REV` | run time | 1 | [LANG/operators\_bits][30] | new |
| `ROL` |  | 14 | [COV/coverage\_004][2] |  |
| `ROL` | assigned, in an expression | 3 | [LANG/operators\_assigned\_expression][5] |  |
| `ROL` | assigned, statement | 9 | [LANG/operators\_assigned\_statement][3] |  |
| `ROL` | folded | 1 | [COV/coverage\_004][2] |  |
| `ROL` | run time | 1 | [LANG/operators\_bits][30] | new |
| `ROR` |  | 4 | [COV/coverage\_004][2] |  |
| `ROR` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `ROR` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `ROR` | folded | 1 | [COV/coverage\_004][2] |  |
| `ROR` | run time | 1 | [LANG/operators\_bits][30] | new |
| `SAR` |  | 4 | [COV/coverage\_004][2] |  |
| `SAR` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `SAR` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `SAR` | folded | 1 | [COV/coverage\_004][2] |  |
| `SAR` | run time | 1 | [LANG/operators\_bits][30] | new |
| `SCA` |  | 4 | [COV/coverage\_004][2] |  |
| `SCA` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `SCA` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `SCA` | folded | 1 | [COV/coverage\_004][2] |  |
| `SCA` | run time | 1 | [LANG/operators\_arithmetic][14] | new |
| `SCAS` |  | 4 | [COV/coverage\_004][2] |  |
| `SCAS` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `SCAS` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `SCAS` | folded | 1 | [COV/coverage\_004][2] |  |
| `SCAS` | run time | 1 | [LANG/operators\_arithmetic][14] | new |
| `SIGNX` |  | 10 | [COV/coverage\_004][2] |  |
| `SIGNX` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `SIGNX` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `SIGNX` | folded | 1 | [COV/coverage\_004][2] |  |
| `SIGNX` | run time | 7 | [LANG/operators\_bits][30] |  |
| `SQRT` |  | 9 | [COV/coverage\_004][2] |  |
| `SQRT` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `SQRT` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `SQRT` | folded | 1 | [COV/coverage\_004][2] |  |
| `SQRT` | run time | 6 | [LANG/operators\_bits][30] |  |
| `XOR` |  | 1 | [LANG/operators\_logical][31] | new |
| `XOR` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `XOR` | assigned, statement | 1 | [LANG/operators\_assigned\_statement][3] | new |
| `XOR` | folded | 1 | [COV/coverage\_004][2] |  |
| `XOR` | run time | 2 | [LANG/operators\_logical][31] |  |
| `ZEROX` |  | 11 | [COV/coverage\_004][2] |  |
| `ZEROX` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `ZEROX` | assigned, statement | 8 | [LANG/operators\_assigned\_statement][3] |  |
| `ZEROX` | folded | 1 | [COV/coverage\_004][2] |  |
| `ZEROX` | run time | 1 | [LANG/operators\_bits][30] | new |
| `\` |  | 12 | [COV/coverage\_001][1] |  |
| `\` | swap | 4 | [COV/coverage\_004][2] |  |
| `^` |  | 16 | [COV/coverage\_004][2] |  |
| `^` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `^` | assigned, statement | 5 | [LANG-FEAT/field\_operator\_modify][7] |  |
| `^` | folded | 9 | [COV/coverage\_004][2] |  |
| `^` | run time | 3 | [LANG/operators\_bits][30] |  |
| `^@` |  | 8 | [COV/coverage\_001][1] |  |
| `^^` |  | 5 | [COV/coverage\_004][2] |  |
| `\|` |  | 65 | [DAT-PASM/spin2\_interpreter][26] |  |
| `\|` | assigned, in an expression | 1 | [LANG/operators\_assigned\_expression][5] | new |
| `\|` | assigned, statement | 35 | [LANG-FEAT/field\_operator\_modify][7] |  |
| `\|` | folded | 52 | [CON/Snippet\_002][8] |  |
| `\|` | run time | 55 | [LANG-VER/Spin2\_v51\_misc][25] |  |
| `\|\|` |  | 34 | [COV/coverage\_004][2] |  |
| `~` |  | 9 | [DBG/debug\_test\_015][33] |  |
| `~` | in an expression | 4 | [LARGE/Flash-FS/flash\_fs][34] |  |
| `~` | statement | 7 | [DBG/debug\_test\_015][33] |  |
| `~` | structure | 2 | [LANG-FEAT/struct\_operations][23] |  |
| `~~` |  | 10 | [COV/coverage\_004][2] |  |
| `~~` | in an expression | 3 | [COV/coverage\_004][2] |  |
| `~~` | statement | 8 | [LANG-FEAT/field\_operator\_modify][7] |  |
| `~~` | structure | 2 | [LANG-FEAT/struct\_operations][23] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_004.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/operators_assigned_statement.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/flash_loader.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/operators_assigned_expression.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-CROP-tests/jm_debug_panel_digits_020.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/field_operator_modify.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/Snippet_002.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_cor_con_float_corners.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/declarations_constants.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_con_doc_comment_midline.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_test_017b.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_acc_beyond_pnut_expression_depth.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/operators_arithmetic.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/BLDC-Motor-drv/demo_dual_motor_rc_hdmi.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/spin_op_unsigned.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_step.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_bug_ptrs.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/operators_float.spin2
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/HDMI_Spiral_Demo_800_x_480.spin2
[21]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/contest2.spin2
[22]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_cor_con_enum_forward_start.spin2
[23]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_operations.spin2
[24]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_clock.spin2
[25]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_misc.spin2
[26]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/spin2_interpreter.spin2
[27]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v50_step.spin2
[28]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/HUB75/demo_hub75_7seg.spin2
[29]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/Spin2_debugger.spin2
[30]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/operators_bits.spin2
[31]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/operators_logical.spin2
[32]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_step.spin2
[33]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_test_015.spin2
[34]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/Flash-FS/flash_fs.spin2
