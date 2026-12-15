# The expected files of CON-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output, or for a run that has no golden, because OpenSpin's output rests
on undefined behaviour (`no-golden=<entry>`), in its place. The run carries `corrects=<entry>` in `MANIFEST`, and the entry
of `../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's
output. `make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no
expected file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

A file is derived by one of these methods, named by its letter below:

| Class | Method |
| --- | --- |
| P | the bytes the Parallax Propeller Tool v2.9.3 wrote for the same source, whole |
| G | the golden, patched by a rule the entry states |
| R | written over many runs from a rule the entry states |
| H | written by hand from the rule the entry states |
| V | the pinned OpenSpin (`dist/ref/openspin`, built by `make p1-tools`) run on a variant of the source written out in the ledger entry, which avoids the defect |
| C | the pinned OpenSpin's own output, where the entry shows it is already the corrected result |

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `hash_bucket_hidden/top.loud.v.stdout.EXPECT` | 47 | V | OpenSpin's own look-up (`Utilities.h:189`, `SymbolEngine.cpp:342-386`), and the control `hash_bucket_hidden_ctl` |
| `con_int_fold_e26/top.binary.EXPECT` | 26 | P | Parallax, batch 1 `e26-scale-carry` |
| `con_ctl/top.v.binary.EXPECT` | 26 | G | Parallax, batch 1 `e26-scale-carry` |
| `con_int_fold/top.binary.EXPECT` | 48 | G | Parallax, batch 3 `01-int-fold-ordinary` and `02-int-fold-edges` |
| `float_values/top.binary.EXPECT` | 49, 50, 51, 52 | G | Parallax, batch 6 `01-values` |
| `con_float_fold/top.errout.EXPECT`, `top.binary.EXPECT-ABSENT` | 28 | H | the entry: a float division by zero is an overflow, in OpenSpin's text |
| `float_double_normal/top.v.errout.EXPECT`, `top.v.binary.EXPECT-ABSENT` | 50 | H | the entry: a written exponent past 255 is refused, with OpenSpin's own range error |
| `con_int_fold_e27/top.binary.EXPECT` | 27 | P | Parallax, batch 2 `01-e27-shift-counts` |
| `rotate_ops_e27/top.loud.v.{binary,exit,stdout}.EXPECT` | 27 | C | the entry: the pinned binary takes counts mod 32 |
| `con_float_fold_e28/top.errout.EXPECT` | 28 | H | Parallax, batch 2 `02-e28-float-to-int` |
| `con_float_fold_e24/top.errout.EXPECT` | 24 | H | OpenSpin's own range error |
| `float_double_normal_e24/top.v.errout.EXPECT` | 24 | H | OpenSpin's own range error |
| `numbers_lists_e24/top.loud.v.{stdout,exit}.EXPECT` | 24 | H | OpenSpin's own range error |
| `con_int_fold_e25/top.errout.EXPECT` | 25 | H | OpenSpin's own, unused `error_dbz` |
| `div_zero/top.v.errout.EXPECT` | 25 | H | OpenSpin's own, unused `error_dbz` |
| `con_int_fold_e40/top.errout.EXPECT` | 40 | H | OpenSpin's own `error_eitc`, at the size of its `savedOp[32]` |
| `con_int_fold_e54/top.binary.EXPECT` | 54 | G | Parallax, batch 6 `01-values` |
| `numbers_lists/top.loud.v.{stdout,exit}.EXPECT`, `top.loud.v.binary.EXPECT-ABSENT` | 31 | H | OpenSpin's own range error |
| `stack_negative/top.errout.EXPECT` | 13 | H | the entry: a negative sum is over the limit when compared unsigned, so the text is the limit's own, as `../EXCEPT-tests/stack_too_big` has it |
| `info_overflow/top.errout.EXPECT`, `top.binary.EXPECT-ABSENT` | 20 | H | the entry: a list of 0x2000 bytes, a name and five bytes for each constant; the value's element is blamed as in `../EXCEPT-tests/util_pubcon_value` |
| `sym_256_ok/top.v.errout.EXPECT`, `top.v.binary.EXPECT-ABSENT` | 20 | H | the entry: a name has at most 30 characters, and the error blames its first 31 |
| `block_line1_space/top.v.errout.EXPECT`, `top.v.binary.EXPECT-ABSENT` | 32 | H | the control `line1col/line2_space.errout.GOLD`, the same line refused on line 2 at `(2:2)` |

