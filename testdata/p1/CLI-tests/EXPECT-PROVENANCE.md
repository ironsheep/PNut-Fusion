# The expected files of CLI-tests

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
| `datonly_bad_obj/top.c.errout.EXPECT` | 10 | H | the entry: the file OpenSpin means to name, blamed where it is named |
| `datonly_bad_obj_first/top.c.errout.EXPECT` | 10 | H | as above |
| `basic/raw.top.spin.-o.-D.{exit,stdout}.EXPECT` | 36 | H | the entry: one reading of the command line, OpenSpin's first |
| `basic/raw.top.spin.-o.-D.stderr.EXPECT-ABSENT` | 36 | H | as above |
| `enc_utf8_trunc/top.p.errout.EXPECT` | 35 | H | the entry; OpenSpin's own error for a character the font lacks |
| `own_size_over_64k_truncated/top.errout.EXPECT` | 8 | H | the entry: OpenSpin's runtime check, with the limit 64 KiB at most |
| `own_size_over_64k_truncated/top.binary.EXPECT-ABSENT` | 8 | H | as above |
| `big_eeprom_no_distill/top.M=262144.errout.EXPECT` | 8 | H | as above |
| `big_eeprom_no_distill/top.M=262144.binary.EXPECT-ABSENT` | 8 | H | as above |
| `doc_program_size_negative/top.loud.d.v.M=65536.stdout.EXPECT` | 14 | G | the entry: the program's size read unsigned |
| `{basic,doc_comments,doc_mode_nodoc,doc_mode_full}/top.loud.d.v.stdout.EXPECT` | 15 | R | the entry: each result's name, as spelled |
| `doc_full_{1993,2004,2091}/top.d.errout.EXPECT` | 15 | R | the entry, and OpenSpin's order of writes into the documentation |
| `basic/top.loud.{t,s,f}.exit.EXPECT` | 2 | H | the entry: a report mode exits 0 when the program compiles |
| `basic/top.loud.f.stdout.EXPECT` | 2 | H | the entry: OpenSpin's unreachable list loop (`openspin.cpp:446-464`) |
| `defines/raw.-DFOO.-D.BAR.-s.top.spin.exit.EXPECT`, `defines/raw.-DFOO=5.-s.top.spin.exit.EXPECT` | 2 | H | as above |
| `top_in_subdir/sub/top.loud.t.exit.EXPECT` | 2 | H | as above |
| `enc_utf8_bom/top.p.binary.EXPECT`, `enc_utf8_long/top.p.binary.EXPECT` | 29 | C | the pinned binary on an unsigned-`char` host |
| `enc_utf8_trunc/control.p.binary.EXPECT` | 29 | C | as above |
| `enc_utf16_be/top.p.errout.EXPECT` | 29 | C | as above: OpenSpin's own refusal of a big-endian UTF-16 file |

The class C files of entry 29 are the pinned binary's own output, captured by `p1gold` from a scratch corpus. On this
host plain `char` is unsigned, which is the entry's decided behaviour. `enc_utf16_be`'s file is
`Unrecognized text encoding format!`, then `top.spin : error : Can not find/open file.`, each line ending in LF.

### The report modes' exits: `basic`, `defines`, `top_in_subdir`

Each file holds `0`. `-t`, `-s` and `-f` run the plain compile, the runtime memory check included, and skip only the
composing of the image, so a report run's program compiles exactly when the plain compile writes an image. Each of
these runs' goldens shows that it does, never from PNut-Fusion's output: `basic/top.loud.binary.GOLD` is the plain
compile's 76-byte image, and the stdout goldens of the `-t` and `-s` runs hold the tree or the symbols with no error;
`defines/raw.-DFOO.-D.BAR.-s.top.spin.stdout.GOLD` and `raw.-DFOO=5.-s.top.spin.stdout.GOLD` hold the symbols with no
error, and `top_in_subdir/sub/top.loud.t.stdout.GOLD` the tree with no error. The case's two other raw runs,
`-a -DFOO -s` and `-DFOO -p -s`, print an error in their stdout golden, so their compile fails and they keep exit 1, as
the `PROGRAMS` tops that fail do (`../PROGRAMS/EXPECT-PROVENANCE.md`).

