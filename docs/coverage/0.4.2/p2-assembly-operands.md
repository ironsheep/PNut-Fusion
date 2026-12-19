# Coverage of the P2 language: Assembly operands, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

56 of 56 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `##constant` | D and S both | 1 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][1] |  |
| `##relative` | in cog code | 3 | [COV/coverage\_003\_v44][2] |  |
| `##relative` | in hub code | 1 | [COV/coverage\_003\_v44][2] |  |
| `#address` | absolute from cog code | 2 | [DAT-PASM/spin2\_interpreter][3] |  |
| `#address` | absolute from hub code | 2 | [DAT-PASM/spin2\_interpreter][3] |  |
| `#address` | absolute with \\ | 14 | [DAT-PASM/Spin2\_debugger][4] |  |
| `#address` | relative in cog code | 57 | [COV/debug\_test\_003][5] |  |
| `#address` | relative in hub code | 2 | [DAT-PASM/spin2\_interpreter][3] |  |
| `#constant` | &#36;1FF | 26 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][1] |  |
| `#constant` | &#36;FF of an instruction that takes a pointer | 2 | [DAT-PASM/gen\_acc\_dat\_rdlut\_imm\_range][6] |  |
| `#relative` | -256 longs | 1 | [LANG/branch\_distance][7] | new |
| `#relative` | 255 longs | 1 | [LANG/branch\_distance][7] | new |
| `#relative` | in cog code | 44 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][1] |  |
| `#relative` | in hub code | 3 | [COV/coverage\_003\_v44][2] |  |
| `#selector` | #1 | 18 | [DAT-PASM/Spin2\_debugger][4] |  |
| `#selector` | #3 | 19 | [DAT-PASM/Spin2\_debugger][4] |  |
| `#selector` | #7 | 11 | [ENCODING/pasm\_encoding\_immediate][8] |  |
| `CALLD-address` | -256 longs | 2 | [DAT-PASM/gen\_acc\_dat\_calld\_rel9\_cog][9] |  |
| `CALLD-address` | 255 longs | 2 | [DAT-PASM/gen\_acc\_dat\_calld\_rel9\_cog][9] |  |
| `CALLD-address` | absolute from cog code | 1 | [LANG/absolute\_addresses][10] | new |
| `CALLD-address` | absolute from hub code | 1 | [COV/coverage\_003\_v44][2] |  |
| `CALLD-address` | absolute with \\ | 1 | [ENCODING/pasm\_encoding\_relative][11] |  |
| `CALLD-address` | far in cog code | 1 | [COV/coverage\_003\_v44][2] |  |
| `CALLD-address` | far in hub code | 1 | [COV/coverage\_003\_v44][2] |  |
| `CALLD-address` | far in hub code, not a whole number of longs | 1 | [COV/coverage\_003\_v44][2] |  |
| `CALLD-address` | near in cog code | 5 | [COV/coverage\_003\_v44][2] |  |
| `CALLD-address` | near in hub code | 2 | [COV/coverage\_003\_v44][2] |  |
| `LOC-address` | absolute from cog code | 2 | [DAT-PASM/Spin2\_debugger][4] |  |
| `LOC-address` | absolute from hub code | 1 | [LANG/absolute\_addresses][10] | new |
| `LOC-address` | absolute with \\ | 11 | [DAT-PASM/Spin2\_debugger][4] |  |
| `LOC-address` | hub label below &#36;400 | 1 | [LANG/absolute\_addresses][10] | new |
| `LOC-address` | relative in cog code | 3 | [DAT-PASM/Spin2\_debugger][4] |  |
| `LOC-address` | relative in hub code | 3 | [DAT-PASM/spin2\_interpreter][3] |  |
| `REP-@label` | 0 instructions | 1 | [LANG/rep][12] | new |
| `REP-@label` | 511 instructions | 1 | [DAT-PASM/gen\_acc\_dat\_rep\_block\_max][13] |  |
| `REP-@label` | in cog code | 29 | [DAT-PASM/Spin2\_debugger][4] |  |
| `REP-@label` | in hub code | 4 | [DAT-PASM/gen\_acc\_dat\_rep\_block\_max][13] |  |
| `pointer` | ++PTRx | 12 | [DAT-PASM/Spin2\_debugger][4] |  |
| `pointer` | ++PTRx\[##index\] | 1 | [COV/coverage\_003\_v44][2] |  |
| `pointer` | ++PTRx\[index\] | 2 | [COV/coverage\_003\_v44][2] |  |
| `pointer` | --PTRx | 4 | [DAT-PASM/spin2\_interpreter][3] |  |
| `pointer` | --PTRx\[##index\] | 1 | [COV/coverage\_003\_v44][2] |  |
| `pointer` | --PTRx\[index\] | 2 | [COV/coverage\_003\_v44][2] |  |
| `pointer` | PTRB | 23 | [DAT-PASM/Spin2\_debugger][4] |  |
| `pointer` | PTRx | 20 | [DAT-PASM/Spin2\_debugger][4] |  |
| `pointer` | PTRx++ | 31 | [COV/coverage\_003\_v44][2] |  |
| `pointer` | PTRx++\[##index\] | 1 | [LANG/pointer\_indexes][14] | new |
| `pointer` | PTRx++\[index\] | 1 | [DAT-PASM/gen\_acc\_dat\_ptr\_update\_range][15] |  |
| `pointer` | PTRx-- | 12 | [COV/coverage\_003\_v44][2] |  |
| `pointer` | PTRx--\[##index\] | 1 | [LANG/pointer\_indexes][14] | new |
| `pointer` | PTRx--\[index\] | 1 | [LANG/pointer\_indexes][14] | new |
| `pointer` | PTRx\[##index\] | 1 | [COV/coverage\_003\_v44][2] |  |
| `pointer` | PTRx\[-32\] | 2 | [DAT-PASM/gen\_acc\_dat\_ptr\_index\_range][16] |  |
| `pointer` | PTRx\[31\] | 2 | [DAT-PASM/gen\_acc\_dat\_ptr\_index\_range][16] |  |
| `pointer` | PTRx\[index\] | 28 | [DAT-PASM/Spin2\_debugger][4] |  |
| `pointer` | update by \[16\] | 2 | [DAT-PASM/gen\_acc\_dat\_ptr\_update\_range][15] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/HDMI_Spiral_Demo_800_x_480.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_003_v44.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/spin2_interpreter.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/Spin2_debugger.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/debug_test_003.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_rdlut_imm_range.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/branch_distance.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/ENCODING-tests/pasm_encoding_immediate.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_calld_rel9_cog.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/absolute_addresses.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/ENCODING-tests/pasm_encoding_relative.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/rep.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_rep_block_max.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/pointer_indexes.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_ptr_update_range.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_ptr_index_range.spin2
