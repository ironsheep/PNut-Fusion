# The --doc expected files

Each `*.txt.expected` file under this folder is the document `pnut-fusion --doc` wrote for its source, copied unchanged. No file is edited by hand. Every fact a document states from the compile, each enumerated value, structure size, constant value, language version and, where a case is about them, its public methods, was checked against the reference compiler: pnut-ts 1.55.13 for a Spin2 source, OpenSpin 1.00.81 for a Spin source. The tests in `internal/docgen` and `internal/cli` compare `pnut-fusion --doc` with these files, and `TestFactsAreTheReferences` in `internal/docgen` checks that PNut-Fusion's compiler gives the same facts as the tables below.

## The cases

| Expected file | Source | What it holds |
| --- | --- | --- |
| `ext/docgen_con_test` | `ext/docgen_con_test.spin2` | Documented CON blocks, an enumeration, structures and `#ifdef` features. It declares a child object, `some_utils`, that is not in the folder, so it is compiled beside a one-method stand-in. |
| `ext/micro_sd_fat32_fs` | `ext/micro_sd_fat32_fs.spin2` | A large driver: structures, many public methods, and a licence block at the end of the file. |
| `p1/FullDuplexSerial`, `p1/Simple_Numbers`, `p1/Basic_I2C_Driver`, `p1/fsrw` | `testdata/p1/PROGRAMS/lib/` (`testdata/p1/SOURCES.md`) | P1 library objects. Two are UTF-16LE with a byte order mark and one ends its lines with CR. `fsrw.spin` is compiled beside `safe_spi.spin`. |
| `p1/docgen_modes` | `p1/docgen_modes.spin` | A P1 enumeration in a documented CON block, with a name with its own count and a name after a `NAME = value` line. |
| `p1/docgen_line_one_directive` | `p1/docgen_line_one_directive.spin` | A `#define` on the first line, which PNut-Fusion does as on any other line (`testdata/p1/OPENSPIN-DEFECTS.md`, entry 29: OpenSpin 1.00.81 reads a first line as source and refuses the file). The `#ifdef` of the name keeps its branch and the `#ifndef` drops its own. The document reads the file as the compile does. |
| `p1/docgen_values`, `p2/docgen_values` | `p1/docgen_values.spin`, `p2/docgen_values.spin2` | `NAME = value` constants whose comments the compiler cuts by its own rules: a quote inside a string (`QUOTE_CHAR = "'"`, then a `'` comment) and a `{ }` comment inside the value (`WIDTH = 4 { pixels }`). The Spin2 source marks its CON block with `{Spin2_Doc_CON}` alone on a line in column 1, a line of comment the preprocessor drops and the compile records as read. |
| `p1/docgen_comments`, `p2/docgen_comments` | `p1/docgen_comments.spin`, `p2/docgen_comments.spin2` | Methods inside block comments: a `{ }` comment that nests another, a `{{ }}` comment that holds a brace, and an indented `{ }` comment; and a brace in a string and in a `'` comment. The public methods the document lists, `shown_one` and `shown_two`, are the ones in the symbol table of pnut-ts and of OpenSpin. The `{{ }}` comment above the first `PUB` is part of the top comments. |
| `p1/docgen_after_close`, `p2/docgen_after_close` | `p1/docgen_after_close.spin`, `p2/docgen_after_close.spin2` | Constants after a block comment closes, on a line that begins inside it: after a `{ }` comment, after a `{{ }}` comment and after a `{ }` comment that nests another. Each is in the symbol table of pnut-ts and of OpenSpin, and the document lists each. The `{{ }}` comment's own text, up to its close, is part of the top comments. |
| `p2/docgen_motor` | `p2/docgen_motor.spin2` | Documented CON blocks, structures, an enumeration, and a method under `#ifdef MOTOR_DEBUG`. |
| `defined/docgen_motor` | `p2/docgen_motor.spin2`, compiled with `-D MOTOR_DEBUG` | The same source with the method under `#ifdef MOTOR_DEBUG` brought in. |
| `p2/docgen_sensors` | `p2/docgen_sensors.spin2` | `#ifdef` features, some defined and some not, and a structure. |
| `p2/docgen_packets` | `p2/docgen_packets.spin2` | Nested structures, one of whose types is declared in a CON block without `{Spin2_Doc_CON}`, and constants in hex, binary and quaternary, with a string and a brace comment in their values. |
| `p2/docgen_display` | `p2/docgen_display.spin2` | Long doc comments that wrap, structures, and features with long names. |
| `p2/docgen_palette` | `p2/docgen_palette.spin2` | Enumerations: names on the `#` line, names on the lines after a bare `#0`, a comment between them, a `$` hex start with a step, a negative start, a name with its own count, and a name after a `NAME = value` line. |
| `p2/docgen_starts` | `p2/docgen_starts.spin2` | Enumeration starts: bare names before any start, a start at a constant's name, at an expression, at a `%` and a `%%` number, a restart in the middle of a line (`#0, F_A, F_B, #20, F_C`), and a `NAME = value` item among the names. Its first line holds a malformed version tag and then `{Spin2_v45}`. |
| `defined/docgen_target` | `defined/docgen_target.spin2` | A method under `#ifdef __P2__` and one under `#ifndef __P2__`: the compile defines `__P2__` itself. |
| `edge/edge_no_doc`, `edge/edge_con_unmarked`, `edge/edge_wrap_101` | `edge/` | A file with no doc comments, a CON block without `{Spin2_Doc_CON}`, and a doc comment line one column wider than the wrap width. |
| `diff/diff_pri_stop` | `diff/diff_pri_stop.spin2` | Doc comments after the `PRI` that follows the last `PUB`, which the last method's details do not take in. |
| `diff/diff_crlf` | `diff/diff_crlf.spin2` | A source with CRLF line endings, whose document ends its lines with LF. |

