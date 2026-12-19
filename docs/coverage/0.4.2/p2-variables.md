# Coverage of the P2 language: Variables, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

5 of 5 names covered (100.0%), 121 of 121 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `BYTE[address]` | alone, modified | 7 | [COV/coverage\_001][1] |  |
| `BYTE[address]` | alone, read | 44 | [DBG/debug\_test\_017b][2] |  |
| `BYTE[address]` | alone, written | 36 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][3] |  |
| `BYTE[address]` | member of a structure, modified | 1 | [SPIN/gen\_cor\_spin\_struct\_name\_address][4] |  |
| `BYTE[address]` | member of a structure, read | 2 | [DBG/gen\_cor\_dbg\_struct\_name\_address][5] |  |
| `BYTE[address]` | member of a structure, written | 1 | [SPIN/gen\_cor\_spin\_struct\_name\_address][4] |  |
| `BYTE[address]` | structure, address | 1 | [SPIN/gen\_cor\_spin\_struct\_name\_address][4] |  |
| `BYTE[address]` | structure, read | 1 | [SPIN/gen\_cor\_spin\_struct\_name\_address][4] |  |
| `BYTE[address]` | structure, written | 1 | [SPIN/gen\_cor\_spin\_struct\_name\_address][4] |  |
| `BYTE[address]` | with an index, modified | 15 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][3] |  |
| `BYTE[address]` | with an index, read | 65 | [COV/coverage\_004][6] |  |
| `BYTE[address]` | with an index, written | 41 | [LANG-FEAT/struct\_pointers][7] |  |
| `CLKFREQ` |  | 49 | [LANG/variables\_system][8] |  |
| `CLKMODE` |  | 3 | [COV/coverage\_001][1] |  |
| `DAT` | member at run-time indexes, modified | 1 | [LANG/variables\_structures][9] | new |
| `DAT` | member at run-time indexes, read | 1 | [LANG/variables\_structures][9] | new |
| `DAT` | member at run-time indexes, written | 1 | [LANG/variables\_structures][9] | new |
| `DAT` | offset and index, modified | 2 | [LARGE/Flash-FS/flash\_fs][10] |  |
| `DAT` | offset and index, read | 16 | [DBG/debug\_test\_001][11] |  |
| `DAT` | offset and index, written | 12 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][3] |  |
| `DAT` | offset, modified | 26 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][3] |  |
| `DAT` | offset, read | 50 | [COV/debug\_test\_003][12] |  |
| `DAT` | offset, written | 43 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][13] |  |
| `DAT` | structure, address | 1 | [LANG/variables\_structures][9] | new |
| `DAT` | structure, read | 1 | [LANG/variables\_structures][9] | new |
| `DAT` | structure, written | 1 | [LANG/variables\_structures][9] | new |
| `FIELD[pointer]` | alone, modified | 1 | [LANG/variables\_pointers][14] | new |
| `FIELD[pointer]` | alone, read | 2 | [COV/coverage\_004][6] |  |
| `FIELD[pointer]` | alone, written | 1 | [LANG/variables\_pointers][14] | new |
| `FIELD[pointer]` | with an index, modified | 6 | [COV/coverage\_001][1] |  |
| `FIELD[pointer]` | with an index, read | 6 | [LANG-FEAT/field\_operator\_basic][15] |  |
| `FIELD[pointer]` | with an index, written | 6 | [LANG-FEAT/field\_operator\_basic][15] |  |
| `RECV` |  | 3 | [COV/coverage\_001][1] |  |
| `SEND` |  | 9 | [COV/coverage\_001][1] |  |
| `SEND` | method that returns none | 4 | [COV/coverage\_001][1] |  |
| `SEND` | several constant bytes | 8 | [COV/coverage\_001][1] |  |
| `SEND` | value | 5 | [COV/coverage\_001][1] |  |
| `VAR` | first 16 longs, modified | 35 | [COV/coverage\_001][1] |  |
| `VAR` | first 16 longs, read | 70 | [LANG-FEAT/field\_operator\_basic][15] |  |
| `VAR` | first 16 longs, written | 69 | [CON/symbol\_length\_test][16] |  |
| `VAR` | member at run-time indexes, modified | 1 | [LANG/variables\_structures][9] | new |
| `VAR` | member at run-time indexes, read | 6 | [LANG-FEAT/gen\_acc\_struct\_runtime\_index\_3][17] |  |
| `VAR` | member at run-time indexes, written | 7 | [LANG-FEAT/struct\_arrays][18] |  |
| `VAR` | offset and index, modified | 4 | [LANG-VER/Spin2\_v51\_misc][19] |  |
| `VAR` | offset and index, read | 15 | [LANG-FEAT/struct\_arrays][18] |  |
| `VAR` | offset and index, written | 15 | [COV/coverage\_001][1] |  |
| `VAR` | offset, modified | 24 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][3] |  |
| `VAR` | offset, read | 44 | [LANG-FEAT/gen\_acc\_struct\_var\_index\_product\_max][20] |  |
| `VAR` | offset, written | 81 | [COV/coverage\_001][1] |  |
| `VAR` | structure, address | 7 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][13] |  |
| `VAR` | structure, read | 8 | [LANG-FEAT/gen\_acc\_struct\_stack\_15][21] |  |
| `VAR` | structure, written | 8 | [LANG-FEAT/struct\_methods][22] |  |
| `VARBASE` |  | 1 | [LANG/variables\_system][8] | new |
| `[pointer]` | modified | 6 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][13] |  |
| `[pointer]` | read | 9 | [LANG-VER/Spin2\_v45\_snippet][23] |  |
| `[pointer]` | step 1 | 1 | [SPIN/gen\_cor\_spin\_pointer\_step\_sizes][24] |  |
| `[pointer]` | step 2 to 33 | 5 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][13] |  |
| `[pointer]` | step over 33 | 1 | [LANG/variables\_pointers][14] | new |
| `[pointer]` | written | 2 | [LANG-VER/Spin2\_v51\_bug\_ptrs][25] |  |
| `^pointer` | alone, modified | 2 | [LANG-VER/Spin2\_v45\_step][26] |  |
| `^pointer` | alone, read | 5 | [LANG-VER/Spin2\_v45\_snippet][23] |  |
| `^pointer` | alone, written | 3 | [LANG-VER/Spin2\_v45\_step][26] |  |
| `^pointer` | member of a structure, modified | 1 | [LANG-VER/Spin2\_v51\_bug\_ptrs][25] |  |
| `^pointer` | member of a structure, read | 4 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][13] |  |
| `^pointer` | member of a structure, written | 2 | [LANG-VER/Spin2\_v51\_bug\_ptrs][25] |  |
| `^pointer` | structure, address | 1 | [LANG/variables\_structures][9] | new |
| `^pointer` | structure, read | 1 | [LANG-VER/Spin2\_v45\_step][26] |  |
| `^pointer` | structure, written | 1 | [LANG-VER/Spin2\_v45\_step][26] |  |
| `^pointer` | with an index, modified | 1 | [LANG/variables\_pointers][14] | new |
| `^pointer` | with an index, read | 3 | [LANG/variables\_pointers][14] |  |
| `^pointer` | with an index, written | 2 | [LANG/variables\_pointers][14] |  |
| `bitfield` | constant of more bytes, modified | 2 | [LANG-VER/Spin2\_v51\_misc][19] |  |
| `bitfield` | constant of more bytes, read | 13 | [LANG/variables\_bitfields][27] |  |
| `bitfield` | constant of more bytes, written | 4 | [LANG/variables\_bitfields][27] |  |
| `bitfield` | constant of one byte, modified | 3 | [LANG/variables\_bitfields][27] |  |
| `bitfield` | constant of one byte, read | 14 | [LANG-VER/Spin2\_v51\_misc][19] |  |
| `bitfield` | constant of one byte, written | 5 | [LANG/variables\_bitfields][27] |  |
| `bitfield` | name of a structure's | 7 | [LANG/variables\_bitfields][27] |  |
| `bitfield` | range known at run time | 3 | [COV/coverage\_004][6] |  |
| `bitfield` | run time, modified | 1 | [LANG/variables\_bitfields][27] | new |
| `bitfield` | run time, read | 6 | [COV/coverage\_004][6] |  |
| `bitfield` | run time, written | 1 | [LANG/variables\_bitfields][27] | new |
| `hub` | alone, modified | 1 | [LANG/variables\_system][8] | new |
| `hub` | alone, read | 49 | [LANG/variables\_system][8] |  |
| `hub` | alone, written | 1 | [LANG/variables\_system][8] | new |
| `hub` | with an index, modified | 1 | [LANG/variables\_system][8] | new |
| `hub` | with an index, read | 2 | [COV/coverage\_004][6] |  |
| `hub` | with an index, written | 1 | [LANG/variables\_system][8] | new |
| `local` | first 16 longs, modified | 137 | [COL/RepeatTest][28] |  |
| `local` | first 16 longs, read | 188 | [COL/RepeatTest][28] |  |
| `local` | first 16 longs, written | 225 | [CON/gen\_cor\_con\_enum\_forward\_start][29] |  |
| `local` | member at run-time indexes, modified | 1 | [LANG/variables\_structures][9] | new |
| `local` | member at run-time indexes, read | 1 | [LANG/variables\_structures][9] | new |
| `local` | member at run-time indexes, written | 1 | [LANG/variables\_structures][9] | new |
| `local` | offset and index, modified | 1 | [LANG/variables\_locals][30] | new |
| `local` | offset and index, read | 2 | [COV/coverage\_001][1] |  |
| `local` | offset and index, written | 1 | [LANG/variables\_locals][30] | new |
| `local` | offset, modified | 11 | [COV/coverage\_001][1] |  |
| `local` | offset, read | 33 | [COV/coverage\_001][1] |  |
| `local` | offset, written | 34 | [COV/coverage\_001][1] |  |
| `local` | structure, address | 3 | [LANG-VER/Spin2\_v45\_step][26] |  |
| `local` | structure, read | 9 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][13] |  |
| `local` | structure, written | 8 | [LANG-FEAT/struct\_methods][22] |  |
| `pointer-update` | \[++\]pointer | 3 | [LANG-VER/Spin2\_v45\_step][26] |  |
| `pointer-update` | \[--\]pointer | 3 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][13] |  |
| `pointer-update` | pointer\[++\] | 5 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][13] |  |
| `pointer-update` | pointer\[--\] | 3 | [LANG/variables\_pointers][14] |  |
| `register` | &#36;1F8 to &#36;1FF, modified | 1 | [LANG/variables\_system][8] | new |
| `register` | &#36;1F8 to &#36;1FF, read | 7 | [COV/coverage\_004][6] |  |
| `register` | &#36;1F8 to &#36;1FF, written | 1 | [LANG/variables\_system][8] | new |
| `register` | PR0 to PR7, modified | 1 | [LANG/variables\_system][8] | new |
| `register` | PR0 to PR7, read | 4 | [COV/coverage\_004][6] |  |
| `register` | PR0 to PR7, written | 2 | [LANG/special\_registers][31] | new |
| `register` | number from &#36;100 | 9 | [COV/coverage\_001][1] |  |
| `register` | number, modified | 1 | [COV/coverage\_001][1] |  |
| `register` | number, read | 3 | [COV/coverage\_004][6] |  |
| `register` | number, written | 8 | [COV/coverage\_001][1] |  |
| `register` | with an index, modified | 1 | [LANG/variables\_system][8] | new |
| `register` | with an index, read | 2 | [COV/coverage\_004][6] |  |
| `register` | with an index, written | 1 | [LANG/variables\_system][8] | new |
| `size-override` | BYTE | 13 | [COV/coverage\_004][6] |  |
| `size-override` | LONG | 1 | [SPIN/gen\_cor\_spin\_pointer\_step\_sizes][24] |  |
| `size-override` | WORD | 5 | [LARGE/eInk/demo\_eInk\_click][32] |  |
| `structure-indexes` | 1 at run time | 8 | [LANG-FEAT/struct\_arrays][18] |  |
| `structure-indexes` | 2 at run time | 2 | [LANG-VER/Spin2\_v51\_misc][19] |  |
| `structure-indexes` | 3 at run time | 1 | [LANG-FEAT/gen\_acc\_struct\_runtime\_index\_3][17] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_test_017b.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/BLDC-Motor-drv/demo_dual_motor_rc_hdmi.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/gen_cor_spin_struct_name_address.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/gen_cor_dbg_struct_name_address.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_004.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_pointers.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/variables_system.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/variables_structures.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/Flash-FS/flash_fs.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_test_001.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/debug_test_003.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_lang_struct_ids_4095.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/variables_pointers.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/field_operator_basic.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/symbol_length_test.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_runtime_index_3.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_arrays.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_misc.spin2
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_var_index_product_max.spin2
[21]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_stack_15.spin2
[22]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_methods.spin2
[23]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_snippet.spin2
[24]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/gen_cor_spin_pointer_step_sizes.spin2
[25]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_bug_ptrs.spin2
[26]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_step.spin2
[27]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/variables_bitfields.spin2
[28]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COL-tests/RepeatTest.spin2
[29]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_cor_con_enum_forward_start.spin2
[30]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/variables_locals.spin2
[31]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/special_registers.spin2
[32]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/eInk/demo_eInk_click.spin2
