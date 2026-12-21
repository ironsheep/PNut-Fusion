# OpenSpin 1.00.81 (commit d1991aa) - defect ledger

This is the maintainers' record of the defects found in OpenSpin d1991aa, beside the corpus cases that show them. It
is read by `internal/p1corpus`: a run marked `no-golden=<n>` in an area's `MANIFEST` must name an entry of this table
whose column "Legs with no golden" names at least one case, and a run marked `corrects=<n>` must name an entry whose
class is DEFECT, UB, NEW or implementation-defined. A corrected run's expected files, beside its goldens, hold what
PNut-Fusion produces in place of OpenSpin's output; how each was derived is recorded in the area's
`EXPECT-PROVENANCE.md`.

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
- NEW: a defect entered after the corpus was closed, held like a DEFECT.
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
| 4 | `-u` string scan reads string bytes as calls | DEFECT, UB | yes | `UNUSED/um_string_call`, `UNUSED/u_string_callbytes_ctl_6` |
| 5 | `-u` merges two files with identical images | DEFECT | yes | |
| 6 | `-u` object-name index drift | DEFECT, UB | yes | `UNUSED/um_name_lead` |
| 7 | `-u` crash for a child 32 KiB or more away | DEFECT, UB | yes | `UNUSED/um_short_offset` (top.spin) |
| 8 | an image of 64 KiB or more is truncated silently | DEFECT | | |
| 9 | a child of 32 KiB or more is read at a negative offset | DEFECT, UB | | `EXCEPT/child_psize_over_32k` |
| 10 | a bad object is named wrongly, with no position | DEFECT | | |
| 11 | negative array sizes accepted | DEFECT | | |
| 12 | message says 4096, limit is 8192 | DEFECT | | |
| 13 | negative `_STACK` sum accepted | DEFECT | | |
| 14 | doc mode prints negative sizes | DEFECT | | |
| 15 | doc mode drops result names | DEFECT | | |
| 16 | the 128k message for any `-M` | DEFECT | | |
| 17 | 256 cases and a larger block stack, where Parallax's compiler allows 64 | DEFECT | | |
| 18 | a ninth block level overruns the block stack | DEFECT, UB | | `SPIN/nest_9_if_next_wrong`, `EXCEPT/nest_case_10`, `EXCEPT/nest_if_10`, `EXCEPT/nest_lookup_too_deep`, `EXCEPT/nest_repeat_10` |
| 19 | the 257th string overruns the string table | DEFECT, UB | | `EXCEPT/string_count_257`, `EXCEPT/string_count_258`, `EXCEPT/string_too_many` |
| 20 | names, DAT scopes and the PUB/CON list larger than Parallax's; a 256-character label overruns `symbolBackup` | DEFECT, UB | | `DAT-PASM/local_label_256` (`listing`), `DAT-PASM/local_label_256_doc` (`quiet`), `EXCEPT/dat_local_name_256` |
| 21 | negative DAT operands accepted | DEFECT | | |
| 22 | negative `ORG` accepted | DEFECT | | |
| 23 | float and integer messages crossed | DEFECT | | |
| 24 | a float literal beyond 3.4e38 is accepted | DEFECT, UB (formal) | | `CON/con_float_fold_e24`, `CON/float_double_normal_e24`, `CON/numbers_lists_e24` |
| 25 | constant divide by zero | DEFECT, UB | | `CON/con_int_fold_e25`, `CON/div_zero` |
| 26 | constant `**` loses its carry | DEFECT | | |
| 27 | constant shift and rotate counts of 32 or more | DEFECT, UB | | `CON/con_int_fold_e27`, `CON/rotate_ops_e27` |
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
| 40 | more than 32 pending operators overrun `savedOp[32]`; 10 values where Parallax's compiler holds 16 | DEFECT, UB | | `CON/con_int_fold_e40` |
| 41 | `mathStack[-1]` | exempt: out-of-bounds, goldens kept | | none |
| 42 | upstream #42: data after a `res` | ORIGINAL | | |
| 43 | upstream #30: a local array sized by a child constant | ORIGINAL | | |
| 44 | upstream #37: `-u` prints preprocessor messages twice | DEFECT | yes | |
| 45 | upstream #43: `ina` as a destination | ORIGINAL | | |
| 46 | `-d -v` prints another object's leftover documentation | DEFECT | | |
| 47 | a name of another hash key between two names of one key hides the older | DEFECT | | |
| 48 | `^^` of an integer reads its operand signed | NEW | | |
| 49 | float arithmetic and `float()` round to even, in IEEE's arithmetic | NEW | | |
| 50 | a float literal is read as the nearest float, through a double | NEW | | |
| 51 | `round` adds a half in single precision and truncates toward zero | NEW | | |
| 52 | a float below the smallest normal float rounds to nearest | NEW | | |
| 53 | a filename character is judged by its low byte, and DEL is accepted | NEW | | |
| 54 | `><` past 32 reads copies of the sign | NEW | | |
| 55 | an object with children is loaded again after them: its messages are told twice and its files opened twice | NEW | | |

The 39 `no-golden` markers of the corpus use entries 4, 6, 7, 9, 18, 19, 20, 24, 25, 27, 28, 29,
33, 35, 39 and 40: 2, 1, 1, 1, 5, 3, 3, 3, 2, 2, 1, 10, 1, 1, 2 and 1 of them, in that order. All are in the focused
areas: no run of `PROGRAMS` carries one.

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
**Corrected behaviour.** `-u` marks cognew targets as OpenSpin does, object by object, and repeats the pass until it
marks nothing more, so the order of the OBJ lines does not change what is kept. The fixed point is at OpenSpin's own
granularity: a cognew target is marked when its object has a marked method, as OpenSpin's single pass marks it. Removing
a method that only a dead method's `cognew` names is dead-code removal, PNut-Fusion's opt-in work, and is not part of
this correction; so the only run it changes is `cognew_order_fail`.
**Authority.** The plain compile of the same sources (the golden above), and the control, whose `-u` image is its
plain image byte for byte; Spin Tools' `spinc -u` compiles it (`testdata/p1/spinc-classes.txt`, class OS-U-OBJORDER).
**Runs and expected files.** `cognew_order_fail` `[top.spin quiet unused]` carries `corrects=1`. Every method of the
program is reached (`main` calls `i.start`, whose `cognew` names `worker`, which calls `j.run`, whose `cognew` names
`loop`), so `-u` removes nothing and its image is the plain compile's: `top.u.binary.EXPECT` is
`cognew_order_fail/top.binary.GOLD`, whole (92 bytes), and `top.u.errout.EXPECT-ABSENT` says the run prints no error.
The control shows the same of the pinned binary: `openspin -q top.spin` on `cognew_order_ctl` writes the image of
`cognew_order_ctl/top.u.binary.GOLD`, byte for byte. Recorded in `UNUSED-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/p1/unused` (`usage.markStarts`) repeats the cognew pass over the
objects with a marked method until a pass marks no method. The unit tests `TestCorrectedPrograms`
(`cognew_order_fail`, held to the expected image) and `TestCognewMarkingReachesAFixedPoint` (a target reached through
two objects passed over in OBJ order) hold it.
**Difference for users.** With `-u`, OpenSpin can reject a valid program depending only on the order of its OBJ lines;
PNut-Fusion accepts it.
**Since OpenSpin's `-u` was retired.** PNut-Fusion's `-u` is no longer OpenSpin's algorithm. DCR case: `cognew_order_fail`.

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
**Corrected behaviour.** Exit 0 for all three modes when the program compiles, and 1 when it does not; `-f` prints the
de-duplicated list of accessed files, one per line, in the order they were first opened, as the loop at `:446-464`
would. A program compiles under `-t`, `-s` or `-f` exactly when its plain compile with the same options writes an
image: the three modes run the same compile, the runtime-memory check included (`CompileSpin.cpp:366-375`), and only
the final composing of the image, which fails only under `-e`, is skipped. OpenSpin's list would print each path as it
recorded it, the absolute path its `realpath` gives for a file opened by the name it was given; PNut-Fusion prints a
path under the working folder relative to it, with `/` between its parts, so the list is the same on every host and in
every folder the program is compiled in.
**Authority.** OpenSpin's own code (the loop exists and is unreachable only because of the early return) and its usage
text. Whether the Propeller Tool exits 0 here is unsettled until checked against a Parallax compiler.
**Runs and expected files.** 161 runs carry `corrects=2`, each held to an exit file holding `0`:
- in `PROGRAMS`, the `tree` and `symbols` runs of each top whose default compile writes an image (its binary golden,
  or its binary expected file, exists): 150 runs of 75 tops and include sets, made by rule (class R) from the
  goldens alone; the 2 tops whose default compile fails keep exit 1. The rule and the method are in
  `PROGRAMS/EXPECT-PROVENANCE.md`; `internal/tools/p1import` marks the same runs by the same rule from the compiles it
  runs.
- in the focused areas, written by hand (class H) where a golden shows the compile succeeds: `CLI/basic` `[tree]`,
  `[files]`, `[symbols]`; `CLI/defines` `[raw: -DFOO -D BAR -s top.spin]` and `[raw: -DFOO=5 -s top.spin]` (the other
  two raw runs end in an error, and keep exit 1); `CLI/top_in_subdir` `[sub/top.spin tree]`; `OBJ/nest_ok` `[tree]`;
  `PREPROC/directive_line1` `[control.spin symbols]`, and `[top.spin symbols]` (`corrects=2,29`, which compiles once
  its line-1 directive is done); `UNUSED/ume_verbose` `[unused tree]` (`corrects=2,38`) and `[unused symbols]`.

`CLI/basic` `[files]` also has its stdout, which OpenSpin's golden leaves empty, held to `top.loud.f.stdout.EXPECT`:
`top.spin`, then `child.spin`, each on its own line. Recorded in each area's `EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/cli` (`compileOpenSpin`) returns 0 after a report mode whose compile
succeeds, and for `-f` prints `fileList`, the files the compile opened, each once. The unit tests
`TestOpenSpinReportModes`, `TestOpenSpin` and `TestOpenSpinTreeIsNotTheObjectTree` (`internal/cli`) hold the exit codes
and the list, and `TestExitCorrectedRuns` (`internal/tools/p1import`) holds the `PROGRAMS` manifest to the rule.
**Difference for users.** `-t`, `-s` and `-f` exit 0 on success; `-f` prints its file list, with paths relative to the
working folder.

## 3. `-u` keeps a call to a child constant spelled with the object suffix out of the usage scan, then rejects it

**Defect.** When a child's OBJ line names it with `.spin` (`l : "leaf.spin"`) and `-u` removes the child (no live
method), a parent that still reads `l#K` fails with `Expected a constant name`.
**Reproduced** (`UNUSED/u_const_suffix_fail`): `openspin -u -q top.spin` rc 1, `mid.spin(8:16) : error : Expected a
constant name`, Offending Item `K`. Two corpus programs fail the same way: `PROGRAMS/JET_Engine_Tile_Sprite_driver__JETENGN2`
(`JET_v02.spin quiet unused`, `JET_v02.spin(14:18)`) and `PROGRAMS/LR3_DriverDemo_1` (`LR3DriverDemo_1_1.spin quiet
unused`, `Servo32v7.spin(113:62)`, the shared `lib/Servo32v7.spin`, whose UTF-16 text names `Servo32_Ramp_v2.spin`).
The import of 2026-12-08, which held every program of the OBEX, showed the defect in four more.
**Controls.** The same sources without `-u` (a run by hand over the case files): rc 0, 76-byte image;
`UNUSED/u_const_suffix_ctl_kept` (`setit` also calls `l.run`, so the child stays) rc 0;
`UNUSED/u_const_suffix_ctl_nosuffix` (`l : "leaf"`) rc 0.
**Goldens** (all `-u`-only): `u_const_suffix_fail/top.u.errout.GOLD`; the `PROGRAMS` tops' `.u.errout.GOLD` files
(`JET_v02.u.errout.GOLD`, `LR3DriverDemo_1_1.u.I=..%2Flib.errout.GOLD`): 3 corpus cases. Control goldens:
`u_const_suffix_ctl_kept/top.u.binary.GOLD`, `u_const_suffix_ctl_nosuffix/top.u.binary.GOLD`.
**Corrected behaviour.** `-u` accepts the program; a constant reference never needs the child's code. A child is found
by its file's name with or without the `.spin` its OBJ line gives, so the program compiles under `-u` to what it
compiles to when the OBJ line leaves `.spin` off; the removal block names the child as its OBJ line spells it.
**Authority.** The plain compile and `spinc -u` accept the program (`spinc-classes.txt`, class U-SUFFIX), and the order
of the OBJ lines does not matter. The pinned binary compiles each program under `-u` once the OBJ line leaves `.spin`
off, which changes no byte of the image: the plain image of each variant below is its case's binary golden, byte for
byte.
**Runs and expected files.** 5 runs carry `corrects=3`: `u_const_suffix_fail` `[top.spin unused quiet]`, and the
`quiet unused` and `unused listing` runs of the two `PROGRAMS` tops above (JET_v02.spin, LR3DriverDemo_1_1.spin). The
error golden of each quiet run has an `.EXPECT-ABSENT` file. `u_const_suffix_fail/top.u.binary.EXPECT` is
`u_const_suffix_ctl_nosuffix/top.u.binary.GOLD`, whole: the two cases differ only in `mid.spin`'s OBJ line,
`l : "leaf.spin"` against `l : "leaf"` (class V, the control being the variant). The `PROGRAMS` files (class V) are the
pinned binary's output for the case with these OBJ lines written without `.spin`, each in its file's own encoding:

```
JET_v02.spin        tv    : "JET_v02_composite"   gfx   : "JET_v02_rendering"
lib/Servo32v7.spin  SERVO : "Servo32_Ramp_v2"     (LR3DriverDemo_1_1)
```

The binary and exit files are the variant's, and the removal block (`<top>.u.removed.EXPECT`) is the variant's with
the one removed object that the case's OBJ line spells with `.spin` written back with it: `JET_v02_rendering.spin`.
The derivation is in `UNUSED-tests/EXPECT-PROVENANCE.md` and
`PROGRAMS/EXPECT-PROVENANCE.md`; `internal/tools/p1import` marks the `PROGRAMS` runs (`markedTops`).
**PNut-Fusion's behaviour, as built.** `internal/p1/unused` (`removal.drop`) looks a removed child's interface up by
its file's name with `.spin` taken off, as it is recorded. The unit tests `TestCorrectedPrograms`
(`u_const_suffix_fail`) and `TestChildUsedForConstants` hold it.
**Difference for users.** With `-u`, OpenSpin rejects `obj#CONST` when the child is removed and its OBJ line ends in
`.spin`; PNut-Fusion accepts it.
**Since OpenSpin's `-u` was retired.** PNut-Fusion's `-u` is no longer OpenSpin's algorithm. DCR case: `u_const_suffix_fail`, `prog_JET_Engine_Tile_Sprite_driver__JETENGN2`, `prog_LR3_DriverDemo_1`.

## 4. `-u` string scan runs past a string's end (UB, crash)

**Defect.** `-u` decodes the bytes of a string literal as opcodes. `string(6, 1, 1)` reads as `callobj objnum=1
pubnum=1`; the range guard passes, entry 0 is a method slot, `GetObject` returns NULL and `MarkCalls` dereferences it
(`UnusedMethodUtils.cpp:631`, `:919`, `:934`).
**Reproduced** (`UNUSED/um_string_call`, `openspin -u -v top.spin`): rc 139 on the pinned binary. Sanitizer build: SEGV
in `MarkCalls`. `UNUSED/u_string_callbytes_ctl_6` (`-u -q`): rc 0, a 56-byte image on the pinned binary, but the
sanitizer build reports `heap-buffer-overflow`, READ of 4 bytes, `UnusedMethodUtils.cpp:919`. The import of
2026-12-08, which held every program of the OBEX, showed the same host-varying finding in four runs of two programs
(the `quiet unused` and `unused listing` run of each top); the corpus keeps neither.
**Controls.** `um_string_call` `ctl.spin` (`string(1, 1, 1)`): `-u -v` completes, removes `ctl.spare`;
`UNUSED/u_string_callbytes_ctl_123` (`-u -q`): rc 0, 56-byte image, sanitizer clean.
**Goldens.** Defect legs: none (`no-golden=4`: `um_string_call` top.spin `unused listing`,
`u_string_callbytes_ctl_6` top.spin `unused quiet`); `p1gold` captures no golden for a no-golden leg. Control goldens:
`um_string_call/ctl.loud.u.v.{binary,exit,stdout}.GOLD`, `u_string_callbytes_ctl_123/top.u.binary.GOLD`.
**Corrected behaviour.** No crash and no out-of-bounds read: the scan of a method stops where its code ends and its
strings begin, so a string constant never marks a call. The result is what the pinned binary gives for the same
program with string bytes that read as no call.
**Authority.** The program is valid (plain compile). A legal program must not crash the compiler, whatever the
imprecision of a byte-level scan. The controls: a string whose bytes read as no call changes nothing else.
**Runs and expected files.** `um_string_call` `[top.spin unused listing]` and `u_string_callbytes_ctl_6`
`[top.spin unused quiet]` carry `corrects=4` beside `no-golden=4`:
- `um_string_call/top.loud.u.v.{binary,exit,stdout}.EXPECT` (class G) are the control `ctl.spin`'s goldens, the
  program with `string(1, 1, 1)` in place of `string(6, 1, 1)`, with the string's first byte `$01` made `$06`. In the
  image (offset 31) the checksum byte at 5 is then `$28`, not `$2D`, so the bytes sum as before; in the stdout the
  hex dump shows `06` for `01` and the object's own checksum at `$18` as `89`, not `8E` (`language_version` less the
  sum of its bytes, `PropellerCompiler.cpp:1597-1603`); the file is named `top.spin` and its unused method `top.spare`
  where the control has `ctl`. The exit holds `0`.
