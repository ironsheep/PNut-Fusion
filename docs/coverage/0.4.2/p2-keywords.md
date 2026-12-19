# Coverage of the P2 language: Keywords, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

39 of 39 names covered (100.0%), 123 of 123 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `ABORT` |  | 33 | [COV/coverage\_004][1] |  |
| `ABORT` | no value | 30 | [COV/coverage\_004][1] |  |
| `ABORT` | with a value | 3 | [LANG/methods\_trapped\_calls][2] |  |
| `BYTE` |  | 120 | [CON/gen\_con\_doc\_comment\_midline][3] |  |
| `BYTE` | DAT, no value | 6 | [LANG/data\_in\_dat][4] |  |
| `BYTE` | DAT, repeat count | 41 | [DAT-PASM/gen\_acc\_dat\_hub\_512k][5] |  |
| `BYTE` | DAT, size of one value | 1 | [LANG/data\_in\_dat][4] | new |
| `BYTE` | DAT, string | 26 | [DAT-PASM/Spin2\_debugger][6] |  |
| `BYTE` | DAT, value | 72 | [CON/gen\_con\_doc\_comment\_midline][3] |  |
| `BYTE` | in an expression, size of one value | 2 | [COV/coverage\_004][1] |  |
| `BYTE` | in an expression, value | 3 | [COV/coverage\_004][1] |  |
| `BYTEFIT` |  | 3 | [COV/coverage\_003\_v44][7] |  |
| `BYTEFIT` | DAT, highest value | 3 | [COV/coverage\_003\_v44][7] |  |
| `BYTEFIT` | DAT, lowest value | 3 | [COV/coverage\_003\_v44][7] |  |
| `BYTEFIT` | DAT, no value | 1 | [LANG/data\_in\_dat][4] | new |
| `BYTEFIT` | DAT, repeat count | 1 | [LANG/data\_in\_dat][4] | new |
| `BYTEFIT` | DAT, string | 1 | [LANG/data\_in\_dat][4] | new |
| `BYTEFIT` | DAT, value | 3 | [COV/coverage\_003\_v44][7] |  |
| `CASE` |  | 76 | [COV/coverage\_001][8] |  |
| `CASE` | range | 14 | [COV/coverage\_001][8] |  |
| `CASE` | several in one case | 4 | [LARGE/Flash-FS/flash\_fs][9] |  |
| `CASE` | value | 76 | [COV/coverage\_001][8] |  |
| `CASE` | with OTHER | 72 | [COV/coverage\_001][8] |  |
| `CASE_FAST` |  | 15 | [COV/coverage\_001][8] |  |
| `CASE_FAST` | range | 2 | [COV/coverage\_001][8] |  |
| `CASE_FAST` | range, high value first | 2 | [COV/coverage\_001][8] |  |
| `CASE_FAST` | several in one case | 1 | [LANG/keywords\_case\_fast][10] | new |
| `CASE_FAST` | value | 15 | [COV/coverage\_001][8] |  |
| `CASE_FAST` | with OTHER | 11 | [COV/coverage\_001][8] |  |
| `CON` |  | 314 | [CON/Snippet\_001][11] |  |
| `DAT` |  | 235 | [CON/Snippet\_001][11] |  |
| `DEBUG` |  | 69 | [COL/RepeatTest][12] |  |
| `DEBUG` | C\_Z | 1 | [LANG-VER/Spin2\_v46\_step][13] |  |
| `DEBUG` | DLY, PC\_KEY or PC\_MOUSE | 5 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | IF or IFNOT after another item | 1 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | IF or IFNOT first | 1 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | UDEC and its like | 24 | [COL/RepeatTest][12] |  |
| `DEBUG` | UDEC\_ and its like | 27 | [COL/RepeatTest][12] |  |
| `DEBUG` | UDEC\_REG\_ARRAY and its like | 5 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | UDEC\_REG\_ARRAY\_ and its like | 6 | [DBG/debug\_test\_011b][15] |  |
| `DEBUG` | \[bit\] | 3 | [LANG-VER/Spin2\_v46\_step][13] |  |
| `DEBUG` | \` string | 25 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | \` string of several lines | 2 | [DBG/gen\_cor\_dbg\_tick\_string\_three\_lines][16] |  |
| `DEBUG` | \`#(...) | 1 | [DBG/debug\_test\_017b][17] |  |
| `DEBUG` | \`&#36;(...) | 2 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | \`%(...) | 2 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | \`(...) | 13 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | \`.(...) | 1 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `DEBUG` | \`?(...) | 1 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `DEBUG` | \`IF or \`IFNOT | 2 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | \`command(...) | 11 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | alone | 2 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | empty list | 2 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | parameter of several results | 4 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | string | 36 | [COL/RepeatTest][12] |  |
| `DEBUG` | string after a \` command | 9 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | value after another | 17 | [COV/debug\_test\_003][14] |  |
| `DEBUG` | value with no command | 1 | [COV/debug\_test\_003][14] |  |
| `ELSE` |  | 71 | [COV/coverage\_001][8] |  |
| `ELSEIF` |  | 61 | [COV/coverage\_001][8] |  |
| `ELSEIFNOT` |  | 4 | [COV/coverage\_001][8] |  |
| `END` |  | 42 | [COV/coverage\_001][8] |  |
| `FIELD` |  | 8 | [COV/coverage\_001][8] |  |
| `FILE` |  | 16 | [DAT-PASM/gen\_acc\_beyond\_pnut\_dat\_files][19] |  |
| `FROM` |  | 73 | [COL/RepeatTest][12] |  |
| `FVAR` |  | 3 | [DAT-PASM/fvar\_fvars\_encoding][20] |  |
| `FVAR` | DAT, 1 byte | 3 | [DAT-PASM/fvar\_fvars\_encoding][20] |  |
| `FVAR` | DAT, 2 bytes | 3 | [DAT-PASM/fvar\_fvars\_encoding][20] |  |
| `FVAR` | DAT, 3 bytes | 3 | [DAT-PASM/fvar\_fvars\_encoding][20] |  |
| `FVAR` | DAT, 4 bytes | 3 | [DAT-PASM/fvar\_fvars\_encoding][20] |  |
| `FVARS` |  | 3 | [COV/coverage\_003\_v44][7] |  |
| `FVARS` | DAT, 1 byte | 1 | [DAT-PASM/fvar\_fvars\_encoding][20] |  |
| `FVARS` | DAT, 2 bytes | 1 | [DAT-PASM/fvar\_fvars\_encoding][20] |  |
| `FVARS` | DAT, 3 bytes | 2 | [COV/coverage\_004][1] |  |
| `FVARS` | DAT, 4 bytes | 2 | [COV/coverage\_003\_v44][7] |  |
| `IF` |  | 87 | [COV/coverage\_001][8] |  |
| `IF` | alone | 83 | [COV/coverage\_001][8] |  |
| `IF` | with ELSE | 69 | [DBG-CROP/jm\_debug\_panel\_digits\_020][21] |  |
| `IF` | with ELSEIF or ELSEIFNOT | 50 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][22] |  |
| `IF` | with ELSEIF or ELSEIFNOT, and ELSE | 57 | [COV/coverage\_001][8] |  |
| `IFNOT` |  | 9 | [COV/coverage\_001][8] |  |
| `IFNOT` | alone | 5 | [LANG-VER/Spin2\_v51\_misc][23] |  |
| `IFNOT` | with ELSE | 6 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][22] |  |
| `IFNOT` | with ELSEIF or ELSEIFNOT | 2 | [LARGE/Flash-FS/flash\_fs][9] |  |
| `IFNOT` | with ELSEIF or ELSEIFNOT, and ELSE | 4 | [COV/coverage\_001][8] |  |
| `LONG` |  | 250 | [CON/const\_clock][24] |  |
| `LONG` | DAT, float | 6 | [DAT-PASM/Spin2\_debugger][6] |  |
| `LONG` | DAT, no value | 3 | [COV/coverage\_001][8] |  |
| `LONG` | DAT, repeat count | 39 | [DAT-PASM/dat\_fill\_to\_address][25] |  |
| `LONG` | DAT, size of one value | 3 | [LANG/data\_in\_dat][4] |  |
| `LONG` | DAT, string | 1 | [LANG/data\_in\_dat][4] | new |
| `LONG` | DAT, value | 144 | [CON/const\_clock][24] |  |
| `LONG` | in an expression, float | 2 | [COV/coverage\_004][1] |  |
| `LONG` | in an expression, size of one value | 1 | [LANG/keywords\_data\_in\_methods][26] | new |
| `LONG` | in an expression, value | 2 | [COV/coverage\_004][1] |  |
| `NEXT` |  | 19 | [COV/coverage\_001][8] |  |
| `NEXT` | leaving CASE | 3 | [SPIN/spin\_test2][27] |  |
| `NEXT` | leaving CASE\_FAST | 2 | [COV/coverage\_001][8] |  |
| `NEXT` | leaving IF | 17 | [COV/coverage\_001][8] |  |
| `NEXT` | leaving REPEAT | 1 | [SPIN/gen\_acc\_spin\_quit\_next\_levels][28] |  |
| `NEXT` | leaving REPEAT with a count | 1 | [SPIN/gen\_cor\_spin\_quit\_next\_levels][29] |  |
| `NEXT` | leaving REPEAT with a variable | 3 | [SPIN/gen\_cor\_spin\_quit\_next\_levels][29] |  |
| `NEXT` | of REPEAT | 7 | [COV/coverage\_001][8] |  |
| `NEXT` | of REPEAT with a count | 1 | [SPIN/gen\_cor\_spin\_quit\_next\_levels][29] |  |
| `NEXT` | of REPEAT with a variable | 15 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][22] |  |
| `OBJ` |  | 110 | [COL/RepeatTest][12] |  |
| `OTHER` |  | 74 | [COV/coverage\_001][8] |  |
| `PRI` |  | 115 | [CON/symbol\_length\_test][30] |  |
| `PUB` |  | 395 | [COL/RepeatTest][12] |  |
| `QUIT` |  | 72 | [COV/coverage\_001][8] |  |
| `QUIT` | leaving CASE | 3 | [LANG/keywords\_quit][31] |  |
| `QUIT` | leaving CASE\_FAST | 3 | [COV/coverage\_001][8] |  |
| `QUIT` | leaving IF | 70 | [COV/coverage\_001][8] |  |
| `QUIT` | leaving REPEAT | 3 | [LANG/keywords\_quit][31] |  |
| `QUIT` | leaving REPEAT with a count | 1 | [LANG/keywords\_quit][31] | new |
| `QUIT` | leaving REPEAT with a variable | 3 | [LANG/keywords\_quit][31] |  |
| `QUIT` | of REPEAT | 41 | [COV/coverage\_001][8] |  |
| `QUIT` | of REPEAT with a count | 26 | [COV/coverage\_001][8] |  |
| `QUIT` | of REPEAT with a variable | 46 | [DBG-CROP/jm\_debug\_panel\_digits\_020][21] |  |
| `REG` |  | 3 | [COV/coverage\_001][8] |  |
| `REPEAT` |  | 146 | [COL/RepeatTest][12] |  |
| `REPEAT` | UNTIL after the block | 35 | [COV/coverage\_001][8] |  |
| `REPEAT` | UNTIL before the block | 24 | [COV/coverage\_001][8] |  |
| `REPEAT` | WHILE after the block | 28 | [COV/coverage\_001][8] |  |
| `REPEAT` | WHILE before the block | 28 | [COV/coverage\_001][8] |  |
| `REPEAT` | constant count | 44 | [CON/contest3][32] |  |
| `REPEAT` | constant count of 0 | 1 | [COV/coverage\_004][1] |  |
| `REPEAT` | count WITH variable | 9 | [COV/coverage\_001][8] |  |
| `REPEAT` | endless | 91 | [COV/coverage\_001][8] |  |
| `REPEAT` | run-time count | 43 | [DBG/debug\_test\_017b][17] |  |
| `REPEAT` | variable FROM TO | 73 | [COL/RepeatTest][12] |  |
| `REPEAT` | variable FROM TO STEP | 11 | [COV/coverage\_001][8] |  |
| `RETURN` |  | 100 | [CON/gen\_acc\_beyond\_pnut\_expression\_depth][33] |  |
| `RETURN` | no value | 90 | [CON/gen\_acc\_beyond\_pnut\_expression\_depth][33] |  |
| `RETURN` | with a value | 57 | [COV/coverage\_001][8] |  |
| `STEP` |  | 11 | [COV/coverage\_001][8] |  |
| `STRUCT` |  | 55 | [DAT-PASM/gen\_cor\_dat\_offsetof\_member][34] |  |
| `STRUCT` | DAT, symbol | 5 | [DAT-PASM/gen\_datpasm\_dat\_struct\_symbol\_order][35] |  |
| `STRUCT` | of another object | 3 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][36] |  |
| `TO` |  | 73 | [COL/RepeatTest][12] |  |
| `UNTIL` |  | 43 | [COV/coverage\_001][8] |  |
| `VAR` |  | 140 | [CON/symbol\_length\_test][30] |  |
| `WHILE` |  | 41 | [COV/coverage\_001][8] |  |
| `WITH` |  | 9 | [COV/coverage\_001][8] |  |
| `WORD` |  | 79 | [COV/coverage\_001][8] |  |
| `WORD` | DAT, no value | 3 | [LANG/data\_in\_dat][4] |  |
| `WORD` | DAT, repeat count | 8 | [COV/coverage\_003\_v44][7] |  |
| `WORD` | DAT, size of one value | 2 | [COV/coverage\_003\_v44][7] |  |
| `WORD` | DAT, string | 1 | [LANG/data\_in\_dat][4] | new |
| `WORD` | DAT, value | 45 | [COV/coverage\_pasmonly\_001][37] |  |
| `WORD` | in an expression, size of one value | 1 | [LANG/keywords\_data\_in\_methods][26] | new |
| `WORD` | in an expression, value | 2 | [COV/coverage\_004][1] |  |
| `WORDFIT` |  | 3 | [COV/coverage\_003\_v44][7] |  |
| `WORDFIT` | DAT, highest value | 3 | [COV/coverage\_003\_v44][7] |  |
| `WORDFIT` | DAT, lowest value | 3 | [COV/coverage\_003\_v44][7] |  |
| `WORDFIT` | DAT, no value | 1 | [LANG/data\_in\_dat][4] | new |
| `WORDFIT` | DAT, repeat count | 1 | [LANG/data\_in\_dat][4] | new |
| `WORDFIT` | DAT, string | 1 | [LANG/data\_in\_dat][4] | new |
| `WORDFIT` | DAT, value | 3 | [COV/coverage\_003\_v44][7] |  |
| `_` |  | 28 | [COV/coverage\_001][8] |  |
| `_` | one value | 27 | [COV/coverage\_001][8] |  |
| `_` | several values | 3 | [LANG-VER/Spin2\_v51\_step][38] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_004.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/methods_trapped_calls.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_con_doc_comment_midline.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/data_in_dat.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_hub_512k.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/Spin2_debugger.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_003_v44.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/Flash-FS/flash_fs.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/keywords_case_fast.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/Snippet_001.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COL-tests/RepeatTest.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v46_step.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/debug_test_003.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_test_011b.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/gen_cor_dbg_tick_string_three_lines.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_test_017b.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_step.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_beyond_pnut_dat_files.spin2
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/fvar_fvars_encoding.spin2
[21]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-CROP-tests/jm_debug_panel_digits_020.spin2
[22]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/BLDC-Motor-drv/demo_dual_motor_rc_hdmi.spin2
[23]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_misc.spin2
[24]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_clock.spin2
[25]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/dat_fill_to_address.spin2
[26]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/keywords_data_in_methods.spin2
[27]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/spin_test2.spin2
[28]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/gen_acc_spin_quit_next_levels.spin2
[29]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/gen_cor_spin_quit_next_levels.spin2
[30]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/symbol_length_test.spin2
[31]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/keywords_quit.spin2
[32]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/contest3.spin2
[33]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_acc_beyond_pnut_expression_depth.spin2
[34]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_cor_dat_offsetof_member.spin2
[35]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_datpasm_dat_struct_symbol_order.spin2
[36]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_lang_struct_ids_4095.spin2
[37]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_pasmonly_001.spin2
[38]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_step.spin2
