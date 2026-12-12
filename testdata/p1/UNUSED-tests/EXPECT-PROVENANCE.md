# The expected files of UNUSED-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output, or for a run that has no golden, because OpenSpin's output rests
on undefined behaviour (`no-golden=<entry>`), in its place. An empty `*.EXPECT-ABSENT` file says the corrected run does
not produce an artifact its golden holds. The run carries `corrects=<entry>` in `MANIFEST`, and the entry of
`../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.
`make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no expected
file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

The method classes are those of `../CON-tests/EXPECT-PROVENANCE.md`.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `cognew_order_fail/top.u.binary.EXPECT`, `top.u.errout.EXPECT-ABSENT` | 1 | G | the case's plain image; the control `cognew_order_ctl` |
| `u_const_suffix_fail/top.u.binary.EXPECT`, `top.u.errout.EXPECT-ABSENT` | 3 | V | the control `u_const_suffix_ctl_nosuffix` |
| `u_string_callbytes_ctl_6/top.u.binary.EXPECT` | 4 | V | the pinned binary on a variant whose string reads as no call |
| `um_string_call/top.loud.u.v.{binary,exit,stdout}.EXPECT` | 4 | G | the control `um_string_call/ctl.spin` |
| `um_twin_files/top.loud.u.v.{binary,exit,stdout}.EXPECT` | 5 | V | the pinned binary on a variant whose two files differ |
| `um_name_lead/top.loud.u.v.{binary,exit,stdout}.EXPECT` | 6 | V | the pinned binary on the case less the method `-u` removes |
| `um_short_offset/top.loud.u.v.{binary,exit,stdout}.EXPECT` | 7 | V | the pinned binary on a variant with smaller unused children |
| `ume_verbose/top.loud.u.t.stdout.EXPECT` | 38 | C | the pinned binary's `-t` of the case |
| `ume_verbose/top.loud.u.{t,s}.exit.EXPECT` | 2 | H | the entry: a report mode exits 0 when the program compiles |
| `define_second_pass/top.u.stderr.EXPECT` | 39 (D10) | G | the run without `-u` |

A variant is captured the way the corpus captures a golden: a scratch corpus holding a copy of `../REFERENCE` and an
`UNUSED-tests` area whose `MANIFEST` names the case, its files, and the run, with the variant's files in the case
folder, captured with `go run ./internal/tools/p1gold -corpus <scratch corpus> -out <folder> -work <case-sensitive
folder> -area UNUSED-tests`. Every variant below passes the sanitizer scan `p1gold` runs (no host-varying finding).
Each variant's source is written out in the ledger entry the table names.

Two rules of OpenSpin's output give the edits below. Its "bytes saved" is the first compile's program size less the
final compile's (`CompileSpin.cpp:670`, `:712`), the first compile being the plain compile, distilled as the plain
compile is; a program's size is its image's less the 16-byte header. Its image checksum (byte 5) makes the bytes of
the image sum to `$14` modulo 256, and an object's own checksum, the byte after its code in the `-v` hex dump, is
`language_version` less the sum of its bytes (`PropellerCompiler.cpp:1597-1603`): a byte raised by `n` lowers each by
`n`.

### `cognew_order_fail/top.u.binary.EXPECT`

The run is `top.spin quiet unused` (`openspin -q -u top.spin`). Every method of the program is reached, so `-u`
removes nothing and its image is the plain compile's: the file is `cognew_order_fail/top.binary.GOLD`, whole, 92
bytes. The control, the same three files with the two OBJ lines swapped, shows the pinned binary's `-u` image of such a
program is its plain image: `openspin -q top.spin` on `cognew_order_ctl` writes `cognew_order_ctl/top.u.binary.GOLD`
byte for byte. The run prints no error, so the error golden has an `.EXPECT-ABSENT` file.

### `u_const_suffix_fail/top.u.binary.EXPECT`

The run is `top.spin unused quiet`. The file is `u_const_suffix_ctl_nosuffix/top.u.binary.GOLD`, whole: the two cases
differ only in `mid.spin`'s OBJ line, `l : "leaf.spin"` against `l : "leaf"`, and an OBJ line's name reaches no byte of
the image. The run prints no error, so the error golden has an `.EXPECT-ABSENT` file.

### `u_string_callbytes_ctl_6/top.u.binary.EXPECT`

The run is `top.spin unused quiet`, which carries `no-golden=4`. The variant is the case with `string(1)` in place of
`string(6)`. Its captured `top.u.binary.GOLD`, 56 bytes, with the string's byte at offset 39 made `$06` (from `$01`)
and the checksum at offset 5 made `$FA` (from `$FF`), is the file. The result is the control
`u_string_callbytes_ctl_123/top.u.binary.GOLD` but for the string's three bytes, `06 00 00` against `01 02 03`, which
sum alike, so the two checksums are equal.

