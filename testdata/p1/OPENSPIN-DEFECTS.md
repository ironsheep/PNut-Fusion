# OpenSpin 1.00.81 (commit d1991aa) - defect ledger

This is the maintainers' record of the defects found in OpenSpin d1991aa, beside the corpus cases that show them. It
is read by `internal/p1corpus`: a run marked `no-golden=<n>` in an area's `MANIFEST` must name an entry of this table
whose column "Legs with no golden" names at least one case.

**Source references.** A file named without a folder is OpenSpin d1991aa's `PropellerCompiler/<file>`, except
`openspin.cpp`, which is `SpinSource/openspin.cpp`. A number after a colon is a line. An upstream issue is given by its
URL.

**Bar for an entry.** Reproduced on the pinned binary `dist/ref/openspin` (built by `make p1-tools`) from a committed
corpus case (`testdata/p1/<AREA>-tests/<case>`), with a control that shows the check can tell right from wrong. An
entry that rests on undefined behaviour (UB) is also shown on the sanitizer build of the same source
(`dist/ref/openspin-san`, the build `p1gold` scans with), with a sanitizer control that is clean. A sanitizer run is
*clean* when it has no finding `p1gold` classes as host-varying (`internal/tools/p1gold/sanitizer.go`). Every compile
also reports the uniform-wrap findings of the symbol hash, signed overflow and left shifts at `Utilities.h:211-217`, and a
control may report other uniform-wrap findings (`CON/con_ctl` reports the multiply at `ExpressionResolver.cpp:835`
and a literal's at `Elementizer.cpp:152`): every two's-complement host defines those the same way, and they are not
counted. Where a sentence
below is a reading of the source and not a measurement, it says so. A control that is not a corpus case is a
program run by hand on the pinned binary and is described in the entry.

**Classes.**
- DEFECT: OpenSpin's behaviour is wrong or its message false. The goldens keep OpenSpin's behaviour and PNut-Fusion
  corrects it.
- UB: the defect rests on undefined behaviour in OpenSpin's source. The legs marked `no-golden=<n>` in the manifests
  get no golden, and PNut-Fusion's result is defined by PNut-Fusion.
- implementation-defined (entry 29): the result depends on the host's plain `char`, so its legs are marked like UB
  legs. Only one host was measured.
- ORIGINAL: behaviour of the original Parallax compiler, kept byte for byte by default.
- exempt (entry 41): an out-of-bounds access with no visible effect. Its goldens stay and `p1gold` counts it apart.

**Goldens.** A golden name is `<case>/<top>.<mode>.<artifact>.GOLD` (`internal/regress/p1run/names.go`, `NamesOf`).
`<mode>` is `loud` when the run is not quiet, then each option but quiet as its letter. `binary`, `errout`, `stdout`,
`stderr` and `exit` are the artifacts. "Defect goldens" are the goldens of the legs that show the defect, "control
goldens" those of the control legs.

**Naming.** A case is `<AREA>/<case>`, the area without its `-tests` suffix (`UNUSED`, `EXCEPT`, `DAT-PASM`, `CON`,
and so on). Within an entry the area is dropped after the first mention. A run, where it matters, follows the case
in brackets in the manifest's neutral terms: `quiet` (`-q`), `unused` (`-u`), `listing` (`-v`), `doc` (`-d`), `tree`
(`-t`), `files` (`-f`), `symbols` (`-s`), `dat-only` (`-c`), `eeprom` (`-e`), `eeprom-size=<n>` (`-M <n>`) and
`no-preprocessor` (`-p`).

## Re-running the evidence

- `make regress-p1-ref` re-proves every golden-backed leg: it runs the whole corpus against the pinned OpenSpin and
  requires each result to equal its golden. That covers every defect golden and every control golden named below.
- `p1gold`'s sanitizer scan re-proves each UB leg when goldens are captured: it runs every leg on the sanitizer build
  and reports a finding that varies with the host, so a leg that must carry `no-golden=<n>` cannot be captured
  without one. A UB leg whose finding the scan cannot see (entries 24 and 33, formal UB or a libc conversion) is
  listed there as a marker that may be stale, and stays marked.
- A leg with no golden is never compared. The numbers an entry gives for it were measured on the pinned binary on an
  aarch64 host.

| # | Defect (short) | Class | `-u`-only | Legs with no golden (`no-golden=`) |
|---|---|---|---|---|
| 1 | `-u` rejects a valid program that depends only on OBJ order | DEFECT | yes | |
| 2 | `-t` `-s` `-f` exit 1, `-f` never lists | DEFECT | | |
| 3 | `-u` rejects `obj#CONST` of a removed child | DEFECT | yes | |
| 4 | `-u` string scan reads string bytes as calls | DEFECT, UB | yes | `UNUSED/um_string_call`, `UNUSED/u_string_callbytes_ctl_6`, `PROGRAMS/RFID.Reader.Writer` (RFID.Reader.Tester.spin, `quiet unused` and `unused listing`), `PROGRAMS/USB_and_Bluetooth_Host_Stack` (test-ft232-loopback.spin, `quiet unused` and `unused listing`) |
| 5 | `-u` merges two files with identical images | DEFECT | yes | |
| 6 | `-u` object-name index drift | DEFECT, UB | yes | `UNUSED/um_name_lead` |
| 7 | `-u` crash for a child 32 KiB or more away | DEFECT, UB | yes | `UNUSED/um_short_offset` (top.spin) |
| 8 | an image of 64 KiB or more is truncated silently | DEFECT | | |
| 9 | a child of 32 KiB or more is read at a negative offset | DEFECT, UB | | `EXCEPT/child_psize_over_32k` |
| 10 | a bad object is named wrongly, with no position | DEFECT | | |
| 11 | negative array sizes accepted | DEFECT | | |
| 12 | message says 4096, limit is 8192 | DEFECT | | |
| 13 | negative `_STACK` accepted | DEFECT | | |
| 14 | doc mode prints negative sizes | DEFECT | | |
| 15 | doc mode drops result names | DEFECT | | |
| 16 | the 128k message for any `-M` | DEFECT | | |
| 17 | message says 64 cases, limit is 256 | DEFECT | | |
| 18 | a ninth block level overruns the block stack | DEFECT, UB | | `SPIN/nest_9_if_next_wrong`, `EXCEPT/nest_case_10`, `EXCEPT/nest_if_10`, `EXCEPT/nest_lookup_too_deep`, `EXCEPT/nest_repeat_10` |
| 19 | the 257th string overruns the string table | DEFECT, UB | | `EXCEPT/string_count_257`, `EXCEPT/string_count_258`, `EXCEPT/string_too_many` |
| 20 | a 256-character label overruns `symbolBackup` | DEFECT, UB | | `DAT-PASM/local_label_256` (`listing`), `DAT-PASM/local_label_256_doc` (`quiet`), `EXCEPT/dat_local_name_256` |
| 21 | negative DAT operands accepted | DEFECT | | |
| 22 | negative `ORG`, `RES`, `FIT` accepted | DEFECT | | |
| 23 | float and integer messages crossed | DEFECT | | |
| 24 | a float literal beyond 3.4e38 is accepted | DEFECT, UB (formal) | | `CON/con_float_fold_e24`, `CON/float_double_normal_e24`, `CON/numbers_lists_e24` |
| 25 | constant divide by zero | DEFECT, UB | | `CON/con_int_fold_e25`, `CON/div_zero` |
| 26 | constant `**` loses its carry | DEFECT | | |
| 27 | constant shift and rotate counts of 32 or more | DEFECT, UB | | `CON/con_int_fold_e27`, `CON/rotate_ops_e27`; in `PROGRAMS`, every run (`quiet`, `quiet unused`, `unused listing`, `listing`, `doc listing`, `tree`, `symbols`) of antbot_nosic_networking.spin, antbot_sebels.spin and propcamera_module_preproc_antbotlayout_pcb.spin in `PROGRAMS/NOSIC`, and of propcamera_module_preproc_antbotlayout_pcb.spin in `PROGRAMS/c3088_cmucam_ASCII_camera_driver` (28 runs) |
| 28 | float-to-integer out of range, sign of NaN | DEFECT, UB | | `CON/con_float_fold_e28` |
| 29 | plain `char` signedness | DEFECT (implementation-defined) | | `PREPROC/directive_line1` (top.spin `symbols`), `PREPROC/first_line_directive`, `PREPROC/latin1_first_byte`, `PREPROC/utf16_odd`, `CLI/enc_utf16_be`, `CLI/enc_utf8_bom`, `CLI/enc_utf8_long`, `CLI/enc_utf8_trunc` (control.spin), `DAT-PASM/high_bytes_in_string` (`listing`), `EXCEPT/high_byte_in_code` |
| 30 | the `%2` message | DEFECT | | |
| 31 | `4294967296` wraps | DEFECT | | |
| 32 | line-1 columns and indentation | DEFECT | | |
| 33 | `-M` value overflow | DEFECT, UB | | `EXCEPT/eeprom_exceeded` (the `eeprom-size=4294967296` run) |
| 34 | an unwritable output file is silent | DEFECT | | |
| 35 | UTF-8 decode reads past the buffer | DEFECT, UB | | `CLI/enc_utf8_trunc` (top.spin) |
| 36 | `-o -D` parsing | DEFECT | | |
| 37 | `strcpy` overruns | DEFECT, UB | | none: a path over 255 characters is not a portable corpus path |
| 38 | `-u -t` shows only the top file | DEFECT | yes | |
| 39 | preprocessor defects D2-D15 | DEFECT (D8 one-byte include: UB) | D10 only | `PREPROC/include_1byte`, `PREPROC/only_newline` |
| 40 | more than 32 pending operators overrun `savedOp[32]` | DEFECT, UB | | `CON/con_int_fold_e40` |
| 41 | `mathStack[-1]` | exempt: out-of-bounds, goldens kept | | none |
| 42 | upstream #42: data after a `res` | ORIGINAL | | |
| 43 | upstream #30: a local array sized by a child constant | ORIGINAL | | |
| 44 | upstream #37: `-u` prints preprocessor messages twice | DEFECT | yes | |
| 45 | upstream #43: `ina` as a destination | ORIGINAL | | |
| 46 | `-d -v` prints another object's leftover documentation | DEFECT | | |

The 71 `no-golden` markers of the focused areas and `PROGRAMS` use entries 4, 6, 7, 9, 18, 19, 20, 24, 25, 27, 28, 29,
33, 35, 39 and 40: 6, 1, 1, 1, 5, 3, 3, 3, 2, 30, 1, 10, 1, 1, 2 and 1 of them, in that order.

---

## 1. `-u` rejects a valid program that depends only on OBJ order

**Defect.** `-u` fails a program the plain compile accepts. The cognew pass runs once per object in OBJ-table order,
skips objects with no marked method, and does not repeat, so a cognew target reached only through another object's
cognew target stays unmarked and pass 2 rejects the live `cognew` that names it (`UnusedMethodUtils.cpp:283-299`,
`:967-970`; a reading, the legs below show the effect).
**Reproduced** (`UNUSED/cognew_order_fail`, top `OBJ j : "jobj"` then `i : "iobj"`): `openspin -q top.spin` rc 0,
92-byte image; `openspin -q -u top.spin` rc 1, `jobj.spin(5:10) : error : Expected an expression term`, Offending Item
`loop`.
**Control** (`UNUSED/cognew_order_ctl`: the same three files, the two OBJ lines swapped): `openspin -q -u top.spin`
rc 0, 92-byte image.
**Goldens.** Defect: `cognew_order_fail/top.u.errout.GOLD` (`-u` only). Control: `cognew_order_fail/top.binary.GOLD`
(the plain compile), `cognew_order_ctl/top.u.binary.GOLD`. No `no-golden` leg.
**Corrected behaviour.** `-u` accepts every program the plain compile accepts and removes only what no live method
reaches; each cognew target is an edge from the method that contains it.
**Authority.** The plain compile of the same sources (the golden above); Spin Tools' `spinc -u` compiles it
(`testdata/p1/spinc-classes.txt`, class OS-U-OBJORDER).
**Difference for users.** With `-u`, OpenSpin can reject a valid program depending only on the order of its OBJ lines;
PNut-Fusion accepts it.

## 2. `-t`, `-s` and `-f` exit 1 on a program that compiles; `-f` never prints its list

**Defect.** With `-t`, `-s` or `-f`, `CompileSpin` composes no image (`CompileSpin.cpp:666`) and returns NULL (`:740`),
so `openspin.cpp:429-444` takes the failure branch and returns 1. The loop that prints the `-f` file list
(`openspin.cpp:446-464`) is behind that return and is never reached, though the usage text promises "a list of
filenames for use in archiving".
**Reproduced** (`CLI/basic`): `openspin -t top.spin` prints `top.spin` / `|-child.spin`, rc 1; `openspin -f top.spin`
prints nothing, rc 1; `openspin -s top.spin` prints the symbols (`CON, _clkmode, 1032` ...), rc 1.
**Control** (same case): `openspin top.spin` rc 0, `Done.`, `Program size is 76 bytes`, a 76-byte image.
**Goldens.** Defect: `basic/top.loud.t.exit.GOLD`, `top.loud.t.stdout.GOLD`, `top.loud.f.exit.GOLD`,
`top.loud.s.exit.GOLD`, `top.loud.s.stdout.GOLD`. Control: `basic/top.loud.binary.GOLD`, `top.loud.exit.GOLD`,
`top.loud.stdout.GOLD`.
**Corrected behaviour.** Exit 0 for all three modes, and `-f` prints the de-duplicated list of accessed files, one per
line, as the loop at `:446-464` would.
**Authority.** OpenSpin's own code (the loop exists and is unreachable only because of the early return) and its usage
text. Whether the Propeller Tool exits 0 here is unsettled until checked against a Parallax compiler.
**Difference for users.** `-t`, `-s` and `-f` exit 0 on success; `-f` prints its file list.

## 3. `-u` keeps a call to a child constant spelled with the object suffix out of the usage scan, then rejects it

**Defect.** When a child's OBJ line names it with `.spin` (`l : "leaf.spin"`) and `-u` removes the child (no live
method), a parent that still reads `l#K` fails with `Expected a constant name`.
**Reproduced** (`UNUSED/u_const_suffix_fail`): `openspin -u -q top.spin` rc 1, `mid.spin(8:16) : error : Expected a
constant name`, Offending Item `K`. Two corpus programs fail the same way: `PROGRAMS/JET_Engine_Tile_Sprite_driver__JETENGN1`
(`JET_v01.spin quiet unused`, `JET_v01.spin(16:18)`) and `PROGRAMS/JET_Engine_Tile_Sprite_driver__JETENGN2`
(`JET_v02.spin(14:18)`).
**Controls.** The same sources without `-u` (a run by hand over the case files): rc 0, 76-byte image;
`UNUSED/u_const_suffix_ctl_kept` (`setit` also calls `l.run`, so the child stays) rc 0;
`UNUSED/u_const_suffix_ctl_nosuffix` (`l : "leaf"`) rc 0; `PROGRAMS/JET_Engine_Tile_Sprite_driver__JETENGN1`
`JET_v01.spin quiet` rc 0.
**Goldens** (all `-u`-only): `u_const_suffix_fail/top.u.errout.GOLD`; the `PROGRAMS` tops' `.u.errout.GOLD` files
(`JET_v01.u.errout.GOLD`, `JET_v02.u.errout.GOLD`, `Continuous Rotation Servo Position Reader v1.0.u.errout.GOLD`,
`LR3DriverDemo_1.u.I=..%2Flib.errout.GOLD`, `LR3DriverDemo_1_1.u.I=..%2Flib.errout.GOLD`): 6 corpus cases. Control
goldens: `u_const_suffix_ctl_kept/top.u.binary.GOLD`, `u_const_suffix_ctl_nosuffix/top.u.binary.GOLD`.
**Corrected behaviour.** `-u` accepts the program; a constant reference never needs the child's code.
**Authority.** The plain compile and `spinc -u` accept the program (`spinc-classes.txt`, class U-SUFFIX), and the order
of the OBJ lines does not matter.
**Difference for users.** With `-u`, OpenSpin rejects `obj#CONST` when the child is removed and its OBJ line ends in
`.spin`; PNut-Fusion accepts it.