- `u_string_callbytes_ctl_6/top.u.binary.EXPECT` (class V) is the pinned binary's `-u -q` image of the case with
  `string(1)` in place of `string(6)`, which the sanitizer build passes clean, with the string's byte (offset 39) made
  `$06` and the checksum `$FF` made `$FA`:

```
OBJ
  c : "child"

PUB main | s
  c.used
  s := string(1)
  repeat
```

Both are recorded in `UNUSED-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` records where each method's code ends (`Method.CodeEnd`),
and `internal/p1/unused` (`usage.scanMethods`) scans each method only up to it. The unit test `TestCorrectedPrograms`
(`um_string_call`, `u_string_callbytes_ctl_6`) holds it to the expected files.
**Difference for users.** With `-u`, OpenSpin can crash or misread a string literal as a call; PNut-Fusion cannot.
**Since OpenSpin's `-u` was retired.** PNut-Fusion's `-u` is no longer OpenSpin's algorithm. DCR case: `um_string_call`, `u_string_callbytes_ctl_6`.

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
**Runs and expected files.** `um_twin_files` `[top.spin unused listing]` carries `corrects=5`; its exit, stdout and
binary are held to `top.loud.u.v.{exit,stdout,binary}.EXPECT` (class V). The variant is the case with `B.spin`'s unused
method returning 3, so the two files differ and OpenSpin does not merge them before its scan:

```
PUB go
  return 1

PUB spare
  return 3
```

The pinned binary removes `A.spare` and `B.spare`, after which the two objects are identical again and are merged in
the image as the plain compile merges them: the image (56 bytes) and the stdout are the variant's, but for one line.
OpenSpin's "bytes saved" is the first compile's program size less the final one's (`CompileSpin.cpp:670`, `:712`); the
variant's first compile holds both objects whole (68 bytes of program, `28 bytes saved`), the case's first compile
holds them merged, as its plain compile does (48 bytes, a 64-byte image), so the line is `    8 bytes saved`. The
exit holds `0`. Recorded in `UNUSED-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/p1/unused` (`newRemoval`, `usage.bind`) names each object of the scan
by the files compiled for it, from the compile's own object tree, so two files with one image are two names of one
object. The unit test `TestCorrectedPrograms` (`um_twin_files`) holds the image and the removal block.
**Difference for users.** With `-u`, OpenSpin rejects a program whose two child files have identical content.
**Since OpenSpin's `-u` was retired.** PNut-Fusion's `-u` is no longer OpenSpin's algorithm. DCR case: `um_twin_files`.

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
**Corrected behaviour.** The object-name table is indexed over the same tree the compile numbered; `-u` accepts, and
removes the one unused method, `R.spare`.
**Authority.** The program is valid (control); the two functions are meant to count the same tree.
**Runs and expected files.** `um_name_lead` `[top.spin unused listing]` carries `corrects=6` beside `no-golden=6`; its
exit, stdout and binary are held to `top.loud.u.v.{exit,stdout,binary}.EXPECT` (class V). No variant keeps the shared
child and avoids the drift, so the variant is the case without the method `-u` removes, compiled without `-u`, which is
what `-u`'s final compile compiles: `R.spin` becomes

```
PUB go
  return 3
```

The image is the variant's (152 bytes). The stdout is the variant's `-v` stdout with the removal block a `-u -v` run
prints written in after `Done.`, in OpenSpin's form (`CompileSpin.cpp:686-718`):

```
Unused Method Elimination:
Unused Methods:
R.spare
---------------
    1 methods removed
    0 objects removed
    8 bytes saved
--------------------------
```

The 8 bytes are the first compile's program size less the final one's: the case's plain image is 160 bytes, the
variant's 152, both with 12 distilled longs. The exit holds `0`. Recorded in `UNUSED-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/p1/unused` (`newRemoval`, `usage.bind`) takes each object's name from
the compile's object tree, walked with the image, and never counts an index of its own. The unit test
`TestCorrectedPrograms` (`um_name_lead`) holds the image and the removal block.
**Difference for users.** With `-u`, OpenSpin can reject or misread a program in which a shared child holding an array
is followed by another object.
**Since OpenSpin's `-u` was retired.** PNut-Fusion's `-u` is no longer OpenSpin's algorithm. DCR case: `um_name_lead`.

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
**Runs and expected files.** `um_short_offset` `[top.spin unused listing]` carries `corrects=7` beside `no-golden=7`;
its exit, stdout and binary are held to `top.loud.u.v.{exit,stdout,binary}.EXPECT` (class V). The variant halves the two
unused children, so the used one sits under 32 KiB from the top; `U1.spin` and `U2.spin` become

```
PUB go
  return @d

DAT
d byte 1[10000]
```

and the same with `2[10000]` (the two must differ, or the pinned binary merges them). The pinned binary removes `U1`
and `U2` and writes the 48-byte image the case's corrected run writes: a removed object's symbol value is
`(index | $40) << 8` whatever its size, and nothing else of the children reaches the image or the listing. The stdout is
the variant's but for `bytes saved`, the first compile's program size less the final one's: the case's plain compile
(`-M 131072`) writes a 40,080-byte image with no distilled longs, so the line is `40032 bytes saved`, where the variant
has `20032`. The exit holds `0`. Recorded in `UNUSED-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/p1/unused` reads each child's offset as unsigned (`slot.offset`). The
unit test `TestCorrectedPrograms` (`um_short_offset`) holds the image and the removal block.
**Difference for users.** With `-u`, OpenSpin crashes when an object sits 32 KiB or more from its parent in the
unpruned image.
**Since OpenSpin's `-u` was retired.** PNut-Fusion's `-u` is no longer OpenSpin's algorithm. DCR case: `um_short_offset`.

## 8. An image of 64 KiB or more is truncated silently, rc 0