### `basic/top.loud.f.stdout.EXPECT`

The run is `top.spin files` (`openspin -f top.spin`), whose golden stdout is empty: OpenSpin returns before its list
loop. The loop prints each file the compile opened, once, in the order it first opened them; `top.spin` names one
child, `child.spin`, in the case folder. The list prints a path under the working folder relative to it (entry 2), so
the file is two lines, each ending in LF:

    top.spin
    child.spin

### `own_size_over_64k_truncated` and `big_eeprom_no_distill`

Each run's program is 64 KiB or more. OpenSpin keeps its sizes and offsets in 16-bit words and writes an image cut to
their low 16 bits; the corrected run keeps the image whole, does not distil it, and holds it to the runtime memory
limit, OpenSpin's own check (`CompileSpin.cpp:369-372`) with the limit the EEPROM's size and never more than 64 KiB.
The check needs `0x10 + psize + vsize + 4 × stack` bytes, with the default stack of 16 longs, and its error is
`top.spin : error : Object exceeds runtime memory limit by N longs.`, `N = (need − limit) >> 2`, on stdout, the line
ending in LF. The program sizes are those of the sources: `own_size_over_64k_truncated`'s golden binary holds 70,000
modulo 65,536 of them plus its 16-byte header, 4,480 bytes; `big_eeprom_no_distill`'s program, past the 128 KiB that
OpenSpin distils, is written whole, 140,028 bytes, its header's 16-bit words holding its sizes cut to 16 bits:

| Run | Program (psize) | vsize | need | limit | N |
| --- | --- | --- | --- | --- | --- |
| `own_size_over_64k_truncated`, `top.spin quiet` | 70,000 | 0 | 70,080 | 32,768 | 9,328 |
| `big_eeprom_no_distill`, `top.spin quiet eeprom-size=262144` | 140,012 | 0 | 140,092 | 65,536 | 18,639 |

A quiet compile that fails writes no binary, so each binary golden has an `.EXPECT-ABSENT` file.

### `doc_program_size_negative/top.loud.d.v.M=65536.stdout.EXPECT`

The golden copied whole, with its one line `Program:  -6383 Longs` made `Program:  10001 Longs`: the program's 40,004
bytes are 10,001 longs, where OpenSpin reads the 16-bit size word as signed (`-25,532 >> 2`). The file has the same
length as the golden and differs from it in those five bytes alone.

### The documentation runs: `{basic,doc_comments,doc_mode_nodoc,doc_mode_full}/top.loud.d.v.stdout.EXPECT`

Each is the golden with entry 15's rule applied to the documentation part of its stdout. The rule: for each `PUB` line
of the documentation that ends in ` : ` (`PUB  name(params) : `), the result's name is the method's declaration in the
top's source, after its colon, the blanks and tabs after the colon skipped, then every following letter, digit and
`_`; the name is written after the ` : `, and the line of underscores just above that line, in the second section of
the documentation, grows by the name's length. A method with no result is left as it is. These four files, and those
of PROGRAMS, were made by one scratch generator that reads only the goldens and the sources, never PNut-Fusion's
output; its method is described in full in `../PROGRAMS/EXPECT-PROVENANCE.md`, so any file can be made again by hand.

### `doc_full_{1993,2004,2091}/top.d.errout.EXPECT`

Each case's text is 2,000 lines of doc comments, 2,000,000 bytes less the generator's argument `D` (`doc-fill D` in
`MANIFEST`), then `PUB first(a, b) : r`, so the documentation fills its 2,000,000-byte buffer `D` bytes before the end
of what follows the comments, and the error is the write that does not fit. In OpenSpin's order of writes
(`PropellerCompiler.cpp:1864-2108`), the bytes after the comments are: CR (1), `Object "top` (11), `" Interface:` and
two CRs (14), `PUB  ` (5), `first` (5), `(a, b)` (6), ` : ` (3), CR (1), the sizes (37), then, the doc comments having
set the second section going: CR (1), the underline (19), CR (1), `PUB  ` (5), `first(a, b) : ` (14), CR (1), CR (1).
That order puts each of the fourteen cases' golden at the write its folder's name gives, the line of
`PropellerCompiler.cpp` that fails, with `D` bytes of room. Entry 15 adds the name `r` (1 byte) after each ` : ` and an
underscore to the underline, and so moves every write after the first ` : ` on: three cases then fail at a different
write, whose error is one another case's golden already holds, so each expected file is that golden, copied whole:

