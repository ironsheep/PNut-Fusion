# The expected files of EXCEPT-tests

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output, or for a run that has no golden, because OpenSpin's output rests
on undefined behaviour (`no-golden=<entry>`), in its place. An empty `*.EXPECT-ABSENT` file says the corrected run does
not produce an artifact its golden holds. The run carries `corrects=<entry>` in `MANIFEST`, and the entry of
`../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.
`make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no expected
file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file.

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
| `res_float_after_int/top.errout.EXPECT` | 23 | G | Parallax, batch 1 |
| `res_floatkw_in_int/top.errout.EXPECT` | 23 | G | Parallax, batch 1 (the same mix check) |
| `con_int_float_mix/top.errout.EXPECT` | 23 | G | Parallax, batch 1 |
| `con_enumx_badexpr/top.errout.EXPECT` | 23 | G | Parallax, batch 1 |
| `res_unary_operand_err/top.errout.EXPECT` | 23 | G | Parallax, batch 1 (the same mix check) |
| `local_array_too_big/top.errout.EXPECT` | 12, 32 | G | the compiler's own limit, 8192 longs; line 1's column counted as line 2's (`first_line_column`) |
| `locals_total_too_big/top.errout.EXPECT` | 12 | G | the compiler's own limit, 8192 longs |
| `first_line_column/top.errout.EXPECT` | 12 | G | the compiler's own limit, 8192 longs |
| `case_257/top.errout.EXPECT` | 17 | H | the entry: a case has at most 64 case lines, and the 65th is refused, at line 67 |
| `nest_case_4/top.errout.EXPECT`, `top.binary.EXPECT-ABSENT` | 17 | H | the entry: the open blocks of a method share 256 slots and a CASE takes 65, so the fourth is refused, at line 11 |
| `{lex_sym_toolong,dat_local_name_256,dat_call_long_symbol}/top.errout.EXPECT`, `dat_local_name_256/top.binary.EXPECT-ABSENT` | 20 | H | the entry: a name has at most 30 characters; the error blames the first 31 |
| `{pubcon_full_pub_name,pubcon_full_pub_params,util_pubcon_name,util_pubcon_type,util_pubcon_value}/top.errout.EXPECT` | 20 | H | as above: each case's names have 256 characters, so the first error is the name on line 2 |
| `{list_overflow,list_overflow_printobj}/top.errout.EXPECT` | 20 | H | as above: the first of its 256-character names is on line 2 |
| `{r3_dat_label_limit,dat_label_limit_dup,r7_dat_label_limit}/top.errout.EXPECT` | 20 | H | the entry: a DAT has 1,024 scopes of local labels, and the 1,024th label that is not local is refused |
| `list_fail_{ascii,freq,hdr,hex,offs,pad1,pad2,pad3}/top.errout.EXPECT` | 20 | H | as above, at line 1029 |
| `list_fail_mode/top.errout.EXPECT` | 20 | H | the entry: its last label, on line 38464, has 47 characters, a name too long that is the first error of the file |
| `res_too_complex/top.errout.EXPECT` | 40 | H | the entry: an expression holds 16 values, so the stray closing parenthesis is the first error |
| `lex_bin_invalid/top.errout.EXPECT` | 30 | G | OpenSpin's own `error_ibn` |
| `dat_adv_{data,fit,instr,nop,org,orgx,res}/top.loud.M=131075.stdout.EXPECT` | 16 | G | the limit in force, `-M` |
| `final_checksum_overflow/top.M=140000.errout.EXPECT` | 16 | G | the limit in force, `-M` |
| `final_pubcon_overflow/top.M=140000.errout.EXPECT` | 16 | G | the limit in force, `-M` |
| `final_header_overflow/top.M=140000.errout.EXPECT` | 16 | G | the limit in force, `-M` |
| `align_overflow/top.M=140001.errout.EXPECT` | 16 | G | the limit in force, `-M` |
| `obj_limit_long/top.M=262144.errout.EXPECT` | 16 | G | the limit in force, `-M` |
| `nest_if_10/top.errout.EXPECT` | 18 | H | Parallax, batch 1, and OpenSpin's own limit error |
| `nest_case_10/top.errout.EXPECT` | 18 | H | Parallax, batch 1, and OpenSpin's own limit error |
| `nest_repeat_10/top.errout.EXPECT` | 18 | H | Parallax, batch 1, and OpenSpin's own limit error |
| `nest_lookup_too_deep/top.errout.EXPECT` | 18 | H | Parallax, batch 1, and OpenSpin's own limit error |
| `string_count_257/top.errout.EXPECT` | 19 | H | Parallax, batch 1, and OpenSpin's own limit error |
| `string_count_258/top.errout.EXPECT` | 19 | H | Parallax, batch 1, and OpenSpin's own limit error |
| `string_too_many/top.errout.EXPECT` | 19 | H | Parallax, batch 1, and OpenSpin's own limit error |
| `eeprom_exceeded/top.loud.e.M=4294967296.stderr.EXPECT` | 33 | G | OpenSpin's own usage text for an `-M` out of range |
| `eeprom_exceeded/top.loud.e.M=4294967296.exit.EXPECT` | 33 | H | OpenSpin's own usage exit |
| `missing_top/raw.-q.-o.nonexistent_dir%2Fx.binary.top.spin.{exit,stdout}.EXPECT` | 34 | H | the entry; OpenSpin's whole-file error form |
| `obj_gt64k_control/top.errout.EXPECT` | 8 | H | the entry: the image kept whole meets OpenSpin's own 128 KiB check |
| `child_psize_over_32k/top.M=65536.binary.EXPECT` | 9 | G | the entry: the child's size read unsigned, as the link reads it |
| `{block_line1_two_spaces,local_array_no_bracket,local_array_undefined,local_missing_comma,p2_local_dup_param,p2_param_dup_param,sub_header_trailing,sub_param_16,sub_param_missing_comma,util_comma_or_right,util_pipe_or_end}/top.errout.EXPECT` | 32 | G | line 1's column counted as line 2's (`first_line_column`, the same text on line 2) |
| `high_byte_in_code/top.errout.EXPECT` | 29 | C | the pinned binary's errout on an unsigned-`char` host: a high byte outside a string is an unrecognized character |
| `include_lineno/top.errout.EXPECT` | 39 (D9) | G | the error's own line in `top.spin`, as `../PREPROC-tests/lineno_ctl` places it |
| `unterminated_cross/top.stderr.EXPECT` | 39 (D11) | H | each conditional reported once, at the end of the reading it began in |
| `dir_errors/top.stderr.EXPECT` | 39 (D14) | G | the directive's own keyword, as lines 2 and 5 name theirs |
| `self_include/top.{errout,exit}.EXPECT` | 39 (D15) | H | the entry: a cycle detected; OpenSpin's whole-file error form |
| `{dat_file_char_del,obj_file_char_wide}/top.errout.EXPECT` | 53 | H | the entry: a name's character is a whole constant from space to tilde |