**Defect.** `rebuildPtr` and `objLength` are `unsigned short` (`DistillObjects.cpp:202, 238, 243, 247-249`); the guard
is `obj_ptr <= 0x20000` (`PropellerCompiler.cpp:1549`), so a 64 KiB-to-128 KiB object passes it and is distilled over a
16-bit map; header size fields are 16-bit (`:1524`, `:1563`).
**Reproduced.** `CLI/own_size_over_64k_truncated` (a DAT of 69,991 bytes, `-q`): rc 0, a 4,480-byte image.
`DAT-PASM/dat_array_wrap` (`byte 0[70000]`, `-M 262144`): `Program size is 4492 bytes`. `DAT-PASM/obj_gt64k_wrap`
(131,058-byte DAT, `-v`): `Program size is 16 bytes`, `Distilled longs: 32768`. `OBJ/dis_u16_wrap` (four 20,000-byte
children): `Program size is 14572 bytes`. `CLI/big_eeprom_no_distill` (a DAT of 140,000 bytes, `-q -M 262144`): past
the guard, so not distilled, it is written whole, 140,028 bytes, rc 0, with its header's 16-bit sizes wrapped.
**Controls.** `CLI/own_size_under_64k_control` (30,000 bytes): 30,016-byte image; `DAT-PASM/dat_array_wrap`
`control.spin` (`byte 0[30000]`): 30,028 bytes; `EXCEPT/obj_gt64k_control` (131,056 bytes): `Object exceeds runtime
memory limit by 8211 longs.`; `OBJ/dis_u16_wrap` `ctl3.spin` (three children): `Object exceeds runtime memory limit
by 6846 longs.`
**Goldens.** Defect: `own_size_over_64k_truncated/top.binary.GOLD`, `dat_array_wrap/top.loud.M=262144.{binary,exit,
stdout}.GOLD`, `obj_gt64k_wrap/top.loud.v.{binary,exit,stdout}.GOLD`, `dis_u16_wrap/top.loud.{binary,exit,stdout}.GOLD`,
`big_eeprom_no_distill/top.M=262144.binary.GOLD`.
Control: the corresponding `own_size_under_64k_control/top.binary.GOLD`, `dat_array_wrap/control.loud.M=262144.*`,
`obj_gt64k_control/top.errout.GOLD`, `dis_u16_wrap/ctl3.loud.{exit,stdout}.GOLD`. `obj_gt64k_control` is itself
distilled over the 16-bit map: its 131,068-byte program is cut to 65,532 bytes, and the 8,211 longs are counted on that.
**Corrected behaviour (decided).** No program image of 64 KiB or more is written. Such an image is kept whole and not
distilled, and is held to OpenSpin's own checks: the check of the object's file against 128 KiB
(`PropellerCompiler.cpp:1557-1606`), then the runtime memory limit (`CompileSpin.cpp:369-372`), whose limit is
`min(eeprom size, 0x10000)`, with OpenSpin's own error, "Object exceeds runtime memory limit by N longs.". A compile of
DAT blocks alone (`-c`) writes their bytes and no table, so its limit stays the EEPROM's size.
**Authority.** The neighbouring control (131,056 bytes) shows the error OpenSpin gives where it does check; the comment
at `PropellerCompiler.cpp:1548` says the limit is 64k; `spinc` rejects the program (`spinc-classes.txt`, class
OS-IMAGE-64K: the binary golden is 4480 bytes for 69,991 declared bytes). The limit `min(eeprom size, 0x10000)` is the
maintainers' decision.
**Runs and expected files.** Six legs carry `corrects=8`, each held to files written by hand (class H): the runtime
error, with `N = (0x10 + psize + vsize + 4 × stack − limit) >> 2` and the default stack of 16 longs, for
`own_size_over_64k_truncated` `[quiet]` (70,000 bytes, 9,328 longs), `big_eeprom_no_distill` `[quiet eeprom-size=262144]`
(140,012 bytes, limit 64 KiB, 18,639 longs), `dat_array_wrap` `top.spin` `[eeprom-size=262144]` (70,012 bytes, limit
64 KiB, 1,139 longs) and `dis_u16_wrap` `top.spin` (80,092 bytes, 11,851 longs); the 128 KiB check's
`top.spin(6:1) : error : Object exceeds 128k (before distilling)`, at the end of the text, for `obj_gt64k_wrap`
`[listing]` (131,072 bytes) and `obj_gt64k_control` `[quiet]` (131,068 bytes), whose files with their interfaces pass
128 KiB once nothing cuts them. Each failed run's binary golden has an `.EXPECT-ABSENT` file, and a loud run's exit is
`1`. The derivations are in `CLI-tests/`, `DAT-PASM-tests/`, `OBJ-tests/` and `EXCEPT-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` (`Object.Distill`) leaves an image of `OffsetLimit`
(`0x10000`) bytes or more as it is, so `Object.Final` holds the whole of it to the image limit; `internal/p1/program`
(`runtimeLimit`) takes the EEPROM's size, capped at `OffsetLimit` except under `-c`, as the runtime memory limit. The
unit tests `TestRuntimeLimit`, `TestImageOf64KiBIsRefused` and `TestWalkErrorGoldens` (`internal/p1/program`) hold the
limit, `dat_array_wrap`, `datonly_big` and three of the legs to it; `make regress` holds all six.
**Difference for users.** OpenSpin silently writes a truncated image for a program of 64 KiB or more; PNut-Fusion
reports OpenSpin's own error for an object that does not fit, and never writes a program image of 64 KiB or more.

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
**Runs and expected files.** The leg `top.spin` `[quiet eeprom-size=65536]` carries `no-golden=9 corrects=9`, held to
`top.M=65536.binary.EXPECT`, the control's golden patched by rule (class G, `EXCEPT-tests/EXPECT-PROVENANCE.md`):
10,000 more zero bytes in the child's DAT, the child's size and first method offset, and the header's `vbase`, `dbase`
and `dcurr`, each 10,000 on, and the checksum restored; 40,032 bytes.
**PNut-Fusion's behaviour, as built.** `internal/p1/objfile` (`Parse`) reads the header's program size unsigned, as the
link does, so a child of 32 KiB or more is read whole. The unit tests `TestParseReadsTheProgramSizeUnsigned`
(`internal/p1/objfile`) and `TestChildOf32KiBOrMoreLinks` (`internal/p1/program`, the leg's expected image) hold it.
**Difference for users.** OpenSpin rejects (or crashes on) a child object of 32 KiB or more; PNut-Fusion compiles it.

## 10. A bad object name is reported with the wrong name and position

**Defect.** `CompileObjSymbol_BadObj` indexes `obj_filenames[nFile]` (`PropellerCompiler.cpp:917`) though names are 256
bytes apart (`i<<8` everywhere else), so the text is the tail of the first name from byte `nFile`; line 921 sets
`error_msg` but not `error`, so the driver prints `(1:1)`, `Line: N/A`, `Offending Item: N/A`.
**Reproduced** (`CLI/datonly_bad_obj`, `-q -c`; `bad.spin` is the second declared object): `top.spin(1:1) : error :
Invalid object file ood.OBJ`.
**Control** (`CLI/datonly_bad_obj_first`, `bad` first): `Invalid object file bad.OBJ`, the right name.
**Goldens.** Defect: `datonly_bad_obj/top.c.errout.GOLD`. Control: `datonly_bad_obj_first/top.c.errout.GOLD`.
**Corrected behaviour (decided).** The message names the failing object (`bad.OBJ`), and the error blames the
object's quoted file name on the OBJ line that declares it, from its opening quote to its closing one, with that line
and item printed.
**Authority.** The control; the indexing reading above. The position is PNut-Fusion's, approved with the plan's
message table.
**Runs and expected files.** Both legs carry `corrects=10`, each held to an errout written by hand (class H,
`CLI-tests/EXPECT-PROVENANCE.md`): `datonly_bad_obj` `[quiet dat-only]` `top.c.errout.EXPECT` (`top.spin(3:7)`,
`  b : "bad"`, Offending Item `"bad"`); `datonly_bad_obj_first` `[quiet dat-only]` `top.c.errout.EXPECT`
(`top.spin(2:7)`, the same line and item). The control's text was already right; its position changes.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` records where each OBJ line names its file
(`Object.objFileAt`), and `badObject` blames that span with the text `Invalid object file <name>.OBJ`, the name being
the child's own. The unit test `TestWalkErrorGoldens` (`internal/p1/program`) holds both legs to their expected files.
**Difference for users.** OpenSpin names the wrong file in "Invalid object file", with no position; PNut-Fusion names
the failing one, at the OBJ line that declares it.

## 11. Negative array sizes are accepted

**Defect.** The size checks are one-sided (`> limit`), so `long a[-1]` and a local `a[-1]` compile and the next
variable gets a negative offset.
**Reproduced.** `VAR/var_negative_count` (`long a[-1]`, then `long b`) and `SPIN/local_array_negative` (`| a[-1], b`):
rc 0, a 28-byte image each.
**Controls.** `EXCEPT/var_count_too_big` (`byte a[32769]`): `Too much variable space is declared`;
`EXCEPT/local_array_too_big` (`a[8193]`): `Limit of 4096 local variables exceeded`; `VAR/var_zero_count` rc 0.
**Goldens.** Defect: `var_negative_count/top.binary.GOLD`, `local_array_negative/top.binary.GOLD`. Control:
`var_count_too_big/top.errout.GOLD`, `local_array_too_big/top.errout.GOLD`, `var_zero_count/top.binary.GOLD`.
**Corrected behaviour (decided).** A negative size is refused, as the OBJ count check already requires 1 to 255
(`:750`), with the error of a size past the top: a VAR array's with "Too much variable space is declared", a local
array's with "Limit of 8192 local variables exceeded", each blaming the count.
**Authority.** Parallax, batch 2: Propeller Tool v2.9.3 refuses `long a[-1]` in a VAR block with the error of too much
variable space. A local array was not asked; its error is the local counterpart, approved with the plan's message
table. Class OS-NEGATIVE in `spinc-classes.txt`.
**Runs and expected files.** Both legs carry `corrects=11`, each held to an errout written by hand (class H), placed as
OpenSpin places the same error for a count past the top, and to an `.EXPECT-ABSENT` file for its binary golden:
`VAR/var_negative_count` `[quiet]` `top.errout.EXPECT` (`top.spin(2:10)`, `  long a[-1]`, Offending Item `-1`;
`VAR-tests/EXPECT-PROVENANCE.md`); `SPIN/local_array_negative` `[quiet]` `top.errout.EXPECT` (`top.spin(1:14)`,
`PUB main | a[-1], b`, Offending Item `-1`; `SPIN-tests/EXPECT-PROVENANCE.md`). The local leg is on line 1, whose
columns OpenSpin prints one low; with entry 32 corrected it carries `corrects=11,32` and its column is line 1's true
one.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` refuses a count below 0 in `varLine` with
`errtext.TooMuchVariableSpace`, and in `declareMethod` with `errtext.TooManyLocals`, whose text is
`Limit of 8192 local variables exceeded` (entry 12). A count of 0 is accepted, as before. The unit tests
`TestNegativeArrayCounts` and `TestSpinGoldens` hold both.
**Difference for users.** OpenSpin accepts a negative array size; PNut-Fusion refuses it.

## 12. The message says 4096 where the limit is 8192

**Reproduced** (`EXCEPT/local_array_too_big`, `| a[8193]`): `top.spin(1:13) : error : Limit of 4096 local variables
exceeded`. **Control** (`SPIN/local_array_8192_accepted`, `| a[8192]`): rc 0.
**Goldens.** Defect `local_array_too_big/top.errout.GOLD`; control `local_array_8192_accepted/top.binary.GOLD`.
**Corrected behaviour.** The text says 8192 ("Limit of 8192 local variables exceeded"): 0x8000 bytes is 8192 longs.
**Authority.** The control accepts 8192 and refuses 8193; the text is `ErrorStrings.cpp:95`. Parallax's compiler has the
same limit, 0x8000 bytes, and the same slip in its message; the message here is kept at the number of longs the limit is.
**Runs and expected files.** Three legs carry `corrects=12`, each held to its golden with the text swapped and nothing
else changed (class G, `EXCEPT-tests/EXPECT-PROVENANCE.md`): `EXCEPT/local_array_too_big`, `locals_total_too_big` and
`first_line_column`, each `[quiet]` `top.errout.EXPECT`. `local_array_too_big` is on line 1 and also corrects entry 32
(`corrects=12,32`): its column is `(1:14)`.
**PNut-Fusion's behaviour, as built.** `errtext.TooManyLocals` is `Limit of 8192 local variables exceeded`; the unit
tests `TestTexts` (`internal/p1/errtext`) and `TestSpinErrorGoldens` (`internal/p1/compile`) hold it.
**Difference for users.** OpenSpin's local-variable limit message says 4096; the limit is 8192 and PNut-Fusion's
message says so.

## 13. Negative `_STACK` is accepted

**Reproduced** (`CON/stack_negative`, `_stack = -1000`): `top.spin : error : Object exceeds runtime memory limit by
1073732639 longs.` **Control** (`CON/free_only`, `_free = 100`): rc 0, 28-byte image. `DetermineStack` has no lower
bound (`PropellerCompiler.cpp:1669`) and the driver converts the negative to unsigned (`CompileSpin.cpp:369`).
**Goldens.** Defect `stack_negative/top.errout.GOLD`; control `free_only/top.binary.GOLD`.
**Corrected behaviour (decided).** The sum of `_STACK` (16 when it is not defined) and `_FREE` is compared with the limit
as an unsigned number. A negative sum is over the limit and is refused with the existing "_STACK and _FREE must sum to
under 8k", in the form of OpenSpin's other `_STACK` and `_FREE` errors, which blame no bytes: line 1, column 1, and
`N/A` for the line and the item. A negative `_STACK` or `_FREE` whose sum is in range compiles: `_STACK = -10` with
`_FREE = 20` is a requirement of 10 longs.
**Authority.** Parallax's compiler compares the sum unsigned, so a negative sum is refused with that message and a
negative term cancelled by a positive one is accepted. Class OS-NEGATIVE (`spinc-classes.txt`): the golden shows a
nonsense shortfall of 1073732639 longs.
**Runs and expected files.** `CON/stack_negative` `[quiet]` carries `corrects=13`, held to an errout written by hand
(class H, `CON-tests/EXPECT-PROVENANCE.md`): `top.errout.EXPECT`, `top.spin(1:1) : error : _STACK and _FREE must sum to
under 8k`, then `Line:`, `N/A`, `Offending Item: N/A`, as `EXCEPT/stack_too_big` has it.
**PNut-Fusion's behaviour, as built.** `internal/p1/clock` (`stack`) reads both constants, checks their types as before,
adds them to the default or to `_STACK`, and refuses a sum over `0x2000` as an unsigned number with
`errtext.StackFreeTooBig`. The unit tests `TestStackRequirement` (a negative sum, a negative term cancelled by a larger
one, and a sum of -1) and `TestStackNegativeCase` hold it.
**Difference for users.** OpenSpin accepts a negative `_STACK` sum and reports a nonsense shortfall; PNut-Fusion
refuses it with the message for a sum over the limit, and compiles a negative `_STACK` that a `_FREE` brings back in
range.

## 14. Doc mode prints negative sizes

**Reproduced** (`CLI/doc_program_size_negative`, `-d -v -M 65536`, a 40,000-byte DAT): `Program:  -6383 Longs`.
**Control** (`CLI/doc_mode_full`): `Program:  10 Longs`. Cause: the `(short)` casts at `PropellerCompiler.cpp:2086-2087`.
**Goldens.** Defect `doc_program_size_negative/top.loud.d.v.M=65536.{binary,exit,stdout}.GOLD`; control
`doc_mode_full/top.loud.d.v.{binary,exit,stdout}.GOLD`.
**Corrected behaviour.** The true long count (10,001 here: -6383 longs is -25,532 bytes, plus 65,536, the program's
40,004 bytes), not its 16-bit wrap.
**Authority.** The size is a count; the control shows the format.
**Runs and expected files.** `doc_program_size_negative` `[doc listing eeprom-size=65536]` carries `corrects=14`; its
stdout is held to `top.loud.d.v.M=65536.stdout.EXPECT`, the golden with `Program:  -6383 Longs` made
`Program:  10001 Longs` and nothing else changed (class G, `CLI-tests/EXPECT-PROVENANCE.md`).
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` (`Object.Document`) prints the counts of longs of the
object's file itself, `len(Program) >> 2` and `VarSize >> 2`. The unit test `TestDocumentationSizesAreCounts`
(`internal/p1/program`) holds a 40,000-byte program to its count.
**Difference for users.** OpenSpin's doc output shows a negative program size for an object of 32 KiB or more;
PNut-Fusion shows its size.

## 15. Doc mode drops result names

**Reproduced** (`CLI/doc_mode_full`, `-d -v`): the symbol listing holds `NAME: RESULT1`, yet the doc prints
`PUB  first(a, b, c) : ` with nothing after the colon. **Control** (same run): parameter names are printed
(`PUB  third(p)`, `PUB  fourth(  q , r  ) : `). Cause: `PropellerCompiler.cpp:1943-1944` (the loop prints per
character, so the name is intended).
**Goldens.** `doc_mode_full/top.loud.d.v.{binary,exit,stdout}.GOLD` (both legs are the same run).
**Corrected behaviour.** `PUB  first(a, b, c) : result1`: after ` : `, the result's name as the source spells it, the
blanks and tabs after the colon skipped, then its letters, digits and `_`; the second section's underline is as wide as
the line, name included.
**Authority.** The code obviously intends to print the name.
**Runs and expected files.** 49 legs carry `corrects=15`, each documentation run's stdout, or errout, held to an
expected file made by rule (class R): `CLI/basic`, `doc_comments`, `doc_mode_nodoc`, `doc_mode_full` `[doc listing]`;
the 42 PROGRAMS `doc listing` runs whose documentation lists a PUB method with a named result, one of them also
correcting entry 46; and `CLI/doc_full_1993`, `doc_full_2004` and `doc_full_2091` `[quiet doc]`, whose 2,000,000-byte
documentation the names fill at a different write, each held to another doc_full case's golden. The rule, the method and
the derivations are in `CLI-tests/` and `PROGRAMS/EXPECT-PROVENANCE.md`; `internal/tools/p1import/doc_corrections.txt`
lists the tops of the whole import, and the corpus keeps these. The import of 2026-12-08 showed the defect in 656 more
`doc listing` runs.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` (`docPass.declaration`) writes the result's name and counts
it in the underline's width. The unit tests `TestDocumentationWritesResultNames`, `TestReportMatchesGolden` and
`TestDocumentationTooLarge` (`internal/p1/program`) hold it, the last two to the expected files of `CLI/basic` and the
doc_full cases.
**Difference for users.** OpenSpin's doc output omits a method's result names; PNut-Fusion prints them.

## 16. The 128 KiB message is printed for any `-M` size

**Reproduced** (`EXCEPT/final_checksum_overflow`, a 139,990-byte DAT, `-q -M 140000`): `top.spin(5:1) : error : Object
exceeds 128k (before distilling)` although the limit in force is 140,000 (`obj_limit` follows `-M`,
`CompileSpin.cpp:640`; the string is fixed). **Control** (same file, no `-M`, run by hand): the same text at
`(2:16)`, where 128k is the limit.
**Goldens.** Defect `final_checksum_overflow/top.M=140000.errout.GOLD`. The control has no golden.
**Corrected behaviour (decided).** The text names the limit in force: at the default limit, 131072 bytes, it stays
"Object exceeds 128k (before distilling)"; at any other, "Object exceeds <limit> bytes (before distilling)", the limit
in decimal.
**Authority.** The two legs: one text, two limits. The wording is PNut-Fusion's, approved with the plan's message
table.
**Runs and expected files.** Twelve legs carry `corrects=16`, each held to its golden with the text swapped and nothing
else changed (class G, `EXCEPT-tests/EXPECT-PROVENANCE.md`): `EXCEPT/dat_adv_data`, `dat_adv_fit`, `dat_adv_instr`,
`dat_adv_nop`, `dat_adv_org`, `dat_adv_orgx` and `dat_adv_res` `[eeprom-size=131075]` `top.loud.M=131075.stdout.EXPECT`
(131075 bytes); `final_checksum_overflow`, `final_pubcon_overflow` and `final_header_overflow`
`[quiet eeprom-size=140000]` `top.M=140000.errout.EXPECT` (140000 bytes); `align_overflow` `[quiet eeprom-size=140001]`
`top.M=140001.errout.EXPECT` (140001 bytes); `obj_limit_long` `[eeprom-size=262144 quiet]` `top.M=262144.errout.EXPECT`
(262144 bytes). The legs at the default limit keep OpenSpin's text and their goldens.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` reports an image past its limit with `Image.tooBig`, which
is `errtext.ObjectExceeds(limit)`: `errtext.ObjectTooBig` at 0x20000, the limit's text otherwise. The unit tests
`TestOwnTexts` (`internal/p1/errtext`), `TestDatErrorGoldens` (`internal/p1/compile`) and `TestWalkErrorGoldens`
(`internal/p1/program`) hold it.
**Difference for users.** OpenSpin's "Object exceeds 128k" message appears for any `-M` size; PNut-Fusion names the real
limit.

## 17. A `case` may have 256 lines where Parallax's compiler allows 64, and the block stack is larger

**Reproduced** (`EXCEPT/case_257`): `top.spin(259:5) : error : Limit of 64 cases exceeded`, Offending Item `257`.
**Control** (`SPIN/case_256_ok`): rc 0, a 2,332-byte image. `case_limit` is 256 (`PropellerCompiler.h:54`); the text
is `ErrorStrings.cpp:86`, which says 64, the number Parallax's compiler enforces. OpenSpin's block stack holds 4096
slots (`PropellerCompiler.h:53`) against Parallax's 256.
Four nested CASEs (`EXCEPT/nest_case_4`) compile: rc 0.
**Goldens.** Defects `case_257/top.errout.GOLD` and `nest_case_4/top.binary.GOLD`; control `case_256_ok/top.binary.GOLD`.
**Corrected behaviour (decided).** A `case` has at most 64 case lines besides OTHER, and the 65th is refused with
"Limit of 64 cases exceeded", blaming its value. The open blocks of a method share 256 slots: a CASE takes 65, an IF 19,
a REPEAT 3 and a LOOKUP 1. A block that would make the slots in use 256 is refused with "Blocknest stack overflow",
blaming the element that opens it, so four nested CASEs, or three CASEs, three IFs, a REPEAT and a LOOKUP, are refused.
The limit of 8 open blocks (entry 18) is checked first.
**Authority.** Parallax's compiler enforces both limits as stated; its message for the case limit says 64, as the text
does. A program with 65 cases or four nested CASEs cannot be compiled by it.
**Runs and expected files.** `EXCEPT/case_257`, `SPIN/case_256_ok` and `EXCEPT/nest_case_4` `[quiet]` carry
`corrects=17`, each held to an errout written by hand (class H, `EXCEPT-tests/EXPECT-PROVENANCE.md` and
`SPIN-tests/EXPECT-PROVENANCE.md`), `top.errout.EXPECT`. For the first two it is `top.spin(67:5) : error : Limit of 64
cases exceeded`, the line `    65: x := 65`, Offending Item `65`; for `nest_case_4` it is `top.spin(11:15) : error :
Blocknest stack overflow`, the line `              case x`, Offending Item `case`. `case_256_ok` and `nest_case_4`, which
OpenSpin compiles, also have `top.binary.EXPECT-ABSENT`.
**PNut-Fusion's behaviour, as built.** `errtext.TooManyCases` is `Limit of 64 cases exceeded`; `internal/p1/compile`
(`maxCases`, `maxBlockSlots`, `blockStack.open`) holds both limits. The unit tests `TestCaseCountLimit` (64 compile, the
65th refused), `TestBlockSlotLimit` (255 slots compile, 256 refused, four nested CASEs refused), `TestTexts` and
`TestSpinErrorGoldens` hold them.
**Difference for users.** OpenSpin accepts a `case` of 256 lines and deeper nesting of CASEs; PNut-Fusion refuses what
Parallax's compiler refuses. No program of the corpus is refused except the three cases that probe the limits.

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
**Corrected behaviour (decided).** The ninth nested block is refused with `Limit of 8 nested blocks exceeded`, blaming
the keyword that opens it, as OpenSpin blames the one that opens the tenth.
**Authority.** Parallax, batch 1 (`nest_if_10`, `nest_9_if_next_wrong`): Propeller Tool v2.9.3 refuses the ninth level.
`block_nest_limit` is 8 (`PropellerCompiler.h:52`) and so is the message; the nine-level program miscompiles.
**Runs and expected files.** The five legs carry `no-golden=18 corrects=18`, each held to an errout written by hand
(class H, `EXCEPT-tests/EXPECT-PROVENANCE.md` and `SPIN-tests/EXPECT-PROVENANCE.md`), each `[quiet]`
`top.errout.EXPECT`: `SPIN/nest_9_if_next_wrong` (`top.spin(10:12)`, `           if x`, Offending Item `if`);
`EXCEPT/nest_case_10`, `nest_if_10` and `nest_repeat_10` (`top.spin(10:11)`, `          if x`, `if`);
`nest_lookup_too_deep` (`top.spin(10:19)`, `                  repeat`, `repeat`). The pinned binary blames the tenth
the same way: `top.spin(11:12)`, `           if x`, `if`, on `nest_if_10`.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` (`maxBlocks`) allows 8 open blocks, and refuses the ninth
with `errtext.TooManyNestedBlocks` at the element that opens it. The unit tests `TestNinthBlockLevel` (the five legs and a
generated nine-IF method) and `TestSpinGoldens` (`nest_8_if_next_control`, eight levels, compiles) hold it.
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
**Corrected behaviour (decided).** The 257th string is refused (`Too many string constants`), blaming the `(` after its
`STRING`, as OpenSpin blames the 258th's.
**Authority.** Parallax, batch 1: Propeller Tool v2.9.3 refuses the 257th string. The 258th errors in OpenSpin, so the
intended limit is 256.
**Runs and expected files.** The three legs carry `no-golden=19 corrects=19`, each held to an errout written by hand
(class H, `EXCEPT-tests/EXPECT-PROVENANCE.md`), each `[quiet]` `top.errout.EXPECT`, line `  x := string("a")`,
Offending Item `(`: `EXCEPT/string_count_257` and `string_count_258` at `top.spin(258:14)`; `string_too_many`, whose
method starts three lines later, at `top.spin(260:14)`. The pinned binary blames the 258th the same way:
`top.spin(259:14)` on `string_count_258`.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` (`maxStrings`) holds 256 strings a method, and refuses the
257th with `errtext.TooManyStrings`. The unit tests `TestStringCountLimit` (the three legs, 256 strings compiled, 257
refused) and `TestSpinGoldens` (`string_count_256` compiles) hold it.
**Difference for users.** OpenSpin accepts a 257th string constant in a method and corrupts the first; PNut-Fusion
refuses it.

## 20. Names and tables are larger than Parallax's compiler allows, and a 256-character label overruns `symbolBackup` (UB)

**Limits.** OpenSpin accepts a name of 256 characters, 1,048,576 DAT label scopes and a PUB/CON list of 0x8000 bytes
(`PropellerCompiler.h:50-51`, `Utilities.cpp:588-615`). Parallax's compiler allows 30 characters (29 for the name of a
DAT local label), 1,024 scopes and 0x2000 bytes, and refuses a 31-character name with "Symbol exceeds 30 characters".
**Corrected behaviour (decided).** The limits are Parallax's:
- A name has at most 30 characters, a DAT local label's at most 29. A longer name is refused as the lexer reads it, so
  wherever it stands in the file it is the first error, before any block is read. A name of 31 or more characters is
  blamed as its first 31 characters; a local label's name of 30 characters is blamed with its colon, as the label is
  read. The text is "Symbol exceeds 30 characters" (`errtext.SymbolTooLong`).
- A DAT has 1,024 scopes of local labels: the 1,024th label that is not local is refused with "Limit of 1024 DAT symbols
  exceeded" (`errtext.TooManyDatSymbols`), blaming the label.
- The list of PUB methods and constants holds 0x2000 bytes: a name and five bytes for each constant, a name and one for
  each PUB. The constant or method that does not fit is refused with "PUB/CON list overflow".
**Authority.** Parallax's compiler enforces all three. The first was confirmed by a run of Propeller Tool v2.9.3, which
refuses a 31-character name with "Symbol exceeds 30 characters." (its full stop is not copied).
**Runs and expected files.** Every run whose OpenSpin output differs carries `corrects=20`, held to an expected file
(class H, `CON-tests`, `DAT-PASM-tests` and `EXCEPT-tests` `EXPECT-PROVENANCE.md`): the name cases `CON/sym_256_ok`,
`DAT-PASM/local_label_100`, `local_label_100_doc`, `EXCEPT/lex_sym_toolong`, `dat_call_long_symbol` and the five
`pubcon_full_pub_*` and `util_pubcon_*` cases, whose names are 256 characters, so their first error is the name's;
`list_overflow` and `list_overflow_printobj`, built of 256-character names; the DAT label cases
`DAT-PASM/dat_label_limit_minus1`, `EXCEPT/r3_dat_label_limit`, `r7_dat_label_limit`, `dat_label_limit_dup` and the nine
`list_fail_*`, which reach the 1,024th label first, except `list_fail_mode`, whose last label of 47 characters is a
name too long, found before any block; and `CON/info_overflow`, whose 820th constant does not fit the list.
**PNut-Fusion's behaviour, as built.** `internal/p1/token` (`symbolLimit`), `internal/p1/expr` and `internal/p1/compile`
(`localLabel`) hold the name limits, `nextScope` the scopes, and `pubConLimit` the list. The unit tests
`TestSymbolLength`, `TestLongLocalLabel`, `TestScopeLimit`, `TestDatLabelLimit` and `TestPubConListLimit` hold the last
accepted size and the first refused of each.
**Difference for users.** OpenSpin accepts names of up to 256 characters, 1,048,576 DAT label scopes and a larger
PUB/CON list; PNut-Fusion refuses what Parallax's compiler refuses. No program of the corpus is refused: only the cases
that probe these limits.

**The overrun (UB).** `CheckLocal` writes one byte past `symbolBackup` for a 256-character DAT local label (`Utilities.cpp:264`;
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
**Corrected behaviour.** No write outside the buffer and no change to `doc_mode`: a label of 256 characters is refused
as a name too long, so the buffer is never reached.
**Authority.** The sanitizer finding; the control.
**Also seen when the expected files were made.** The overrun does more than the listing shows: in `local_label_256`
`[listing]` the pinned binary gives the label the cog address 0 (`VALUE: 0000000C (00000000)`), so `jmp #:L...`
assembles as `jmp #0` (`5C7C0000`), and the listing's dump differs from the control's in that long and in the byte at
`$1C`; the control `local_label_100` gives the cog address 4 (long 1) and `jmp #1`.
**Runs of the overrun.** The three legs carry `corrects=20` beside `no-golden=20`, held to the name error of the limits
above: `DAT-PASM/local_label_256` `[listing]` (`top.loud.v.stdout.EXPECT`, with the two banner lines, and
`top.loud.v.exit.EXPECT` holding `1`, and `top.loud.v.binary.EXPECT-ABSENT`), `DAT-PASM/local_label_256_doc` `[quiet]` and
`EXCEPT/dat_local_name_256` `[quiet]` (`top.errout.EXPECT` and `top.binary.EXPECT-ABSENT`), each `top.spin(<line>:<column>)`
at the first character of the name, with the first 31 characters as the item. The controls `local_label_100` and
`local_label_100_doc` have names of 100 characters, which Parallax's compiler refuses too, so they carry `corrects=20`
as well, with the same expected files.
**PNut-Fusion's behaviour, as built.** See the limits above; the unit test `TestLongLocalLabel` (`internal/p1/compile`)
holds a label of 28 and of 29 characters at long 1 with `jmp #1`, and one of 30 refused.
**Difference for users.** OpenSpin overruns an internal buffer on a 256-character DAT local label, which can switch
documentation output on and can put the label at the wrong cog address; PNut-Fusion refuses a name that long.

## 21. Negative DAT operands are accepted

**Reproduced** (`DAT-PASM/neg_operands`: `mov a, #-1`, `mov a, #-2`): rc 0, the words `$FFFFFFFF` and `$FFFFFFFE`.
**Control** (`DAT-PASM/neg_operands_ctl`, `#1`, `#2`): `$A0FC0401`, `$A0FC0402`. The checks test only the upper bound on
a signed int (`CompileDatBlocks.cpp:467, 557, 577, 614`), and `instruction |= s` is right only for 0..`$1FF`.
**Goldens.** Defect `neg_operands/top.binary.GOLD`; control `neg_operands_ctl/top.binary.GOLD`.
**Corrected behaviour (decided).** A value outside 0..`$1FF` is refused with the existing "cannot exceed $1FF" message:
"Source register/constant cannot exceed $1FF" for a source, "Destination register cannot exceed $1FF" for a
destination, blaming the operand. A name not yet defined on the first pass is not checked until it is.
**Authority.** Parallax, batch 2: Propeller Tool v2.9.3 refuses `mov a, #-1` with the error of a source past `$1FF`.
The code's own guard and message (a destination above `$1FF` is refused: entry 45's control).
**Runs and expected files.** `DAT-PASM/neg_operands` `[quiet]` carries `corrects=21`, held to an errout written by hand
(class H, `DAT-PASM-tests/EXPECT-PROVENANCE.md`) placed as `EXCEPT/dat_src_range` places the error for `#$200`:
`top.errout.EXPECT`, `top.spin(6:21) : error : Source register/constant cannot exceed $1FF`, `        mov     a, #-1`,
Offending Item `-1`; its binary golden has `top.binary.EXPECT-ABSENT`.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` (`operandFits`) accepts an operand from 0 to
`isa.MaxRegister`, or one still undefined on the first pass; the destination and the source are checked alike. The
unit test `TestRegisterRange` (`#-1`, `#-2`, a destination of -1, and a forward reference) and `TestDatPasmGoldens`
(`neg_operands`) hold it.
**Difference for users.** OpenSpin accepts a negative DAT source or destination and emits a corrupted instruction.

## 22. A negative `ORG` is accepted

**Reproduced** (`DAT-PASM/neg_origin`: `org -1`, `res -3`, `fit -1`, then `jmp #a`, `jmp #b`): rc 0, the words
`$FFFFFFFF`, `$FFFFFFFD`. **Control** (`DAT-PASM/dat_directives`): in-range directives, no `$FFFFFFFF` word. The guards
`newOrg > 0x1F0` and `cog_org > 0x1F0*4` have no lower bound (`CompileDatBlocks.cpp:305, 331, 359`).
**Goldens.** Defect `neg_origin/top.binary.GOLD`; control `dat_directives/top.binary.GOLD`.
**Corrected behaviour (decided).** A negative `ORG` operand is refused with "Origin exceeds $1F0 limit", the error of
an `ORG` past `$1F0`, at column 1 of its line, blaming the end of the line as that error does. `RES` and `FIT` are not
refused for the sign of their operand: both compare unsigned, as Parallax's compiler does. `RES` moves the cog address
by the count, and the address reached is refused when it is above `$1F0` longs, so a negative count moves the address
back and is refused only where it would take it below 0, which is a huge unsigned address. A negative `FIT` limit is a
huge unsigned address that nothing exceeds, so `fit -1` always passes. OpenSpin accepts all three.
**Authority.** Parallax, batch 2: Propeller Tool v2.9.3 refuses `org -1`, the first of the case's three, with the error
of an origin past `$1F0`. Parallax's compiler compares the `RES` address and the `FIT` limit unsigned, and has no lower
bound on either operand. The guards' own upper-bound messages (class OS-DAT-RANGE, `spinc-classes.txt`).
**Runs and expected files.** `DAT-PASM/neg_origin` `[quiet]` carries `corrects=22`, held to an errout written by hand
(class H, `DAT-PASM-tests/EXPECT-PROVENANCE.md`): `top.errout.EXPECT`, which is `EXCEPT/dat_org_limit`'s golden for
`org $1F1` with the source line written as `        org     -1`: `top.spin(5:1) : error : Origin exceeds $1F0 limit`,
Offending Item the CR at the end of the line. Its binary golden has `top.binary.EXPECT-ABSENT`. The case's `org -1`
comes first, so its `res -3` and `fit -1` are never reached; they are held by the unit test.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` refuses an `ORG` operand outside 0 to `$1F0` with
`errtext.OriginTooBig`; `RES` adds its count to the cog address and refuses an address above `$1F0` longs compared as
unsigned, and `FIT` refuses an address above its limit compared as unsigned. The unit tests `TestFitAtLimit` (`org -1`
refused; `res -2` after two longs accepted and `res -3` refused; `fit -1` accepted at any address; `res 0` then `fit 0`
accepted) and `TestDatPasmGoldens` (`neg_origin`) hold it.
**Difference for users.** OpenSpin accepts a negative `ORG` and emits corrupted words; PNut-Fusion refuses it. A
negative `RES` that stays within the cog, and any negative `FIT`, compile as in OpenSpin.

## 23. Float and integer messages are crossed

**Reproduced.** `EXCEPT/res_float_after_int` (`a = 1 + 2.0`): `Integer not allowed in floating-point expression`,
Offending Item `2.0`; `res_int_after_float` (`1.5 + 2`): `Floating-point not allowed in integer expression`, Offending
Item `2`; `EXCEPT/con_int_float_mix` (`x = 1 + 1.5`) and `EXCEPT/con_enumx_badexpr` (`a[1.5]`) likewise.
**Controls.** `CON/con_float_fold` (all-float constants) and `CON/con_int_fold` (all-integer) compile.
`EXCEPT/res_floatkw_in_int` (`a = 1 + float(2)`, Offending Item `float`) and `EXCEPT/res_unary_operand_err`
(`a = 1 + !2.0`, Offending Item `2.0`) give the same text as `res_float_after_int`.
**Goldens.** Defect: `res_float_after_int`, `res_int_after_float`, `con_int_float_mix`, `con_enumx_badexpr`,
`res_floatkw_in_int`, `res_unary_operand_err` `/top.errout.GOLD`. Control: `con_float_fold/top.binary.GOLD`,
`con_int_fold/top.binary.GOLD`.
**Corrected behaviour (decided).** The rejection stands, and every mix of an integer and a float in a constant
expression reports one message, "Floating-point not allowed in integer expression", whichever kind came first. The
message is Parallax's identity in OpenSpin's spelling.
**Authority.** Parallax, batch 1, all four legs above it names: Propeller Tool v2.9.3 reports every mix as a float in an
integer expression, `res_int_after_float` (`1.5 + 2`) included, where OpenSpin already says so. The crossing is not
Parallax's, so the entry stays a DEFECT; its correction is not the kind of each term, as an earlier reading of the
message's words had it, but Parallax's single message.
**Runs and expected files.** Five legs carry `corrects=23`, each held to its golden with the text swapped and nothing
else changed (class G, `EXCEPT-tests/EXPECT-PROVENANCE.md`), each `[quiet]` `top.errout.EXPECT`:
`EXCEPT/res_float_after_int`, `res_floatkw_in_int`, `con_int_float_mix`, `con_enumx_badexpr` and
`res_unary_operand_err`. `res_int_after_float` keeps its golden.
**PNut-Fusion's behaviour, as built.** `internal/p1/expr` (`Resolver.constant`) refuses a float term, a float literal
or a `FLOAT`, in an integer expression with `errtext.FloatInInteger`, as it refuses an integer term in a float one. The
unit tests `TestKindMixing` (`1 + 2.0`, `1 + float(2)`, `1 + !2.0`, `float(1.5)`, `1 + 1.5` and `1.5 + 2`) and
`TestErrorGoldens` (`internal/p1/expr`) hold it. An integer operator in a float expression is not a mix of terms and
keeps OpenSpin's own "Integer operator not allowed in floating-point expression" at the operator
(`ExpressionResolver.cpp:574-593`, `Resolver.previewOp`), since no Parallax run asks it: `EXCEPT/res_intop_in_float`
(`1.5 << 2`) and `res_unary_intop_in_float` (`1.5 + !2.0`) keep their goldens, and `TestKindMixing` holds `1.5 << 2`,
`1.5 + !2.0` and `1.5 // 2.0`.
**Difference for users.** OpenSpin's two "not allowed in ... expression" messages depend on which kind came first;
PNut-Fusion reports every mix as Parallax's compiler does.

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
**Corrected behaviour (decided).** OpenSpin's own error "Floating-point constant must be within +/- 3.4e+38", for a
literal whose value, read as Parallax's compiler reads it (entry 50), overflows a float.
**Authority.** That error exists and is raised for `1e999`.
**Runs and expected files.** The three legs carry `corrects=24`, each held to an expected file written by hand (class
H, `CON-tests/EXPECT-PROVENANCE.md`) in the form the pinned binary prints the same error for `1e999` in the same place:
`con_float_fold_e24` `[quiet]` `top.errout.EXPECT` (`top.spin(6:8)`, Offending Item `3.5e38`); `float_double_normal_e24`
`[listing quiet]` `top.v.errout.EXPECT` (`top.spin(2:7)`, `1e308`); `numbers_lists_e24` `[listing]`
`top.loud.v.stdout.EXPECT` (`top.spin(3:7)`, `1e39`) and `top.loud.v.exit.EXPECT` (1). A float literal's Offending
Item ends with the character after it, the CR of its line.
**PNut-Fusion's behaviour, as built.** `internal/p1/pfloat` (`Parse`) reads a literal as Parallax's compiler does
(entry 50) and refuses it when the power of ten it scales by is past 38 or the scaled value overflows a float; so the
limit is not the tie with 2**128 but the overflow of that product: `3.4028237e38` is `$7F7FFFFF`, `3.4028238e38` is
refused. The unit tests `TestParseLimits` (package `pfloat`) and `TestLexicalErrors` (`3.5e38`, `3.4028238e38`,
`1e39` and the tie with 2**128) hold the limit.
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
is `INT_MIN` and `INT_MIN // -1` is 0. **Authority.** OpenSpin's own, unused `error_dbz`. Parallax's compiler gives
no answer for `INT_MIN / -1` and `INT_MIN // -1`: Propeller Tool v2.9.3 closes its compile dialog without a result
(batch 3, `06-negx-div-minus-1`), so the results above stand.
**Runs and expected files.** Both legs carry `corrects=25`, each held to an errout written by hand (class H,
`CON-tests/EXPECT-PROVENANCE.md`) that blames the operator, as OpenSpin's other operator errors do:
`con_int_fold_e25` `[quiet]` `top.errout.EXPECT` (`top.spin(6:10)`, `long 7 / 0`, Offending Item `/`); `div_zero`
`[listing quiet]` `top.v.errout.EXPECT` (`top.spin(2:9)`, `a = 1 / 0`, Offending Item `/`).
**PNut-Fusion's behaviour, as built.** `internal/p1/expr` (`quotient`, `remainder`) refuses a divisor of 0 with
`errtext.DivideByZero`, and gives `INT_MIN` and 0 for `INT_MIN` by -1; the unit tests `TestDivision` and
`TestIntegerExpressions` hold both.
**Difference for users.** OpenSpin's constant `/` and `//` by zero are undefined; PNut-Fusion reports "Divide by zero".

## 26. Constant `**` loses its carry

**Defect.** `op_scl` (`ExpressionResolver.cpp:824-837`) builds the product from 16-bit halves read as unsigned, sums
two partial products as signed ints and keeps `(y >> 16) & 0xffff`, so bit 16 of the middle sum, the carry into the
high word, is dropped, and an operand with its top bit set is read as a large positive number.
**Reproduced** (`CON/con_int_fold_e26`, seven products): `-1 ** -1` and `$ffffffff ** $ffffffff` fold to `$FFFEFFFE`.
The unsigned high word of that product is `$FFFFFFFE`, the signed one is 0; neither reading gives `$FFFEFFFE`. The
other five products in the same run are the unsigned high word (`$ffff0000 ** $ffff0000` = `$FFFE0001`,
`$12345678 ** $9abcdef0` = `$0B00EA4E`, `$80000000 ** 2` = 1, `$0000ffff ** $0001ffff` = 1, `$7fffffff ** $7fffffff`
= `$3FFFFFFF`); under the signed reading Parallax's compiler takes, only the last two are right. Sanitizer build:
signed overflow of `65535 * 65535` at `ExpressionResolver.cpp:832` and `:835`.
**Controls.** The two products whose operands are positive (same leg), which every reading agrees on.
**Goldens.** Defect: `con_int_fold_e26/top.binary.GOLD`, and `con_ctl/top.v.binary.GOLD`, whose line 15 is
`$ffff0000 ** $ffff0000` = `$FFFE0001`. Control: `con_int_fold/top.binary.GOLD` (no `**`). Spin Tools agrees with
OpenSpin on the carry-losing lines and differs on three others (`spinc-classes.txt`, class SCL-HIGH, whose
adjudication was written before Parallax answered).
**Why it carries no marker.** The wrong value comes from the mask at line 834, which is deterministic on every host.
The only undefined operation is signed overflow in the partial products, which `p1gold`'s scan classes as uniform
two's-complement wraparound (the same on every host, so accepted), and its scan lists `con_int_fold_e26` as having no host-varying finding.
So the result is the same on every host, the leg carries a golden (`$FFFEFFFE`), and the entry is a deterministic
DEFECT like the others.
**Corrected behaviour.** `a ** b` is the high 32 bits of the signed 64-bit product, `(a * b) >> 32` in 64-bit
arithmetic: `$ffff0000 ** $ffff0000` = 1, `$12345678 ** $9abcdef0` = `$F8CC93D6`, `-1 ** -1` = 0, `$80000000 ** 2` =
`$FFFFFFFF`, `$ffffffff ** $ffffffff` = 0, `$0000ffff ** $0001ffff` = 1, `$7fffffff ** $7fffffff` = `$3FFFFFFF`.
**Authority.** Parallax's Propeller Tool v2.9.3, the last P1 compiler Parallax released, run on the source of
`con_int_fold_e26` (`dist/WIndows-Runs-batch-001`, `tier1-open-questions/e26-scale-carry`): its image holds the seven
values above. That settles signed against unsigned.
**Runs and expected files.** `con_int_fold_e26` `[quiet]` carries `corrects=26`; its image is held to
`top.binary.EXPECT`, Parallax's image whole (class P). `con_ctl` `[listing quiet]` carries `corrects=26`; its image is
held to `top.v.binary.EXPECT`, the golden with the long of line 15 (`$ffff0000 ** $ffff0000`) written as 1 and the
checksum restored (class G). Both are recorded in `CON-tests/EXPECT-PROVENANCE.md`. No other golden of the corpus
changes: the whole corpus, run on the corrected compiler with no run declared, differed in these runs and in the runs
of entries 48 to 51 only.
**PNut-Fusion's behaviour, as built.** `internal/p1/expr` (`scale`) multiplies the operands as int64 and keeps the high
word; the unit tests `TestScale` and `TestIntegerExpressions` hold the seven Parallax products.
**Difference for users.** OpenSpin's constant `**` reads its operands unsigned and loses the carry into the high word;
PNut-Fusion gives the high word of the signed product, as Parallax's compiler does.

## 27. Constant shift and rotate counts of 32 or more (UB)

**Defect.** `<<`, `>>`, `~>`, `->`, `<-` and `|<` apply the count (after `& $FF`) as a C shift
(`ExpressionResolver.cpp:644, 648, 738, 809`; `Utilities.cpp:823, 828`); a count of 32 or more is undefined.
**Reproduced** (`CON/con_int_fold_e27`): `1 << 32` = 1, `1 << 33` = 2, `1 << 255` = `$80000000`, `$80000000 >> 32` =
`$80000000`, `$80000000 ~> 40` = `$FF800000` on this host (the count taken mod 32). `CON/rotate_ops_e27`: `1 <- 32` =
1, `1 <- 33` = 2, `$F0 -> 256` = `$F0`, `$F0 -> 36` = `$0F`. Sanitizer build: `shift exponent 32 is too large` at
`ExpressionResolver.cpp:648:29`, `:644:43`, `:738:29`, `Utilities.cpp:828:39`. The import of 2026-12-08, which held
every program of the OBEX, showed it in 28 runs of four programs, whose constants fold such a shift; the corpus keeps
none of them.
**Controls.** `CON/rotate_ops` (in-range rotates: `$C0000000`, `$23456781`), and `CON/con_ctl` (`1 << 31`,
`1 << 1`, `$80000000 ~> 8`, `$12345678 -> 4`); sanitizer clean on `rotate_ops`.
**Goldens.** Defect: none (`no-golden=27`: `con_int_fold_e27`, `rotate_ops_e27`). Control:
`rotate_ops/top.loud.v.{binary,exit,stdout}.GOLD`, `con_ctl/top.v.binary.GOLD`.
**Corrected behaviour (decided).** Counts are taken mod 32, the P1 hardware's. The values above are those, so the
pinned build agrees with the corrected behaviour on this host; other hosts need not.
**Authority.** Parallax's Propeller Tool v2.9.3 on the source of `con_int_fold_e27` (`dist/WIndows-Runs-batch-002`,
`01-e27-shift-counts`): its image is byte for byte the pinned binary's for the same source, so mod 32 is also
Parallax's.
**Runs and expected files.** Both legs carry `corrects=27` beside `no-golden=27`. `con_int_fold_e27` `[quiet]`:
`top.binary.EXPECT`, Parallax's image whole (class P). `rotate_ops_e27` `[listing]`: the pinned binary's own output
(class C), captured by `p1gold` as for any golden, with the sanitizer scan given the pinned build itself, so the
host-varying finding this entry names does not stop the capture. They are recorded in `CON-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/p1/expr` (`shiftCount`) takes every shift, rotate and `|<` count mod
32; the unit tests `TestShiftCount` and `TestShiftsBeyondWord` hold the values above on any host.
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
**Corrected behaviour.** `round` or `trunc` of a value of magnitude 2**31 or more, -2**31 included, is the compile
error "Floating-point overflow", which blames the `round` or `trunc`. This replaces the saturation decided before
Parallax answered. The message is OpenSpin's text for the error (`ErrorStrings.cpp:76`), which Parallax's compiler
words "Floating point overflow". Parallax's float arithmetic has no infinity and no NaN, so every float operation
whose result is too large for a float, every float division by zero (`1.0 / 0.0`, `0.0 / 0.0`) and every float
comparison, `#>` and `<#` included, whose difference is too large for a float (`3.0e38 < -3.0e38`) is the same error,
blamed at the operator; and `^^` of a float with its sign set, `-0.0` included, is OpenSpin's "Cannot compute square
root of negative floating-point number".
**Authority.** Parallax's Propeller Tool v2.9.3 on the source of `con_float_fold_e28` (`dist/WIndows-Runs-batch-002`,
`02-e28-float-to-int`): "Floating point overflow", with no line; the first conversion, `round(3.0e9)` on line 6, is
the first out of range. The rest is decided from Parallax's float arithmetic, which reports an overflow where IEEE's
gives an infinity or a NaN, refuses the root of any value with its sign set, and converts only a magnitude below
2**31; no run of Parallax's compiler was asked for them.
**Runs and expected files.** `con_float_fold_e28` `[quiet]` carries `corrects=28` beside `no-golden=28`. Its errout is
held to `top.errout.EXPECT`, written by hand (class H, `CON-tests/EXPECT-PROVENANCE.md`): `top.spin(6:8) : error :
Floating-point overflow`, the line `  long round(3.0e9)`, Offending Item `round`. `con_float_fold` `[quiet]` carries
`corrects=28`: its line 27, `  long 1.0 / 0.0`, is now its first error, held to `top.errout.EXPECT` (class H:
`top.spin(27:12)`, Offending Item `/`), and its image to `top.binary.EXPECT-ABSENT`.
**PNut-Fusion's behaviour, as built.** `internal/p1/pfloat` (`Round`, `Trunc`) reports a magnitude of 2**31 or more,
and its arithmetic an overflow, as failures; `internal/p1/expr` turns them into `errtext.FloatOverflow`, at the
`round` or `trunc` or at the operator, unless a name in the expression is not yet defined, when the value is not
known and is not judged. The unit tests `TestFailures` and `TestToInt` (package `pfloat`), `TestFoldFloatErrors` and
`TestFloatToIntegerExpressions` hold the range, the errors and the elements they blame.
**Difference for users.** OpenSpin's constant float-to-integer conversions out of range depend on the host, and its
float constants can be infinities and NaNs; PNut-Fusion reports "Floating-point overflow" for each, as Parallax's
compiler does.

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
mark precisely so a line-1 directive works (`preprocess.cpp:867-872`). Parallax, batch 3, `07-high-bytes-in-string`:
Propeller Tool v2.9.3's image of `DAT-PASM/high_bytes_in_string` is byte for byte the pinned binary's.
**Runs and expected files.** The ten legs carry `corrects=29` beside `no-golden=29`; `directive_line1`'s top.spin
`[symbols]` carries `corrects=2,29`. Class V, the pinned binary's output for the source with the line-1 directive
done by hand and its line kept as an empty line: `PREPROC/first_line_directive` `[quiet]` `top.binary.EXPECT` (the
source with `X` written as `1`); `PREPROC/directive_line1` `top.loud.s.stdout.EXPECT` (the source with `LIMIT` written
as `10`: `CON, x, 10`, `PUB, main, 0, 0`, the control's own stdout) and `top.loud.s.exit.EXPECT`, `0`, by entry 2
(class H). Class C, the pinned binary's own output, which on this host (unsigned `char`) is the decided behaviour:
`PREPROC/latin1_first_byte` `top.errout.EXPECT` (`top.spin(1:1) : error : Unrecognized character`);
`EXCEPT/high_byte_in_code` `top.errout.EXPECT` (`top.spin(2:9) : error : Unrecognized character`);
`DAT-PASM/high_bytes_in_string` `[listing]` `top.loud.v.{binary,stdout,exit}.EXPECT` (Parallax agrees, above);
`PREPROC/utf16_odd` `top.binary.EXPECT`; `CLI/enc_utf8_bom`, `CLI/enc_utf8_long` `top.p.binary.EXPECT`;
`CLI/enc_utf16_be` `top.p.errout.EXPECT` (`Unrecognized text encoding format!`, then `top.spin : error : Can not
find/open file.`); `CLI/enc_utf8_trunc` `control.p.binary.EXPECT`. Recorded in the `EXPECT-PROVENANCE.md` of
`PREPROC-tests`, `EXCEPT-tests`, `DAT-PASM-tests` and `CLI-tests`.
**PNut-Fusion's behaviour, as built.** `internal/p1/preproc` (`leadingMarkLen`) reads past the byte order mark a
file's first line begins with in the merged text, so a directive there is done, in the file preprocessed first and in
an `#include`, in every encoding; the lexer reads every character as a byte, 0 to 255. The unit tests
`TestFirstLineOfAFileCanBeADirective` (`internal/p1/preproc`), `TestHighBytesAreUnsigned` (`internal/p1/token`, every
byte from `$80` to `$FF`, outside a string and in one), `TestDocP1DirectiveOnLineOne` (`internal/cli`) and
`TestLineOneFollowsTheCompile` (`internal/docgen`) hold it; `--doc` follows the compile
(`testdata/docgen/p1/docgen_line_one_directive.spin`).
**D7** (entry 39) is this entry's line-1 mark comparison; nothing of it is left to entry 39.
**Difference for users.** OpenSpin reads source text through plain `char`, so a line-1 directive and high bytes behave
differently on different hosts; PNut-Fusion treats characters as unsigned and skips the byte-order mark, so a
directive on line 1 works.

## 30. The `%2` message

**Reproduced** (`EXCEPT/lex_bin_invalid`, `x = %2`): `Invalid double-binary number`. **Control**
(`EXCEPT/lex_dblbin_invalid`, `%%4`): the same text, which is right there. `Elementizer.cpp:409` raises `error_idbn` in
the single-`%` branch (`:400` is the `%%` branch); `error_ibn` ("Invalid binary number", `ErrorStrings.cpp:77`) has no
other use.
**Goldens.** `lex_bin_invalid/top.errout.GOLD`; control `lex_dblbin_invalid/top.errout.GOLD`.
**Corrected behaviour.** `%2` reports "Invalid binary number". **Authority.** `error_ibn` exists and is never used.
**Runs and expected files.** `EXCEPT/lex_bin_invalid` `[quiet]` carries `corrects=30`, held to its golden with the text
swapped and nothing else changed (class G, `EXCEPT-tests/EXPECT-PROVENANCE.md`): `top.errout.EXPECT`,
`top.spin(2:7) : error : Invalid binary number`, Offending Item `%2`.
**PNut-Fusion's behaviour, as built.** `internal/p1/token` reports a `%` with no binary digit after it with
`errtext.BadBinary`, and a `%%` with no quaternary digit with `errtext.BadDoubleBinary`. The unit tests
`TestLexicalErrors` (`%2`, a lone `%`, `%%4`) and `TestLexicalGoldens` hold it.
**Difference for users.** OpenSpin reports `%2` as an invalid double-binary number; PNut-Fusion says "Invalid binary
number".

## 31. `4294967296` wraps

**Reproduced** (`CON/numbers_lists`, `g = 4294967296`): the constant `G` is 0. **Control** (`EXCEPT/lex_const_overflow`):
a larger literal gives `Constant exceeds 32 bits`. The overflow test covers the multiply only (`Elementizer.cpp:155`;
the error is raised at `:539`).
**Goldens.** Defect `numbers_lists/top.loud.v.{binary,exit,stdout}.GOLD`; control `lex_const_overflow/top.errout.GOLD`.
**Corrected behaviour.** A decimal literal of 2^32 or more is "Constant exceeds 32 bits". **Authority.** The control.
**Runs and expected files.** `CON/numbers_lists` `[listing]` carries `corrects=31`, held to files written by hand (class
H, `CON-tests/EXPECT-PROVENANCE.md`): `top.loud.v.stdout.EXPECT`, `Compiling...`, `top.spin`, then
`top.spin(8:7) : error : Constant exceeds 32 bits`, `  g = 4294967296`, Offending Item `4294967296`, placed as
`lex_const_overflow` places the error; `top.loud.v.exit.EXPECT` (1); and `top.loud.v.binary.EXPECT-ABSENT`, since the
failed run writes no image.
**PNut-Fusion's behaviour, as built.** `internal/p1/token` checks the add of each decimal digit for overflow as well as
the multiply, so 4294967296 to 4294967299 are refused with `errtext.ConstantTooBig`. The unit tests
`TestLexicalErrors` (4294967296, 4294967299, `4_294_967_296`, 42949672960) and `TestNumbersListsOverflow` hold it.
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
**Runs and expected files.** Fourteen runs, each an error on line 1 at a column past 1, carry `corrects=32`:
`CON/block_line1_space` `[listing quiet]`, `top.v.errout.EXPECT`, `top.spin(1:2) : error : Block designator must be in
first column`, the line ` CON`, Offending Item `CON`, placed as `line1col` places the same line on line 2 (class H),
with `top.v.binary.EXPECT-ABSENT`; and thirteen `[quiet]` runs whose golden column on line 1 is one higher in
`top.errout.EXPECT`, nothing else changed (class G): `EXCEPT/block_line1_two_spaces` `(1:3)`,
`local_array_no_bracket` `(1:16)`, `local_array_too_big` `(1:14)` (`corrects=12,32`), `local_array_undefined` `(1:14)`,
`local_missing_comma` `(1:14)`, `p2_local_dup_param` `(1:15)`, `p2_param_dup_param` `(1:13)`, `sub_header_trailing`
`(1:10)`, `sub_param_16` `(1:76)`, `sub_param_missing_comma` `(1:12)`, `util_comma_or_right` `(1:12)`,
`util_pipe_or_end` `(1:10)`, and `SPIN/local_array_negative` `(1:14)` (`corrects=11,32`). An error at column 1 of
line 1, or at a line's end, does not move. Recorded in `CON-tests`, `EXCEPT-tests` and `SPIN-tests`
`EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/p1/token` (`newTracker`) counts every line's columns from its first
byte, line 1's included. The unit tests `TestColumnsLine1` and `TestBlockColumnCases` (`internal/p1/token`) and
`TestMethodDeclarationErrors` (`internal/p1/compile`) hold it.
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
**Corrected behaviour (decided).** An overflowing `-M` value is a usage error, rc 1: any value outside 0 to 16777216,
as `-M 16777217` already is.
**Runs and expected files.** The leg carries `no-golden=33 corrects=33`. It is run loud, `top.spin eeprom
eeprom-size=4294967296` (`openspin -e -M 4294967296 top.spin`), where it was quiet: a usage error prints the banner,
which carries the build's date, on stdout under `-q` too, and a quiet run's stdout is compared whole, while a loud
run's is compared less its banner. Its expected files (`EXCEPT-tests/EXPECT-PROVENANCE.md`) are
`top.loud.e.M=4294967296.stderr.EXPECT`, a copy of the control's usage text `basic/top.loud.M=16777217.stderr.GOLD`
(class G), and `top.loud.e.M=4294967296.exit.EXPECT` (1, class H).
**PNut-Fusion's behaviour, as built.** `internal/cli/openspinargs` (`scanDecimal`) reads the value as `sscanf`'s `%d`
reads it, saturating at the limits of a 64-bit integer, and `Parse` refuses a value below 0 or above `MaxEepromSize`
with `ErrUsage`; a value with no digits leaves the size as it was, as before. The unit test `TestParse` (`-M` of 0, of
16777216, of 2^32 and of 2^32 + 5) holds it.
**Difference for users.** OpenSpin's behaviour for an `-M` value beyond 32 bits depends on the C library; PNut-Fusion
reports a usage error.

## 34. An unwritable output file is silent

**Reproduced** (`EXCEPT/missing_top`, `-q -o nonexistent_dir/x.binary top.spin`): rc 0, no output, no file
(`openspin.cpp:431-437` has no `else`). **Control** (`-q -o x.binary top.spin`, run by hand): rc 0, `x.binary` written
(28 bytes).
**Goldens.** The defect leg is a raw run: `missing_top/raw.-q.-o.nonexistent_dir%2Fx.binary.top.spin.exit.GOLD` (exit
0). The control has no golden.
**Corrected behaviour (decided).** An error message and rc 1. The message is
`<top> : error : Unable to write output file <output>`, in the form of OpenSpin's errors about a whole file, on stdout,
where OpenSpin prints its compile errors, after anything the compile printed before it.
**Authority.** A write that fails is a failure. The text is PNut-Fusion's own, approved with the plan's message table;
its verb echoes OpenSpin's "Unable to open file".
**Runs and expected files.** The raw leg carries `corrects=34`, held to files written by hand (class H,
`EXCEPT-tests/EXPECT-PROVENANCE.md`): `missing_top/raw.-q.-o.nonexistent_dir%2Fx.binary.top.spin.exit.EXPECT` (1) and
`.stdout.EXPECT`, `top.spin : error : Unable to write output file nonexistent_dir/x.binary`.
**PNut-Fusion's behaviour, as built.** `internal/cli` (`writeImage`) returns the write's error, and the OpenSpin
command line prints the message and returns 1. The unit test `TestOpenSpin` (quiet and loud) holds it.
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
**Corrected behaviour (decided).** An error that does not depend on memory: the missing bytes of a sequence cut short
by the end of the file are read as 0. A lead byte of a sequence of four or more then spells a character that is cut to
0, which the Parallax font does not have, so it is the font's byte for such a character, `$FF`, and the error is
OpenSpin's own `Unrecognized character`, at the lead byte's place.
**Authority.** The entry; the error is the class OpenSpin reaches, approved with the plan's message table.
**Runs and expected files.** The leg (`top.spin`, `[no-preprocessor quiet]`) carries `no-golden=35 corrects=35`, held
to an errout written by hand (class H, `CLI-tests/EXPECT-PROVENANCE.md`): `enc_utf8_trunc/top.p.errout.EXPECT`,
`top.spin(3:1) : error : Unrecognized character`, with the line and the Offending Item each the one byte `$FF`.
**PNut-Fusion's behaviour, as built.** `internal/p1/token` (`decodeUnit`) reads a byte past the end of the text as 0;
the lexer then reports the `$FF` its character becomes. The unit test `TestTruncatedSequenceAtEnd` (the leg, and each
lead byte from `$F0` to `$FD` at the end of a text) holds it.
**Difference for users.** OpenSpin can read past the file buffer when a UTF-8 file ends in a truncated sequence;
PNut-Fusion reports an unrecognized character there.

## 36. `-o -D` parsing

**Defect.** The second option scan (`openspin.cpp:390-419`) does not skip option values, so `-o -D` (the first scan
takes `-D` as the output file name) is read again as a `-D` with no value.
**Reproduced** (`CLI/basic`, raw `top.spin -o -D`): the banner, `Compiling...`, `top.spin`, then the banner and the
usage text, rc 1. **Controls.** `top.spin -o x.binary -D X`, run by hand: rc 0, a 76-byte image; `top.spin -D` (no
`-o`): the usage text before `Compiling...`, rc 1.
**Goldens.** Defect: `basic/raw.top.spin.-o.-D.{exit,stderr,stdout}.GOLD`. Control:
`basic/raw.top.spin.-D.{exit,stderr}.GOLD`; the `-o x.binary -D X` leg has no golden.
**Corrected behaviour (decided).** One reading of the command line for both scans, the first scan's: `-o` takes `-D`
as the output's name, the compile succeeds, and the image is written to the file `-D`.
**Runs and expected files.** The raw leg carries `corrects=36`, held to files written by hand (class H,
`CLI-tests/EXPECT-PROVENANCE.md`): `basic/raw.top.spin.-o.-D.exit.EXPECT` (0), `.stdout.EXPECT`, a copy of the plain
loud compile's `basic/top.loud.stdout.GOLD` (`Compiling...`, `top.spin`, `|-child.spin`, `Done.`,
`Program size is 76 bytes`), and `.stderr.EXPECT-ABSENT`, since a compile that succeeds writes nothing to stderr.
**PNut-Fusion's behaviour, as built.** `internal/cli/openspinargs` (`Defines`) passes over the value of each option that
takes one (`-I`, `-L`, `-M`, `-o` and `--cache-dir`), as `Parse` does, so a value is never read again as a define. The
unit tests `TestDefines` and `TestOpenSpin` hold it.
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
**The long title.** The same name is also copied into the documentation's title, `obj_title` (`CompileSpin.cpp:644`,
a reading), which `-d -v` prints less `.spin` (`PropellerCompiler.cpp:2078`), so such a path overruns there too. PNut-Fusion prints the title whole: `Object "<path less
.spin>" Interface:`.
**PNut-Fusion's behaviour, as built.** No fixed buffer holds a file name: `internal/cli` and `internal/p1/program`
carry names and paths as strings, so a path of any length compiles, `-q` is honoured, the image is written beside the
source, and `-d -v` prints the title whole. The unit test `TestOpenSpinLongPath` (`internal/cli`) builds relative paths
of 308 and 608 characters under a temporary folder; for each, `--openspin -q` writes the image the same program writes
from a short path, and `--openspin -v -d` prints the title with the whole path. There is still no corpus case: a path
over 255 characters is not portable.
**Difference for users.** OpenSpin overruns a stack buffer on a path of 256 characters or more; PNut-Fusion has no such
limit, and prints a long documentation title whole.

