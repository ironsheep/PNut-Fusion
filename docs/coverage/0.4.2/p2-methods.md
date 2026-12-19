# Coverage of the P2 language: Methods, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

92 of 92 names covered (100.0%), 48 of 48 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `AKPIN` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `BYTECOMP` |  | 3 | [LANG-VER/Spin2\_v45\_step][2] |  |
| `BYTEFILL` |  | 40 | [COV/coverage\_001][3] |  |
| `BYTEMOVE` |  | 42 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `BYTESWAP` |  | 3 | [LANG-VER/Spin2\_v45\_step][2] |  |
| `CALL` |  | 2 | [COV/coverage\_001][3] |  |
| `CLKSET` |  | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `COGATN` |  | 2 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `COGCHK` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `COGID` |  | 12 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `COGINIT` |  | 38 | [COV/coverage\_004][5] |  |
| `COGINIT` | in an expression | 24 | [COV/coverage\_004][5] |  |
| `COGINIT` | statement | 15 | [COV/coverage\_004][5] |  |
| `COGSPIN` |  | 15 | [COV/coverage\_001][3] |  |
| `COGSPIN` | in an expression | 14 | [COV/coverage\_001][3] |  |
| `COGSPIN` | statement | 3 | [COV/coverage\_001][3] |  |
| `COGSTOP` |  | 27 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `ENDIANL` |  | 2 | [V52A/v52a\_test\_all\_features][6] |  |
| `ENDIANW` |  | 2 | [V52A/v52a\_test\_all\_features][6] |  |
| `FLOAT` |  | 15 | [COV/coverage\_004][5] |  |
| `FLOAT` | in a constant expression | 2 | [CON/Snippet\_001][7] |  |
| `FLOAT` | in a method | 15 | [COV/coverage\_004][5] |  |
| `GETCRC` |  | 2 | [LARGE/Flash-FS/flash\_fs][8] |  |
| `GETCT` |  | 31 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `GETMS` |  | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `GETREGS` |  | 1 | [SPIN/spin\_builtin\_regs][9] |  |
| `GETRND` |  | 8 | [DBG/debug\_test\_018][10] |  |
| `GETSEC` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `HUBSET` |  | 1 | [DBG-CROP/jm\_debug\_panel\_digits\_020][11] |  |
| `LOCKCHK` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `LOCKNEW` |  | 2 | [LARGE/Flash-FS/flash\_fs][8] |  |
| `LOCKREL` |  | 2 | [LARGE/Flash-FS/flash\_fs][8] |  |
| `LOCKRET` |  | 2 | [LARGE/Flash-FS/flash\_fs][8] |  |
| `LOCKTRY` |  | 2 | [LARGE/Flash-FS/flash\_fs][8] |  |
| `LONGCOMP` |  | 3 | [LANG-VER/Spin2\_v45\_step][2] |  |
| `LONGFILL` |  | 29 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `LONGMOVE` |  | 30 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `LONGSWAP` |  | 3 | [LANG-VER/Spin2\_v45\_step][2] |  |
| `LOOKDOWN` |  | 8 | [LANG/methods\_lookup\_tables][12] |  |
| `LOOKDOWN` | range | 6 | [LANG/methods\_lookup\_tables][12] |  |
| `LOOKDOWN` | value | 8 | [LANG/methods\_lookup\_tables][12] |  |
| `LOOKDOWNZ` |  | 1 | [LANG/methods\_lookup\_tables][12] | new |
| `LOOKDOWNZ` | range | 1 | [LANG/methods\_lookup\_tables][12] | new |
| `LOOKDOWNZ` | value | 1 | [LANG/methods\_lookup\_tables][12] | new |
| `LOOKUP` |  | 11 | [LANG/methods\_lookup\_tables][12] |  |
| `LOOKUP` | range | 1 | [LANG/methods\_lookup\_tables][12] | new |
| `LOOKUP` | value | 11 | [LANG/methods\_lookup\_tables][12] |  |
| `LOOKUPZ` |  | 13 | [LANG/methods\_lookup\_tables][12] |  |
| `LOOKUPZ` | range | 11 | [LANG/methods\_lookup\_tables][12] |  |
| `LOOKUPZ` | value | 3 | [LANG/methods\_lookup\_tables][12] |  |
| `LSTRING` |  | 3 | [COV/coverage\_004][5] |  |
| `MOVBYTS` |  | 3 | [V52A/v52a\_test\_all\_features][6] |  |
| `MULDIV64` |  | 18 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `NAN` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `OFFSETOF` |  | 8 | [DAT-PASM/gen\_cor\_dat\_offsetof\_member][13] |  |
| `OFFSETOF` | in a constant expression | 2 | [DAT-PASM/gen\_cor\_dat\_offsetof\_member][13] |  |
| `OFFSETOF` | in a method | 6 | [LANG-FEAT/gen\_acc\_struct\_offsetof\_index\_product\_max][14] |  |
| `PINCLEAR` |  | 24 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `PINF` |  | 21 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `PINFLOAT` |  | 9 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `PINH` |  | 9 | [COV/coverage\_001][3] |  |
| `PINHIGH` |  | 17 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `PINL` |  | 22 | [COV/coverage\_001][3] |  |
| `PINLOW` |  | 15 | [LARGE/HUB75/demo\_hub75\_7seg][15] |  |
| `PINR` |  | 26 | [COV/debug\_test\_002][16] |  |
| `PINREAD` |  | 6 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `PINSTART` |  | 10 | [COV/coverage\_004][5] |  |
| `PINT` |  | 2 | [COV/coverage\_001][3] |  |
| `PINTOGGLE` |  | 10 | [CON/contest3][17] |  |
| `PINW` |  | 1 | [COV/coverage\_004][5] |  |
| `PINWRITE` |  | 6 | [COV/coverage\_001][3] |  |
| `POLLATN` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `POLLCT` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `POLXY` |  | 4 | [COV/coverage\_001][3] |  |
| `QCOS` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `QSIN` |  | 3 | [DBG/debug\_test\_012][18] |  |
| `RDPIN` |  | 21 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `REGEXEC` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `REGLOAD` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `ROTXY` |  | 1 | [SPIN/spin\_builtin\_cordic][19] |  |
| `ROUND` |  | 5 | [COV/coverage\_004][5] |  |
| `ROUND` | in a constant expression | 4 | [CON/Snippet\_001][7] |  |
| `ROUND` | in a method | 4 | [COV/coverage\_004][5] |  |
| `RQPIN` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `SETREGS` |  | 1 | [SPIN/spin\_builtin\_regs][9] |  |
| `SIZEOF` |  | 10 | [LANG-FEAT/struct\_basic][20] |  |
| `SIZEOF` | in a constant expression | 2 | [LANG-VER/Spin2\_v51\_misc][21] |  |
| `SIZEOF` | in a method | 8 | [LANG-FEAT/struct\_basic][20] |  |
| `STRCOMP` |  | 5 | [LARGE/Flash-FS/flash\_fs][8] |  |
| `STRCOPY` |  | 5 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `STRING` |  | 38 | [COV/coverage\_001][3] |  |
| `STRSIZE` |  | 42 | [COV/coverage\_001][3] |  |
| `TASKCHK` |  | 3 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TASKCONT` |  | 2 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TASKHALT` |  | 2 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TASKID` |  | 3 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TASKNEXT` |  | 3 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TASKSPIN` |  | 3 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TASKSPIN` | in an expression | 2 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TASKSPIN` | statement | 3 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TASKSTOP` |  | 2 | [LANG-VER/Spin2\_v47\_step][22] |  |
| `TRUNC` |  | 16 | [COV/coverage\_004][5] |  |
| `TRUNC` | in a constant expression | 3 | [CON/Snippet\_001][7] |  |
| `TRUNC` | in a method | 15 | [COV/coverage\_004][5] |  |
| `WAITATN` |  | 1 | [LANG/methods\_built\_in][1] | new |
| `WAITCT` |  | 5 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `WAITMS` |  | 87 | [COV/coverage\_001][3] |  |
| `WAITUS` |  | 27 | [DBG/debug\_test\_012][18] |  |
| `WORDCOMP` |  | 3 | [LANG-VER/Spin2\_v45\_step][2] |  |
| `WORDFILL` |  | 14 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `WORDMOVE` |  | 9 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `WORDSWAP` |  | 3 | [LANG-VER/Spin2\_v45\_step][2] |  |
| `WRPIN` |  | 12 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `WXPIN` |  | 16 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `WYPIN` |  | 20 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][4] |  |
| `XYPOL` |  | 1 | [SPIN/spin\_builtin\_cordic][19] |  |
| `method` | in an expression | 96 | [COV/coverage\_001][3] |  |
| `method` | several results | 53 | [COV/coverage\_004][5] |  |
| `method` | started by COGSPIN or TASKSPIN | 17 | [COV/coverage\_001][3] |  |
| `method` | statement | 94 | [CON/symbol\_length\_test][23] |  |
| `method` | with \\, in an expression | 3 | [LANG/methods\_trapped\_calls][24] |  |
| `method` | with \\, statement | 3 | [COV/coverage\_001][3] |  |
| `method-pointer` | in an expression | 5 | [COV/coverage\_001][3] |  |
| `method-pointer` | several results | 4 | [COV/coverage\_001][3] |  |
| `method-pointer` | started by COGSPIN or TASKSPIN | 2 | [COV/coverage\_001][3] |  |
| `method-pointer` | statement | 3 | [COV/coverage\_001][3] |  |
| `method-pointer` | with \\, in an expression | 2 | [COV/coverage\_001][3] |  |
| `method-pointer` | with \\, statement | 1 | [LANG/methods\_trapped\_calls][24] | new |
| `object.method` | in an expression | 58 | [COV/coverage\_001][3] |  |
| `object.method` | several results | 32 | [COV/coverage\_001][3] |  |
| `object.method` | started by COGSPIN or TASKSPIN | 2 | [COV/coverage\_001][3] |  |
| `object.method` | statement | 64 | [COL/RepeatTest][25] |  |
| `object.method` | with \\, in an expression | 2 | [COV/coverage\_001][3] |  |
| `object.method` | with \\, statement | 1 | [LANG/methods\_trapped\_calls][24] | new |
| `object[index].method` | in an expression | 8 | [COV/coverage\_001][3] |  |
| `object[index].method` | several results | 3 | [LARGE/PnlLtMeas/isp\_measure\_panel][26] |  |
| `object[index].method` | started by COGSPIN or TASKSPIN | 1 | [LANG/methods\_started\_in\_cogs][27] | new |
| `object[index].method` | statement | 11 | [LANG/methods\_trapped\_calls][24] |  |
| `object[index].method` | with \\, in an expression | 1 | [LANG/methods\_trapped\_calls][24] | new |
| `object[index].method` | with \\, statement | 1 | [LANG/methods\_trapped\_calls][24] | new |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/methods_built_in.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_step.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/BLDC-Motor-drv/demo_dual_motor_rc_hdmi.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_004.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/V52A-tests/v52a_test_all_features.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/Snippet_001.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/Flash-FS/flash_fs.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/spin_builtin_regs.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_test_018.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-CROP-tests/jm_debug_panel_digits_020.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/methods_lookup_tables.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_cor_dat_offsetof_member.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/gen_acc_struct_offsetof_index_product_max.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/HUB75/demo_hub75_7seg.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/debug_test_002.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/contest3.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_test_012.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/spin_builtin_cordic.spin2
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-FEAT-tests/struct_basic.spin2
[21]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_misc.spin2
[22]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v47_step.spin2
[23]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/symbol_length_test.spin2
[24]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/methods_trapped_calls.spin2
[25]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COL-tests/RepeatTest.spin2
[26]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/PnlLtMeas/isp_measure_panel.spin2
[27]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/methods_started_in_cogs.spin2
