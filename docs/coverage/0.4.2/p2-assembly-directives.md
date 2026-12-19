# Coverage of the P2 language: Assembly directives, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

8 of 8 names covered (100.0%), 23 of 23 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `ALIGNL` |  | 14 | [COV/coverage\_pasmonly\_001][1] |  |
| `ALIGNL` | VAR, with padding | 1 | [VAR/var\_test][2] |  |
| `ALIGNL` | local, with padding | 1 | [LANG/declarations\_results\_and\_locals][3] | new |
| `ALIGNL` | with padding | 2 | [COV/coverage\_pasmonly\_001][1] |  |
| `ALIGNW` |  | 7 | [COV/coverage\_001][4] |  |
| `ALIGNW` | VAR, with padding | 1 | [VAR/var\_test][2] |  |
| `ALIGNW` | local, with padding | 2 | [COV/coverage\_001][4] |  |
| `ALIGNW` | with padding | 2 | [COV/coverage\_pasmonly\_001][1] |  |
| `DITTO` |  | 6 | [DAT-PASM/gen\_acc\_dat\_ditto\_zero][5] |  |
| `DITTO` | &#36;&#36; | 3 | [LANG-VER/Spin2\_v50\_step][6] |  |
| `DITTO` | count 0 | 4 | [DAT-PASM/gen\_acc\_dat\_ditto\_zero][5] |  |
| `DITTO` | repeated | 3 | [LANG-VER/Spin2\_v50\_step][6] |  |
| `FIT` |  | 47 | [DAT-PASM/Spin2\_debugger][7] |  |
| `FIT` | in cog code | 46 | [DAT-PASM/Spin2\_debugger][7] |  |
| `FIT` | in hub code | 1 | [DAT-PASM/gen\_acc\_dat\_fit\_hub][8] |  |
| `ORG` |  | 170 | [CON/const\_clock][9] |  |
| `ORG` | DAT, address | 95 | [CON/const\_clock][9] |  |
| `ORG` | DAT, address and limit | 5 | [COV/coverage\_003\_v44][10] |  |
| `ORG` | DAT, address in the LUT | 13 | [DAT-PASM/gen\_acc\_dat\_org\_max][11] |  |
| `ORG` | DAT, no operand | 52 | [CON/gen\_con\_doc\_comment\_midline][12] |  |
| `ORG` | inline, address | 1 | [SPIN/gen\_acc\_spin\_inline\_org\_limit][13] |  |
| `ORG` | inline, address and limit | 2 | [COV/coverage\_001][4] |  |
| `ORG` | inline, no operand | 35 | [COV/coverage\_001][4] |  |
| `ORGF` |  | 4 | [DAT-PASM/gen\_acc\_dat\_orgf\_at\_origin][14] |  |
| `ORGH` |  | 38 | [COV/coverage\_001][4] |  |
| `ORGH` | DAT, address | 8 | [COV/coverage\_pasmonly\_001][1] |  |
| `ORGH` | DAT, address and limit | 6 | [COV/coverage\_003\_v44][10] |  |
| `ORGH` | DAT, filled up to the address | 8 | [COV/coverage\_pasmonly\_001][1] |  |
| `ORGH` | DAT, no operand | 17 | [COV/coverage\_001][4] |  |
| `ORGH` | inline, no operand | 7 | [LANG-VER/Spin2\_v50\_step][6] |  |
| `RES` |  | 40 | [COV/coverage\_004][15] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_pasmonly_001.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/VAR-tests/var_test.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/declarations_results_and_locals.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_ditto_zero.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v50_step.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/Spin2_debugger.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_fit_hub.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_clock.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_003_v44.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_org_max.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_con_doc_comment_midline.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/SPIN-tests/gen_acc_spin_inline_org_limit.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_orgf_at_origin.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_004.spin2