## 38. `-u -t` shows only the top file

**Reproduced** (`UNUSED/ume_verbose`, `-u -t top.spin`): `top.spin` alone, rc 1. **Control** (`-t top.spin`, run by
hand): `top.spin`, `|-used.spin`, `|-unusedobj.spin`, rc 1 (the exit code is entry 2). The first pass is quiet and the
final pass is skipped for `-t` (`CompileSpin.cpp:213, 666-668`).
**Goldens** (`-u`-only): `ume_verbose/top.loud.u.t.{exit,stdout}.GOLD`.
**Corrected behaviour.** The tree, as `-t` alone prints it.
**Runs and expected files.** `ume_verbose` `[top.spin unused tree]` carries `corrects=2,38`. Its stdout is held to
`top.loud.u.t.stdout.EXPECT` (class C: the pinned binary's own `-t` stdout for the case, the control above, which the
corpus capture writes as `top.loud.t.stdout.GOLD` for a `tree` run of the case), `top.spin`, `|-used.spin` and
`|-unusedobj.spin`, each on its own line; its exit to `top.loud.u.t.exit.EXPECT`, `0`, by entry 2. Recorded in
`UNUSED-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** `internal/cli` (`compileOpenSpin`): `-t`, `-s` and `-f` write no image, so
`-u` beside them has nothing to remove methods from, and the run is the one compile `-t` alone runs, which prints the
tree. The unit test `TestOpenSpinReportModes` (`internal/cli`) holds `-u -t` to the tree `-t` prints. The unified
command line's `-u --tree` is not the same report: it writes an image, with the unused objects taken out, and its tree
is that image's, so the regression's unified leg holds it to be a part of this tree (`treeFilesProblems` in
`internal/regress`), here `top.spin` and `used.spin`.
**Difference for users.** With `-u`, OpenSpin's `-t` prints only the top file.
**Since OpenSpin's `-u` was retired.** PNut-Fusion's `-u` is no longer OpenSpin's algorithm. DCR case: `ume_verbose`.
The paragraph "as built" above is the behaviour before then. Under `--openspin`, `-u -t` now prints the tree of the
program `-u` builds, with the objects it removes left out: `top.spin` and `|-used.spin` for this case, rc 0
(`P1.md`, "Command line and reports"). `TestOpenSpinReportModes` holds `-u -t` to the `-t` tree for a program with no
unused object. The `-u` runs of the corpus are judged on the reference only, so the expected files above stand for
what a corrected OpenSpin `-u -t` prints, with OpenSpin's own `-u`.

## 39. The preprocessor defects D2-D15

One entry, one root: the preprocessor's state and word parsing. Every sub-defect below has a defect leg and a control
leg. (D7, the line-1 comparison against the byte order mark through plain `char`, is entered and corrected under 29;
nothing of it is left here.)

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
**Runs and expected files (D10).** `UNUSED/define_second_pass` `[top.spin unused quiet]` carries `corrects=39`. Its
stderr is held to `top.u.stderr.EXPECT` (class G): the golden with the repeat and the warning deleted, which leaves
the one line the control prints, `top.spin:3: info: #info:  compiled`. Its binary keeps its golden: the restart leaves
the image alone. Recorded in `UNUSED-tests/EXPECT-PROVENANCE.md`.
**Runs and expected files (D2-D9, D11-D15).** Each run below carries `corrects=39`; `include_1byte` and `only_newline`
also `no-golden=39`. A case without an area is in `PREPROC`. Recorded in `PREPROC-tests`, `OBJ-tests` and
`EXCEPT-tests` `EXPECT-PROVENANCE.md`.
- D2, D3, D13: `brace_string`, `linecomment_brace`, `underscore_macro` `[quiet]` compile: `top.binary.EXPECT` is the
  pinned binary's image of the source with the macro written out by hand (class V), and the golden errout has an
  `.EXPECT-ABSENT` file.