| Case | D | OpenSpin fails at | Corrected run fails at | Expected file is |
| --- | --- | --- | --- | --- |
| `doc_full_2091` | 46 | the sizes (line 2091), at the end of the file | the first interface's CR, blaming `first` | `doc_full_1965/top.d.errout.GOLD` |
| `doc_full_1993` | 83 | the second section's first CR, blaming `PUB` | the sizes, at the end of the file | `doc_full_2091/top.d.errout.GOLD` |
| `doc_full_2004` | 84 | the underline, blaming `first` | the second section's first CR, blaming `PUB` | `doc_full_1993/top.d.errout.GOLD` |

The other eleven cases keep their goldens: with `D` of 45 or less the corrected run fails where OpenSpin does, or, for
`doc_full_1965`, at the name itself, which blames `first` as its golden does; `doc_full_2009` and `doc_full_2028` fail
at another write that blames the same element, `first`, with the same text.

### `datonly_bad_obj/top.c.errout.EXPECT` and `datonly_bad_obj_first/top.c.errout.EXPECT`

Each run is `top.spin quiet dat-only` (`openspin -q -c top.spin`), whose child `bad` cannot be compiled to DAT blocks
alone. OpenSpin prints the error at line 1, column 1, with no line and no item, and names the file by the bytes at the
wrong offset of its table of names: `ood.OBJ`, the tail of `good`, in `datonly_bad_obj`. The corrected error names
`bad.OBJ`, and blames the quoted name of the OBJ line that declares it, from its opening quote to its closing one, in
OpenSpin's error form (`CompileSpin.cpp:148-185`), each line ending in LF:

| Expected file | First line | Line | Item |
| --- | --- | --- | --- |
| `datonly_bad_obj/top.c.errout.EXPECT` | `top.spin(3:7) : error : Invalid object file bad.OBJ` | `  b : "bad"` | `"bad"` |
| `datonly_bad_obj_first/top.c.errout.EXPECT` | `top.spin(2:7) : error : Invalid object file bad.OBJ` | `  b : "bad"` | `"bad"` |

### `basic/raw.top.spin.-o.-D.{exit,stdout}.EXPECT`

The run is `openspin top.spin -o -D`. OpenSpin's first pass over the arguments takes `-D` as the output's name; its
second, which reads the defines once the banner is out, reads the same `-D` again as a define with no value, and ends
in the usage text, exit 1, with the compile's first two lines already printed. The corrected run reads the command line
once: the output is the file `-D`, the compile succeeds, and it prints what a plain loud compile of the case prints.
The stdout is `basic/top.loud.stdout.GOLD`, the stdout of `openspin top.spin`, less its banner, copied whole:

    Compiling...
    top.spin
    |-child.spin
    Done.
    Program size is 76 bytes

The exit holds `0`. A successful compile writes nothing to stderr, so the stderr golden, OpenSpin's usage text, has an
`.EXPECT-ABSENT` file.

### `enc_utf8_trunc/top.p.errout.EXPECT`

The run is `top.spin no-preprocessor quiet` (`openspin -p -q top.spin`), which carries `no-golden=35`. The file is a
byte order mark, `PUB go`, `  return`, each line ending in LF, and the lone byte `$FC`, the lead byte of a UTF-8
sequence of six, at its end. OpenSpin reads the five missing bytes past the end of its buffer. The corrected run reads
them as 0, so the character is cut to 0, which the Parallax font does not have: it is the font's byte for any such
character, `$FF`, and OpenSpin's own error for it, at the lead byte's place, line 3, column 1. The file is written by
hand in OpenSpin's error form; the line and the item are the one byte `$FF`:

    top.spin(3:1) : error : Unrecognized character
    Line:
    <$FF>
    Offending Item: <$FF>

where `<$FF>` is the byte `$FF`, and each line ends in LF.
