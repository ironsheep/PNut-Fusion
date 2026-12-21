# Test coverage by release

What the tests prove of each compiler, release by release, newest first. The change from the release before is in brackets.

[**The report of 0.5.1**](0.5.1/README.md) has every name and form, the case that covers it, and the code no test runs yet. [Coverage.md](../../Coverage.md) says how the figures are measured.

## Propeller 1

| Release | Golden cases | Language names | Language forms | P1 compiler code | OpenSpin's code |
| --- | ---: | ---: | ---: | ---: | ---: |
| [0.5.1](0.5.1/README.md) | 684 | 271 of 271 | 677 of 677 | 97.9% | 97.4% |
| [0.5.0](0.5.0/README.md) | 684 | 271 of 271 | 677 of 677 | 97.9% | 97.4% |
| [0.4.2](0.4.2/README.md) | 684 (+5) | 271 of 271 | 677 of 677 (+49) | 97.9% | 97.4% |
| [0.4.1](https://github.com/ironsheep/PNut-Fusion/tree/v0.4.1/docs/coverage/0.4.1) | 679 | 271 of 271 | 628 of 677 | 97.9% (+0.1) | 97.4% |
| [0.4.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.4.0/docs/coverage/0.4.0) | 679 | not recorded | not recorded | 97.8% (+0.3) | not recorded |
| [0.3.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.3.0/docs/coverage/0.3.0) | 679 (+1) | not recorded | not recorded | 97.5% (−0.5) | not recorded |
| [0.2.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.2.0/docs/coverage/0.2.0) | 678 | not recorded | not recorded | 98.0% | not recorded |

## Propeller 2

| Release | Golden cases | Language names | Language forms | P2 compiler code |
| --- | ---: | ---: | ---: | ---: |
| [0.5.1](0.5.1/README.md) | 964 | 1070 of 1070 | 2733 of 2733 | 94.0% |
| [0.5.0](0.5.0/README.md) | 964 | 1070 of 1070 | 2733 of 2733 | 94.0% |
| [0.4.2](0.4.2/README.md) | 964 (+71) | 1070 of 1070 (+212) | 2733 of 2733 (+726) | 94.0% (+0.1) |
| [0.4.1](https://github.com/ironsheep/PNut-Fusion/tree/v0.4.1/docs/coverage/0.4.1) | 893 | 858 of 1070 | 2007 of 2733 | 93.9% (+1.0) |
| [0.4.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.4.0/docs/coverage/0.4.0) | 893 | not recorded | not recorded | 92.9% (+0.6) |
| [0.3.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.3.0/docs/coverage/0.3.0) | 893 | not recorded | not recorded | 92.3% (+0.4) |
| [0.2.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.2.0/docs/coverage/0.2.0) | 893 | not recorded | not recorded | 91.9% (−0.1) |
| [0.1.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.1.0/docs/coverage/0.1.0) | 893 | not recorded | not recorded | 92.0% |

## Both chips

| Release | All code | Shared code | Blocks with no test yet |
| --- | ---: | ---: | ---: |
| [0.5.1](0.5.1/README.md) | 95.9% | 97.1% | 335 |
| [0.5.0](0.5.0/README.md) | 95.9% | 97.1% | 335 |
| [0.4.2](0.4.2/README.md) | 95.9% (+0.1) | 97.1% | 335 (−1) |
| [0.4.1](https://github.com/ironsheep/PNut-Fusion/tree/v0.4.1/docs/coverage/0.4.1) | 95.8% (+0.4) | 97.1% | 336 (−16) |
| [0.4.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.4.0/docs/coverage/0.4.0) | 95.4% (+0.4) | 97.1% (+0.1) | 352 (+13) |
| [0.3.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.3.0/docs/coverage/0.3.0) | 95.0% (+0.1) | 97.0% (+0.3) | 339 (+10) |
| [0.2.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.2.0/docs/coverage/0.2.0) | 94.9% (+2.3) | 96.7% (+1.8) | 329 (−1) |
| [0.1.0](https://github.com/ironsheep/PNut-Fusion/tree/v0.1.0/docs/coverage/0.1.0) | 92.6% | 94.9% | 330 |

## What the figures mean

- **Golden cases** are the test programs whose output, or error, must equal an expected file.
- **Language names** are the words and symbols of the language: instructions, operators, methods, constants. One is covered when a golden case that uses it passes.
- **Language forms** are the ways to write a name that give different code, covered in the same way.
- **Code** is the share of the compiler's own statements that the tests run.
- **OpenSpin's code** is the share of that reference compiler's lines that the P1 cases run.
- **Blocks with no test yet** are pieces of the compiler's code that a test could run and none does.
