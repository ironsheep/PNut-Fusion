# Coverage of the P2 language: Declarations, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

60 of 60 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `CON` | enumerated | 1 | [LANG/declarations\_constants][1] | new |
| `CON` | enumerated from #start | 63 | [CON/gen\_cor\_con\_enum\_forward\_start][2] |  |
| `CON` | enumerated from #start\[step\] | 10 | [LANG/declarations\_constants][1] |  |
| `CON` | enumerated, with a count | 1 | [LANG/declarations\_constants][1] | new |
| `CON` | float value | 7 | [CON/gen\_cor\_con\_float\_corners][3] |  |
| `CON` | integer value | 128 | [CON/gen\_con\_doc\_comment\_midline][4] |  |
| `CON` | set by the parent | 5 | [OBJ/spin\_test11][5] |  |
| `CON` | value found by pass 2 | 4 | [CON/gen\_cor\_con\_enum\_forward\_start][2] |  |
| `CON` | value found by pass 3 | 34 | [LANG/declarations\_constants][1] |  |
| `CON` | value found by pass 4 | 1 | [LANG/declarations\_constants][1] | new |
| `OBJ` | array | 16 | [COV/coverage\_001][6] |  |
| `OBJ` | file name with its extension | 1 | [LANG/declarations\_object\_file\_name][7] | new |
| `OBJ` | file of a line before | 26 | [COV/coverage\_001][6] |  |
| `OBJ` | one | 99 | [COL/RepeatTest][8] |  |
| `OBJ` | sets a float constant | 1 | [COV/coverage\_001][6] |  |
| `OBJ` | sets an integer constant | 6 | [OBJ/gen\_acc\_obj\_params\_16][9] |  |
| `STRUCT` | = another | 2 | [LANG-FEAT/struct\_nested][10] |  |
| `STRUCT` | BYTE | 21 | [LANG-FEAT/gen\_acc\_struct\_bitfield\_bounds][11] |  |
| `STRUCT` | LONG | 35 | [DAT-PASM/gen\_cor\_dat\_offsetof\_member][12] |  |
| `STRUCT` | WORD | 14 | [LANG-FEAT/gen\_acc\_struct\_bitfield\_bounds][11] |  |
| `STRUCT` | bitfield of a range | 10 | [LANG-FEAT/gen\_acc\_struct\_bitfield\_bounds][11] |  |
| `STRUCT` | bitfield of one bit | 8 | [LANG-FEAT/gen\_acc\_struct\_bitfield\_bounds][11] |  |
| `STRUCT` | member with no name | 6 | [SPIN/gen\_cor\_spin\_pointer\_step\_sizes][13] |  |
| `STRUCT` | no size | 15 | [LANG-FEAT/struct\_arrays][14] |  |
| `STRUCT` | several bitfields of a member | 8 | [LANG/variables\_bitfields][15] |  |
| `STRUCT` | structure | 22 | [LANG-FEAT/gen\_acc\_struct\_indexed\_member\_count\_one][16] |  |
| `STRUCT` | with a count | 28 | [LANG-FEAT/gen\_acc\_struct\_count\_max][17] |  |
| `VAR` | BYTE | 54 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `VAR` | LONG | 106 | [CON/symbol\_length\_test][19] |  |
| `VAR` | WORD | 16 | [LANG-VER/Spin2\_v46\_step][20] |  |
| `VAR` | ^BYTE | 1 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `VAR` | ^LONG | 1 | [SPIN/gen\_cor\_spin\_ptr\_postdec\_index][21] |  |
| `VAR` | ^WORD | 1 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `VAR` | ^structure | 1 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `VAR` | no size | 10 | [COV/coverage\_001][6] |  |
| `VAR` | structure | 29 | [LANG-FEAT/gen\_acc\_struct\_runtime\_index\_3][22] |  |
| `VAR` | type of the variable before | 6 | [LANG-FEAT/struct\_operations][23] |  |
| `VAR` | with a count | 92 | [COV/coverage\_001][6] |  |
| `local` | BYTE | 37 | [COV/coverage\_001][6] |  |
| `local` | LONG | 2 | [LANG-FEAT/struct\_pointers][24] |  |
| `local` | WORD | 8 | [COV/coverage\_001][6] |  |
| `local` | ^BYTE | 2 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `local` | ^LONG | 3 | [LANG/declarations\_results\_and\_locals][25] |  |
| `local` | ^WORD | 2 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `local` | ^structure | 4 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `local` | no size | 203 | [COL/RepeatTest][8] |  |
| `local` | structure | 9 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][26] |  |
| `local` | with a count | 36 | [COV/coverage\_001][6] |  |
| `parameter` | ^BYTE | 2 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `parameter` | ^LONG | 3 | [LANG-VER/Spin2\_v45\_snippet][27] |  |
| `parameter` | ^WORD | 1 | [SPIN/gen\_cor\_spin\_pointer\_step\_sizes][13] |  |
| `parameter` | ^structure | 3 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][26] |  |
| `parameter` | no size | 124 | [COL/RepeatTest][8] |  |
| `parameter` | structure | 8 | [LANG-FEAT/gen\_acc\_struct\_stack\_15][28] |  |
| `result` | ^BYTE | 2 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `result` | ^LONG | 1 | [LANG/declarations\_results\_and\_locals][25] | new |
| `result` | ^WORD | 2 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `result` | ^structure | 2 | [LANG-VER/Spin2\_v45\_step][18] |  |
| `result` | no size | 134 | [CON/symbol\_length\_test][19] |  |
| `result` | structure | 8 | [LANG-FEAT/gen\_lang\_struct\_ids\_4095][26] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/declarations_constants.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_cor_con_enum_forward_start.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_cor_con_float_corners.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_con_doc_comment_midline.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/OBJ-tests/spin_test11.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/declarations_object_file_name.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COL-tests/RepeatTest.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/OBJ-tests/gen_acc_obj_params_16.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_nested.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_bitfield_bounds.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_cor_dat_offsetof_member.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/gen_cor_spin_pointer_step_sizes.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_arrays.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/variables_bitfields.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_indexed_member_count_one.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_count_max.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_step.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/symbol_length_test.spin2
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v46_step.spin2
[21]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/gen_cor_spin_ptr_postdec_index.spin2
[22]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_runtime_index_3.spin2
[23]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_operations.spin2
[24]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_pointers.spin2
[25]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/declarations_results_and_locals.spin2
[26]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_lang_struct_ids_4095.spin2
[27]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_snippet.spin2
[28]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_stack_15.spin2