## 4. `-u` string scan runs past a string's end (UB, crash)

**Defect.** `-u` decodes the bytes of a string literal as opcodes. `string(6, 1, 1)` reads as `callobj objnum=1
pubnum=1`; the range guard passes, entry 0 is a method slot, `GetObject` returns NULL and `MarkCalls` dereferences it
(`UnusedMethodUtils.cpp:631`, `:919`, `:934`).
**Reproduced** (`UNUSED/um_string_call`, `openspin -u -v top.spin`): rc 139 on the pinned binary. Sanitizer build: SEGV
in `MarkCalls`. `UNUSED/u_string_callbytes_ctl_6` (`-u -q`): rc 0, a 56-byte image on the pinned binary, but the
sanitizer build reports `heap-buffer-overflow`, READ of 4 bytes, `UnusedMethodUtils.cpp:919`. Four `PROGRAMS` runs
(the `quiet unused` and `unused listing` runs of RFID.Reader.Tester.spin in `PROGRAMS/RFID.Reader.Writer` and of
test-ft232-loopback.spin in `PROGRAMS/USB_and_Bluetooth_Host_Stack`) have the same host-varying finding.
**Controls.** `um_string_call` `ctl.spin` (`string(1, 1, 1)`): `-u -v` completes, removes `ctl.spare`;
`UNUSED/u_string_callbytes_ctl_123` (`-u -q`): rc 0, 56-byte image, sanitizer clean.
**Goldens.** Defect legs: none (`no-golden=4`: `um_string_call` top.spin `unused listing`,
`u_string_callbytes_ctl_6` top.spin `unused quiet`, and the four `PROGRAMS` runs above); `p1gold` captures no golden
for a no-golden leg. Control goldens: `um_string_call/ctl.loud.u.v.{binary,exit,stdout}.GOLD`,
`u_string_callbytes_ctl_123/top.u.binary.GOLD`.
**Corrected behaviour.** No crash and no out-of-bounds read: the usage analysis walks statements, so a string constant
never marks a call. Its result for `um_string_call` is defined by PNut-Fusion.
**Authority.** The program is valid (plain compile). A legal program must not crash the compiler, whatever the
imprecision of a byte-level scan.
**Difference for users.** With `-u`, OpenSpin can crash or misread a string literal as a call; PNut-Fusion cannot.

## 5. `-u` treats two files with identical images as one object

**Defect.** Distilling merges the two identical images, so the pass-1 image holds one object named after the first;
`BuildTables` skips the second entry (`UnusedMethodUtils.cpp:391-400`) and `IsObjectUsed("B")` finds nothing (`:142`).
The two files in the case differ in name, `A` and `B`, and are identical in content, which is what the merge needs.
**Reproduced** (`UNUSED/um_twin_files`, `openspin -u -v top.spin`): rc 1, `top.spin(7:5) : error : Expected a
subroutine name`, Offending Item `go` (`b.go`); the tree lists only `A.spin`.
**Control** (same files, `openspin -v top.spin`, run by hand): rc 0, tree `A.spin`, `B.spin`, 64-byte image.
**Goldens.** Defect (`-u`-only): `um_twin_files/top.loud.u.v.exit.GOLD`, `top.loud.u.v.stdout.GOLD`. No no-golden leg.
**Corrected behaviour.** `-u` keeps both names; identical images are still merged in the image, as in a plain compile.
**Authority.** The program is valid without `-u` (control); `-u` is documented as removing unused code only.
**Difference for users.** With `-u`, OpenSpin rejects a program whose two child files have identical content.

