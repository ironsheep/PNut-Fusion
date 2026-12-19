# Coverage of the P2 language: Registers, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

25 of 25 names covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `DIRA` |  | 10 | [LANG/variables\_system][1] |  |
| `DIRB` |  | 9 | [DAT-PASM/loader\_demo][2] |  |
| `IJMP1` |  | 8 | [LARGE/HUB75/demo\_hub75\_7seg][3] |  |
| `IJMP2` |  | 8 | [LARGE/HUB75/demo\_hub75\_7seg][3] |  |
| `IJMP3` |  | 8 | [LARGE/HUB75/demo\_hub75\_7seg][3] |  |
| `INA` |  | 7 | [DAT-PASM/spin2\_interpreter][4] |  |
| `INB` |  | 5 | [DAT-PASM/Spin2\_debugger][5] |  |
| `IRET1` |  | 1 | [LANG/special\_registers][6] | new |
| `IRET2` |  | 1 | [LANG/special\_registers][6] | new |
| `IRET3` |  | 1 | [LANG/special\_registers][6] | new |
| `OUTA` |  | 12 | [DAT-PASM/spin2\_interpreter][4] |  |
| `OUTB` |  | 10 | [DAT-PASM/loader\_demo][2] |  |
| `PA` |  | 28 | [COV/coverage\_003\_v44][7] |  |
| `PB` |  | 23 | [DAT-PASM/Spin2\_debugger][5] |  |
| `PR0` |  | 4 | [COV/coverage\_004][8] |  |
| `PR1` |  | 1 | [LANG/special\_registers][6] | new |
| `PR2` |  | 1 | [LANG/special\_registers][6] | new |
| `PR3` |  | 2 | [LANG/special\_registers][6] | new |
| `PR4` |  | 1 | [LANG/special\_registers][6] | new |
| `PR5` |  | 1 | [LANG/special\_registers][6] | new |
| `PR6` |  | 1 | [LANG/special\_registers][6] | new |
| `PR7` |  | 1 | [LANG/special\_registers][6] | new |
| `PTRA` |  | 43 | [COV/coverage\_001][9] |  |
| `PTRB` |  | 26 | [COV/coverage\_003\_v44][7] |  |
| `TASKHLT` |  | 1 | [LANG-VER/Spin2\_v47\_step][10] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/variables_system.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/loader_demo.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/HUB75/demo_hub75_7seg.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/spin2_interpreter.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/Spin2_debugger.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/special_registers.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_003_v44.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_004.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v47_step.spin2
