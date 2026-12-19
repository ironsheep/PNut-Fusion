# Coverage of the P2 language: Numbers and strings, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

49 of 49 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `binary` | plain | 44 | [CON/const\_clock][1] |  |
| `binary` | with \_ | 56 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][2] |  |
| `block-address` | 1 byte | 62 | [COL/RepeatTest][3] |  |
| `block-address` | 2 bytes | 82 | [COV/coverage\_001][4] |  |
| `block-address` | 4 bytes | 4 | [LARGE/TOF/demo\_180degrFOV][5] |  |
| `branch-distance` | 1 byte | 149 | [CON/contest3][6] |  |
| `branch-distance` | 2 bytes | 67 | [COV/coverage\_001][4] |  |
| `branch-distance` | 3 bytes | 1 | [LANG/branch\_distance\_in\_method][7] | new |
| `characters` | 1 | 1 | [LANG/literals\_characters][8] | new |
| `characters` | 2 | 2 | [LANG-VER/Spin2\_v45\_step][9] |  |
| `characters` | 3 | 1 | [LANG/literals\_characters][8] | new |
| `characters` | 4 | 2 | [EXT/flash\_loader][10] |  |
| `constant-bytecode` | byte | 153 | [CON/symbol\_length\_test][11] |  |
| `constant-bytecode` | byte, inverted | 44 | [COV/coverage\_004][12] |  |
| `constant-bytecode` | in the bytecode | 242 | [COL/RepeatTest][3] |  |
| `constant-bytecode` | long | 79 | [CON/gen\_cor\_con\_float\_corners][13] |  |
| `constant-bytecode` | low bits | 62 | [COV/coverage\_004][12] |  |
| `constant-bytecode` | low bits, inverted | 46 | [COV/coverage\_004][12] |  |
| `constant-bytecode` | one bit | 57 | [COV/coverage\_001][4] |  |
| `constant-bytecode` | one bit, inverted | 12 | [COV/coverage\_004][12] |  |
| `constant-bytecode` | word | 102 | [CON/symbol\_length\_test][11] |  |
| `constant-bytecode` | word, inverted | 5 | [COV/coverage\_004][12] |  |
| `constant-limit` | -1 | 81 | [COV/coverage\_004][12] |  |
| `constant-limit` | -2 | 18 | [COV/coverage\_004][12] |  |
| `constant-limit` | -256 | 1 | [LANG/literals\_constants\_in\_methods][14] | new |
| `constant-limit` | -258 | 1 | [LANG/literals\_constants\_in\_methods][14] | new |
| `constant-limit` | -65535 | 2 | [COV/coverage\_004][12] |  |
| `constant-limit` | 14 | 35 | [LANG/literals\_constants\_in\_methods][14] |  |
| `constant-limit` | 15 | 53 | [LANG-FEAT/field\_operator\_basic][15] |  |
| `constant-limit` | 255 | 67 | [DBG-CROP/jm\_debug\_panel\_digits\_020][16] |  |
| `constant-limit` | 257 | 6 | [LANG/literals\_constants\_in\_methods][14] |  |
| `constant-limit` | 65534 | 3 | [LANG/literals\_constants\_in\_methods][14] |  |
| `decimal` | plain | 394 | [COL/RepeatTest][3] |  |
| `decimal` | with \_ | 53 | [DAT-PASM/Spin2\_debugger][17] |  |
| `float` | exponent | 2 | [CON/gen\_cor\_con\_float\_corners][13] |  |
| `float` | exponent with + | 3 | [DAT-PASM/Spin2\_debugger][17] |  |
| `float` | exponent with - | 3 | [DAT-PASM/Spin2\_debugger][17] |  |
| `float` | point | 28 | [CON/gen\_cor\_con\_float\_corners][13] |  |
| `float` | with \_ | 1 | [LANG/literals\_numbers][18] | new |
| `hexadecimal` | plain | 199 | [CON/const\_modcz][19] |  |
| `hexadecimal` | with \_ | 52 | [CON/symbol\_length\_test][11] |  |
| `negative` | float, in a constant expression | 7 | [CON/contest2][20] |  |
| `negative` | float, in an expression that runs | 1 | [COV/coverage\_004][12] |  |
| `negative` | integer, in a constant expression | 81 | [CON/contest2][20] |  |
| `negative` | integer, in an expression that runs | 48 | [COV/coverage\_004][12] |  |
| `quaternary` | plain | 26 | [DAT-PASM/Spin2\_debugger][17] |  |
| `quaternary` | with \_ | 1 | [LANG/literals\_numbers][18] | new |
| `string` | one character | 56 | [COV/coverage\_001][4] |  |
| `string` | several characters | 158 | [COL/RepeatTest][3] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_clock.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/HDMI_Spiral_Demo_800_x_480.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COL-tests/RepeatTest.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/TOF/demo_180degrFOV.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/contest3.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/branch_distance_in_method.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/literals_characters.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_step.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXT-tests/flash_loader.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/symbol_length_test.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_004.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_cor_con_float_corners.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/literals_constants_in_methods.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/field_operator_basic.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-CROP-tests/jm_debug_panel_digits_020.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/Spin2_debugger.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/literals_numbers.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_modcz.spin2
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/contest2.spin2