## 6. `-u` index drift in the object-name table (UB)

**Defect.** On the second visit of a shared object `AdvanceCompileIndex` (`UnusedMethodUtils.cpp:344-357`) counts
repeated instances that `BuildTables` skips, so the next object gets an index with no name; `GetObjectName` returns -1
(`:57`) and `s_objectNames[-1]` is read.
**Reproduced** (`UNUSED/um_name_lead`, `openspin -u -v top.spin`): rc 1, `top.spin(9:5) : error : Expected a
subroutine name` (`r.go`). Sanitizer build: `UnusedMethodUtils.cpp:285:68` and `:136:63`, `index -1 out of bounds for
type 'ObjectNameEntry [1024]'`.
**Controls.** Same files, no `-u` (`-v`), run by hand: rc 0, 160-byte image; sanitizer build without `-u`: clean.
**Goldens.** Defect: none (`no-golden=6`: `um_name_lead` top.spin `unused listing`). No control golden for the plain
compile.
**Corrected behaviour.** The object-name table is indexed over the same tree the compile numbered; `-u` accepts.
**Authority.** The program is valid (control); the two functions are meant to count the same tree.
**Difference for users.** With `-u`, OpenSpin can reject or misread a program in which a shared child holding an array
is followed by another object.

## 7. `-u` crash when a child sits 32,768 bytes or more from its parent (UB)

**Defect.** `IndexEntry.offset` is a signed `short` (`UnusedMethodUtils.cpp:66`), so the offset reads negative, the
child is never walked and gets no `ObjectEntry`, and the call into it dereferences NULL (`:384`, `:934`).
**Reproduced** (`UNUSED/um_short_offset`, two unused 20 KB children before the used one, `openspin -u -v top.spin`):
rc 139. Sanitizer build: `UnusedMethodUtils.cpp:934:41 member access within null pointer of type 'struct
ObjectEntry'`, then SEGV.
**Controls.** `ctl.spin` (one 20 KB child) `-u -v`: rc 0, `20016 bytes saved`; the top with no `-u` and `-M 131072`
(run by hand): rc 0, a 40,080-byte image, so the program is valid.
**Goldens.** Defect: none (`no-golden=7`: `um_short_offset` top.spin `unused listing`). Control goldens:
`um_short_offset/ctl.loud.u.v.{binary,exit,stdout}.GOLD`.
**Corrected behaviour.** Offsets are read as unsigned; `-u` removes the unused children and completes.
**Authority.** This is the use case `-u` exists for, a program too large before pruning (`CompileSpin.cpp:366`); the
control saves 20016 bytes.
**Difference for users.** With `-u`, OpenSpin crashes when an object sits 32 KiB or more from its parent in the
unpruned image.

## 8. An image of 64 KiB or more is truncated silently, rc 0

**Defect.** `rebuildPtr` and `objLength` are `unsigned short` (`DistillObjects.cpp:202, 238, 243, 247-249`); the guard
is `obj_ptr <= 0x20000` (`PropellerCompiler.cpp:1549`), so a 64 KiB-to-128 KiB object passes it and is distilled over a
16-bit map; header size fields are 16-bit (`:1524`, `:1563`).
**Reproduced.** `CLI/own_size_over_64k_truncated` (a DAT of 69,991 bytes, `-q`): rc 0, a 4,480-byte image.
`DAT-PASM/dat_array_wrap` (`byte 0[70000]`, `-M 262144`): `Program size is 4492 bytes`. `DAT-PASM/obj_gt64k_wrap`
(131,058-byte DAT, `-v`): `Program size is 16 bytes`, `Distilled longs: 32768`. `OBJ/dis_u16_wrap` (four 20,000-byte
children): `Program size is 14572 bytes`.
**Controls.** `CLI/own_size_under_64k_control` (30,000 bytes): 30,016-byte image; `DAT-PASM/dat_array_wrap`
`control.spin` (`byte 0[30000]`): 30,028 bytes; `EXCEPT/obj_gt64k_control` (131,056 bytes): `Object exceeds runtime
memory limit by 8211 longs.`; `OBJ/dis_u16_wrap` `ctl3.spin` (three children): `Object exceeds runtime memory limit
by 6846 longs.`
**Goldens.** Defect: `own_size_over_64k_truncated/top.binary.GOLD`, `dat_array_wrap/top.loud.M=262144.{binary,exit,
stdout}.GOLD`, `obj_gt64k_wrap/top.loud.v.{binary,exit,stdout}.GOLD`, `dis_u16_wrap/top.loud.{binary,exit,stdout}.GOLD`.
Control: the corresponding `own_size_under_64k_control/top.binary.GOLD`, `dat_array_wrap/control.loud.M=262144.*`,
`obj_gt64k_control/top.errout.GOLD`, `dis_u16_wrap/ctl3.loud.{exit,stdout}.GOLD`.
**Corrected behaviour.** The compile fails with OpenSpin's own memory-limit error ("Object exceeds runtime memory
limit by N longs.") for any image that does not fit, never a truncated image with rc 0.
**Authority.** The neighbouring control (131,056 bytes) shows the error OpenSpin gives where it does check; the comment
at `PropellerCompiler.cpp:1548` says the limit is 64k; `spinc` rejects the program (`spinc-classes.txt`, class
OS-IMAGE-64K: the binary golden is 4480 bytes for 69,991 declared bytes).
**Difference for users.** OpenSpin silently writes a truncated image for a program of 64 KiB or more; PNut-Fusion
reports the memory-limit error.

## 9. A child of 32 KiB or more is read at a negative offset (UB)

**Defect.** `CompileObjSymbols` reads the child's size as a signed `short` (`PropellerCompiler.cpp:940-941`), then
`pData += psize` (`:952`) moves the read pointer backwards for a size of 32768 or more. The same field is read as
`unsigned short` elsewhere (`:1503`), and `CompileFinal` keeps the sizes apart "in case they are larger than 65536"
(`:1593`), so sizes above 32767 are meant to work.
**Reproduced** (`EXCEPT/child_psize_over_32k`, a valid 40,000-byte child, `-q -M 65536`): the compile never succeeds.
On the pinned binary six runs gave rc 1 `top.spin(1:1) : error : Invalid object file big40k.OBJ` (`Line: N/A`). On the
sanitizer build six runs gave that same rejection in some runs and, in others, rc 1 with `AddressSanitizer: SEGV on
unknown address` reading at `PropellerCompiler.cpp:961` (`CompileObjSymbols`): the result depends on what memory the
wild read lands on.
**Control** (`EXCEPT/child_psize_under_32k_control`, a 30,000-byte child, same options): rc 0, a 30,032-byte image.
**Why it carries a marker.** UB, no golden. Reading the source: the read starts at `obj_data + 4 + psize`, and for a
40,000-byte child `psize` is -25,536, so it starts about 16.7 KB before the `CompilerData` struct (`obj_data` is about
8.8 KB into the struct: the leading fields, `obj_filenames` 8,192 and four `file_limit` int arrays;
`PropellerCompiler.h:73-102`; an arithmetic reading, not measured). That address belongs to whatever the allocator
placed there, so the bytes it finds vary with the layout. The sanitizer sees an access only inside memory it tracks,
so a single scan can report nothing: `p1gold` lists this leg as a marker that may be stale, and the repeated runs above
show the finding is intermittent, not absent. The marker stays.
**Goldens.** Defect: none (`no-golden=9`). Control: `child_psize_under_32k_control/top.M=65536.binary.GOLD`.
**Corrected behaviour.** A child of any size up to the image limit loads as a small one; the 40,000-byte child
compiles.
**Authority.** The valid control and the two reads of the same field described above.
**Difference for users.** OpenSpin rejects (or crashes on) a child object of 32 KiB or more; PNut-Fusion compiles it.

## 10. A bad object name is reported with the wrong name and position

**Defect.** `CompileObjSymbol_BadObj` indexes `obj_filenames[nFile]` (`PropellerCompiler.cpp:917`) though names are 256
bytes apart (`i<<8` everywhere else), so the text is the tail of the first name from byte `nFile`; line 921 sets
`error_msg` but not `error`, so the driver prints `(1:1)`, `Line: N/A`, `Offending Item: N/A`.
**Reproduced** (`CLI/datonly_bad_obj`, `-q -c`; `bad.spin` is the second declared object): `top.spin(1:1) : error :
Invalid object file ood.OBJ`.
**Control** (`CLI/datonly_bad_obj_first`, `bad` first): `Invalid object file bad.OBJ`, the right name.
**Goldens.** Defect: `datonly_bad_obj/top.c.errout.GOLD`. Control: `datonly_bad_obj_first/top.c.errout.GOLD`.
**Corrected behaviour.** The message names the failing object (`bad.OBJ`). Its position is PNut-Fusion's to define.
**Authority.** The control; the indexing reading above.
**Difference for users.** OpenSpin names the wrong file in "Invalid object file"; PNut-Fusion names the failing one.

## 11. Negative array sizes are accepted

