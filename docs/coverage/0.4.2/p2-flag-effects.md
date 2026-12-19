# Coverage of the P2 language: Flag effects, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

9 of 9 names covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `ANDC` |  | 5 | [ENCODING/pasm\_instr\_rotate\_test][1] |  |
| `ANDZ` |  | 10 | [ENCODING/pasm\_instr\_rotate\_test][1] |  |
| `ORC` |  | 6 | [ENCODING/pasm\_instr\_rotate\_test][1] |  |
| `ORZ` |  | 10 | [LANG/bits\_and\_bit\_tests][2] |  |
| `WC` |  | 79 | [CON/const\_modcz][3] |  |
| `WCZ` |  | 50 | [CON/const\_modcz][3] |  |
| `WZ` |  | 65 | [CON/const\_modcz][3] |  |
| `XORC` |  | 10 | [LANG/bits\_and\_bit\_tests][2] |  |
| `XORZ` |  | 2 | [LANG/bits\_and\_bit\_tests][2] | new |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/ENCODING-tests/pasm_instr_rotate_test.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/bits_and_bit_tests.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_modcz.spin2