The Parallax batches are the sources and images Propeller Tool v2.9.3 compiled on Windows
(`dist/WIndows-Runs-batch-001` to `-003` in the maintainers' working tree; not committed).

### The class G message swaps

Each file is the run's golden with the text of its first line's message replaced, and nothing else changed: the
position, the `Line:` line and the `Offending Item:` line, with any CR the golden's item holds, are the golden's.

| Expected file | Golden's text | Expected file's text |
| --- | --- | --- |
| the five of entry 23 | `Integer not allowed in floating-point expression` | `Floating-point not allowed in integer expression` |
| the three of entry 12 | `Limit of 4096 local variables exceeded` | `Limit of 8192 local variables exceeded` |
| `lex_bin_invalid` | `Invalid double-binary number` | `Invalid binary number` |
| the seven `dat_adv_*` | `Object exceeds 128k (before distilling)` | `Object exceeds 131075 bytes (before distilling)` |
| the three `final_*_overflow` | `Object exceeds 128k (before distilling)` | `Object exceeds 140000 bytes (before distilling)` |
| `align_overflow` | `Object exceeds 128k (before distilling)` | `Object exceeds 140001 bytes (before distilling)` |
| `obj_limit_long` | `Object exceeds 128k (before distilling)` | `Object exceeds 262144 bytes (before distilling)` |

The `dat_adv_*` files are stdouts of loud runs: they keep the golden's `Compiling...` and `top.spin` lines before the
error. The runs of entry 16 that compile at the default limit, 131072 bytes, keep OpenSpin's text, "128k", and their
goldens.

### `eeprom_exceeded/top.loud.e.M=4294967296.{stderr,exit}.EXPECT`

The run is `top.spin eeprom eeprom-size=4294967296` (`openspin -e -M 4294967296 top.spin`), which carries
`no-golden=33`: OpenSpin's `sscanf` reads the size past 32 bits. The corrected run ends in the usage text, as an `-M`
above 16777216 does. The stderr is `../CLI-tests/basic/top.loud.M=16777217.stderr.GOLD`, OpenSpin's usage text for
`-M 16777217`, copied whole; the exit holds `1`. The run is loud: a quiet run's usage still prints the banner, which
carries the build's date, on stdout, and a quiet run's stdout is compared whole; a loud run's stdout is compared less
its banner, and is then empty, so no stdout file is expected.

### `missing_top/raw.-q.-o.nonexistent_dir%2Fx.binary.top.spin.{exit,stdout}.EXPECT`

The run is `openspin -q -o nonexistent_dir/x.binary top.spin`, whose output folder does not exist. OpenSpin's write
fails, it says nothing and exits 0. The corrected run says so on stdout, where OpenSpin prints its compile errors, in
the form of its errors about a whole file (`top.spin : error : <text>`), and exits 1:

    top.spin : error : Unable to write output file nonexistent_dir/x.binary

The exit holds `1`.

### The class H errouts of entries 18 and 19

Each is written by hand in OpenSpin's error form (`CompileSpin.cpp:148-185`): `top.spin(<line>:<column>) : error :
<text>`, then `Line:`, the source line, and `Offending Item: <item>`, each ending in LF. The runs carry `no-golden=18`
or `no-golden=19`: OpenSpin refuses one block or one string too late, and the one before writes past its tables.

The corrected error is OpenSpin's own limit error, one element earlier, blaming what OpenSpin's blames. The pinned
binary blames the keyword that opens the refused block, and the `(` after the refused `STRING`: run with `-q` on
`nest_if_10`, it prints `top.spin(11:12) : error : Limit of 8 nested blocks exceeded`, line `           if x`, item
`if`, for the tenth IF; on `string_count_258`, `top.spin(259:14) : error : Too many string constants`, line
`  x := string("a")`, item `(`, for the 258th string. Each expected file blames the ninth block or the 257th string
instead:

| Expected file | First line | Line | Item |
| --- | --- | --- | --- |
| `nest_if_10/top.errout.EXPECT` | `top.spin(10:11) : error : Limit of 8 nested blocks exceeded` | `          if x` | `if` |
| `nest_case_10/top.errout.EXPECT` | `top.spin(10:11) : error : Limit of 8 nested blocks exceeded` | `          if x` | `if` |
| `nest_repeat_10/top.errout.EXPECT` | `top.spin(10:11) : error : Limit of 8 nested blocks exceeded` | `          if x` | `if` |
| `nest_lookup_too_deep/top.errout.EXPECT` | `top.spin(10:19) : error : Limit of 8 nested blocks exceeded` | `                  repeat` | `repeat` |
| `string_count_257/top.errout.EXPECT` | `top.spin(258:14) : error : Too many string constants` | `  x := string("a")` | `(` |
| `string_count_258/top.errout.EXPECT` | `top.spin(258:14) : error : Too many string constants` | `  x := string("a")` | `(` |
| `string_too_many/top.errout.EXPECT` | `top.spin(260:14) : error : Too many string constants` | `  x := string("a")` | `(` |

The failed runs write no image, so no image file is expected.

### `obj_gt64k_control/top.errout.EXPECT`

The run is `top.spin quiet`. The DAT's 131,056 bytes make a program of 131,068 bytes. OpenSpin distils that image over
offsets cut to 16 bits, which cuts it to 65,532 bytes, and its golden is the runtime memory check's error for that size,
8,211 longs over 32 KiB. The corrected run keeps the image whole and does not distil it (entry 8), so OpenSpin's own
check of the object's file, its image with the checksum, the interface and the header long against 128 KiB
(`PropellerCompiler.cpp:1557-1606`), fails first, at the end of the text, line 6, column 1. The file is written by hand
in OpenSpin's error form, as `final_checksum_overflow/top.M=140000.errout.GOLD` shows the same error at the end of a
file, each line ending in LF:

    top.spin(6:1) : error : Object exceeds 128k (before distilling)
    Line:
    End Of File
    Offending Item: N/A

### `child_psize_over_32k/top.M=65536.binary.EXPECT`

The run is `top.spin quiet eeprom-size=65536`, which carries `no-golden=9`: OpenSpin reads the child's program size,
40,000 bytes, as a signed word in its interface reader and reads memory before the child's file. The corrected run
reads the size unsigned, as the link does, and links the child as any other. The case's control,
`child_psize_under_32k_control`, is the same top with a child of 29,990 DAT bytes in place of 39,990, and its golden
`top.M=65536.binary.GOLD` (30,032 bytes) is OpenSpin's correct image of it. The expected image is that golden with:

- 10,000 more zero bytes in the child's DAT, inserted at image offset 40, before the child's code (`$32 $00`);
- the child's program size, the word at offset 32, 30,000 made 40,000;
- the child's first method's offset, the word at offset 36, 29,998 made 39,998;
- the header's `vbase` (offset 8) 30,032 made 40,032, its `dbase` (offset 10) 30,040 made 40,040, and its `dcurr`
  (offset 14) 30,044 made 40,044;
- the checksum, byte 5, set so the image's bytes sum, modulo 256, as the control's do.

The result is 40,032 bytes; its checksum byte is `$5B`.

### The line-1 columns of entry 32

Each run is `top.spin quiet`, an error on line 1 at a column past 1. Each file is the run's golden with the column of
its first line one higher, and nothing else changed: the line and the item are the golden's. The control
`first_line_column` holds the same text as `local_array_too_big` on line 2, and OpenSpin places its error one column
further along the line than on line 1.

| Expected file | Golden | Expected |
| --- | --- | --- |
| `block_line1_two_spaces` | `(1:2)` | `(1:3)` |
| `local_array_no_bracket` | `(1:15)` | `(1:16)` |
| `local_array_too_big` | `(1:13)` | `(1:14)`, with entry 12's text |
| `local_array_undefined`, `local_missing_comma` | `(1:13)` | `(1:14)` |
| `p2_local_dup_param` | `(1:14)` | `(1:15)` |
| `p2_param_dup_param` | `(1:12)` | `(1:13)` |
| `sub_header_trailing`, `util_pipe_or_end` | `(1:9)` | `(1:10)` |
| `sub_param_16` | `(1:75)` | `(1:76)` |
| `sub_param_missing_comma`, `util_comma_or_right` | `(1:11)` | `(1:12)` |

### The preprocessor files of entry 39

- `include_lineno/top.errout.EXPECT` (D9): the golden with `(7:7)` made `(4:7)`. The error is on line 4 of `top.spin`
  itself, after a three-line `#include`; `../PREPROC-tests/lineno_ctl`, the same top with the `#include` line made a
  comment, has it at `(4:7)`.
- `unterminated_cross/top.stderr.EXPECT` (D11): `top.spin` includes `a.spin`, which includes `b.spin`, which includes
  `a.spin` again; each reading opens an `#if` on its line 2 and never closes it. A conditional belongs to the reading of
  the file it began in, and is reported once, when that reading ends: the inner `a.spin` first (`a.spin:5`), then
  `b.spin` (`b.spin:4`), then the outer `a.spin` (`a.spin:5`). The golden says `a.spin:5` twice before `b.spin:4`,
  because OpenSpin matches the frames by the file's name. The image keeps its golden.
- `dir_errors/top.stderr.EXPECT` (D14): the golden with lines 3 and 4 made `#elseifdef without matching #if` and
  `#elseifndef without matching #if`.
- `self_include/top.errout.EXPECT` and `top.exit.EXPECT` (D15): `top.spin` includes itself. The cycle is found at the
  `#include`, before the file is opened again, and reported in OpenSpin's form of an error about a whole file, then
  exit 1:

      top.spin : error : File [top.spin] includes itself; remove this #include, or guard the file with #ifndef

### The filename characters of entry 53

Each is written by hand in OpenSpin's error form, as `dat_file_badchar/top.errout.GOLD` and
`obj_bad_filename/top.errout.GOLD` show the same error for a `/` and for a constant: the existing "Invalid filename
character", blaming the character's constant, at its line and column, each line ending in LF. OpenSpin takes the
constant's low byte, accepts the name and fails later, when no file of that name is found.

| Expected file | First line | Line | Item |
| --- | --- | --- | --- |
| `dat_file_char_del/top.errout.EXPECT` | `top.spin(5:22) : error : Invalid filename character` | `        file    "a", $7F` | `$7F` |
| `obj_file_char_wide/top.errout.EXPECT` | `top.spin(2:12) : error : Invalid filename character` | `  a : "b", $142` | `$142` |

### The class C file of entry 29

The pinned binary's own output, captured by `p1gold` as for any golden with the sanitizer scan given the pinned build
itself. On this host plain `char` is unsigned, which is entry 29's decided behaviour.

### The limit errors of entries 17, 20 and 40

Each is written by hand in OpenSpin's error form (`CompileSpin.cpp:148-185`), each line ending in LF, and each run is
`top.spin quiet`.

A name over 30 characters is found by the lexer, so it is the first error of the file wherever it stands, and it
blames the name as far as its 31st character: `lex_sym_toolong` (line 2, column 3, `AAAA...`), `dat_local_name_256`
(`:` then the name, line 5, column 2), `dat_call_long_symbol` (`call #` then the name, line 5, column 18), the five
`pubcon_full_*` and `util_pubcon_*` cases and the two `list_overflow*` cases (their first name, line 2, columns 3 and 8).
A binary golden of a failed run has an `.EXPECT-ABSENT` file where it holds one. `list_fail_mode` ends with a label of
47 characters, line 38464, `z` and 46 `q`, which is found before the 1,024th label of line 1029.

The 1,024th label that is not local is refused with `Limit of 1024 DAT symbols exceeded`, blaming the label: line 1028
`l00sf` (`r3_dat_label_limit`), line 1029 `l00sf` (the eight `list_fail_*` cases whose labels follow a `long` line), and
line 1024 `DAT L1024` at column 5 (`r7_dat_label_limit`, `dat_label_limit_dup`, whose labels are `DAT L1` to `DAT L<n>`
from line 1).

`case_257` has a value on each line from line 3, so the 65th, `65`, on line 67 at column 5, is refused with `Limit of 64
cases exceeded`, and `res_too_complex`'s ten closing parentheses close nine open, so the tenth, at column 46, ends
the constant's expression with `Expected "," or end of line`, blaming `)`. `nest_case_4` opens four CASEs inside each
other. Three take 195 of the 256 slots and the fourth would make it 260, so the `case` on line 11, at column 15, is
refused with `Blocknest stack overflow`.
