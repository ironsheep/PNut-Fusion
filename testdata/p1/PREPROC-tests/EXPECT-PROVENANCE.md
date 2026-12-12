# The expected files of PREPROC-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output. The run carries `corrects=<entry>` in `MANIFEST`, and the entry
of `../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.
`make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no expected
file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

The method classes are those of `../CON-tests/EXPECT-PROVENANCE.md`.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `directive_line1/control.loud.s.exit.EXPECT` | 2 | H | the entry: a report mode exits 0 when the program compiles |
| `warning_twice_unused/top.loud.u.stderr.EXPECT` | 44 | G | the control, `warning_twice_unused/top.loud.stderr.GOLD` |

### `directive_line1/control.loud.s.exit.EXPECT`

The run is `control.spin symbols` (`openspin -s control.spin`). The file holds `0`. `-s` runs the plain compile, the
runtime memory check included, and skips only the composing of the image, so the program compiles exactly when the
plain compile writes an image; the run's stdout golden, `control.loud.s.stdout.GOLD`, holds the symbols with no error.
The case's other run, `top.spin symbols`, carries `no-golden=29` and is not corrected here.

### `warning_twice_unused/top.loud.u.stderr.EXPECT`

The run is `top.spin unused` (`openspin -u top.spin`), whose golden stderr holds the `#warning` line twice, once for
each of `-u`'s two compiles. The file is the golden with the second line deleted, one line ending in LF, which is the
stderr of the run without `-u`, `top.loud.stderr.GOLD`, byte for byte:

    top.spin:3: warning: #warning:  the preprocessor reports this line

The run's stdout, binary and exit are held to their goldens, which the repeat does not reach.
