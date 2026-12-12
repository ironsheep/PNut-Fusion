# The expected files of OBJ-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output. An empty `*.EXPECT-ABSENT` file says the corrected run does not
produce an artifact its golden holds. The run carries `corrects=<entry>` in `MANIFEST`, and the entry of
`../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.
`make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no expected
file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

The method classes are those of `../CON-tests/EXPECT-PROVENANCE.md`; this area's files are class H, written by hand
from the rule the entry states, except one of class V.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `dis_u16_wrap/top.loud.{stdout,exit}.EXPECT` | 8 | H | the entry: OpenSpin's runtime check, with the limit 64 KiB at most |
| `dis_u16_wrap/top.loud.binary.EXPECT-ABSENT` | 8 | H | as above |
| `nest_ok/top.loud.t.exit.EXPECT` | 2 | H | the entry: a report mode exits 0 when the program compiles |
| `incomment_leak/top.{binary.EXPECT,errout.EXPECT-ABSENT}` | 39 (D4) | V | the define written out by hand |
| `dis_list_full/top.errout.EXPECT` | 39 (D9) | H | the end of the text placed at the end of the object's own file |

### `incomment_leak/top.binary.EXPECT`

The run is `top.spin quiet`. `child1.spin`'s string `"{"` leaves OpenSpin's preprocessor in a comment it carries into
the next file, so `top.spin`'s `X` is not replaced. Each file's text starts outside any comment in the corrected run,
and `X` is `1`. The variant is `top.spin` with its line 2, `#define X 1`, made an empty line and `a.v + X` written
`a.v + 1`; the pinned binary compiles it, and its image is the expected image. The failed golden errout has an
`.EXPECT-ABSENT` file.

### `dis_list_full/top.errout.EXPECT`

The run is `top.spin quiet`. `top.spin`'s 283 lines include `chunk.spin`, two lines, on every odd line from 5 to 283,
and the error is at the end of the text. OpenSpin counts lines in the merged text and prints `top.spin(564:1)`; the
corrected run places the end of
the text at the end of the object's own file, after its last line, as it places the end of any file with no
`#include`: line 284, column 1. The rest is the golden's:

    top.spin(284:1) : error : List is too large
    Line:
    End Of File
    Offending Item: N/A

### `nest_ok/top.loud.t.exit.EXPECT`

The run is `top.spin tree` (`openspin -t top.spin`). The file holds `0`. The program compiles: its stdout golden is the
whole tree, sixteen files deep, with no error, and `-t` runs the plain compile, the runtime memory check included, so
the program compiles exactly when the plain compile writes an image (entry 2).

### `dis_u16_wrap/top.loud.{stdout,exit}.EXPECT`

The run is `top.spin` (`openspin top.spin`, loud). The top has four distinct children, `C1.spin` to `C4.spin`, each a
program of 20,012 bytes, so its program is 80,092 bytes, with no duplicate for the distiller to take out. OpenSpin
writes an image of 14,572 bytes, 80,092 modulo 65,536 plus the 16-byte header (`Program size is 14572 bytes` in the
golden stdout), its tables holding their offsets cut to 16 bits. The corrected run keeps the image whole, does not distil it, and holds it to OpenSpin's
runtime memory limit (`CompileSpin.cpp:369-372`), the EEPROM's size, 32 KiB by default, and never more than 64 KiB: it
needs `0x10 + 80,092 + 0 + 64` = 80,172 bytes, so `N = (80,172 − 32,768) >> 2 = 11,851`. The case's control,
`ctl3.spin` with three of the children, is OpenSpin's own error of this kind, and its golden
(`ctl3.loud.stdout.GOLD`, `ctl3.loud.exit.GOLD`) gives the form: the tree OpenSpin prints as it compiles, then the
error, each line ending in LF, and exit 1. So the stdout is

    Compiling...
    top.spin
    |-C1.spin
    |-C2.spin
    |-C3.spin
    |-C4.spin
    top.spin : error : Object exceeds runtime memory limit by 11851 longs.

the exit holds `1`, and the failed run writes no binary, so the binary golden has an `.EXPECT-ABSENT` file.