- D4: `OBJ/incomment_leak` `[quiet]`, the same, with the define written out in `top.spin` (class V).
- D5: `crlf_define` `top.errout.EXPECT`, `(5:7)`, the line of `crlf_control` (class G).
- D6: `utf16_nobom` `top.binary.EXPECT`, `utf16_control`'s golden image (class V), and an `.EXPECT-ABSENT` errout.
- D8: `include_2byte` `top.errout.EXPECT`: the two bytes read once, `two.spin(1:1)`, the line `5`, item `5` (class G,
  with D9); `include_1byte` `top.errout.EXPECT`: `one.spin(1:1)`, the line `5PUB main`, item `5` (the included file's
  last line has no line end, so the includer's next line runs on, as with any included file), from the pinned binary on
  the file with a byte order mark before its byte, then placed by D9 (class V); `only_newline` `top.errout.EXPECT`:
  `top.spin(2:1) : error : No PUB routines found` at the end of the file, from the pinned binary on the file with a
  byte order mark before its newline (class V).
- D9: `EXCEPT/include_lineno` `top.errout.EXPECT`, `top.spin(4:7)`, as `lineno_ctl` (class G);
  `include_3byte_control` `top.errout.EXPECT`, `three.spin(1:1)` (class G, the control's own error placed in its own
  file); and, found when the change was made, `OBJ/dis_list_full` `top.errout.EXPECT`, `top.spin(284:1)` where the
  golden says `top.spin(564:1)`: the end of the text is placed at the end of the object's own file, after its 283
  lines, though the last text read was an `#include`'s (class H); and `MULTI-ERROR/include_file` `[quiet]`, whose
  `top.errlist.EXPECT` holds each error of the chain at its place in the source, in `inc.spin` or in `top.spin` after
  the `#include` (`MULTI-ERROR-tests/EXPECT-PROVENANCE.md`).
- D11: `EXCEPT/unterminated_cross` `top.stderr.EXPECT`: `a.spin:5`, `b.spin:4`, `a.spin:5`, each
  `error: Unterminated #if starting at line 2` (class H); the image keeps its golden.
- D12: `include_basic` `top.stderr.EXPECT`, `top.spin:4: error: Unable to open file missing.spin` (class H); the
  image keeps its golden.
- D14: `EXCEPT/dir_errors` `top.stderr.EXPECT`, lines 3 and 4 `#elseifdef without matching #if` and `#elseifndef
  without matching #if` (class G); the image keeps its golden.
- D15: `EXCEPT/self_include` `top.errout.EXPECT`, `top.spin : error : File [top.spin] includes itself; remove this
  #include, or guard the file with #ifndef`, and `top.exit.EXPECT`, `1` (class H).

**Decided where the table's corrected behaviour left a choice.** D11: a conditional belongs to the reading of the file
it began in, and is reported once, when that reading ends, innermost first; a file included twice is two readings, so
`unterminated_cross`'s two readings of `a.spin` are each reported, once. D15: a recursive include is the include of a
file already being read, found by its cleaned path, in the same defines and conditional state it was entered in; an
include whose state differs, as in a guarded header that defines its guard, is read again and ends at its guard. It is
an error about a whole file, reported in that form, and the run exits 1, as for any error. D9: an error at the end of
the text is placed at the end of the object's own file.

**New and changed message texts.** `Unable to open file <name>` (OpenSpin's own, `preprocess.cpp:328`, which it never
reaches), on stderr in the preprocessor's form, `<file>:<line>: error: Unable to open file <name>`. `#elseifdef without
matching #if` and `#elseifndef without matching #if`, where OpenSpin says `#else`. `File [<name>] includes itself;
remove this #include, or guard the file with #ifndef`, new, on stdout after `<file> : error : `, as OpenSpin reports an
error about a whole file. The `pnuts` command line names the line of the `#include` too.

**On the `pnuts` command line** an error the preprocessor reports, D12's among them, fails the compile: the errors of
the file are told, no image is written, and the exit code is 1, as for a P2 program. The expected files of this entry
are those of `--openspin`, which goes on to the image as OpenSpin does.

**PNut-Fusion's behaviour, as built (D2-D9, D11-D15).** `internal/p1/preproc`:
- D2, D3: `expand` keeps a string as one word, and a `'` outside a comment ends the line's brace counting, so neither
  opens a comment.
- D4: each file's reading has its own brace depth, starting at 0 and ending with the file; no depth passes between
  files, objects or passes, and the object key no longer holds one.
- D5: a `#define`'s value ends before the CR of a CR LF line end.
- D6, D8: a file's text starts after its mark (`textStart`), with nothing read twice and nothing read before the
  buffer, at any length.
- D9: the line map below.
- D11: an `#if` is owned by the reading it began in (`ifFrame.owner`); ending a reading reports and drops its own.
- D12: a missing include is reported and the run goes on, the file read as empty.
- D13: a name starting with a letter or `_` is replaced, `__SPIN__` and `_X` included.
- D14: the orphan message names its own keyword.
- D15: `rereads` refuses an include of a file being read in the state it was entered in.

**D9, the line map.** The preprocessor gives, for the text it produces, the files it read (`Result.Files`, the top
first) and each output line's origin (`Result.Lines`, an `Origin{File, Line}`: the index of the file and the line's
number there), in every run, whether or not line tables are asked for; a line at the end of the text is the top
file's line after its last. `internal/p1/program` keeps the map with the object (`loaded.origins`, `loaded.files`),
and the error printer (`Error.Error`) places each error and each end-of-file by it: `placeOf` gives the file's name and
line, `lineOf` the same origin for the listing's line tables. A run with no preprocessor maps each line to itself.