**Defect.** The size checks are one-sided (`> limit`), so `long a[-1]` and a local `a[-1]` compile and the next
variable gets a negative offset.
**Reproduced.** `VAR/var_negative_count` (`long a[-1]`, then `long b`) and `SPIN/local_array_negative` (`| a[-1], b`):
rc 0, a 28-byte image each.
**Controls.** `EXCEPT/var_count_too_big` (`byte a[32769]`): `Too much variable space is declared`;
`EXCEPT/local_array_too_big` (`a[8193]`): `Limit of 4096 local variables exceeded`; `VAR/var_zero_count` rc 0.
**Goldens.** Defect: `var_negative_count/top.binary.GOLD`, `local_array_negative/top.binary.GOLD`. Control:
`var_count_too_big/top.errout.GOLD`, `local_array_too_big/top.errout.GOLD`, `var_zero_count/top.binary.GOLD`.
**Corrected behaviour.** A negative size is refused, as the OBJ count check already requires 1 to 255 (`:750`).
**Authority.** Confidence is lower here: OpenSpin documents no intent either way. Class OS-NEGATIVE in
`spinc-classes.txt`: the golden is the specification, `spinc`'s reading the sound one. **Open: the refusal's message is
not decided.**
**Difference for users.** OpenSpin accepts a negative array size; PNut-Fusion refuses it.

## 12. The message says 4096 where the limit is 8192

**Reproduced** (`EXCEPT/local_array_too_big`, `| a[8193]`): `top.spin(1:13) : error : Limit of 4096 local variables
exceeded`. **Control** (`SPIN/local_array_8192_accepted`, `| a[8192]`): rc 0.
**Goldens.** Defect `local_array_too_big/top.errout.GOLD`; control `local_array_8192_accepted/top.binary.GOLD`.
**Corrected behaviour.** The text says 8192 ("Limit of 8192 local variables exceeded"): 0x8000 bytes is 8192 longs.
**Authority.** The control accepts 8192 and refuses 8193; the text is `ErrorStrings.cpp:95`.
**Difference for users.** OpenSpin's local-variable limit message says 4096; the limit is 8192 and PNut-Fusion's
message says so.

## 13. Negative `_STACK` is accepted

**Reproduced** (`CON/stack_negative`, `_stack = -1000`): `top.spin : error : Object exceeds runtime memory limit by
1073732639 longs.` **Control** (`CON/free_only`, `_free = 100`): rc 0, 28-byte image. `DetermineStack` has no lower
bound (`PropellerCompiler.cpp:1669`) and the driver converts the negative to unsigned (`CompileSpin.cpp:369`).
**Goldens.** Defect `stack_negative/top.errout.GOLD`; control `free_only/top.binary.GOLD`.
**Corrected behaviour.** A negative `_STACK` is refused with a message about the stack. **Open: its text.**
**Authority.** Class OS-NEGATIVE (`spinc-classes.txt`): the golden shows a nonsense shortfall of 1073732639 longs.
**Difference for users.** OpenSpin accepts a negative `_STACK` and reports a nonsense shortfall; PNut-Fusion refuses it.

## 14. Doc mode prints negative sizes

**Reproduced** (`CLI/doc_program_size_negative`, `-d -v -M 65536`, a 40,000-byte DAT): `Program:  -6383 Longs`.
**Control** (`CLI/doc_mode_full`): `Program:  10 Longs`. Cause: the `(short)` casts at `PropellerCompiler.cpp:2086-2087`.
**Goldens.** Defect `doc_program_size_negative/top.loud.d.v.M=65536.{binary,exit,stdout}.GOLD`; control
`doc_mode_full/top.loud.d.v.{binary,exit,stdout}.GOLD`.
**Corrected behaviour.** The true long count (about 10,001 here: -6383 longs is -25,532 bytes, plus 65,536), not its
16-bit wrap.
**Authority.** The size is a count; the control shows the format.
**Difference for users.** OpenSpin's doc output shows a negative program size for an object of 32 KiB or more.

## 15. Doc mode drops result names

**Reproduced** (`CLI/doc_mode_full`, `-d -v`): the symbol listing holds `NAME: RESULT1`, yet the doc prints
`PUB  first(a, b, c) : ` with nothing after the colon. **Control** (same run): parameter names are printed
(`PUB  third(p)`, `PUB  fourth(  q , r  ) : `). Cause: `PropellerCompiler.cpp:1943-1944` (the loop prints per
character, so the name is intended).
**Goldens.** `doc_mode_full/top.loud.d.v.{binary,exit,stdout}.GOLD` (both legs are the same run).
**Corrected behaviour.** `PUB  first(a, b, c) : result1`.
**Authority.** The code obviously intends to print the name.
**Difference for users.** OpenSpin's doc output omits a method's result names; PNut-Fusion prints them.

## 16. The 128 KiB message is printed for any `-M` size

**Reproduced** (`EXCEPT/final_checksum_overflow`, a 139,990-byte DAT, `-q -M 140000`): `top.spin(5:1) : error : Object
exceeds 128k (before distilling)` although the limit in force is 140,000 (`obj_limit` follows `-M`,
`CompileSpin.cpp:640`; the string is fixed). **Control** (same file, no `-M`, run by hand): the same text at
`(2:16)`, where 128k is the limit.
**Goldens.** Defect `final_checksum_overflow/top.M=140000.errout.GOLD`. The control has no golden.
**Corrected behaviour.** The text names the limit in force. **Open: its wording.**
**Authority.** The two legs: one text, two limits.
**Difference for users.** OpenSpin's "Object exceeds 128k" message appears for any `-M` size; PNut-Fusion names the real
limit.

## 17. The `case` limit message says 64 where the limit is 256

**Reproduced** (`EXCEPT/case_257`): `top.spin(259:5) : error : Limit of 64 cases exceeded`, Offending Item `257`.
**Control** (`SPIN/case_256_ok`): rc 0, a 2,332-byte image. `case_limit` is 256 (`PropellerCompiler.h:54`); the text
is `ErrorStrings.cpp:86`.
**Goldens.** Defect `case_257/top.errout.GOLD`; control `case_256_ok/top.binary.GOLD`.
**Corrected behaviour.** "Limit of 256 cases exceeded". **Authority.** The control accepts 256.
**Difference for users.** OpenSpin's case-limit message says 64; the limit is 256.

## 18. A ninth block level overruns the block stack (UB) before the limit error at the tenth

**Defect.** `BlockNest_New` allows `bnest_ptr == 8` (`> block_nest_limit`), writing `bnest_type[8]`, one past the array
(`BlockNestStackRoutines.cpp:30`, `:38-39`), so a ninth nested block is accepted and corrupts the stack.
**Reproduced** (`SPIN/nest_9_if_next_wrong`: `repeat`, eight nested `if`, `next`): rc 0, a 60-byte image whose `next`
jump is `04 7D` and whose loop-end jump is `04 5F` (their offsets differ by 30; for a `next` that goes to the loop
start they differ by 5, the distance between the two jump sites). Sanitizer build: `BlockNestStackRoutines.cpp:38:59`
`index 8 out of bounds for type 'unsigned char [8]'` and `:39:62`. `EXCEPT/nest_if_10`: the limit error `Limit of 8
nested blocks exceeded` comes only at the tenth.
**Control** (`SPIN/nest_8_if_next_control`): rc 0, `next` `04 67` and loop end `04 62` (difference 5); sanitizer clean.
**Goldens.** Defect: none (`no-golden=18`: `SPIN/nest_9_if_next_wrong`, `EXCEPT/nest_case_10`, `EXCEPT/nest_if_10`,
`EXCEPT/nest_lookup_too_deep`, `EXCEPT/nest_repeat_10`). Control: `nest_8_if_next_control/top.binary.GOLD`.
**Corrected behaviour.** The ninth nested block is refused with `Limit of 8 nested blocks exceeded`.
**Authority.** `block_nest_limit` is 8 (`PropellerCompiler.h:52`) and so is the message; the nine-level program
miscompiles.
**Difference for users.** OpenSpin accepts (and miscompiles) nine nested blocks, then refuses the tenth; PNut-Fusion
refuses the ninth.

## 19. The 257th string overruns the string table (UB)

**Defect.** `StringConstant_GetIndex` allows index 256 (`> str_limit`, `StringConstantRoutines.cpp:45`), one past
`str_source[256]` (`:52-53`, `:82`, `:95`, `:99-100`).
**Reproduced** (`EXCEPT/string_count_257`, 257 strings in one method): rc 0, a 1,568-byte image whose first string site
is corrupted to `87 80 00` (the second is `87 84 0f`). Sanitizer build: `StringConstantRoutines.cpp:52:45` `index 256 out
of bounds for type 'int [256]'`. `EXCEPT/string_count_258` refuses at the 258th: `Too many string constants`.
**Control** (`SPIN/string_count_256`): rc 0, first site `87 84 09`, sanitizer clean.
**Goldens.** Defect: none (`no-golden=19`: `EXCEPT/string_count_257`, `string_count_258`, `string_too_many`). Control:
`string_count_256/top.binary.GOLD`.
**Corrected behaviour.** The 257th string is refused (`Too many string constants`). **Authority.** The 258th errors, so
the intended limit is 256.
**Difference for users.** OpenSpin accepts a 257th string constant in a method and corrupts the first; PNut-Fusion
refuses it.

## 20. A 256-character label overruns `symbolBackup` (UB)

**Defect.** `CheckLocal` writes one byte past `symbolBackup` for a 256-character DAT local label (`Utilities.cpp:264`;
`BackupSymbol` copies 261 bytes into 258, `Elementizer.cpp:788`). The next fields are `doc_flag` and `doc_mode`, so with
`-v` doc comments are copied into the listing although `-d` is absent.
**Reproduced** (`DAT-PASM/local_label_256`, `-v`): rc 0, nothing visible in the listing; with `-v` on
`DAT-PASM/local_label_256_doc` the text `injected doc text` appears in the output (three runs); the `-q` variants and
`EXCEPT/dat_local_name_256` compile quietly. Sanitizer build: `heap-buffer-overflow`, WRITE of size 1, `Utilities.cpp:264`,
`CheckLocal`, 0 bytes after a 336-byte block.
**Control** (`DAT-PASM/local_label_100`, `-v`; `local_label_100_doc`, `-v`): rc 0, no doc text injected; sanitizer clean.
**Goldens.** Defect: none (`no-golden=20`: `local_label_256` (`listing`), `local_label_256_doc` (`quiet`),
`EXCEPT/dat_local_name_256`). Control: `local_label_100/top.loud.v.{binary,exit,stdout}.GOLD`,
`local_label_100_doc/top.binary.GOLD`.
**Corrected behaviour.** No write outside the buffer and no change to `doc_mode`; the label is handled as any other.
**Authority.** The sanitizer finding; the control.
**Difference for users.** OpenSpin overruns an internal buffer on a 256-character DAT local label, which can switch
documentation output on; PNut-Fusion cannot.

