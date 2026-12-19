# Coverage of the P2 language: Language versions, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

18 of 18 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `v43` | a name it adds, refused below it | 1 | [LANG-EXCEPT/lstring\_below\_v43][1] | new |
| `v43` | a name it adds, used | 3 | [COV/coverage\_004][2] |  |
| `v44` | a name it adds, refused below it | 1 | [LANG-EXCEPT/byteswap\_below\_v44][3] | new |
| `v44` | a name it adds, used | 3 | [LANG-VER/Spin2\_v45\_step][4] |  |
| `v45` | a name it adds, refused below it | 1 | [LANG-EXCEPT/sizeof\_below\_v45][5] | new |
| `v45` | a name it adds, used | 55 | [DAT-PASM/gen\_cor\_dat\_offsetof\_member][6] |  |
| `v46` | a name it adds, refused below it | 1 | [LANG-EXCEPT/c\_z\_below\_v46][7] | new |
| `v46` | a name it adds, used | 1 | [LANG-VER/Spin2\_v46\_step][8] |  |
| `v47` | a name it adds, refused below it | 1 | [LANG-EXCEPT/newtask\_below\_v47][9] | new |
| `v47` | a name it adds, used | 4 | [LANG-VER/Spin2\_v47\_step][10] |  |
| `v50` | a name it adds, refused below it | 1 | [LANG-EXCEPT/ditto\_below\_v50][11] | new |
| `v50` | a name it adds, used | 6 | [DAT-PASM/gen\_acc\_dat\_ditto\_zero][12] |  |
| `v51` | a name it adds, refused below it | 1 | [LANG-EXCEPT/pow\_below\_v51][13] | new |
| `v51` | a name it adds, used | 4 | [LANG-VER/Spin2\_v51\_step][14] |  |
| `v52` | a name it adds, refused below it | 1 | [LANG-EXCEPT/endianl\_below\_v52][15] | new |
| `v52` | a name it adds, used | 3 | [V52A/v52a\_test\_all\_features][16] |  |
| `v53` | a name it adds, refused below it | 1 | [EXCEPT/gen\_err\_b\_requires\_version][17] |  |
| `v53` | a name it adds, used | 8 | [DAT-PASM/gen\_cor\_dat\_offsetof\_member][6] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/lstring_below_v43.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_004.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/byteswap_below_v44.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_step.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/sizeof_below_v45.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_cor_dat_offsetof_member.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/c_z_below_v46.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v46_step.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/newtask_below_v47.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v47_step.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/ditto_below_v50.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_acc_dat_ditto_zero.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/pow_below_v51.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_step.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/endianl_below_v52.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/V52A-tests/v52a_test_all_features.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_requires_version.spin2