The Parallax batches are the sources and images Propeller Tool v2.9.3 compiled on Windows
(`dist/WIndows-Runs-batch-001` to `-003` and `-006` in the maintainers' working tree; not committed). The batch sources of
`con_int_fold_e26`, `con_int_fold_e27` and `con_float_fold_e28` are the case's `top.spin` byte for byte but for their
line ends, which are CR LF; the pinned OpenSpin makes the same image from either form of the first two, so the line
ends do not reach the bytes. The batch 3 sources are other files, which hold the expressions of `con_int_fold` and
`con_float_fold` line for line; a class G file of those cases is compared with them by expression text.

A class G image is the golden with the named longs replaced. A DAT long of these cases sits at image offset
`24 + 4 * k`, where `k` counts the `long` lines of the DAT block from 0, and is little-endian. The checksum byte at
offset 5 is then set so the bytes of the image sum to what the golden's sum to (`$14` modulo 256): the old checksum
less the change in the sum of the other bytes. Every long a class G file leaves alone was compared with Parallax's
long for the same expression text, and is equal, unless the table of its file says otherwise.

### `hash_bucket_hidden/top.loud.v.stdout.EXPECT`

The run is `top.spin listing` (`openspin -v top.spin`). OpenSpin loses `Q25AEA` in its second CON pass, because
`Z1006` lies in its hash bucket between it and `Q6HAAA`, which shares its key, and defines it twice. The corrected
listing defines each name once.

The variant is the case's `top.spin` with `Z1006` renamed `Z1060`, in both places it appears; its text is in entry 47
of the ledger. `Z1060` holds the same five bytes as `Z1006` in another order, and its hash key, `$D50C59B2`, puts it in
bucket 6578 of 8192, away from the bucket of `Q25AEA` and `Q6HAAA` (4186). Since the bytes are the same, every size,
count and checksum the listing prints is the one the case's own corrected listing has; only the name's text differs.

The expected file is the variant's stdout from the pinned OpenSpin less its banner, which is the golden the corpus
capture (`internal/tools/p1gold`) writes for that run, with two lines then written back to the case's name:

| Line | Variant | Expected file |
| --- | --- | --- |
| 6 | `TYPE: 43   VALUE: 00000005 (00000000)   NAME: Z1060` | `TYPE: 43   VALUE: 00000005 (00000000)   NAME: Z1006` |
| 19 | `0020- 01 00 00 00 5A 31 30 36 30 10 05 00 00 00 51 36   ....Z1060.....Q6` | `0020- 01 00 00 00 5A 31 30 30 36 10 05 00 00 00 51 36   ....Z1006.....Q6` |

The run's binary and exit are held to their goldens: the variant's image and exit code are byte for byte the case's.

To derive the file again: make a scratch corpus holding a copy of `../REFERENCE` and a `CON-tests` area whose
`MANIFEST` names one case, `hash_bucket_hidden`, with `file top.spin` and `run top.spin listing`, and whose
`hash_bucket_hidden/top.spin` is the variant. Capture it with
`go run ./internal/tools/p1gold -corpus <scratch corpus> -work <case-sensitive folder> -area CON-tests`, and write
`Z1060` back as `Z1006` on the two lines above of the `top.loud.v.stdout.GOLD` it writes. The result equals the
committed file byte for byte.

### `con_int_fold_e26/top.binary.EXPECT`

The run is `top.spin quiet`. The file is Parallax's `top.binary` for batch 1
`tier1-open-questions/e26-scale-carry/con_int_fold_e26`, whole: 56 bytes, the seven products of entry 26 at offsets
`$18` to `$30`. Its other bytes equal the golden's but the checksum.

### `con_ctl/top.v.binary.EXPECT`

The run is `top.spin listing quiet`. The golden with one long replaced:

| Line | Expression | Offset | Golden | Expected file |
| --- | --- | --- | --- | --- |
| 15 | `$ffff0000 ** $ffff0000` | `$40` | `$FFFE0001` | `$00000001` (Parallax, batch 1) |

Checksum `$1C` becomes `$19`. The case's other ten longs are in-range folds no entry changes (`/`, `//`, `<<`, `~>`,
`->`, `round` and `trunc` of positive and negative thousands), and keep OpenSpin's values.