Every Spin2 source compiles with pnut-ts 1.55.13, and every Spin source written for these tests with OpenSpin 1.00.81 but `p1/docgen_line_one_directive.spin`, whose first-line directive OpenSpin refuses.

## The facts checked against the compilers

Every Spin2 source was compiled with `pnut-ts -l`, and each Spin source written for these tests with `openspin -v`. `defined/docgen_motor` was compiled from `p2/docgen_motor.spin2` with `-D MOTOR_DEBUG`. Each document agrees with the compiler on every fact below.

### Enumerated values

From the symbol table of the listing, or of OpenSpin's symbol dump:

| Expected file | Names and values, as both the document and the compiler give them |
| --- | --- |
| `ext/docgen_con_test` | `MODE_NONE` 0, `MODE_RAW` 1, `MODE_FULL` 2 |
| `p2/docgen_motor`, `defined/docgen_motor` | `STOPPED` 0, `RUNNING` 1, `HOMING` 2, `FAULTED` 3 |
| `p2/docgen_sensors` | `KIND_TEMP` 1, `KIND_HUMIDITY` 3, `KIND_PRESSURE` 5 |
| `p2/docgen_palette` | `RED` 0, `GREEN` 1, `BLUE` 2, `CYAN` 3, `MAGENTA` 4, `YELLOW` 5, `REG_CTRL` 16, `REG_STATUS` 20, `REG_DATA` 24, `LEVEL_LOW2` -2, `LEVEL_LOW1` -1, `LEVEL_ZERO` 0, `SLOT_A[2]` 0, `SLOT_B` 2, `SLOT_C` 3, `REG_SPARE` 4 |
| `p2/docgen_starts` | `BARE_A` 0, `BARE_B` 1, `BARE_C` 2, `NAMED_A` 7, `NAMED_B` 8, `NAMED_C` 9, `EXPR_A` 5, `EXPR_B` 6, `EXPR_C` 7, `BIN_A` 5, `BIN_B` 6, `QUAT_A` 6, `QUAT_B` 7, `F_A` 0, `F_B` 1, `F_C` 20, `DEC_A` 0, `AFTER_A` 4, `AFTER_B` 5, `PAST_LIMIT` 6, `SPARE[2]` 7, `LAST` 9 |
| `p1/docgen_modes` | `MODE_IDLE` 0, `MODE_RX[2]` 1, `MODE_TX` 3, `MODE_SPARE` 4, `PORT_A` 16, `PORT_B` 17 |

### Constant values