## 21. Negative DAT operands are accepted

**Reproduced** (`DAT-PASM/neg_operands`: `mov a, #-1`, `mov a, #-2`): rc 0, the words `$FFFFFFFF` and `$FFFFFFFE`.
**Control** (`DAT-PASM/neg_operands_ctl`, `#1`, `#2`): `$A0FC0401`, `$A0FC0402`. The checks test only the upper bound on
a signed int (`CompileDatBlocks.cpp:467, 557, 577, 614`), and `instruction |= s` is right only for 0..`$1FF`.
**Goldens.** Defect `neg_operands/top.binary.GOLD`; control `neg_operands_ctl/top.binary.GOLD`.
**Corrected behaviour.** A value outside 0..`$1FF` is refused with the existing "cannot exceed $1FF" message.
**Authority.** The code's own guard and message (a destination above `$1FF` is refused: entry 45's control).
**Difference for users.** OpenSpin accepts a negative DAT source or destination and emits a corrupted instruction.

## 22. Negative `ORG`, `RES` and `FIT` are accepted

**Reproduced** (`DAT-PASM/neg_origin`: `org -1`, `res -3`, `fit -1`, then `jmp #a`, `jmp #b`): rc 0, the words
`$FFFFFFFF`, `$FFFFFFFD`. **Control** (`DAT-PASM/dat_directives`): in-range directives, no `$FFFFFFFF` word. The guards
`newOrg > 0x1F0` and `cog_org > 0x1F0*4` have no lower bound (`CompileDatBlocks.cpp:305, 331, 359`).
**Goldens.** Defect `neg_origin/top.binary.GOLD`; control `dat_directives/top.binary.GOLD`.
**Corrected behaviour.** A negative `ORG`, `RES` or `FIT` operand is refused like an over-range one.
**Authority.** The guards' own upper-bound messages (class OS-DAT-RANGE, `spinc-classes.txt`).
**Difference for users.** OpenSpin accepts negative `ORG`, `RES` and `FIT` and emits corrupted words.

## 23. Float and integer messages are crossed

**Reproduced.** `EXCEPT/res_float_after_int` (`a = 1 + 2.0`): `Integer not allowed in floating-point expression`,
Offending Item `2.0`; `res_int_after_float` (`1.5 + 2`): `Floating-point not allowed in integer expression`, Offending
Item `2`; `EXCEPT/con_int_float_mix` (`x = 1 + 1.5`) and `EXCEPT/con_enumx_badexpr` (`a[1.5]`) likewise.
**Controls.** `CON/con_float_fold` (all-float constants) and `CON/con_int_fold` (all-integer) compile.
**Goldens.** Defect: `res_float_after_int`, `res_int_after_float`, `con_int_float_mix`, `con_enumx_badexpr`
`/top.errout.GOLD`. Control: `con_float_fold/top.binary.GOLD`, `con_int_fold/top.binary.GOLD`.
**Corrected behaviour.** The rejection stands; each message names the kind of the offending term (a float term in an
integer expression: "Floating-point not allowed in integer expression").
**Authority.** The message's own words (`ExpressionResolver.cpp:293, 308, 323, 353, 384, 454, 490, 533, 585`, class
OS-FLOAT-INT-MIX). **Open: whether the crossing is original Parallax behaviour is unsettled until checked against a
Parallax compiler; if it is, this entry becomes ORIGINAL.**
**Difference for users.** OpenSpin's two "not allowed in ... expression" messages name the opposite of the offending
term; PNut-Fusion's name the right one.

## 24. A float literal beyond +/-3.4e38 is accepted (UB conversion)

**Defect.** The range check is `ERANGE` of the double `strtod` (`Utilities.cpp:334`); the cast to `float` is unchecked,
and a double-to-float conversion out of range is undefined behaviour ([conv.double]).
**Reproduced.** `CON/con_float_fold_e24` (`long 3.5e38`): the word `$7F800000`, positive infinity.
`CON/numbers_lists_e24` (`h = 1e39`): the constant `H` is `$7F800000`. `CON/float_double_normal_e24` (`1e308`):
accepted.
**Controls.** `CON/con_float_fold` (3.4e38): the finite word `$7F7FC99E`; `EXCEPT/lex_float_range` (`1e999`):
`Floating-point constant must be within +/- 3.4e+38`.
**Goldens.** Defect: none (`no-golden=24`: `con_float_fold_e24`, `numbers_lists_e24`, `float_double_normal_e24`).
Control: `con_float_fold/top.binary.GOLD`, `lex_float_range/top.errout.GOLD`.
**Note on the class.** The sanitizer build, compiled with GCC, does not instrument double-to-float narrowing
(`float-cast-overflow` covers float-to-int), so it shows no finding here, and every IEEE host gives `+inf`. The UB is
formal. `p1gold` lists the three legs as markers that may be stale.
**Corrected behaviour (decided).** OpenSpin's own error "Floating-point constant must be within +/- 3.4e+38".
**Authority.** That error exists and is raised for `1e999`.
**Difference for users.** OpenSpin accepts a float literal beyond 3.4e38 as infinity; PNut-Fusion reports its range
error.

## 25. Constant divide by zero (UB)

**Defect.** `ExpressionResolver.cpp:847` (`/`) and `:852` (`%`) divide unguarded; `error_dbz` ("Divide by zero",
`ErrorStrings.h:30`, `ErrorStrings.cpp:26`) is defined and has no caller.
**Reproduced** (`CON/con_int_fold_e25`): the words `7 / 0` = 0, `7 // 0` = 7, `$80000000 / -1` = `$80000000`,
`$80000000 // -1` = 0 on this host (aarch64; an x86 host traps, which was not measured here). `CON/div_zero` (`1 / 0`
in a CON): accepted, a 28-byte image. Sanitizer build: `ExpressionResolver.cpp:847:33` and `:852:29` `division by zero`.
**Control** (`CON/con_ctl`): `7 / 2`, `7 // 2`, `-7 / 2`, `-7 // 2` fold to 3, 1, -3, -1; sanitizer clean.
**Goldens.** Defect: none (`no-golden=25`: `con_int_fold_e25`, `div_zero`). Control: `CON/con_int_fold/top.binary.GOLD`
holds the ordinary folds, `con_ctl/top.v.binary.GOLD` those four with the controls of entries 26 to 28.
**Corrected behaviour (decided).** Constant `/` or `//` by zero is the compile error "Divide by zero"; `INT_MIN / -1`
is `INT_MIN` and `INT_MIN // -1` is 0. **Authority.** OpenSpin's own, unused `error_dbz`.
**Difference for users.** OpenSpin's constant `/` and `//` by zero are undefined; PNut-Fusion reports "Divide by zero".

## 26. Constant `**` loses its carry

**Defect.** `op_scl` (`ExpressionResolver.cpp:824-837`) sums two partial products as signed ints and keeps
`(y >> 16) & 0xffff`, so bit 16 of the middle sum, the carry into the high word, is dropped.
**Reproduced** (`CON/con_int_fold_e26`, seven products): `-1 ** -1` and `$ffffffff ** $ffffffff` fold to `$FFFEFFFE`.
The unsigned high word of that product is `$FFFFFFFE`, the signed one is 0; neither reading gives `$FFFEFFFE`. The
other five products in the same run are right (`$ffff0000 ** $ffff0000` = `$FFFE0001`, `$12345678 ** $9abcdef0` =
`$0B00EA4E`, `$80000000 ** 2` = 1, `$0000ffff ** $0001ffff` = 1, `$7fffffff ** $7fffffff` = `$3FFFFFFF`). Sanitizer
build: signed overflow of `65535 * 65535` at `ExpressionResolver.cpp:832` and `:835`.
**Controls.** The five correct products above (same leg), and `CON/con_ctl` (`$ffff0000 ** $ffff0000` =
`$FFFE0001`).
**Goldens.** Defect: `con_int_fold_e26/top.binary.GOLD`. Control: `con_int_fold/top.binary.GOLD`,
`con_ctl/top.v.binary.GOLD`. Spin Tools agrees
with OpenSpin on the carry-losing lines and differs on three correct ones (`spinc-classes.txt`, class SCL-HIGH).
**Why it carries no marker.** The wrong value comes from the mask at line 834, which is deterministic on every host.
The only undefined operation is signed overflow in the partial products, which `p1gold`'s scan classes as uniform
two's-complement wraparound (the same on every host, so accepted), and its scan lists `con_int_fold_e26` as having no host-varying finding.
So the result is the same on every host, the leg carries a golden (`$FFFEFFFE`), and the entry is a deterministic
DEFECT like the others.
**Corrected behaviour.** The `**` of the P1 definition (signed against unsigned is settled when the P1 Manual or
interpreter is checked). **Authority.** Not yet: this entry establishes only that `$FFFEFFFE` is wrong under both
readings.
**Difference for users.** OpenSpin's constant `**` loses the carry into the high word for large operands; PNut-Fusion
follows the P1 definition.

## 27. Constant shift and rotate counts of 32 or more (UB)