### `um_string_call/top.loud.u.v.{binary,exit,stdout}.EXPECT`

The run is `top.spin unused listing` (`openspin -u -v top.spin`), which carries `no-golden=4`. The control `ctl.spin` is
the same program with `string(1, 1, 1)` in place of `string(6, 1, 1)`, whose goldens `ctl.loud.u.v.*.GOLD` give the
files:

- the binary: the golden, 36 bytes, with offset 31 made `$06` (from `$01`) and the checksum at offset 5 made `$28` (from
  `$2D`);
- the exit: `0`;
- the stdout: the golden with `ctl.spin` made `top.spin` (line 2), `ctl.spare` made `top.spare` (line 6), and, on the
  hex dump's last line, `32 01 01 01` made `32 06 01 01` and the object's checksum `8E` made `89`; the text column is
  unchanged, both bytes printing as `.`.

### `um_twin_files/top.loud.u.v.{binary,exit,stdout}.EXPECT`

The run is `top.spin unused listing`. The variant is the case with `B.spin`'s `spare` returning 3, so the two files
differ and the pinned binary does not merge them before its scan. It removes `A.spare` and `B.spare`; the two objects
are then identical and merged in the image, as the case's plain compile merges them. The binary and exit files are the
variant's captured goldens (56 bytes; `0`). The stdout is the variant's captured stdout with `   28 bytes saved` made
`    8 bytes saved`: the variant's first compile is 68 bytes of program (an 84-byte image, the two files whole), the
case's 48 (its plain image is 64 bytes, the two merged), and the final program is 40 bytes.

### `um_name_lead/top.loud.u.v.{binary,exit,stdout}.EXPECT`

The run is `top.spin unused listing`, which carries `no-golden=6`. The variant is the case with `R.spin`'s unused
method deleted, and its run is `top.spin listing` (`-v`, no `-u`): the compile `-u`'s final compile is. The binary is the
variant's captured image (152 bytes) and the exit is `0`. The stdout is the variant's captured stdout with this block
written in after its `Done.` line, in OpenSpin's form (`CompileSpin.cpp:686-718`):

    Unused Method Elimination:
    Unused Methods:
    R.spare
    ---------------
        1 methods removed
        0 objects removed
        8 bytes saved
    --------------------------

The 8 bytes: the case's plain `-v` compile, captured the same way, writes a 160-byte image, the variant 152, both with
12 distilled longs.

### `um_short_offset/top.loud.u.v.{binary,exit,stdout}.EXPECT`

The run is `top.spin unused listing`, which carries `no-golden=7`. The variant is the case with `U1.spin`'s DAT
`byte 1[10000]` and `U2.spin`'s `byte 2[10000]`, half the case's 20,000 bytes, so the used child sits under 32 KiB from
the top; the two must still differ, or the pinned binary merges them. The pinned binary removes `U1` and `U2`, and its
image, 48 bytes, and its listing are the corrected run's: a removed object's symbol value is `(index | $40) << 8`,
`$4000` and `$4100`, whatever its size. The binary and exit files are the variant's captured goldens (exit `0`). The
stdout is the variant's captured stdout with `20032 bytes saved` made `40032 bytes saved`: the case's plain compile,
captured with `top.spin listing eeprom-size=131072`, writes a 40,080-byte image with no distilled longs (40,064 bytes
of program), and the final program is 32 bytes.

### `ume_verbose/top.loud.u.t.stdout.EXPECT`

The run is `top.spin unused tree` (`openspin -u -t top.spin`). The file is the pinned binary's stdout for
`top.spin tree` on the case, captured as above (`top.loud.t.stdout.GOLD`), unchanged:

    top.spin
    |-used.spin
    |-unusedobj.spin

### `ume_verbose/top.loud.u.{t,s}.exit.EXPECT`

The runs are `top.spin unused tree` and `top.spin unused symbols`. Each file holds `0`. The program compiles: the case's
`top.spin unused listing` golden is a compile's whole listing, with an image (`top.loud.u.v.binary.GOLD`).

### `define_second_pass/top.u.stderr.EXPECT`

The run is `top.spin unused quiet`. Its golden stderr is the `#info` line of the first compile, a warning that the second
compile redefines `X`, and the `#info` line again. The file is the golden with the second and third lines deleted, the
stderr the case prints without `-u`, one line ending in LF:

    top.spin:3: info: #info:  compiled

The run's binary is held to its golden.