### `con_int_fold/top.binary.EXPECT`

The run is `top.spin quiet`. The golden with two longs replaced:

| Line | Expression | Offset | Golden | Expected file |
| --- | --- | --- | --- | --- |
| 28 | `^^(-1)` | `$70` | `$00000000` | `$0000FFFF` (Parallax, batch 3 `02`) |
| 29 | `^^$ffffffff` | `$74` | `$00000000` | `$0000FFFF` (Parallax, batch 3 `02`) |

Checksum `$09` becomes `$0D`. Every one of the case's 62 lines is in batch 3 `01` or `02`, with the same expression
text, and the other 60 longs equal Parallax's.

### `con_int_fold_e54/top.binary.EXPECT`

The run is `top.spin quiet`. The case's five `long` lines and the comment above them are lines 43 to 47 and 41 to 42
of the batch 6 source `01-values/top.spin`, the five longs of `><` that `float_values` leaves out. The golden with
three longs replaced:

| Line | Expression | Offset | Golden | Expected file |
| --- | --- | --- | --- | --- |
| 9 | `-1 >< 33` | `$20` | `$FFFFFFFF` | `$FFFFFFFE` (Parallax, batch 6 `01`) |
| 10 | `-1 >< 40` | `$24` | `$FFFFFFFF` | `$FFFFFF00` (Parallax, batch 6 `01`) |
| 11 | `$80000000 >< 40` | `$28` | `$000001FF` | `$00000100` (Parallax, batch 6 `01`) |

Checksum `$E0` becomes `$DF`. Lines 7 and 8 (`$1E6A2C48`, `$0000001E`) equal Parallax's already. The file was made by
a scratch program, not committed, that reads only the golden and writes those three longs and the checksum.

### `float_values/top.binary.EXPECT`