**Defect.** `<<`, `>>`, `~>`, `->`, `<-` and `|<` apply the count (after `& $FF`) as a C shift
(`ExpressionResolver.cpp:644, 648, 738, 809`; `Utilities.cpp:823, 828`); a count of 32 or more is undefined.
**Reproduced** (`CON/con_int_fold_e27`): `1 << 32` = 1, `1 << 33` = 2, `1 << 255` = `$80000000`, `$80000000 >> 32` =
`$80000000`, `$80000000 ~> 40` = `$FF800000` on this host (the count taken mod 32). `CON/rotate_ops_e27`: `1 <- 32` =
1, `1 <- 33` = 2, `$F0 -> 256` = `$F0`, `$F0 -> 36` = `$0F`. Sanitizer build: `shift exponent 32 is too large` at
`ExpressionResolver.cpp:648:29`, `:644:43`, `:738:29`, `Utilities.cpp:828:39`. Twenty-eight `PROGRAMS` runs carry the
marker for the same reason: a program of the four tops listed in the table folds such a shift in its constants.
**Controls.** `CON/rotate_ops` (in-range rotates: `$C0000000`, `$23456781`), and `CON/con_ctl` (`1 << 31`,
`1 << 1`, `$80000000 ~> 8`, `$12345678 -> 4`); sanitizer clean on `rotate_ops`.
**Goldens.** Defect: none (`no-golden=27`: `con_int_fold_e27`, `rotate_ops_e27`, and the 28 `PROGRAMS` runs named in
the table). Control: `rotate_ops/top.loud.v.{binary,exit,stdout}.GOLD`, `con_ctl/top.v.binary.GOLD`.
**Corrected behaviour (decided).** Counts are taken mod 32, the P1 hardware's. The values above are those, so the
pinned build agrees with the corrected behaviour on this host; other hosts need not.
**Difference for users.** OpenSpin's constant shifts and rotates by 32 or more depend on the host compiler;
PNut-Fusion takes the count mod 32.

## 28. Float-to-integer out of range, and the sign of NaN (UB)

**Defect.** `round` and `trunc` cast out-of-range floats to `int` (`ExpressionResolver.cpp:376, 407`); `0.0 / 0.0`
yields the host's NaN.
**Reproduced** (`CON/con_float_fold_e28`): `round(3.0e9)` = `$7FFFFFFF`, `trunc(3.0e9)` = `$7FFFFFFF`, `trunc(-3.0e9)` =
`$80000000`, `trunc(1.0e20)` = `$7FFFFFFF`, `0.0 / 0.0` = `$7FC00000` on this host (aarch64; an x86-64 host differs,
which was not measured here). Sanitizer build: `3e+09 is outside the range of representable values of type 'int'` at
`ExpressionResolver.cpp:376:60` and `:407:53`.
**Control** (`CON/con_ctl`): `round(3.0e3)` = 3000, `trunc(-3.0e3)` = -3000; sanitizer clean.
**Goldens.** Defect: none (`no-golden=28`: `con_float_fold_e28`). Control: `con_float_fold/top.binary.GOLD`,
`con_ctl/top.v.binary.GOLD`.
**Corrected behaviour (decided).** Out-of-range `round`/`trunc` saturate to `$7FFFFFFF` or `$80000000`, NaN gives 0;
`0.0 / 0.0` is `$7FC00000`.
**Difference for users.** OpenSpin's constant float-to-integer conversions out of range depend on the host;
PNut-Fusion saturates.

## 29. Plain `char` signedness

**Defect.** OpenSpin uses plain `char`, signed on some hosts and unsigned on others (this build, aarch64: unsigned).
`do_line` skips the UTF-8 byte-order mark with `data[0] == -17 && data[1] == -69 && data[2] == -65`
(`preprocess.cpp:867-872`), never true for an unsigned `char`, so a directive on line 1, which the preprocessor has
prefixed with the mark, is not recognised; high bytes outside strings, the first byte of a Latin-1 file, and sign
extension in strings (`textconvert.cpp:216`) depend on the same type.
**Reproduced.** `PREPROC/first_line_directive` (`#define X 1` on line 1): rc 1, `top.spin(1:8) : error : Expected ","
or end of line`; `PREPROC/directive_line1` (`symbols`): the same at `(1:8)`; `PREPROC/latin1_first_byte`: `(1:1)
Unrecognized character`; `EXCEPT/high_byte_in_code`: `(2:9) Unrecognized character`; `DAT-PASM/high_bytes_in_string`:
bytes `C3 A9 C3 A9 C3 BF C3 BF`; also compiled or rejected on this host: `PREPROC/utf16_odd`, `CLI/enc_utf8_bom`,
`CLI/enc_utf8_long`, `CLI/enc_utf16_be` (`Unrecognized text encoding format!`), `CLI/enc_utf8_trunc` `control.spin`.
**Controls.** `PREPROC/first_line_directive_control` (the directive after a blank line 1) rc 0;
`PREPROC/directive_line1` `control.spin` (`CON, x, 10`); `PREPROC/latin1_second_line_control`;
`PREPROC/utf16_control`.
**Goldens.** Defect: none (`no-golden=29` on the ten runs in the table). Control:
`first_line_directive_control/top.binary.GOLD`, `directive_line1/control.loud.s.{exit,stdout}.GOLD`,
`latin1_second_line_control/top.binary.GOLD`, `utf16_control/top.binary.GOLD`.
**Note.** Plain-`char` signedness is implementation-defined, not undefined. The legs are marked because their result
differs between hosts, and only one host was measured.
**Corrected behaviour (decided).** The byte-order mark is skipped, so a line-1 directive works; characters are unsigned
0-255; a high byte outside a string is an unrecognized-character error. **Authority.** The code compares against the
mark precisely so a line-1 directive works (`preprocess.cpp:867-872`).
**Difference for users.** OpenSpin reads source text through plain `char`, so a line-1 directive and high bytes behave
differently on different hosts; PNut-Fusion treats characters as unsigned and skips the byte-order mark.

## 30. The `%2` message

**Reproduced** (`EXCEPT/lex_bin_invalid`, `x = %2`): `Invalid double-binary number`. **Control**
(`EXCEPT/lex_dblbin_invalid`, `%%4`): the same text, which is right there. `Elementizer.cpp:409` raises `error_idbn` in
the single-`%` branch (`:400` is the `%%` branch); `error_ibn` ("Invalid binary number", `ErrorStrings.cpp:77`) has no
other use.
**Goldens.** `lex_bin_invalid/top.errout.GOLD`; control `lex_dblbin_invalid/top.errout.GOLD`.
**Corrected behaviour.** `%2` reports "Invalid binary number". **Authority.** `error_ibn` exists and is never used.
**Difference for users.** OpenSpin reports `%2` as an invalid double-binary number; PNut-Fusion says "Invalid binary
number".

## 31. `4294967296` wraps

**Reproduced** (`CON/numbers_lists`, `g = 4294967296`): the constant `G` is 0. **Control** (`EXCEPT/lex_const_overflow`):
a larger literal gives `Constant exceeds 32 bits`. The overflow test covers the multiply only (`Elementizer.cpp:155`;
the error is raised at `:539`).
**Goldens.** Defect `numbers_lists/top.loud.v.{binary,exit,stdout}.GOLD`; control `lex_const_overflow/top.errout.GOLD`.
**Corrected behaviour.** A decimal literal of 2^32 or more is "Constant exceeds 32 bits". **Authority.** The control.
**Difference for users.** OpenSpin wraps the literals 4294967296 to 4294967299 to 0..3; PNut-Fusion refuses them.

## 32. Line-1 columns and indentation

**Defect.** On line 1 the back-walk stops at offset 0 and then adds 1 (`Elementizer.cpp:645-651`), so columns are one too
small and a block designator with one leading space is accepted.
**Reproduced.** `EXCEPT/local_array_too_big` (the error on line 1): `(1:13)`; `CON/block_line1_space` (` CON` on
line 1): accepted; `EXCEPT/block_line1_two_spaces` (`  CON`): `(1:2) Block designator must be in first column`.
**Controls.** `EXCEPT/first_line_column` (the same text on line 2): `(2:14)`; `CON/line1col` (` CON` on line 2):
refused at `(2:2)`.
**Goldens.** Defect: `local_array_too_big/top.errout.GOLD`, `block_line1_space/top.v.binary.GOLD`,
`block_line1_two_spaces/top.errout.GOLD`. Control: `first_line_column/top.errout.GOLD`,
`line1col/line2_space.errout.GOLD`.
**Corrected behaviour.** Line 1 is counted like every other line: the first error above is `(1:14)`, and an indented
block designator on line 1 is refused. **Authority.** The line-2 control (class OS-BLOCK-COL-LINE1).
**Difference for users.** OpenSpin's columns on line 1 are one too small and an indented block designator on line 1 is
accepted; PNut-Fusion counts line 1 like the others.

## 33. `-M` value overflow (UB)

**Defect.** `-M` is read with `sscanf("%d")` into an `unsigned` (`openspin.cpp:206`); overflow is undefined and libc
dependent.
**Reproduced** (`EXCEPT/eeprom_exceeded`, `-q -e -M 4294967296`): `Object exceeds runtime memory limit by 7 longs.`, the
shortfall the same program gives for `-M 0`: the value acted as 0. The sanitizer cannot see a libc conversion, so it
shows nothing; `p1gold` lists the leg as a marker that may be stale.
**Controls.** `-q -e -M 0`, run by hand: the same shortfall; `-M 16777217`: the usage text, rc 1 (`CLI/basic` run).
**Goldens.** Defect: none (`no-golden=33`: the `eeprom-size=4294967296` run of `eeprom_exceeded`). Control:
`basic/top.loud.M=16777217.{exit,stderr}.GOLD` (the usage text); the other run of the case, `-M 28`, has
`eeprom_exceeded/top.e.M=28.errout.GOLD`.
**Corrected behaviour (decided).** An overflowing `-M` value is a usage error, rc 1.
**Difference for users.** OpenSpin's behaviour for an `-M` value beyond 32 bits depends on the C library; PNut-Fusion
reports a usage error.