The unit tests: `TestBraceInStringOrQuoteCommentOpensNoComment`, `TestBraceDepthEndsWithTheFile`,
`TestBraceCorpusCases`, `TestUnderscoreMacroCorpusCase`, `TestCRLFValueEndsBeforeTheLineEnd`,
`TestUTF16WithoutMarkKeepsItsFirstCharacter`, `TestTwoByteIncludeIsReadOnce`, `TestOneByteInclude`,
`TestFileOfOnlyANewline`, `TestUnterminatedIfCrossFileOfCorpusCase`, `TestIncludeOfAMissingFileIsReported`,
`TestEveryDirectiveErrorOfCorpusCase`, `TestRecursiveIncludeIsRefused`, `TestGuardedRecursiveIncludeIsRead`,
`TestIncludeChainEndsAtTheFileLimit`, `TestLineMapWithoutLines` (`internal/p1/preproc`);
`TestErrorsArePlacedInTheirOwnFile`, `TestListingTooLarge`, `TestCachedStateHandedOn` (`internal/p1/program`);
`TestP1ErrorInAnInclude` (`internal/cli`).
**PNut-Fusion's behaviour, as built (D10).** `internal/p1/unused` (`Compile`) starts the second compile from the
defines of the command line, not from those the first ended with, and keeps the first compile's messages, said once.
The unit test `TestSecondCompileSaysMessagesOnce` (`internal/p1/unused`) holds the case's expected stderr and image.
**Difference for users.** OpenSpin's preprocessor mishandles braces in strings and comments, comment state across files,
CRLF line numbers, UTF-16 without a BOM, tiny includes, the origin of errors in includes, messages on the `-u` restart,
nested `#if` frames, missing includes, `_`-leading macro names, `#elseif` messages and self-includes; PNut-Fusion does
not.