A `NAME = value` constant is stated with the expression the compiler reads. Each of these was checked to be the expression that gives the compiler's value:

| Expected file | Constants: the expression the document states, and the compiler's value |
| --- | --- |
| `p2/docgen_values` | `QUOTE_CHAR` `"'"` 39, `WIDTH` `4` 4, `HEIGHT` `2 + 1` 3, `AREA` `WIDTH * HEIGHT` 12 |
| `p1/docgen_values` | `QUOTE_CHAR` `"'"` 39, `WIDTH` `4` 4, `HEIGHT` `2 + 1` 3 |
| `p2/docgen_packets` | `SYNC_CHAR` `$7E` 126, `ESCAPE_CHAR` `$7D` 125, `QUOTE_TEXT` `"'"` 39, `BRACE_VALUE` `3` 3, `EMPTY_NOTE` `7` 7, `FLAG_SET` `%1010_0000` 160, `FLAG_QUAD` `%%3210` 228 |
| `p1/docgen_line_one_directive` | `SHOWN` `LIMIT` 10, `KEPT` `1` 1. OpenSpin refuses the first-line `#define`, so these were checked on the same text with a comment line first, where it does the directive |
| `p1/docgen_comments`, `p2/docgen_comments` | `BRACE_CHAR` `"{"` 123, `AFTER_BRACE` `5` 5 |
| `p1/docgen_after_close`, `p2/docgen_after_close` | `AFTER_CLOSE` `9` 9, `AFTER_DOC` `10` 10, `AFTER_NESTED` `11` 11 |

### Structure sizes

pnut-ts does not list a structure's size, and `SIZEOF` is not allowed in a CON block. So each source was compiled with a DAT block added at its end: a label before `BYTE 0[SIZEOF(name)]` for each structure, and one after the last. A structure's size is the address of the next label less its own. Those copies are not committed.

| Expected file | Structures and sizes in bytes |
| --- | --- |
| `ext/docgen_con_test` | `point_t` 8, `color_t` 4, `pixel_t` 12 |
| `ext/micro_sd_fat32_fs` | `cid_t` 16, `scr_t` 8 |
| `p2/docgen_motor`, `defined/docgen_motor` | `motor_cfg` 12, `motor_state` 20 |
| `p2/docgen_sensors` | `reading` 12 |
| `p2/docgen_packets` | `wire_hdr` 8, `header` 4, `body` 34, `packet` 46, `trailer` 4, `ring` 192 |
| `p2/docgen_display` | `point` 4, `rect` 8 |

A document lists only the structures of its documented CON blocks; `wire_hdr` is not listed.

### Language version

From the `Spin2_vNN` line of the listing. The document states the version when it is above v41, the language without a version tag.

| Expected file | Version |
| --- | --- |
| `ext/docgen_con_test`, `p2/docgen_motor`, `defined/docgen_motor`, `diff/diff_crlf` | 46 |
| `ext/micro_sd_fat32_fs`, `p2/docgen_packets` | 47 |
| `p2/docgen_sensors` | 50 |
| `p2/docgen_display` | 51 |
| `p2/docgen_starts`, `edge/edge_con_unmarked` | 45 |
| `p2/docgen_palette`, `p2/docgen_values`, `p2/docgen_comments`, `p2/docgen_after_close`, `defined/docgen_target`, `edge/edge_no_doc`, `edge/edge_wrap_101`, `diff/diff_pri_stop` | 41: none stated |

A Spin source has no version tag, and no P1 document states a version.

## Licences of the sources

- `ext/docgen_con_test.spin2` and `ext/micro_sd_fat32_fs.spin2` come from the Spin2 VS Code extension project. `ext/docgen_con_test.spin2` is under that project's MIT licence, given in full in [THIRD-PARTY-NOTICES.md](../../THIRD-PARTY-NOTICES.md). `ext/micro_sd_fat32_fs.spin2` is MIT, "Copyright (c) 2023 Chris Gadd" and "Copyright (c) 2026 Iron Sheep Productions, LLC"; its licence is the text at the end of the file.
- The P1 library sources are under the licences that `testdata/p1/SOURCES.md` records.
- The sources in `p1/`, `p2/`, `defined/`, `edge/` and `diff/` were written for PNut-Fusion and are under its licence.
