# The expected files of DAT-PASM-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output, or for a run that has no golden, because OpenSpin's output rests
on undefined or implementation-defined behaviour (`no-golden=<entry>`), in its place. An empty `*.EXPECT-ABSENT` file
says the corrected run does not produce an artifact its golden holds. The run carries `corrects=<entry>` in `MANIFEST`, and the entry of
`../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.
`make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no expected
file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

The method classes are those of `../CON-tests/EXPECT-PROVENANCE.md`. A class C file is the pinned binary's own output,
captured by `p1gold` from a scratch corpus.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `neg_operands/top.errout.EXPECT` | 21 | H | Parallax, batch 2 |
| `neg_operands/top.binary.EXPECT-ABSENT` | 21 | H | Parallax, batch 2 |
| `neg_origin/top.errout.EXPECT` | 22 | H | Parallax, batch 2 |
| `neg_origin/top.binary.EXPECT-ABSENT` | 22 | H | Parallax, batch 2 |
| `dat_array_wrap/top.loud.M=262144.{stdout,exit}.EXPECT` | 8 | H | the entry: OpenSpin's runtime check, with the limit 64 KiB at most |
| `dat_array_wrap/top.loud.M=262144.binary.EXPECT-ABSENT` | 8 | H | as above |
| `obj_gt64k_wrap/top.loud.v.{stdout,exit}.EXPECT` | 8 | H | the entry: the image kept whole meets OpenSpin's own 128 KiB check |
| `obj_gt64k_wrap/top.loud.v.binary.EXPECT-ABSENT` | 8 | H | as above |
| `local_label_256/top.loud.v.stdout.EXPECT`, `top.loud.v.exit.EXPECT`, `top.loud.v.binary.EXPECT-ABSENT` | 20 | H | the entry: a name has at most 30 characters, a local label's 29; the error blames the name's first 31 |
| `local_label_256_doc/top.errout.EXPECT`, `top.binary.EXPECT-ABSENT` | 20 | H | as above |
| `local_label_100/top.loud.v.stdout.EXPECT`, `top.loud.v.exit.EXPECT`, `top.loud.v.binary.EXPECT-ABSENT` | 20 | H | as above |
| `local_label_100_doc/top.errout.EXPECT`, `top.binary.EXPECT-ABSENT` | 20 | H | as above |
| `dat_label_limit_minus1/top.errout.EXPECT` | 20 | H | the entry: a DAT has 1,024 scopes of local labels; the 1,024th label that is not local is refused |
| `high_bytes_in_string/top.loud.v.{binary,stdout,exit}.EXPECT` | 29 | C | the pinned binary on an unsigned-`char` host; Parallax, batch 3 `07-high-bytes-in-string`, the same image |

### The name errors of `local_label_256`, `local_label_256_doc`, `local_label_100` and `local_label_100_doc`

Each case is `PUB main`, then a DAT whose line 6 is a local label of 256 characters (100 in the two controls) in column
4, after a `glob nop` on line 5. The label is refused as the lexer reads its name, 31 characters of it, before any
block is read: `top.spin(6:4) : error : Symbol exceeds 30 characters`, `Line:` and the whole of line 6, and the 31
characters of the name as the item. The quiet runs hold it in `top.errout.EXPECT`. The two listing runs are loud, so
their stdout is the two lines a loud compile opens with, `Compiling...` and `top.spin`, then the error; their exit
holds `1`. No run writes an image, so each binary golden has an `.EXPECT-ABSENT` file.

### `dat_label_limit_minus1`

The program has a label on each of its lines from line 5, named `l` and four base-36 digits of its index. The
1,024th is `l00sf` on line 1028, in column 1, and it is refused with `Limit of 1024 DAT symbols exceeded`, blaming
the label.

The Parallax batches are the sources and images Propeller Tool v2.9.3 compiled on Windows
(`dist/WIndows-Runs-batch-001` to `-003` in the maintainers' working tree; not committed). Parallax's compiler refuses
both sources, with the errors of a source register past `$1FF` and of an origin past `$1F0`; the message texts are
OpenSpin's own for those errors.

### The class H errouts

Each is written by hand in OpenSpin's error form (`CompileSpin.cpp:148-185`): `top.spin(<line>:<column>) : error :
<text>`, then `Line:`, the source line, and `Offending Item: <item>`, each ending in LF. Each run is `top.spin quiet`,
and its error is the first of its file. It is placed and blamed as OpenSpin places and blames the same error for a
value past the top of the range, in the error area's own goldens: `../EXCEPT-tests/dat_src_range` (`#$200`, blamed on
the operand) and `../EXCEPT-tests/dat_org_limit` (`org $1F1`, blamed on the end of the line at column 1, whose item is
the CR OpenSpin's source buffer holds there).

| Expected file | First line | Line | Item |
| --- | --- | --- | --- |
| `neg_operands/top.errout.EXPECT` | `top.spin(6:21) : error : Source register/constant cannot exceed $1FF` | `        mov     a, #-1` | `-1` |
| `neg_origin/top.errout.EXPECT` | `top.spin(5:1) : error : Origin exceeds $1F0 limit` | `        org     -1` | CR |

`neg_origin/top.errout.EXPECT` is `../EXCEPT-tests/dat_org_limit/top.errout.GOLD` with its source line,
`        org     $1F1`, written as `neg_origin`'s, `        org     -1`; the two errors share their line number and
column. The failed runs write no image, so each binary golden has an `.EXPECT-ABSENT` file.

### `dat_array_wrap` and `obj_gt64k_wrap`: images of 64 KiB or more

OpenSpin keeps an object's sizes and offsets in 16-bit words, distils an image of up to 128 KiB over offsets cut to 16
bits, and writes the image cut short. The corrected run keeps such an image whole, does not distil it, and holds it to
OpenSpin's own checks: the check of the object's file against 128 KiB once its interface is added
(`PropellerCompiler.cpp:1557-1606`), then the runtime memory limit (`CompileSpin.cpp:369-372`), whose limit is the
EEPROM's size and never more than 64 KiB. Both runs are loud, so each stdout is OpenSpin's loud form of a failed
compile, as `../OBJ-tests/dis_u16_wrap/ctl3.loud.stdout.GOLD` shows it: `Compiling...`, the file's name, then the error,
each line ending in LF; the exit holds `1`, and no binary is written.

- `dat_array_wrap`, `top.spin eeprom-size=262144` (`-M262144`): the program is 70,012 bytes (the golden binary holds
  70,012 modulo 65,536 plus its 16-byte header, 4,492 bytes), with no variables. The runtime check needs
  `0x10 + 70,012 + 0 + 64` = 70,092 bytes against the limit 65,536, so `N = (70,092 − 65,536) >> 2 = 1,139`:

      Compiling...
      top.spin
      top.spin : error : Object exceeds runtime memory limit by 1139 longs.

- `obj_gt64k_wrap`, `top.spin listing` (`-v`): the DAT's 131,058 bytes make a program of 131,072 bytes (the golden binary
  holds 0 of them, only its header: `Program size is 16 bytes`). With the checksum, the interface and the header long, the
  object's file passes 128 KiB, so the check of its file fails first, at the end of the text, line 6, column 1, in
  OpenSpin's error form with its `Line:` and `Offending Item:`, as `../EXCEPT-tests/final_checksum_overflow` shows the
  same error at the end of a file:

      Compiling...
      top.spin
      top.spin(6:1) : error : Object exceeds 128k (before distilling)
      Line:
      End Of File
      Offending Item: N/A