## 40. Expression limits: more than 32 pending operators overrun `savedOp[32]` (UB), and ten values are held where Parallax's compiler holds sixteen

**Defect.** `savedOp[currentOp]` is written without a bound (`ExpressionResolver.cpp:135, 197`) and read at
`currentOp-1` (`:633`), overrunning into the distiller's `dis_ptr` and `dis[]`.
**Reproduced** (`CON/con_int_fold_e40`: forty `!` and thirty-six `-` before `5`): rc 0, a 36-byte image with the correct
values 5 and 5 on this build. Sanitizer build: `ExpressionResolver.cpp:197:60` `index 32 out of bounds for type 'int
[32]'` and `:633:65` `index 39 out of bounds for type 'int [32]'`.
**Controls.** `CON/con_ctl` (short expressions): sanitizer clean; `CON/con_int_fold`: compiles.
**Goldens.** Defect: none (`no-golden=40`: `con_int_fold_e40`). Control: `con_int_fold/top.binary.GOLD`,
`con_ctl/top.v.binary.GOLD`.
**Corrected behaviour (decided).** No write outside the array: an expression that would hold more than 32 pending
operators is refused at the thirty-third, with OpenSpin's own "Expression is too complex" (`error_eitc`,
`ErrorStrings.cpp:60`). An operator is pending from when it is read until its operation is performed: a unary operator
from `ExpressionResolver.cpp:197` to `:210`, and a binary one, once its left operand is read, from `:135` to `:150`. The
count belongs to the whole expression and is reset only when one begins (`:59`), so the operators inside parentheses
(`:212-219`) and inside the argument of `float`, `round` or `trunc` (`:335`, `:365`, `:396`) add to those around them.
Separately, an expression holds 16 values at once, as Parallax's compiler does, where OpenSpin refuses the eleventh
(`:597`); the seventeenth is refused with the same text. Each pending binary operator holds its left operand among the
values, so 33 pending operators are reached only with a run of unary operators. An expression that stays within both
limits compiles as OpenSpin compiles it. The limits apply wherever the resolver runs: CON, DAT, and `constant`,
`string`, `float`, `round` and `trunc` in a method (`CompileExpression.cpp:203`, `:235`, `:284`).
**Authority.** Propeller Tool v2.9.3 refuses the program of `CON/con_int_fold_e40`, forty `!` and thirty-six `-` before
`5` (`dist/WIndows-Runs-batch-002`, `03-e40-many-operators`), with "Floating point not allowed in integer expression" and
no line, though the program holds no float. Parallax's compiler is the authority for what is refused, and PNut-Fusion
ships its limits, so a run that long is refused here too. No run fixes the exact count at which it begins, so it is
taken from the array both compilers share: 32 pending operators compile and the thirty-third is refused. Parallax's
message names a float the program does not hold, so it is not taken; the text is "Expression is too complex".
**PNut-Fusion's behaviour, as built.** `internal/p1/expr` (`maxOperators`, `maxValues`, `Resolver.pushOperator`,
`Resolver.push`) refuses the thirty-third pending operator with "Expression is too complex", blaming that operator, and
reads nothing after it. OpenSpin's resolver reads the closing parenthesis of each level it leaves after an error
(`:215`), which moves the error onto that parenthesis or replaces it with `Expected ")"`; the refusal is kept clear of
that, so it always names the operator. The value stack holds 16. `con_int_fold_e40` `[quiet]` carries `corrects=40`
beside `no-golden=40`, held to an errout written by hand (class H, `CON-tests/EXPECT-PROVENANCE.md`): `top.errout.EXPECT`,
`top.spin(6:40) : error : Expression is too complex`, the source line 6, Offending Item `!`. Column 40 is the
thirty-third `!` of line 6, whose first is at column 8; the compile stops there, before line 7. `EXCEPT/res_too_complex`
`[quiet]` carries `corrects=40`: its expression holds eleven values, which OpenSpin refuses, so the corrected run reads
on to the tenth closing parenthesis, one more than the nine open, and refuses it with `Expected "," or end of line`
(class H, `EXCEPT-tests/EXPECT-PROVENANCE.md`). The unit tests `TestPendingValues` (16 values compile, 17 refused) and
`TestPendingOperators` (32 and 33 pending operators for unary, binary, parenthesised and `round` forms, 41 operators
never pending together, and a sum nested to 16 and 17 values) hold it.
**Difference for users.** A constant expression with more than 32 pending operators, which OpenSpin compiles by
writing past an internal array, is refused by PNut-Fusion with "Expression is too complex", as Parallax's compiler also
refuses it; one of eleven to sixteen values, which OpenSpin refuses, compiles. Write the expression with fewer
operators stacked on one term.

## 41. `mathStack[-1]` (out of bounds, exempt, goldens kept)