## 34. An unwritable output file is silent

**Reproduced** (`EXCEPT/missing_top`, `-q -o nonexistent_dir/x.binary top.spin`): rc 0, no output, no file
(`openspin.cpp:431-437` has no `else`). **Control** (`-q -o x.binary top.spin`, run by hand): rc 0, `x.binary` written
(28 bytes).
**Goldens.** The defect leg is a raw run: `missing_top/raw.-q.-o.nonexistent_dir%2Fx.binary.top.spin.exit.GOLD` (exit
0). The control has no golden.
**Corrected behaviour.** An error message and rc 1. **Authority.** A write that fails is a failure.
**Difference for users.** OpenSpin exits 0 without a word when it cannot write the output file; PNut-Fusion reports it
and exits 1.

## 35. UTF-8 decode reads past the buffer (UB)

**Defect.** `DecodeUtf8` indexes `pBuffer[1..5]` unconditionally (`textconvert.cpp:23-47`) and the result is cast to
`unsigned short` (`:216`); reached only with `-p` and a UTF-8 file ending in a lone lead byte.
**Reproduced** (`CLI/enc_utf8_trunc`, `-p -q top.spin`): rc 1, `(3:1) Unrecognized character` built from bytes past the
allocation. Sanitizer build: `heap-buffer-overflow`, READ of size 1, `textconvert.cpp:47`, `DecodeUtf8`, 0 bytes after a
21-byte block.
**Control** (same case, `control.spin`): rc 0, a 28-byte image; sanitizer clean.
**Goldens.** Defect: none (`no-golden=35`: top.spin); the control run, `control.spin`, carries `no-golden=29`.
**Corrected behaviour.** An error that does not depend on memory.
**Difference for users.** OpenSpin can read past the file buffer when a UTF-8 file ends in a truncated sequence;
PNut-Fusion reports a decode error.

## 36. `-o -D` parsing

**Defect.** The second option scan (`openspin.cpp:390-419`) does not skip option values, so `-o -D` (the first scan
takes `-D` as the output file name) is read again as a `-D` with no value.
**Reproduced** (`CLI/basic`, raw `top.spin -o -D`): the banner, `Compiling...`, `top.spin`, then the banner and the
usage text, rc 1. **Controls.** `top.spin -o x.binary -D X`, run by hand: rc 0, a 76-byte image; `top.spin -D` (no
`-o`): the usage text before `Compiling...`, rc 1.
**Goldens.** Defect: `basic/raw.top.spin.-o.-D.{exit,stderr,stdout}.GOLD`. Control:
`basic/raw.top.spin.-D.{exit,stderr}.GOLD`; the `-o x.binary -D X` leg has no golden.
**Corrected behaviour.** One reading of the command line for both scans.
**Difference for users.** OpenSpin reads `-o -D` two different ways; PNut-Fusion reads it one way.

## 37. `strcpy` overruns (UB)

**Defect.** `strcpy(outputFilename, infile)` copies an unbounded argument into a 256-byte stack buffer
(`openspin.cpp:343, 347`; also `:376`, `CompileSpin.cpp:242, 644`).
**Reproduced.** The input is a path of 309 characters (six nested folders). A path over 255 characters is not a
portable corpus path, so there is no corpus case; it was built by hand. On the pinned binary six runs compile (rc 0)
but ignore `-q` (the banner is printed) and write no `top.binary`: the overrun has overwritten the output name and the
quiet flag; the image goes to a file with a garbage name that differs from run to run, or to none (the control honours
`-q` and writes a 28-byte `top.binary`). Sanitizer build: `stack-buffer-overflow`, WRITE of size 309,
`openspin.cpp:347`, `'outputFilename'` (309 bytes written into a 256-byte variable).
**Control.** A path of 145 characters: rc 0, `-q` honoured, `top.binary` written; sanitizer clean.
**Goldens.** None (no corpus case).
**Corrected behaviour.** Bounded copies; a path of any length handled.
**Difference for users.** OpenSpin overruns a stack buffer on a path of 256 characters or more; PNut-Fusion has no such
limit.

## 38. `-u -t` shows only the top file

**Reproduced** (`UNUSED/ume_verbose`, `-u -t top.spin`): `top.spin` alone, rc 1. **Control** (`-t top.spin`, run by
hand): `top.spin`, `|-used.spin`, `|-unusedobj.spin`, rc 1 (the exit code is entry 2). The first pass is quiet and the
final pass is skipped for `-t` (`CompileSpin.cpp:213, 666-668`).
**Goldens** (`-u`-only): `ume_verbose/top.loud.u.t.{exit,stdout}.GOLD`.
**Corrected behaviour.** The tree, as `-t` alone prints it.
**Difference for users.** With `-u`, OpenSpin's `-t` prints only the top file.

## 39. The preprocessor defects D2-D15

One entry, one root: the preprocessor's state and word parsing. Every sub-defect below has a defect leg and a control
leg. (D7 is entered under 29.)

| D | Defect | Reproduced | Control | Corrected behaviour |
|---|---|---|---|---|
| D2 | `{` inside a string disables macros | `PREPROC/brace_string` `(8:10) Expected an expression term` | `brace_string_control` rc 0 | a string never starts a comment |
| D3 | `{` in a `'` comment disables macros | `linecomment_brace` same error | `linecomment_ctl`: the same program with a `'` comment that holds no brace, rc 0 | a `'` comment never starts a brace comment |
| D4 | comment depth leaks across files and passes | `OBJ/incomment_leak` `(2:9) Expected "," ...` | `incomment_leak_control` rc 0 | state reset per file and pass |
| D5 | CRLF shifts line numbers once a macro is used | `crlf_define` `(6:7)` | `crlf_control` `(5:7)` | the true line |
| D6 | UTF-16 without BOM loses the first character | `utf16_nobom` `(1:7) Expected "=" ...` | `utf16_control` rc 0 | the character kept |
| D8 | `mungetc` underflow | `include_2byte` doubles the first byte; `include_1byte` loses the newline | `include_3byte_control` reads `5` whole | no underflow |
| D9 | an error in an include carries the includer's name and line | `EXCEPT/include_lineno` `top.spin(7:7)` for line 4 | `lineno_ctl`: the same top with the `#include` line replaced by a comment: the error is at `(4:7)` | origin tracking |
| D10 | `-u` repeats messages and warns "redefining" | `UNUSED/define_second_pass` | the same without `-u`: once, no warning | no repeat, no warning |
| D11 | one unterminated `#if` reported three times | `EXCEPT/unterminated_cross` | `unterm_ctl`: one file with a single unterminated `#ifndef`: reported once | frames matched by frame |
| D12 | an include of a missing file is silent | `include_basic` (includes `missing.spin`) rc 0, no output | `EXCEPT/include_badquote` does speak | "Unable to open file" |
| D13 | names starting with `_` never substitute | `underscore_macro` `Undefined symbol` `_X` | `dir_cond` (plain name works) | `_X` and `__SPIN__` substitute |
| D14 | `#else` text printed for `#elseifdef`/`#elseifndef` | `EXCEPT/dir_errors` lines 3 and 4 | line 2 (`#else`), line 5 (`#endif`) | the right keyword |
| D15 | a self-include ends in the file counter | `EXCEPT/self_include` `Too many files!`, rc 254 | `include_basic` finishes | a cycle is detected |

A case without an area prefix is in `PREPROC`.

**UB legs.** D8 with a one-byte file (`PREPROC/include_1byte`) and `only_newline` read before the buffer: sanitizer
build `heap-buffer-overflow`, READ of size 1, `preprocess.cpp:72` (`mgetc`), 1 byte left of a 2-byte block; the
control `include_3byte_control` is clean.
**Goldens.** Defect goldens: `brace_string`, `linecomment_brace`, `incomment_leak`, `crlf_define`, `utf16_nobom`,
`include_2byte`, `include_lineno`, `underscore_macro`, `self_include` `/top.errout.GOLD` (self_include also
`top.exit.GOLD`); `define_second_pass/top.u.binary.GOLD`, `top.u.stderr.GOLD` (`-u`-only);
`unterminated_cross/top.{binary,stderr}.GOLD`; `include_basic/top.binary.GOLD`; `dir_errors/top.{binary,stderr}.GOLD`.
No golden: `include_1byte`, `only_newline` (`no-golden=39`). Control goldens: the controls' `top.binary.GOLD` or
`top.errout.GOLD`, `include_badquote` and `dir_cond/top.{binary,stderr}.GOLD`; `linecomment_ctl/top.binary.GOLD`,
`lineno_ctl/top.errout.GOLD`, `unterm_ctl/top.{binary,stderr}.GOLD`.
**Authority.** Readings of the source: D2 the word parser keeps a quoted string as one word so it is not expanded, then
the comment tracker reads the string (`preprocess.cpp:484-499`); D3 `pp_setcomments(..., "'", "{", "}")` passes a
line-comment string that is never used (`:996-1001`); D4 comment depth is never reset (`pp_init` only); D10 define
state is restored before a parent's second pass, not before `restart_compile` (`CompileSpin.cpp:291-295`); D12 the
"Unable to open file" branch exists (`:328`) but `mopen` never returns NULL; D13 the predefined values are set for
substitution; D14 wrong keyword in the text (`:752`). **Open: D9 is arguably a design limitation (no `#line` or origin
tracking); PNut-Fusion treats it as needing include-origin tracking.**
**Difference for users.** OpenSpin's preprocessor mishandles braces in strings and comments, comment state across files,
CRLF line numbers, UTF-16 without a BOM, tiny includes, the origin of errors in includes, messages on the `-u` restart,
nested `#if` frames, missing includes, `_`-leading macro names, `#elseif` messages and self-includes; PNut-Fusion does
not.

