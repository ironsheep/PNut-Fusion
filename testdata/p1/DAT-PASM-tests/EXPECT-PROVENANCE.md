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
| `local_label_256/top.loud.v.binary.EXPECT` | 20 | V | the control `local_label_100`'s image: a label's name does not reach the image |
| `local_label_256/top.loud.v.stdout.EXPECT` | 20 | H | the pinned binary's listing with the label's cog address and the dump line the overrun changed set to the control's |
| `local_label_256/top.loud.v.exit.EXPECT` | 20 | C | the pinned binary's exit, `0` |
| `local_label_256_doc/top.binary.EXPECT` | 20 | C | the pinned binary's image, the same bytes as the control `local_label_100_doc`'s golden |
| `high_bytes_in_string/top.loud.v.{binary,stdout,exit}.EXPECT` | 29 | C | the pinned binary on an unsigned-`char` host; Parallax, batch 3 `07-high-bytes-in-string`, the same image |

### `local_label_256/top.loud.v.{binary,stdout,exit}.EXPECT`

The run is `top.spin listing` (`openspin -v top.spin`), which carries `no-golden=20`. The 256-character label is the
second long of the DAT, after one `nop`, and a `jmp` refers to it. The pinned binary's overrun gives it the cog
address 0: its listing shows the label's value as `0000000C (00000000)`, and the `jmp` assembles as `jmp #0`. The
control `local_label_100`, the same program with a label of 100 characters, gives `(00000004)` and `jmp #1`. The
binary is the control's golden image. The stdout is the pinned binary's for the case with two changes: the label's
cog address `(00000000)` made `(00000004)`, and the dump's line `0010-`, which holds the `jmp` and differs from the
control's in the `jmp`'s operand and in the byte at `$1C`, made the control's line `0010-`:

    0010- 00 00 00 00 01 00 7C 5C 35 33 32 00 52 4D 41 49   ......|\532.RMAI

The exit is the pinned binary's, `0`.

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
