# The expected files of SPIN-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output, or for a run that has no golden, because OpenSpin's output rests
on undefined behaviour (`no-golden=<entry>`), in its place. An empty `*.EXPECT-ABSENT` file says the corrected run does
not produce an artifact its golden holds. The run carries `corrects=<entry>` in `MANIFEST`, and the entry of
`../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.
`make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no expected
file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

The method classes are those of `../CON-tests/EXPECT-PROVENANCE.md`; this area's files are class H, written by hand
from the rule the entry states.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `local_array_negative/top.errout.EXPECT` | 11, 32 | H | the local counterpart of Parallax's VAR answer (batch 2); OpenSpin's own limit error; line 1's column counted as line 2's (`../EXCEPT-tests/first_line_column`) |
| `local_array_negative/top.binary.EXPECT-ABSENT` | 11 | H | as above |
| `nest_9_if_next_wrong/top.errout.EXPECT` | 18 | H | Parallax, batch 1, and OpenSpin's own limit error |
| `case_256_ok/top.errout.EXPECT`, `top.binary.EXPECT-ABSENT` | 17 | H | the entry: a case has at most 64 case lines, and the 65th is refused; the same error as `../EXCEPT-tests/case_257` |

The Parallax batches are the sources and images Propeller Tool v2.9.3 compiled on Windows
(`dist/WIndows-Runs-batch-001` to `-003` in the maintainers' working tree; not committed).

### The class H errouts

Each is written by hand in OpenSpin's error form (`CompileSpin.cpp:148-185`): `top.spin(<line>:<column>) : error :
<text>`, then `Line:`, the source line, and `Offending Item: <item>`, each ending in LF. Each run is `top.spin quiet`.

`local_array_negative` declares `PUB main | a[-1], b` on line 1. The error is the local-variable limit's, placed and
blamed as OpenSpin places and blames it for a count past the top, `../EXCEPT-tests/local_array_too_big`
(`PUB main | a[8193]`, golden `(1:13)`, blamed on the count). Both counts start at the same column of line 1, whose
columns OpenSpin prints one low; with entry 32 corrected the column is one higher, `(1:14)`, as on any other line. The
text is the one entry 12 corrects.

`nest_9_if_next_wrong` carries `no-golden=18`: OpenSpin compiles its ninth nested block past its tables. The corrected
error is OpenSpin's own limit error at the ninth block, blaming the keyword that opens it, as the pinned binary blames
the IF that opens the tenth in `../EXCEPT-tests/nest_if_10`.

| Expected file | First line | Line | Item |
| --- | --- | --- | --- |
| `local_array_negative/top.errout.EXPECT` | `top.spin(1:14) : error : Limit of 8192 local variables exceeded` | `PUB main \| a[-1], b` | `-1` |
| `nest_9_if_next_wrong/top.errout.EXPECT` | `top.spin(10:12) : error : Limit of 8 nested blocks exceeded` | `           if x` | `if` |

The failed runs write no image: `local_array_negative`'s and `case_256_ok`'s binary goldens have an `.EXPECT-ABSENT`
file, and `nest_9_if_next_wrong` has no golden.

`case_256_ok` has a value on each line from line 3: the 65th, `65` on line 67 at column 5, is refused with
`top.spin(67:5) : error : Limit of 64 cases exceeded`, the line `    65: x := 65` and the item `65`.
