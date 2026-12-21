# PNut-Fusion (PNuts) - OpenSpin Issues

Every issue we have found in OpenSpin, the open-source Propeller 1 compiler, and what PNut-Fusion does instead.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

The P1 compiler in PNut-Fusion (PNuts) began as a port of OpenSpin 1.00.81 (commit `d1991aa`), Parallax's open-source compiler for Spin and PASM. While porting it we tested OpenSpin against Parallax's own compiler, Propeller Tool, and against its own source, and we found the issues listed here. OpenSpin is no longer under active development, so they remain in it. We publish them so that anyone who uses OpenSpin knows where it goes wrong, and so that anyone who takes up its maintenance starts from every issue we found and a test that shows it.

Every issue but two is shown by a test case in this repository, under `testdata/p1`. The number of each issue is its entry in the maintainers' [defect ledger](testdata/p1/OPENSPIN-DEFECTS.md), which gives the cause in OpenSpin's source, the test cases that show it and the control cases that show the test can tell right from wrong. [P1](P1.md#where-pnut-fusion-differs-from-openspin) tells the same story from the other side: what PNuts does in each case, grouped by what you are doing.

## Table of Contents

On this Page:

- [Reading the list](#reading-the-list) - what each column says
- [The issues](#the-issues) - all 55, by ledger number
- [Seen, not settled](#seen-not-settled) - findings not yet shown to be wrong, or not shown to matter

Additional pages:

- [README](README.md) - what PNuts is and how to install it
- [P1](P1.md) - the P1 compiler, and where PNuts differs from OpenSpin
- [Comparison](Comparison.md#if-you-use-openspin) - the short version, if you use OpenSpin today
- [CommandLine](CommandLine.md#openspins-command-line) - `--openspin`, which reads a command line as OpenSpin does
- [Known Issues](KnownIssues.md) - known issues in PNuts itself
- [ChangeLog](CHANGELOG.md) - history of releases

## Reading the list

**Effect** says what the issue does to you:

- **Wrong image**: OpenSpin writes a program whose bytes are not the ones the source asks for, and says nothing.
- **Undefined behaviour**: OpenSpin reads or writes memory it does not own, or computes something its language leaves undefined or to the machine. It can crash, or give a result that changes from one machine, or one build of OpenSpin, to the next.
- **Refuses a valid program**: OpenSpin stops with an error on a program that is correct.
- **Accepts an invalid program**: OpenSpin compiles a program that Parallax's compiler refuses.
- **Wrong message or report**: the message, the report or the exit code says the wrong thing; the image is right.
- **None visible**: OpenSpin's source is wrong, but no output shows it.

**PNuts** says what PNut-Fusion does:

- **Corrected**: PNuts does the right thing, and where Parallax's compiler gives a definite answer in what it compiles or refuses, PNuts gives that one; the words of a message are PNuts' own. Under `--openspin` it keeps OpenSpin's command line and messages, but not the issue.
- **Kept**: the behaviour is Parallax's compiler's own, so PNuts keeps it, byte for byte.

The issues marked `-u` are in OpenSpin's unused method elimination. PNuts' `-u` is a removal of its own ([DeadCodeRemoval](DeadCodeRemoval.md)), and has none of them.

## The issues

| # | What you meet in OpenSpin | Effect | PNuts |
| --- | --- | --- | --- |
| [1][L1] | `-u`: a program that depends only on the order of its `OBJ` lines is rejected | Refuses a valid program | Corrected |
| [2][L2] | `-t`, `-s` and `-f` exit 1 on a program that compiles, and `-f` prints no list | Wrong message or report | Corrected |
| [3][L3] | `-u`: `obj#CONST` is rejected when the child, named with `.spin`, is removed | Refuses a valid program | Corrected |
| [4][L4] | `-u`: string bytes that look like a call are read as one, past the string's end | Undefined behaviour | Corrected |
| [5][L5] | `-u`: two child files with identical content are merged, and the program is rejected | Refuses a valid program | Corrected |
| [6][L6] | `-u`: the table of object names drifts, so the program is rejected or misread | Undefined behaviour | Corrected |
| [7][L7] | `-u`: a child 32 KiB or more from its parent crashes the compile | Undefined behaviour | Corrected |
| [8][L8] | an image of 64 KiB or more is written truncated, with exit code 0 | Wrong image | Corrected: refused with OpenSpin's own size message |
| [9][L9] | a child object of 32 KiB or more is read at a negative offset | Undefined behaviour | Corrected: compiles |
| [10][L10] | a bad child object is reported with the wrong name, cut short, and no position | Wrong message or report | Corrected |
| [11][L11] | a negative array size is accepted, and the next variable gets a negative offset | Accepts an invalid program | Corrected |
| [12][L12] | the local-variable message says 4096, where the limit is 8192 | Wrong message or report | Corrected: the message says 8192 |
| [13][L13] | a negative `_STACK` plus `_FREE` is accepted | Accepts an invalid program | Corrected |
| [14][L14] | documentation mode prints a negative size for an object of 32 KiB or more | Wrong message or report | Corrected |
| [15][L15] | documentation mode leaves a method's result names out | Wrong message or report | Corrected |
| [16][L16] | "Object exceeds 128k" is printed whatever the `-M` size | Wrong message or report | Corrected |
| [17][L17] | a `case` may have 256 lines, where Parallax's compiler allows 64, and blocks may nest deeper | Accepts an invalid program | Corrected |
| [18][L18] | a ninth level of nested blocks overruns the block stack and is miscompiled | Undefined behaviour | Corrected: refused at the ninth |
| [19][L19] | a 257th string constant in one method overruns the string table and corrupts the first | Undefined behaviour | Corrected: refused |
| [20][L20] | names, DAT label scopes and the `PUB`/`CON` list may be larger than Parallax's compiler allows, and a 256-character label overruns a buffer | Accepts an invalid program; undefined behaviour | Corrected |
| [21][L21] | a negative DAT source or destination is accepted, and the instruction is corrupted | Wrong image | Corrected: refused |
| [22][L22] | a negative `ORG` is accepted, and the words after it are corrupted | Wrong image | Corrected: refused. A negative `RES` that stays within the cog, and a negative `FIT`, still compile: Parallax's compiler reads both unsigned |
| [23][L23] | the message for an integer in a float expression, or the reverse, depends on which came first | Wrong message or report | Corrected |
| [24][L24] | a float literal beyond 3.4e38 is taken as infinity | Accepts an invalid program | Corrected: refused |
| [25][L25] | a constant divide by zero gives an undefined result | Undefined behaviour | Corrected: "Divide by zero" |
| [26][L26] | the constant `**` loses the carry into the high word | Wrong image | Corrected |
| [27][L27] | a constant shift or rotate by 32 or more gives a result that depends on the machine | Undefined behaviour | Corrected: the count is taken modulo 32 |
| [28][L28] | a constant float too large, or a float converted to an integer out of range, gives a result that depends on the machine | Undefined behaviour | Corrected: "Floating-point overflow" |
| [29][L29] | source is read through the host's plain `char`, so a directive on line 1 and bytes above `$7F` read differently from one machine to the next | Undefined behaviour | Corrected |
| [30][L30] | `%2` is called an invalid double-binary number | Wrong message or report | Corrected |
| [31][L31] | `4294967296` to `4294967299` wrap to 0 to 3 | Accepts an invalid program | Corrected: "Constant exceeds 32 bits" |
| [32][L32] | columns on line 1 are one too small, and an indented block designator there is accepted | Wrong message or report; accepts an invalid program | Corrected |
| [33][L33] | an `-M` value of 4294967296 or more keeps its low 32 bits, or what the C library makes of it | Undefined behaviour | Corrected: refused |
| [34][L34] | an output file that cannot be written is not reported, and the exit code is 0 | Wrong message or report | Corrected |
| [35][L35] | a UTF-8 file that ends in a truncated character is read past the end of its buffer | Undefined behaviour | Corrected |
| [36][L36] | `-o -D` reads `-D` both as the file name and as a define | Wrong message or report | Corrected |
| [37][L37] | a source path of 256 characters or more overruns a buffer | Undefined behaviour | Corrected: no such limit |
| [38][L38] | `-u -t` prints only the top file | Wrong message or report | Corrected |
| [39][L39] | the preprocessor: thirteen issues, from macros switched off by a `{` in a string to a file that includes itself | Wrong image; wrong message or report; undefined behaviour for an include of one byte | Corrected |
| [40][L40] | a constant expression with more than 32 operators waiting on one term overruns an array, and one with 11 to 16 values waiting is refused | Undefined behaviour; refuses a valid program | Corrected |
| [41][L41] | an expression stack is read one slot before its start | None visible | Corrected |
| [42][L42] | data after a `res` in DAT is placed as if the `res` space did not exist ([OpenSpin issue #42](https://github.com/parallaxinc/OpenSpin/issues/42)) | Parallax's compiler does the same | Kept |
| [43][L43] | a local array sized by a child object's constant is "Undefined symbol" ([OpenSpin issue #30](https://github.com/parallaxinc/OpenSpin/issues/30)) | Parallax's compiler does the same | Kept |
| [44][L44] | `-u` prints a preprocessor message twice, and warns that a name is redefined ([OpenSpin issue #37](https://github.com/parallaxinc/OpenSpin/issues/37)) | Wrong message or report | Corrected |
| [45][L45] | `ina` as a destination (`test ina, x`) is assembled with no message ([OpenSpin issue #43](https://github.com/parallaxinc/OpenSpin/issues/43)) | Parallax's compiler does the same | Kept |
| [46][L46] | `-d -v` can append the tail of another object's documentation | Wrong message or report | Corrected |
| [47][L47] | a name can be lost when another name with a different hash key falls between two with the same key | Refuses a valid program; wrong listing | Corrected |
| [48][L48] | the constant `^^` of a value with its top bit set gives 0 | Wrong image | Corrected |
| [49][L49] | constant float arithmetic and `float()` round a tie to even, where Parallax's compiler does not | Wrong image | Corrected |
| [50][L50] | a float literal is read as the nearest float, where Parallax's compiler reads it differently | Wrong image | Corrected |
| [51][L51] | `round` of a negative float truncates toward zero after adding a half | Wrong image | Corrected |
| [52][L52] | a float below the smallest normal float is rounded to nearest, where Parallax's compiler drops the bits | Wrong image | Corrected |
| [53][L53] | a file name written as constants accepts DEL and reads a constant above 255 as its low byte | Accepts an invalid program | Corrected: "Invalid filename character" |
| [54][L54] | the constant `><` by more than 32 reads copies of the sign | Wrong image | Corrected |
| [55][L55] | an object with children is loaded again after them, so its messages are printed twice and its files counted twice | Wrong message or report | Corrected; `--openspin` keeps OpenSpin's behaviour |

Issues 37 and 55 have no test case in `testdata/p1`; their ledger entries say how each is shown by hand.

## Seen, not settled

These are recorded too, but are not entries: none is yet shown to give a wrong result, or none has an answer from Parallax's compiler to judge it by.

- **A label-only line takes its type from the line before it.** Another compiler, Spin Tools, reads such lines differently. Which is right waits for a run of Parallax's compiler. ([Not entered](testdata/p1/OPENSPIN-DEFECTS.md#not-entered))
- **A `byte 1,` in DAT is read out of range in the first pass**, though the compile still fails correctly in the next one, and one clean-up routine frees nothing. No output shows either. ([Not entered](testdata/p1/OPENSPIN-DEFECTS.md#not-entered))
- **A two-byte relative address can wrap at 15 bits.** No program has been shown to give a wrong image from it. ([Not entered](testdata/p1/OPENSPIN-DEFECTS.md#not-entered))
- **An object may not be named `enc`.** OpenSpin refuses `enc : "child"` with "Expected a unique object name", because `enc` is in its table of instructions, and accepts the same program with any other name. PNuts refuses it too. Whether Parallax's compiler refuses it waits for a run.

---

> If you like my work and/or this has helped you in some way then feel free to help me out for a couple of :coffee:'s or :pizza: slices or support my work by contributing at Patreon!
>
> [![coffee](https://www.buymeacoffee.com/assets/img/custom_images/black_img.png)](https://www.buymeacoffee.com/ironsheep) &nbsp;&nbsp; -OR- &nbsp;&nbsp; [![Patreon](https://raw.githubusercontent.com/ironsheep/PNut-Fusion/main/docs/images/patreon.png)](https://www.patreon.com/IronSheep?fan_landing=true)[Patreon.com/IronSheep](https://www.patreon.com/IronSheep?fan_landing=true)

---

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code. See [BUILD-RUN](BUILD-RUN.md#preparing-a-pull-request)

## Disclaimer and Legal

Parallax, Propeller Spin, and the Parallax and Propeller Hat logos are trademarks of Parallax Inc., dba Parallax Semiconductor

---

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg

[Issues-shield]: https://img.shields.io/github/issues/ironsheep/PNut-Fusion.svg

[go-badge]: https://img.shields.io/github/go-mod/go-version/ironsheep/PNut-Fusion

[L1]: testdata/p1/OPENSPIN-DEFECTS.md#1--u-rejects-a-valid-program-that-depends-only-on-obj-order
[L2]: testdata/p1/OPENSPIN-DEFECTS.md#2--t--s-and--f-exit-1-on-a-program-that-compiles--f-never-prints-its-list
[L3]: testdata/p1/OPENSPIN-DEFECTS.md#3--u-keeps-a-call-to-a-child-constant-spelled-with-the-object-suffix-out-of-the-usage-scan-then-rejects-it
[L4]: testdata/p1/OPENSPIN-DEFECTS.md#4--u-string-scan-runs-past-a-strings-end-ub-crash
[L5]: testdata/p1/OPENSPIN-DEFECTS.md#5--u-treats-two-files-with-identical-images-as-one-object
[L6]: testdata/p1/OPENSPIN-DEFECTS.md#6--u-index-drift-in-the-object-name-table-ub
[L7]: testdata/p1/OPENSPIN-DEFECTS.md#7--u-crash-when-a-child-sits-32768-bytes-or-more-from-its-parent-ub
[L8]: testdata/p1/OPENSPIN-DEFECTS.md#8-an-image-of-64-kib-or-more-is-truncated-silently-rc-0
[L9]: testdata/p1/OPENSPIN-DEFECTS.md#9-a-child-of-32-kib-or-more-is-read-at-a-negative-offset-ub
[L10]: testdata/p1/OPENSPIN-DEFECTS.md#10-a-bad-object-name-is-reported-with-the-wrong-name-and-position
[L11]: testdata/p1/OPENSPIN-DEFECTS.md#11-negative-array-sizes-are-accepted
[L12]: testdata/p1/OPENSPIN-DEFECTS.md#12-the-message-says-4096-where-the-limit-is-8192
[L13]: testdata/p1/OPENSPIN-DEFECTS.md#13-negative-_stack-is-accepted
[L14]: testdata/p1/OPENSPIN-DEFECTS.md#14-doc-mode-prints-negative-sizes
[L15]: testdata/p1/OPENSPIN-DEFECTS.md#15-doc-mode-drops-result-names
[L16]: testdata/p1/OPENSPIN-DEFECTS.md#16-the-128-kib-message-is-printed-for-any--m-size
[L17]: testdata/p1/OPENSPIN-DEFECTS.md#17-a-case-may-have-256-lines-where-parallaxs-compiler-allows-64-and-the-block-stack-is-larger
[L18]: testdata/p1/OPENSPIN-DEFECTS.md#18-a-ninth-block-level-overruns-the-block-stack-ub-before-the-limit-error-at-the-tenth
[L19]: testdata/p1/OPENSPIN-DEFECTS.md#19-the-257th-string-overruns-the-string-table-ub
[L20]: testdata/p1/OPENSPIN-DEFECTS.md#20-names-and-tables-are-larger-than-parallaxs-compiler-allows-and-a-256-character-label-overruns-symbolbackup-ub
[L21]: testdata/p1/OPENSPIN-DEFECTS.md#21-negative-dat-operands-are-accepted
[L22]: testdata/p1/OPENSPIN-DEFECTS.md#22-a-negative-org-is-accepted
[L23]: testdata/p1/OPENSPIN-DEFECTS.md#23-float-and-integer-messages-are-crossed
[L24]: testdata/p1/OPENSPIN-DEFECTS.md#24-a-float-literal-beyond--34e38-is-accepted-ub-conversion
[L25]: testdata/p1/OPENSPIN-DEFECTS.md#25-constant-divide-by-zero-ub
[L26]: testdata/p1/OPENSPIN-DEFECTS.md#26-constant--loses-its-carry
[L27]: testdata/p1/OPENSPIN-DEFECTS.md#27-constant-shift-and-rotate-counts-of-32-or-more-ub
[L28]: testdata/p1/OPENSPIN-DEFECTS.md#28-float-to-integer-out-of-range-and-the-sign-of-nan-ub
[L29]: testdata/p1/OPENSPIN-DEFECTS.md#29-plain-char-signedness
[L30]: testdata/p1/OPENSPIN-DEFECTS.md#30-the-2-message
[L31]: testdata/p1/OPENSPIN-DEFECTS.md#31-4294967296-wraps
[L32]: testdata/p1/OPENSPIN-DEFECTS.md#32-line-1-columns-and-indentation
[L33]: testdata/p1/OPENSPIN-DEFECTS.md#33--m-value-overflow-ub
[L34]: testdata/p1/OPENSPIN-DEFECTS.md#34-an-unwritable-output-file-is-silent
[L35]: testdata/p1/OPENSPIN-DEFECTS.md#35-utf-8-decode-reads-past-the-buffer-ub
[L36]: testdata/p1/OPENSPIN-DEFECTS.md#36--o--d-parsing
[L37]: testdata/p1/OPENSPIN-DEFECTS.md#37-strcpy-overruns-ub
[L38]: testdata/p1/OPENSPIN-DEFECTS.md#38--u--t-shows-only-the-top-file
[L39]: testdata/p1/OPENSPIN-DEFECTS.md#39-the-preprocessor-defects-d2-d15
[L40]: testdata/p1/OPENSPIN-DEFECTS.md#40-expression-limits-more-than-32-pending-operators-overrun-savedop32-ub-and-ten-values-are-held-where-parallaxs-compiler-holds-sixteen
[L41]: testdata/p1/OPENSPIN-DEFECTS.md#41-mathstack-1-out-of-bounds-exempt-goldens-kept
[L42]: testdata/p1/OPENSPIN-DEFECTS.md#42-data-after-a-res-in-dat-is-placed-as-if-the-res-space-did-not-exist-upstream-42---original
[L43]: testdata/p1/OPENSPIN-DEFECTS.md#43-a-local-array-sized-by-a-child-constant-is-undefined-symbol-upstream-30---original
[L44]: testdata/p1/OPENSPIN-DEFECTS.md#44--u-prints-preprocessor-messages-twice-upstream-37-remainder---defect
[L45]: testdata/p1/OPENSPIN-DEFECTS.md#45-ina-as-a-destination-test-ina-x-is-accepted-silently-upstream-43---original
[L46]: testdata/p1/OPENSPIN-DEFECTS.md#46--d--v-prints-another-objects-leftover-documentation---defect
[L47]: testdata/p1/OPENSPIN-DEFECTS.md#47-a-name-of-another-hash-key-between-two-names-of-one-key-hides-the-older-one---defect
[L48]: testdata/p1/OPENSPIN-DEFECTS.md#48--of-an-integer-reads-its-operand-signed---new
[L49]: testdata/p1/OPENSPIN-DEFECTS.md#49-float-arithmetic-and-float-round-to-even-in-ieees-arithmetic---new
[L50]: testdata/p1/OPENSPIN-DEFECTS.md#50-a-float-literal-is-read-as-the-nearest-float-through-a-double---new
[L51]: testdata/p1/OPENSPIN-DEFECTS.md#51-round-adds-a-half-in-single-precision-and-truncates-toward-zero---new
[L52]: testdata/p1/OPENSPIN-DEFECTS.md#52-a-float-below-the-smallest-normal-float-rounds-to-nearest---new
[L53]: testdata/p1/OPENSPIN-DEFECTS.md#53-a-filename-character-is-judged-by-its-low-byte-and-del-is-accepted---new
[L54]: testdata/p1/OPENSPIN-DEFECTS.md#54--past-32-reads-copies-of-the-sign---new
[L55]: testdata/p1/OPENSPIN-DEFECTS.md#55-an-object-with-children-is-loaded-again-after-them-its-messages-are-told-twice-and-its-files-opened-twice---new
