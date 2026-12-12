# The expected files of PREPROC-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output, or for a run that has no golden, because OpenSpin's output rests
on undefined or implementation-defined behaviour (`no-golden=<entry>`), in its place. An empty `*.EXPECT-ABSENT` file
says the corrected run does not produce an artifact its golden holds. The run carries `corrects=<entry>` in
`MANIFEST`, and the entry of `../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied
from PNut-Fusion's output. `make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens
where it has no expected file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

The method classes are those of `../CON-tests/EXPECT-PROVENANCE.md`. A class V file is the pinned binary's output for
a variant of the case's source, written out below, captured by `p1gold` from a scratch corpus; the variants are not
committed.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `directive_line1/control.loud.s.exit.EXPECT` | 2 | H | the entry: a report mode exits 0 when the program compiles |
| `warning_twice_unused/top.loud.u.stderr.EXPECT` | 44 | G | the control, `warning_twice_unused/top.loud.stderr.GOLD` |
| `first_line_directive/top.binary.EXPECT` | 29 | V | the line-1 directive done by hand |
| `directive_line1/top.loud.s.stdout.EXPECT` | 29 | V | the line-1 directive done by hand; the same as the control's stdout |
| `directive_line1/top.loud.s.exit.EXPECT` | 2, 29 | H | the entry: a report mode exits 0 when the program compiles |
| `latin1_first_byte/top.errout.EXPECT` | 29 | C | the pinned binary on an unsigned-`char` host |
| `utf16_odd/top.binary.EXPECT` | 29 | C | the pinned binary on an unsigned-`char` host |
| `brace_string/top.{binary.EXPECT,errout.EXPECT-ABSENT}` | 39 (D2) | V | the macro written out by hand |
| `linecomment_brace/top.{binary.EXPECT,errout.EXPECT-ABSENT}` | 39 (D3) | V | the macro written out by hand |
| `crlf_define/top.errout.EXPECT` | 39 (D5) | G | the line `crlf_control` gives the same error |
| `utf16_nobom/top.{binary.EXPECT,errout.EXPECT-ABSENT}` | 39 (D6) | V | the same text with its mark, `utf16_control` |
| `include_2byte/top.errout.EXPECT` | 39 (D8, D9) | G | the file's two bytes read once; the error in the included file's own line |
| `include_1byte/top.errout.EXPECT` | 39 (D8, D9) | V, then G | the included file with a byte order mark before its one byte; the error in its own line |
| `only_newline/top.errout.EXPECT` | 39 (D8) | V | the file with a byte order mark before its newline |
| `include_3byte_control/top.errout.EXPECT` | 39 (D9) | G | the error in the included file's own line |
| `include_basic/top.stderr.EXPECT` | 39 (D12) | H | OpenSpin's own "Unable to open file" text (`preprocess.cpp:328`) |
| `underscore_macro/top.{binary.EXPECT,errout.EXPECT-ABSENT}` | 39 (D13) | V | the macro written out by hand |

### `directive_line1/control.loud.s.exit.EXPECT` and `top.loud.s.exit.EXPECT`

The runs are `control.spin symbols` and `top.spin symbols` (`openspin -s`). Each file holds `0`. `-s` runs the plain
compile, the runtime memory check included, and skips only the composing of the image, so the program compiles exactly
when the plain compile writes an image; the stdout, `control.loud.s.stdout.GOLD` and `top.loud.s.stdout.EXPECT`,
holds the symbols with no error.

### `warning_twice_unused/top.loud.u.stderr.EXPECT`

The run is `top.spin unused` (`openspin -u top.spin`), whose golden stderr holds the `#warning` line twice, once for
each of `-u`'s two compiles. The file is the golden with the second line deleted, one line ending in LF, which is the
stderr of the run without `-u`, `top.loud.stderr.GOLD`, byte for byte:

    top.spin:3: warning: #warning:  the preprocessor reports this line

The run's stdout, binary and exit are held to their goldens, which the repeat does not reach.

### The variants of entry 29

The line-1 directive is done by hand and its line kept as an empty line, so the lines keep their numbers:

- `first_line_directive`: `#define X 1` made an empty line, and `v = X` written `v = 1`.
- `directive_line1`: `#define LIMIT 10` made an empty line, and `x = LIMIT` written `x = 10`. The stdout is
  `CON, x, 10` and `PUB, main, 0, 0`, the control's own.

### The variants of entry 39

- `brace_string`, `linecomment_brace`: `return X` written `return 1`, the value `#define X 1` gives it. The brace in the
  string or the `'` comment is kept, and opens no comment in the corrected run.
- `underscore_macro`: `v = _X` written `v = 1`.
- `utf16_nobom`: the variant is `utf16_control`, the same text with the UTF-16LE byte order mark; its golden image is
  the expected image.
- `include_1byte`: `one.spin` is the byte `5` with a UTF-8 byte order mark before it, which the pinned binary reads
  with no read before the buffer. It prints `top.spin(5:1) : error : Expected a unique constant name or "#"`, the
  line `5PUB main` (the included file's last line has no line end, so the includer's next line runs on, as with any
  included file), item `5`. D9 then places the error in the included file's own line: `one.spin(1:1)`.
- `only_newline`: `top.spin` is the UTF-8 byte order mark and a newline. The pinned binary prints
  `top.spin(2:1) : error : No PUB routines found` at the end of the file.

### The class G files of entry 39

- `crlf_define`: the golden with `(6:7)` made `(5:7)`; `crlf_control` has the same error at `(5:7)`.
- `include_2byte`: the golden is `top.spin(5:1)`, the line `55`, item `55`: the two-byte file `5` and a newline was
  read with its first byte twice. Read once, the file is the line `5`, line 1 of `two.spin`: `two.spin(1:1)`, the line
  `5`, item `5`, as the control `include_3byte_control` reads its `5`.
- `include_3byte_control`: the golden with `top.spin(5:1)` made `three.spin(1:1)`, the error's line in the included
  file.

### `include_basic/top.stderr.EXPECT`

The run is `top.spin quiet`. `top.spin` includes `missing.spin` on its line 4, which is not there. The corrected run
says so on stderr, in the form of OpenSpin's preprocessor messages, and goes on; its image keeps the golden:

    top.spin:4: error: Unable to open file missing.spin
