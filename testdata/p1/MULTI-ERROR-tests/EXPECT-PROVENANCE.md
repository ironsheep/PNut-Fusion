# The expected files of MULTI-ERROR-tests

Each `*.errlist.EXPECT` file in this area holds the list of errors PNut-Fusion's compiler must report for a case whose
OpenSpin chain places them wrongly, beside the `*.errlist.GOLD` that keeps the places OpenSpin printed. The run carries
`corrects=39` in `MANIFEST`, the one ledger mark a multi-error run may carry, and entry 39 of `../OPENSPIN-DEFECTS.md`
(D9) says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.

`make regress` holds PNut-Fusion's compiler to each expected list, with and without `-u`; `make regress-p1-ref` holds
OpenSpin's chain to the gold. Both, and the compiler-free check of the area, first hold the expected list to the gold:
the same errors in the same order with the same texts, each at the place in the source of the gold's error, which is the
place of the step that answers it. The place in the source is read from the case's files the way OpenSpin numbers them
(`internal/regress/multierror_include.go`): an `#include` line is one line of the text and the included file's lines
follow it, so an error in the included file, and an error of the includer after the `#include`, is printed at its line in
that text, with the includer's name. An error before any `#include` keeps its place.

The method classes are those of `../CON-tests/EXPECT-PROVENANCE.md`.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `include_file/top.errlist.EXPECT` | 39 (D9) | G | each error's own line, as `../EXCEPT-tests/include_lineno` places it |

### `include_file/top.errlist.EXPECT`

The run is `top.spin quiet`. `top.spin` includes `inc.spin` on its line 4; `inc.spin` has four lines, so OpenSpin's text
is `top.spin` lines 1 to 4, `inc.spin` lines 1 to 4 as lines 5 to 8, and `top.spin` lines 5 to 8 as lines 9 to 12. The
gold is the chain's, as OpenSpin printed each error:

    top.spin:11:error:Expected an expression term
    top.spin:7:error:Expected an expression term
    top.spin:8:error:Expected an expression term

The file is the gold with each place made the line it stands for: `top.spin:11` made `top.spin:7` (the top's own line
after the `#include`, as `include_lineno`'s `(7:7)` is made `(4:7)`), `top.spin:7` made `inc.spin:3`, and `top.spin:8`
made `inc.spin:4`. These are the places of the case's three steps, in order:

    top.spin:7:error:Expected an expression term
    inc.spin:3:error:Expected an expression term
    inc.spin:4:error:Expected an expression term