## 40. A constant expression with more than 32 pending operators overruns `savedOp[32]` (UB)

**Defect.** `savedOp[currentOp]` is written without a bound (`ExpressionResolver.cpp:135, 197`) and read at
`currentOp-1` (`:633`), overrunning into the distiller's `dis_ptr` and `dis[]`.
**Reproduced** (`CON/con_int_fold_e40`: forty `!` and forty `-` before `5`): rc 0, a 36-byte image with the correct
values 5 and 5 on this build. Sanitizer build: `ExpressionResolver.cpp:197:60` `index 32 out of bounds for type 'int
[32]'` and `:633:65` `index 39 out of bounds for type 'int [32]'`.
**Controls.** `CON/con_ctl` (short expressions): sanitizer clean; `CON/con_int_fold`: compiles.
**Goldens.** Defect: none (`no-golden=40`: `con_int_fold_e40`). Control: `con_int_fold/top.binary.GOLD`,
`con_ctl/top.v.binary.GOLD`.
**Corrected behaviour.** No write outside the array; PNut-Fusion either evaluates any number of pending operators or
refuses an over-complex expression with "Expression is too complex" (its choice); for this case 5 and 5.
**Difference for users.** OpenSpin overruns an internal array on a constant expression with more than 32 pending
operators; PNut-Fusion does not.

## 41. `mathStack[-1]` (out of bounds, exempt, goldens kept)

**Finding.** `ExpressionResolver.cpp:48` (read) and `:620` (write): `mathStack[mathCurrent - 1]` with `mathCurrent == 0`
reaches the adjacent `int mathCurrent`. Over the corpus scan it is 121 of 124 host-varying findings.
**Decision.** Entered, and exempt: no output differs, so the goldens stay, and `p1gold` counts it apart ("exempt
mathStack finding, counted apart and golden kept"). It is an out-of-bounds read and write, so PNut-Fusion must not
copy it, and the corrected behaviour ("PNut-Fusion reads no slot outside its stack") has no visible effect on this
build either. It is not a user-visible difference and is left out of the user-facing list.
**Reproduced** (`DAT-PASM/data_label_refs`, `-q`): rc 0, an 80-byte image, equal to the golden; sanitizer build:
`ExpressionResolver.cpp:48:71 index -1 out of bounds for type 'int [16]'`. **Control** (`CON/clk_rcfast_only`):
sanitizer reports no `ExpressionResolver.cpp:48`.
**Goldens.** `data_label_refs/top.binary.GOLD` (kept). No no-golden leg.
**Corrected behaviour.** PNut-Fusion reads and writes no slot outside its stack. **Difference for users.** None.

---

# Entries from the upstream OpenSpin issues

`https://github.com/parallaxinc/OpenSpin/issues`: the open issues were checked on 2026-12-07, with no open pull
request. Each maintainer position below is as recorded on the issue that day; the issue page is the source. Issues #25
and #44 are feature requests and have no entry.

## 42. Data after a `res` in DAT is placed as if the `res` space did not exist (upstream #42) - ORIGINAL

**Issue:** `https://github.com/parallaxinc/OpenSpin/issues/42`. **Maintainer:** original behaviour, documented.
**Reproduced.** `DAT-PASM/dat_directives` (`-v`): `b res 1`, `c res`, `d res 3` and `e` (after `org`) all share image
offset `$2C`, and the image holds `a`=1, `e`=2, `f`=3, the `nop` word, `g`=4 with no gap for the five `res` longs. A
`DAT-PASM/res_dat` `top.spin` (`a long`, `b res 2`, `c long`): `C`'s cog address is `$0C` (3 longs in) but its data is
the second long of the image (`$11111111 $22222222`).
**Control.** `res_dat` `ctl_long.spin`, the same program with `long 0[2]` in place of `res 2`: the same cog address for
`C`, and its data is the fourth long, after two zero longs.
**Goldens.** `dat_directives/top.binary.GOLD` (equal to the pinned output; entry 22's control leg),
`res_dat/top.v.binary.GOLD`; control `res_dat/ctl_long.v.binary.GOLD`. No no-golden leg.
**Behaviour.** `res` reserves cog space and adds no image bytes, so data after it sits in the image where it would be if
the space were absent; this is the documented `res` and is kept byte for byte. **Improvement (opt-in):** a warning when
data follows a `res` inside the loaded image.
**Difference for users.** None by default; a warning is available for data after a `res`.

## 43. A local array sized by a child constant is "Undefined symbol" (upstream #30) - ORIGINAL

**Issue:** `https://github.com/parallaxinc/OpenSpin/issues/30`. **Maintainer:** design limitation: locals are sized
before the child objects are compiled.
**Reproduced** (`OBJ/child_const_local_size`): `PUB init | params[c#SIZE]`: `top.spin(8:19) : error : Undefined symbol`,
Offending Item `c`; `via_con.spin` (the constant copied to a CON of the parent, `COUNT = c#SIZE`): the same at
`(10:19)`, Offending Item `COUNT`.
**Control** (`control.spin`): `long held[c#SIZE]` as a VAR array: rc 0, a 48-byte image.
**Goldens.** Defect `child_const_local_size/top.errout.GOLD`, `via_con.errout.GOLD`; control `control.binary.GOLD`.
**Behaviour.** Kept: rejecting it is OpenSpin's (`PropellerCompiler.cpp:580`, class OS-CHILD-CONST-LOCAL). Accepting it
would be a language extension; PNut-Fusion does not by default.
**Difference for users.** None.

## 44. `-u` prints preprocessor messages twice (upstream #37 remainder) - DEFECT

**Issue:** `https://github.com/parallaxinc/OpenSpin/issues/37` (the part still open). The golden shows it doubled.
**Reproduced** (`PREPROC/warning_twice_unused`, `openspin -u top.spin`): `top.spin:3: warning: #warning:  the
preprocessor reports this line` appears twice. **Control** (`openspin top.spin`): once.
**Goldens** (`-u`-only defect): `warning_twice_unused/top.loud.u.stderr.GOLD` (doubled); control
`top.loud.stderr.GOLD`. This is the same restart as entry 39 D10.
**Corrected behaviour.** Each preprocessor message once. **Authority.** The control.
**Difference for users.** With `-u`, OpenSpin prints preprocessor messages twice; PNut-Fusion prints them once.

## 45. `ina` as a destination (`test ina, x`) is accepted silently (upstream #43) - ORIGINAL

**Issue:** `https://github.com/parallaxinc/OpenSpin/issues/43`.
**Reproduced** (`DAT-PASM/ina_dest` `top.spin`, `test ina, #1 wz`): rc 0, no message and no warning, the word
`$627FE401` (destination field `$1F2`, `ina`). **Control** (`ina_dest` `ctl_range.spin`, `test $200, #1 wz`):
`Destination register cannot exceed $1FF`, so the assembler does report range errors.
**Goldens.** `ina_dest/top.binary.GOLD`; control `ina_dest/ctl_range.errout.GOLD`.
**Behaviour.** The P1 hardware reads the shadow register for a destination operand, not the pins;
OpenSpin assembles the instruction as written and says nothing, as the original compiler does. Kept byte for byte.
**Improvement (opt-in):** a warning when `ina` or `inb` is a destination that is read.
**Difference for users.** None by default.

## 46. `-d -v` prints another object's leftover documentation - DEFECT

**Defect.** The doc buffer is allocated and zeroed once per compile (`CompileSpin.cpp:626-628`) and each object's doc is
written from offset 0. When the top object's documentation is shorter than a child's and ends without a CR,
`DumpDoc`'s `strstr` (`CompileSpin.cpp:552`) runs past `doc_length` into the child's text. Deterministic (the buffer is
zeroed), not UB, so the goldens stand.
**Reproduced** (`PROGRAMS/TPA81Object`, `TPA81Object.spin doc listing`): the last doc line prints ` TPA81 i2c
Addressng application to see the last 32 ack/naks returned in a multi-write operation.`, the top's text followed by the
tail of the child's. **Control** (`i2cObject.spin doc listing`): the child alone prints the whole line (`-> Implemented
to allow the calling application to see the last 32 ack/naks returned in a multi-write operation.`).
**Goldens.** `TPA81Object.loud.d.v.{binary,exit,stdout}.GOLD` (defect, line 298); `i2cObject.loud.d.v.stdout.GOLD`
(control, line 210). A scan finds 65 doc runs in the corpus whose last doc character is not a CR.
**Corrected behaviour.** Print exactly `doc_length` bytes.
**Difference for users.** OpenSpin's `-d -v` can append the tail of a child's documentation to the top object's;
PNut-Fusion prints exactly the object's own text.

---

## Not entered

- Rounding of negatives (`round(-2.5)` = -2): a suspicion, unsettled until checked against a Parallax compiler.
- A label-only line takes its type from the previous line, and the `spinc` LABEL class: provisional until checked
  against a Parallax compiler.
- A `byte 1,` read out of range in pass 0 while the compile still fails correctly in pass 1, and
  `CleanUpUnusedMethodData` freeing nothing (a harmless leak): internal, no observable output.
- The 15-bit wrap of a two-byte relative address: a hazard, not shown to produce wrong output.

## Observations that are not entries

- **Entry 9** is not seen by a single sanitizer scan (`p1gold` calls its marker possibly stale); repeated runs show an
  intermittent SEGV on the sanitizer build, so the marker stays.
- **Entries 24 and 33** are called possibly stale by `p1gold`'s scan (no host-varying finding). Both rest on formal UB
  the sanitizer cannot see, so their markers stay. Entry 26 carries no marker, as its entry explains.
- **Entry 37** has no corpus case (path length rule).