The run is `top.spin quiet`. The batch 6 source `01-values/top.spin` is the case's `top.spin` with five more `long`
lines of `><` between the float arithmetic and the literals below the smallest normal float, and comment lines of
other text; its line ends are LF, as the case's are. Parallax's image holds 42 DAT longs; the case's 37 are those
longs less the five of `><` (Parallax's longs 32 to 36), in order.

The file is the golden with each of its 37 DAT longs written as Parallax's long for the same expression, and the
checksum set as above: `$92` becomes `$99`. 24 longs change; the other 13 equal Parallax's already. The header, the
method table and the method's code, the long `$00000032` at `$AC`, are the golden's, and equal Parallax's with 20 less
in each size and offset.

| Lines | Expressions | Offsets | Entry |
| --- | --- | --- | --- |
| 13 to 18, 20 to 25 | the literals from `9.4` to `0.587e33`, but the integer `20518719` (line 19) | `$30` to `$60` | 50 |
| 32 to 36 | `0.7 + 1.1` to `2.2 + 5.5`; lines 29 to 31 (`1.5 + 2.25` and the two divisions by 3.0) already equal | `$74` to `$84` | 49 |
| 37 to 40 | `round(float(...))` of 8388609, 8388611, 16777215 and -8388609 | `$88` to `$94` | 51 |
| 43, 45 | `7.0e-45` (`$00000004`), `1.0e-39` (`$000AE397`); `2.1e-45` and `1e-50` already equal | `$98`, `$A0` | 52 |
| 47 | `1.000000059604644775390625`, read to nine digits (`$3F800001`) | `$A8` | 50 |

The same file is the result of a second construction, checked to be byte for byte equal: Parallax's image with its
five `><` longs cut out, each of the six header words that hold a size or an offset (bytes 8 to 17 and 20 to 21)
lowered by 20, and the checksum set the same way. Both were made by a scratch program, not committed, that reads only
the golden and Parallax's image.

### `con_float_fold/top.errout.EXPECT`, `top.binary.EXPECT-ABSENT`

The run is `top.spin quiet`. Line 27, `  long 1.0 / 0.0`, divides by zero, which entry 28 makes the error
`Floating-point overflow` at the operator; no earlier line is in error. The errout is the class H file below. The
failed run writes no image, so the binary golden has an `.EXPECT-ABSENT` file. The lines after 27 are not reached;
`float_values` and the unit tests hold the folds they held.

### `float_double_normal/top.v.errout.EXPECT`, `top.v.binary.EXPECT-ABSENT`

The run is `top.spin listing quiet`. Line 2, `  x = 1e-307`, writes an exponent past 255, which entry 50 refuses with
OpenSpin's own range error. The errout is the class H file below; the failed run writes no image.

### `con_int_fold_e27/top.binary.EXPECT`

The run is `top.spin quiet`, which carries `no-golden=27`. The file is Parallax's `top.binary` for batch 2
`01-e27-shift-counts`, whole. The pinned OpenSpin's image for the same source is byte for byte the same, which is why
entry 27's corrected behaviour is its own on this host.

### `rotate_ops_e27/top.loud.v.{binary,exit,stdout}.EXPECT`

The run is `top.spin listing`, which carries `no-golden=27`. The three files are what the corpus capture writes for the
run from the pinned OpenSpin, renamed from `.GOLD` to `.EXPECT`. Entry 27 shows the pinned build already takes counts
mod 32, the corrected behaviour. To derive them again: make a scratch corpus holding a copy of `../REFERENCE` and a
`CON-tests` area whose `MANIFEST` names one case, `rotate_ops_e27`, with `file top.spin` and `run top.spin listing`
(no marker), and the case's `top.spin`. Capture it with
`go run ./internal/tools/p1gold -corpus <scratch corpus> -out <folder> -work <case-sensitive folder> -area CON-tests
-sanitizer dist/ref/openspin`: the plain build in the sanitizer's place reports nothing, so the shift the sanitizer
build flags does not stop the capture.

### The class H errouts and stdouts

Each is written by hand in OpenSpin's error form (`CompileSpin.cpp:148-185`): `top.spin(<line>:<column>) : error :
<text>`, then `Line:`, the source line, and `Offending Item: <item>`, each ending in LF. An operator's or keyword's
error blames the operator or keyword, as `EXCEPT/res_sqrt_negative` (`^^`) and `EXCEPT/res_round_in_float` (`round`)
do. A float literal's item ends with the character after the literal, which at the end of a line is the CR OpenSpin's
source buffer holds there, as in `EXCEPT/lex_float_range` (`1e999` then CR). The pinned binary prints the range error
of entry 24 in this form, in these places, for the same sources with `1e999` in place of the literal: run with
`-q` for the quiet runs and with `-v` for `numbers_lists_e24`, whose stdout less the banner opens with `Compiling...`
and `top.spin`.

| Expected file | First line | Line | Item |
| --- | --- | --- | --- |
| `con_float_fold_e28/top.errout.EXPECT` | `top.spin(6:8) : error : Floating-point overflow` | `  long round(3.0e9)` | `round` |
| `con_float_fold/top.errout.EXPECT` | `top.spin(27:12) : error : Floating-point overflow` | `  long 1.0 / 0.0` | `/` |
| `float_double_normal/top.v.errout.EXPECT` | `top.spin(2:7) : error : Floating-point constant must be within +/- 3.4e+38` | `  x = 1e-307` | `1e-307` CR |
| `con_float_fold_e24/top.errout.EXPECT` | `top.spin(6:8) : error : Floating-point constant must be within +/- 3.4e+38` | `  long 3.5e38` | `3.5e38` CR |
| `float_double_normal_e24/top.v.errout.EXPECT` | `top.spin(2:7) : error : Floating-point constant must be within +/- 3.4e+38` | `  y = 1e308` | `1e308` CR |
| `numbers_lists_e24/top.loud.v.stdout.EXPECT` | `Compiling...`, `top.spin`, then `top.spin(3:7) : error : Floating-point constant must be within +/- 3.4e+38` | `  h = 1e39` | `1e39` CR |
| `con_int_fold_e25/top.errout.EXPECT` | `top.spin(6:10) : error : Divide by zero` | `  long 7 / 0` | `/` |
| `div_zero/top.v.errout.EXPECT` | `top.spin(2:9) : error : Divide by zero` | `  a = 1 / 0` | `/` |
| `con_int_fold_e40/top.errout.EXPECT` | `top.spin(6:40) : error : Expression is too complex` | `  long` then forty `!` then `5` | `!` |
| `info_overflow/top.errout.EXPECT` | `top.spin(821:11) : error : PUB/CON list overflow` | `  k0819 = 819` | `819` |
| `sym_256_ok/top.v.errout.EXPECT` | `top.spin(2:3) : error : Symbol exceeds 30 characters` | the line of the 256-character name | its first 31 characters |

`numbers_lists_e24/top.loud.v.exit.EXPECT` holds `1`. Each run is the first error of its file: `con_float_fold_e28`
stops at line 6, the first `round` out of range, as Parallax's compiler does; `con_float_fold` at line 27, the first
float division by zero, blamed at the operator as an integer one is; `con_int_fold_e25` at line 6, the first
division by zero; `con_int_fold_e40` at line 6, the thirty-third `!` of a run of forty that starts at column 8, so
column 40, before line 7's run of thirty-six `-` is reached. The failed runs write no image, so no image file is
expected.

`info_overflow` has the constants `k0000` to `k1000`, each a name of five characters and five bytes of the list, ten in
all, from line 2. The list holds 0x2000 bytes: 819 constants take 8,190 and leave 2, so the 820th, `k0819`, on line 821, is the one
that does not fit. The error blames the constant's value as OpenSpin blames the same overflow in
`../EXCEPT-tests/util_pubcon_value`, where the item is the value `127`; here it is `819`, at column 11. The run writes no
image. `sym_256_ok` is `top.spin listing quiet`: the 256-character name on line 2 starts at column 3, and the error
blames it as far as its 31st character.

### `numbers_lists/top.loud.v.{stdout,exit}.EXPECT`

The run is `top.spin listing` (`openspin -v top.spin`). Line 8, `  g = 4294967296`, holds a decimal constant one past
32 bits, which OpenSpin's lexer wraps to 0, as it wraps 4294967297 to 4294967299 to 1 to 3; 4294967300 and above it refuses with
its own range error, `Constant exceeds 32 bits`. The corrected run refuses the constant with that error, in OpenSpin's
error form (`CompileSpin.cpp:148-185`), placed and blamed as OpenSpin places and blames it in
`../EXCEPT-tests/lex_const_overflow` (`  x = 4294967300` on line 2, `(2:7)`, item `4294967300` with no CR after it,
since the item of a decimal integer ends with its last digit). The stdout, less its banner, is the two lines a loud
compile opens with, then the error, each line ending in LF:

    Compiling...
    top.spin
    top.spin(8:7) : error : Constant exceeds 32 bits
    Line:
      g = 4294967296
    Offending Item: 4294967296

The exit holds `1`. The failed run writes no image, so the binary golden has an `.EXPECT-ABSENT` file.

### `stack_negative/top.errout.EXPECT`

The run is `top.spin quiet`. The case sets `_STACK` negative. OpenSpin takes it as a size, and reports the runtime
memory limit exceeded by a count of longs that wrapped. The corrected run compares the sum of `_STACK` and `_FREE`
unsigned, so a negative sum is over the limit, and refuses it with the limit's text, in the form OpenSpin gives the
other errors of `_STACK` and `_FREE`, which blame no bytes: line 1, column 1, and `N/A` for the line and the item, as
`../EXCEPT-tests/stack_too_big` shows:

    top.spin(1:1) : error : _STACK and _FREE must sum to under 8k
    Line:
    N/A
    Offending Item: N/A