**Finding.** `ExpressionResolver.cpp:48` (read) and `:620` (write): `mathStack[mathCurrent - 1]` with `mathCurrent == 0`
reaches the adjacent `int mathCurrent`. Over the corpus scan it is 121 of 124 host-varying findings.
**Decision.** Entered, and exempt: no output differs, so the goldens stay, and `p1gold` counts it apart ("exempt
mathStack finding, counted apart and golden kept"). It is an out-of-bounds read and write, so PNut-Fusion must not
copy it, and the corrected behaviour ("PNut-Fusion reads no slot outside its stack") has no visible effect on this
build either. It is not a user-visible difference; the user-facing list, `OpenSpinIssues.md`, names it with the effect
"None visible", as it names every issue found.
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
**Runs and expected files.** `warning_twice_unused` `[top.spin unused]` carries `corrects=44`. Its stderr is held to
`top.loud.u.stderr.EXPECT` (class G): the golden with the repeated line deleted, which is the control's
`top.loud.stderr.GOLD` byte for byte, `top.spin:3: warning: #warning:  the preprocessor reports this line`. Recorded in
`PREPROC-tests/EXPECT-PROVENANCE.md`.
**PNut-Fusion's behaviour, as built.** As for entry 39 D10: `internal/p1/unused` (`Compile`) keeps the first compile's
messages, said once. The unit test `TestSecondCompileSaysMessagesOnce` holds it.
**Difference for users.** With `-u`, OpenSpin prints preprocessor messages twice; PNut-Fusion prints them once.
**Since OpenSpin's `-u` was retired.** PNut-Fusion's `-u` is no longer OpenSpin's algorithm. DCR case: `warning_twice_unused`.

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
(control, line 210). A scan of the import of 2026-12-08, which held every program of the OBEX, found 65 doc runs whose
last doc character is not a CR.
**Corrected behaviour.** Print exactly `doc_length` bytes.
**Authority.** `doc_length` is the length OpenSpin records for the object's text; the control prints the child's text in
its own place.
**Runs and expected files.** One PROGRAMS `doc listing` leg carries `corrects=15,46` (`TPA81Object`); the import
showed the defect in 11 more `doc listing` runs, which the corpus does not keep, and the rest of the scan's 65 runs print
no foreign tail, as the whole import run on the corrected compiler showed. The stdout is held to an expected file made by
rule (class R, `PROGRAMS/EXPECT-PROVENANCE.md`): where the top's last doc comment ends without a line end, the stdout's
last line is cut just after that comment's last line of text. `internal/tools/p1import/doc_corrections.txt` lists the
tops of the whole import.
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` (`Object.Document`) gives each object a documentation
buffer of its own, and `internal/p1/listing` (`Buffer.Lines`) reads only the bytes written. The unit tests
`TestDocumentationHoldsOnlyItsObject` (`internal/p1/program`) and `TestLines` (`internal/p1/listing`) hold it.
**Difference for users.** OpenSpin's `-d -v` can append the tail of a child's documentation to the top object's;
PNut-Fusion prints exactly the object's own text.

## 47. A name of another hash key between two names of one key hides the older one - DEFECT

**Defect.** A symbol is kept in the bucket its 32-bit hash key picks, newest first (`Utilities.h:130-151`).
`FindSymbol` (`SymbolEngine.cpp:342-386`) takes the newest node of the bucket with the name's key (`FindFirst`,
`Utilities.h:170-187`) and then follows `FindNext` (`:191-199`), which returns the next node only when that node has
the same key. When two names share a key and a name of another key was added to their bucket between them, the walk
stops at that name, and the older of the two is never compared. `Q25AEA` and `Q6HAAA` share the key `$8017B05A`;
`Z1006` (key `$717F905A`) falls in the same user-symbol bucket, 4186 of 8192. The locals' table (1024 buckets,
`SymbolEngine.cpp:318`) is walked the same way. (A reading; the legs below show the effect.) Deterministic, not UB:
the sanitizer build reports only the uniform-wrap findings of the hash.
**Reproduced** (`CON/hash_bucket_hidden`: `CON` `Q25AEA = 1`, `Z1006 = 5`, `Q6HAAA = 2`, then `PUB main` returning
their sum; `listing`): rc 0, a 36-byte image. The listing defines `Q25AEA` a second time, after `MAIN`, because the
second CON pass no longer finds it; `OBJ bytes: 73`, and the object's PUB/CON list holds `Q25AEA` twice. The local
form, run by hand: `PUB main | Q2G2DA, Z486, Q6ZVHA` then `Q2G2DA := 1` (`Q2G2DA` and `Q6ZVHA` share a key, `Z486`
falls in their local bucket): rc 1, `top.spin(2:3) : error : Expected an instruction or variable`, Offending Item
`Q2G2DA`.
**Controls.** `CON/hash_bucket_hidden_ctl`, the same program without `Z1006`: rc 0, each name defined once,
`OBJ bytes: 48`. `CON/hash_collision` (`Q25AEA`, `Q6HAAA`, `KV61G1IA`, with no other name in their bucket): rc 0, a
40-byte image. The local form without `Z486`, run by hand: rc 0.
**Goldens.** Defect: `hash_bucket_hidden/top.loud.v.{binary,exit,stdout}.GOLD`. Control:
`hash_bucket_hidden_ctl/top.loud.v.{binary,exit,stdout}.GOLD`, `hash_collision/top.binary.GOLD`. No `no-golden` leg.
The image does not change: the defect leg's binary and exit goldens are also its corrected ones.
**Corrected behaviour.** A look-up compares the name with every symbol of its bucket that has its key, so a name is
found whatever else its bucket holds, and is defined once. For `hash_bucket_hidden` the listing has four symbol lines,
`OBJ bytes: 62`, and the PUB/CON list holds each constant once. The same holds for locals: the local form compiles.
**Authority.** OpenSpin's own code: `FindNext` is the "find the next node with a matching key" of its comment
(`Utilities.h:189`), and `FindSymbol` loops on it to compare every node of the key, so stopping at a node of another
key is the defect. The controls: a name with no other name between it and its twin is found and defined once.
**Runs and expected files.** `hash_bucket_hidden` `[top.spin listing]` carries `corrects=47`. Its stdout is held to
`top.loud.v.stdout.EXPECT` (class V, recorded in `CON-tests/EXPECT-PROVENANCE.md`); its binary and exit are held to
their goldens. The variant is the case's source with `Z1006` renamed `Z1060`, the same five bytes in another order,
whose key `$D50C59B2` puts it in bucket 6578, away from `Q25AEA`:

```
CON
  Q25AEA = 1
  Z1060 = 5
  Q6HAAA = 2

PUB main
  return Q25AEA + Z1060 + Q6HAAA
```

The expected file is the pinned binary's `-v` stdout for the variant, less the banner, with `Z1060` written back as
`Z1006` on its symbol line and in its hex dump line (`36 30` back to `30 36`, and the text column). The name's bytes
are a permutation of the case's, so the checksum byte at `$18`, every size and every other line are the variant's
unchanged.
**PNut-Fusion's behaviour, as built.** `internal/p1/symbols` (`scope.find`) returns the newest symbol of the bucket
whose folded name is the name, in the object scope and in the locals. `hash_bucket_hidden` gives the expected
listing; the unit tests `TestBucketKeepsTheOlderName` and `TestLocalBucketKeepsTheOlderName` hold the look-up for
the CON names above and for the local form.
**Difference for users.** OpenSpin can lose a name that shares its hash key with a later one, when a third name falls
in their bucket between them: a constant is defined twice in the listing and in the object's interface, and a local
can become "Expected an instruction or variable". PNut-Fusion finds every name.

---

# Entries from Parallax's compiler

Propeller Tool v2.9.3, the last P1 compiler Parallax released, was run on Windows in three batches during the P1 port;
the sources and images are kept with the maintainers' working files (`dist/WIndows-Runs-batch-001` to `-003`, not
committed). Where it and OpenSpin differ on a source, Parallax's image is the authority. Batch 3 folded the corpus's
constant expressions: `01-int-fold-ordinary` and `02-int-fold-edges` hold every line of `CON/con_int_fold`,
`03-float-ops-in-range`, `04-float-literals` and `05-float-subnormal-literals` every line of `CON/con_float_fold` but
the infinities, the NaNs and `1e-50`, which were not asked. The ordinary integer folds all agree; the differences batch
3 found are the entries below, which are NEW: found after the corpus was closed. Batches 1 and 2 answered questions on
entries already in the ledger.

A later run settled two doubts in OpenSpin's favour. The program of `OBJ/lang_mixed_forms` holds a label after `ORGX`,
whose cog address is 0, and every binary and unary operator that assigns inside an expression: Propeller Tool v2.9.3
makes OpenSpin's 332 bytes of it.

## 48. `^^` of an integer reads its operand signed - NEW

**Defect.** The integer square root (`ExpressionResolver.cpp:869`) loops on the signed `value1`, so a value with its
top bit set, read as negative, gives 0.
**Reproduced** (`CON/con_int_fold`, quiet): `^^(-1)` and `^^$ffffffff` fold to 0, the longs of lines 28 and 29.
**Controls.** `^^15` = 3 and `^^$7fffffff` = `$B504` (lines 26 and 27), equal in both compilers.
**Goldens.** `con_int_fold/top.binary.GOLD` (OpenSpin's 0 at image offsets `$70` and `$74`).
**Corrected behaviour.** `^^` of an integer is the square root of its operand read as an unsigned 32-bit number,
rounded down: `^^(-1)` and `^^$ffffffff` are `$0000FFFF`.
**Authority.** Parallax, batch 3 `02-int-fold-edges`: both are `$0000FFFF`.
**Runs and expected files.** `con_int_fold` `[quiet]` carries `corrects=48`; its image is held to
`top.binary.EXPECT`, the golden with the longs of lines 28 and 29 written as `$0000FFFF` and the checksum restored
(class G, `CON-tests/EXPECT-PROVENANCE.md`). Its other 60 longs equal Parallax's.
**PNut-Fusion's behaviour, as built.** `internal/p1/expr` (`isqrt`) takes the root of the operand as a uint32; the
unit tests `TestIsqrt` and `TestIntegerExpressions` hold `^^(-1)` = `$FFFF`.
**Difference for users.** OpenSpin's constant `^^` gives 0 for a value with its top bit set; PNut-Fusion reads the
value unsigned, as Parallax's compiler does.

## 49. Float arithmetic and `float()` round to even, in IEEE's arithmetic - NEW

**Defect.** `float(n)` is the C cast `(float)(value)` (`ExpressionResolver.cpp:344`) and the float operators are the
host's single-precision arithmetic: each result is the exact one rounded to the nearest float, a tie to the even one.
Parallax's compiler has a float arithmetic of its own, whose results can differ in the last place.
**Reproduced** (`CON/float_values`, quiet): `0.7 + 1.1` = `$3FE66666`, `0.7 - 2.2` = `$BFC00000`, `0.7 - 1.7` =
`$BF800000`, `1.1 - 3.3` = `$C00CCCCC`, `2.2 + 5.5` = `$40F66666` (lines 32 to 36); `CON/con_float_fold`:
`float($1000001)` (line 16), 2**24 + 1, halfway between `$4B800000` and `$4B800001`, folds to `$4B800000`.
**Controls.** `1.5 + 2.25`, `1.0 / 3.0` and `float(1) / float(3)` (`float_values` lines 29 to 31), and `float(3)`,
`float(-3)`, `float($7fffffff)` and `float($ffffff01)` (`con_float_fold` lines 13 to 17), equal in both compilers.
**Goldens.** `float_values/top.binary.GOLD`, `con_float_fold/top.binary.GOLD`.
**Corrected behaviour.** Parallax's arithmetic. A float is unpacked into a sign, an exponent and a 24-bit magnitude,
a value below the normal range normalized like any other. `float(n)` takes the integer's magnitude exactly; a sum
aligns the smaller operand to the larger by a shift that rounds toward minus infinity, and drops it when it lies more
than 24 binary places below; a product keeps the high 32 bits of the 64-bit product of the magnitudes; a quotient is
30 bits of long division; a root is taken bit by bit. Every result is then packed to 24 bits by adding a half of the
last place to the magnitude, so a tie goes away from zero, and a result below the normal range is shifted into place
and truncated (entry 52). A result too large for a float is entry 28's error. `1.0 - 1.0` and `0.0 - 0.0` are `+0.0`.
**Authority.** Parallax's Propeller Tool v2.9.3 on the source of `float_values` (`CON-tests/EXPECT-PROVENANCE.md`):
`$3FE66667`, `$BFC00001`, `$BF800001`, `$C00CCCCD` and `$40F66667` for the five sums above, and the earlier runs of
`con_float_fold`'s expressions: `float($1000001)` and `16777217.0` are `$4B800001`. Its images of the four programs
below, and of a probe of their unused float constants, confirm the rule on whole programs.
**Runs and expected files.** `float_values` `[quiet]` carries `corrects=49,50,51,52`; its image is held to
`top.binary.EXPECT`, the golden with each DAT long written as Parallax's and the checksum restored (class G,
`CON-tests/EXPECT-PROVENANCE.md`). 24 of its 37 longs change. Every one of its longs is Parallax's. The 20 compile
runs of four programs, `JET_Engine_Tile_Sprite_driver__JETENGN2/demo.spin` and the three tops of
`MPU-9150_Driver_Spin`, carry `corrects=49,50`; each top's image is held to Parallax's image of it, and its other
binaries and listings to their goldens with Parallax's values (classes P and G, `PROGRAMS/EXPECT-PROVENANCE.md`).
**PNut-Fusion's behaviour, as built.** `internal/p1/pfloat` holds the arithmetic (`Add`, `Sub`, `Mul`, `Div`,
`Sqrt`, `Compare`, `FromInt`) on the bits alone, so no result depends on the host; `internal/p1/expr` folds every
float operator through it. The unit tests `TestArithmeticAsParallax`, `TestFromInt` and `TestFailures` (package
`pfloat`), and `TestFoldFloat`, `TestFloatExpressions` and `TestSinglePrecision` hold the Parallax values; `float_values`
holds them in an image.
**Difference for users.** OpenSpin's float constants are IEEE's, and can differ from Parallax's compiler's in the last
place; PNut-Fusion folds them as Parallax's compiler does.

## 50. A float literal is read as the nearest float, through a double - NEW

**Defect.** A literal is converted by `strtod` to a double, then cast to a float (`Utilities.cpp:331`): the float
nearest the literal's value, give or take the double's own rounding. Parallax's compiler reads a literal its own way,
and its float can be one away from the nearest.
**Reproduced** (`CON/float_values`, quiet): of the 18 float literals of lines 7 to 25 (line 19 is an integer), 12
differ from Parallax's in the last place: `9.4` is `$41166666`, `3.14159265` is `$40490FDB`, `0.587e33` is
`$75E787DA`. `1.000000059604644775390625` (line 47), exactly halfway between `$3F800000` and `$3F800001`, is
`$3F800000`. `CON/con_float_fold`:
`1.00000017881393432617187499` (line 12), just under halfway between `$3F800001` and `$3F800002`, is `$3F800002`.
`CON/float_double_normal` (`listing quiet`): `1e-307` is accepted as 0.
**Controls.** `1.5`, `0.1`, `2.5`, `100.0`, `1.0e10` and `6.02214076e23` (`float_values` lines 7 to 12), and `1e-255`
(line 27), equal in both compilers.
**Goldens.** `float_values/top.binary.GOLD`, `con_float_fold/top.binary.GOLD`, `float_double_normal/top.v.binary.GOLD`.
**Corrected behaviour.** Parallax's reading. The first nine significant digits are read as an integer; each digit
past the ninth raises the power of ten by one before the point and is dropped after it, and the written exponent is
added. A written exponent past 255 is refused, whatever the digits. An integer of 0 is `+0.0`. Otherwise the integer
is converted as `float()` converts it (entry 49), and multiplied by the float nearest 10 to the power: first by
`1e-37` while the power is below -37; a power past 38 is refused. Each product rounds by entry 49's rule. A refused
literal, or one whose product overflows, is entry 24's error "Floating-point constant must be within +/- 3.4e+38".
So `9.4` is 94 times the float of `0.1`, `$41166667`, and both halfway literals above are `$3F800001`.
**Authority.** Parallax's Propeller Tool v2.9.3 on the source of `float_values`, every float literal of the case, and
the earlier runs of `con_float_fold`'s literals (`1.00000017881393432617187499` is `$3F800001`), and its images of the
four programs of entry 49 and their probe (`0.285` is `$3E91EB86`, `0.315` is `$3EA147AF`). No run of Parallax's
compiler was asked for an exponent past 255; that refusal is decided from its reading, whose exponent has eight bits.
**Runs and expected files.** `float_values` `[quiet]` and the 20 program runs, as entry 49. `float_double_normal`
`[listing quiet]` carries
`corrects=50`: its errout is held to `top.v.errout.EXPECT` (class H, `top.spin(2:7)`, Offending Item `1e-307` and the
CR after it) and its image to `top.v.binary.EXPECT-ABSENT`.
**PNut-Fusion's behaviour, as built.** `internal/p1/pfloat` (`Parse`) reads the literal; `internal/p1/token`
(`floatBits`) gives it the text OpenSpin's lexer takes as the literal, so where a literal ends is unchanged. The unit
tests `TestParseAsParallax`, `TestParseLimits` and `TestTens` (package `pfloat`), `TestNumbers`, `TestLexicalErrors`
and `TestLiteralNineDigits` hold it.
**Difference for users.** OpenSpin reads a float literal as the nearest float; PNut-Fusion reads it as Parallax's
compiler does, which can differ in the last place, and refuses a written exponent past 255.

## 51. `round` adds a half in single precision and truncates toward zero - NEW

**Defect.** `round(x)` is `(int)(x + 0.5f)` (`ExpressionResolver.cpp:376`): for a negative `x` the sum is truncated
toward zero, so a negative half goes up and a negative value past a half by less than one goes to the integer above
its nearest; and the sum is a float, so an odd value at or above 2**23 is rounded before it is truncated.
**Reproduced** (`CON/float_values`, quiet): `round(float(8388609))` = 8388610, `round(float(8388611))` = 8388612,
`round(float(16777215))` = 16777216 and `round(float(-8388609))` = -8388608 (lines 37 to 40). `CON/con_float_fold`:
`round(-2.5)` = -2, `round(-0.6)` = 0, `round(-1.6)` = -1 (lines 19 to 21).
**Controls.** `round(2.5)` = 3 and `round(1.4)` = 1 (`con_float_fold` lines 18 and 22), equal in both compilers.
**Goldens.** `float_values/top.binary.GOLD`, `con_float_fold/top.binary.GOLD`.
**Corrected behaviour.** `round` rounds the exact value, a half away from zero: the magnitude plus a half, truncated,
with the sign of the value. `round(-2.5)` = -3, `round(-0.6)` = -1, `round(-1.6)` = -2, and each of the four above is
its integer. `trunc` is exact as before. A magnitude of 2**31 or more is entry 28's error.
**Authority.** Parallax's Propeller Tool v2.9.3 on the source of `float_values` (the four integers), and the earlier
runs of `con_float_fold`'s expressions (-3, -1 and -2).
**Runs and expected files.** `float_values` `[quiet]`, as entry 49.
**PNut-Fusion's behaviour, as built.** `internal/p1/pfloat` (`Round`, `Trunc`) converts on the bits, exactly. The unit
tests `TestArithmeticAsParallax` and `TestToInt` (package `pfloat`) and `TestIntegerExpressions` hold the Parallax
values.
**Difference for users.** OpenSpin's constant `round` of a negative value can give the integer above the nearest one,
and of a large odd value the even one above; PNut-Fusion rounds the exact value, a half away from zero, as Parallax's
compiler does.

## 52. A float below the smallest normal float rounds to nearest - NEW

**Defect.** A literal below 2**-126 is converted by `strtod` and a cast (`Utilities.cpp:331`), and a result of the
host's arithmetic below it is rounded, to the nearest subnormal float. Parallax's compiler truncates there.
**Reproduced** (`CON/float_values`, quiet): `7.0e-45` is 5 and `1.0e-39` is `$000AE398` (lines 43 and 45), where
truncation gives 4 and `$000AE397`; `CON/con_float_fold`: `1.0e-45` (line 9), 0.71 of the smallest, is 1.
**Controls.** `2.1e-45` = 1 and `1e-50` = 0 (`float_values` lines 44 and 46), equal in both compilers, as is
`1.0e-40` = `$000116C2` in the earlier runs.
**Goldens.** `float_values/top.binary.GOLD`, `con_float_fold/top.binary.GOLD`.
**Corrected behaviour.** A float result below 2**-126, a literal's included, keeps the bits of its magnitude that fall
in the subnormal range and drops the rest, after the half of entry 49 is added at the normal position: `7.0e-45` is 4,
`1.0e-39` is `$000AE397`, `1.0e-45` is 0.
**Authority.** Parallax's Propeller Tool v2.9.3 on the source of `float_values`: 4, 1, `$000AE397` and 0 for lines 43
to 46, and the earlier runs of `con_float_fold`'s literals (`1.0e-45` is 0, `1.0e-40` is `$000116C2`).
**Runs and expected files.** `float_values` `[quiet]`, as entry 49.
**PNut-Fusion's behaviour, as built.** `internal/p1/pfloat` packs every result that way. The unit tests
`TestParseAsParallax` (package `pfloat`), `TestNumbers` and `TestFloatExpressions` hold the Parallax values.
**Difference for users.** OpenSpin rounds a float below the normal range to the nearest; PNut-Fusion truncates it, as
Parallax's compiler does.

## 53. A filename character is judged by its low byte, and DEL is accepted - NEW

**Defect.** A name in `FILE`, `OBJ`, `PRECOMPILE` or `ARCHIVE` is a list of constants, one per character.
`GetFilename` casts each constant to a `char` before it checks it (`Utilities.cpp:492-500`): a constant above 255 is
judged by its low byte, so `$142` is the letter `B`, and the range check (`> 127 || < 32`) lets DEL (127) through.
**Reproduced.** `EXCEPT/dat_file_char_del` (`file "a", $7F`): the name is accepted and the compile fails at the file
search, `Cannot find/open dat file`. `EXCEPT/obj_file_char_wide` (`a : "b", $142`): the name is read as `bB` and the
compile fails with `bB.spin : error : Can not find/open file.`
**Controls.** `EXCEPT/dat_file_badchar` (`/`) and `EXCEPT/obj_bad_filename` (the constant 5) are refused with
"Invalid filename character" in both compilers.
**Goldens.** `dat_file_char_del/top.errout.GOLD`, `obj_file_char_wide/top.errout.GOLD`.
**Corrected behaviour.** A name's character is the whole constant, and it must lie from space (`$20`) to tilde (`$7E`)
and not be one of `\ / : * ? " < > |`. Anything else, DEL, a value above a byte or a negative value, is refused with
"Invalid filename character", blaming that constant.
**Authority.** Parallax's compiler checks the whole constant against space and tilde; DEL is a control character no
file system name needs, and a value that is not a byte is not a character.
**Runs and expected files.** Both cases' runs `[quiet]` carry `corrects=53` and are held to `top.errout.EXPECT`,
written by hand in OpenSpin's error form (class H, `EXCEPT-tests/EXPECT-PROVENANCE.md`).
**PNut-Fusion's behaviour, as built.** `internal/p1/compile` (`fileNameChar`) judges the token's whole value; the unit
test `TestDatFileNameCharacters` holds `$20` and `$7E` accepted, and `$1F`, `$7F`, `$80`, `$142`'s kind (`$141`) and
`$FFFFFFC1` refused.
**Difference for users.** OpenSpin accepts DEL in a file name and reads a constant above 255 as its low byte;
PNut-Fusion refuses both with "Invalid filename character".

## 54. `><` past 32 reads copies of the sign - NEW

**Defect.** The constant fold of `a >< n` (`ExpressionResolver.cpp:741-749`) shifts the signed `value1` right once per
bit it reads, `n & $FF` times. Past bit 31 a value with its top bit set gives copies of the sign, not zeros, and they
fill the low bits of the result.
**Reproduced** (`CON/con_int_fold_e54`, quiet): `-1 >< 33` and `-1 >< 40` fold to `$FFFFFFFF`, `$80000000 >< 40` to
`$000001FF` (lines 9 to 11).
**Controls.** `$12345678 >< 32` = `$1E6A2C48` and `$12345678 >< 8` = `$1E` (lines 7 and 8), equal in both compilers;
past 32, a value with its top bit clear brings in zeros in both (`CON/con_int_fold`, `$12345678 >< 40`).
**Goldens.** `con_int_fold_e54/top.binary.GOLD`. Spin Tools agrees with neither: it reverses one bit more than asked,
controls included (`spinc-classes.txt`, class REV-WIDTH).
**Corrected behaviour.** The bits read past bit 31 are zeros: `-1 >< 33` = `$FFFFFFFE`, `-1 >< 40` = `$FFFFFF00`,
`$80000000 >< 40` = `$00000100`.
**Authority.** Parallax, batch 6 `01-values`: the same five lines give `$1E6A2C48`, `$0000001E`, `$FFFFFFFE`,
`$FFFFFF00` and `$00000100`.
**Runs and expected files.** `con_int_fold_e54` `[quiet]` carries `corrects=54`; its image is held to
`top.binary.EXPECT`, the golden with the longs of lines 9 to 11 written as Parallax's and the checksum restored (class
G, `CON-tests/EXPECT-PROVENANCE.md`).
**PNut-Fusion's behaviour, as built.** `internal/p1/expr` (`reverse`) shifts the operand as a uint32; the unit test
`TestReverse` holds the three values above.
**Difference for users.** OpenSpin fills a bit reverse past 32 bits with copies of a negative value's sign;
PNut-Fusion fills it with zeros, as Parallax's compiler does.

## 55. An object with children is loaded again after them: its messages are told twice and its files opened twice - NEW

**Defect.** OpenSpin loads and preprocesses an object with children a second time after the children are compiled, and
takes it through its first pass again (`CompileSpin.cpp:290-313`, "redo first pass on parent object"). Its compiler
state is one global that the children overwrite, so it starts over (a reading of the source). The second load tells the
object's preprocessor messages again, and opens the object's file and its `#include`s again, which count again toward
the 2048 files a run may open (`openspin.cpp:20`, `MAX_FILES`; the opens are recorded at `openspin.cpp:59-103`).
**Reproduced** on `dist/ref/openspin`, two files: `top.spin` (`' top`, `#define BAR 1`, `#define BAR 2`, `OBJ`,
`k : "kid"`, `PUB main`, `k.go`) and `kid.spin` (`' kid`, `#define FOO 1`, `#define FOO 2`, `PUB go`). OpenSpin
prints the redefinition warning of `BAR` at `top.spin:3`, then that of `FOO` at `kid.spin:3`, then that of `BAR` at
`top.spin:3` again. The same files compiled by PNut-Fusion's `--openspin` give the same three lines and open `top.spin`,
`kid.spin`, `top.spin`.
**Control.** `openspin kid.spin`, an object with no children: its warning once.
**Goldens.** None in the corpus: no committed case has an object with children and a preprocessor message in its own
file. The `--openspin` runs of the corpus keep OpenSpin's goldens, and the unified runs compare images and errors,
which this leaves alone.
**Corrected behaviour.** Each object is loaded once on PNut-Fusion's own command line. Its messages are told once, and
each file counts once toward the limit of 2048. The defines its children made are still undone when it is done, so a
sibling sees the object's own defines and not the children's.
**Authority.** The control: an object whose first load is complete tells its messages once, and a second load of the
same text under the same defines can only repeat what the first told. Parallax's Propeller Tool has no preprocessor, so
no Parallax compiler answers.
**Runs and expected files.** None. Measured over the whole P1 corpus: no run's expected output changes on the unified
command line, so no run carries `corrects=55`. `--openspin` keeps the second load, so its messages, its open count and
its `-f` list (which prints each file once, as OpenSpin's does) are OpenSpin's.
**PNut-Fusion's behaviour, as built.** `internal/p1/program` (`Adopt`) keeps the object's first pass unless
`Config.ReloadParents` is set, which `--openspin` sets; it restores the state the object's own load ended in, which
holds its defines and not its children's. The unit tests `TestParentLoadedOnce` and `TestChildDefinesDoNotLeak`
(`internal/p1/program`) and `TestP1ParentLoadedOnce` (`internal/cli`) hold the two files above on both command lines.
**Difference for users.** With an object that declares children, OpenSpin prints that object's preprocessor messages
twice and counts its files twice toward the open limit; PNut-Fusion prints each once and counts each once, except under
`--openspin`.

---

## Not entered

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
