# The expected files of VAR-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output. An empty `*.EXPECT-ABSENT` file says the corrected run does not
produce an artifact its golden holds. The run carries `corrects=<entry>` in `MANIFEST`, and the entry of
`../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.
`make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no expected
file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

The method classes are those of `../CON-tests/EXPECT-PROVENANCE.md`; this area's files are class H, written by hand
from the rule the entry states.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `var_negative_count/top.errout.EXPECT` | 11 | H | Parallax, batch 2 |
| `var_negative_count/top.binary.EXPECT-ABSENT` | 11 | H | Parallax, batch 2 |

The Parallax batches are the sources and images Propeller Tool v2.9.3 compiled on Windows
(`dist/WIndows-Runs-batch-001` to `-003` in the maintainers' working tree; not committed). Parallax's compiler refuses
`long a[-1]` with the error of too much variable space; the message text is OpenSpin's own for that error.

### `var_negative_count/top.errout.EXPECT`

The run is `top.spin quiet`. The file is written by hand in OpenSpin's error form (`CompileSpin.cpp:148-185`), each
line ending in LF, and is placed and blamed as OpenSpin places and blames the same error for a count past the top of
the range, `../EXCEPT-tests/var_count_too_big` (`byte a[32769]` on line 2, `(2:10)`, blamed on the count):

    top.spin(2:10) : error : Too much variable space is declared
    Line:
      long a[-1]
    Offending Item: -1

The failed run writes no image, so the binary golden has an `.EXPECT-ABSENT` file.
