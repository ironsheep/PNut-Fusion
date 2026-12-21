# OpenSpin regression package

Everything PNut-Fusion uses to test OpenSpin, packed so that a fixed OpenSpin can be checked against it. It is made by `make openspin-handoff` from the PNut-Fusion repository, and holds:

| Path | What |
| --- | --- |
| `README.md` | this file |
| `OpenSpinIssues.md` | every issue found in OpenSpin 1.00.81 (commit `d1991aa`), one line each, as PNut-Fusion publishes it |
| `testdata/p1/` | the P1 corpus: nine areas of focused cases and one of whole programs, 718 cases and 1,278 runs. Each area's `MANIFEST` says how each case is compiled; beside each case are its goldens (`*.GOLD`, what OpenSpin 1.00.81 writes) and, for a run that shows an issue, its expected files (`*.EXPECT`, `*.EXPECT-ABSENT`) |
| `testdata/p1/OPENSPIN-DEFECTS.md` | the defect ledger: for each issue, its cause in OpenSpin's source, the cases that show it, its controls, and what a corrected compiler does |
| `testdata/p1/*-tests/EXPECT-PROVENANCE.md` | how each expected file was made |
| `bin/<system>-<cpu>/p1gold` | the checker, for Linux, macOS and Windows on x64 and arm64 (`p1gold.exe` on Windows) |
| `VERSION` | the PNut-Fusion commit the package was made from |

## Checking a compiler

Build the OpenSpin you want to check, and, if you can, a second build of the same source with the address and undefined-behaviour sanitizers. OpenSpin's own `Makefile` makes it:

```text
make BUILD=build/san MSTATIC="-fsanitize=address,undefined,float-cast-overflow -fno-omit-frame-pointer"
```

Then run the checker from this folder:

```text
bin/linux-x64/p1gold -check -work /tmp/openspin-check \
    -openspin path/to/openspin -sanitizer path/to/openspin-san -jobs 4
```

- `-work` is an empty folder where each run is staged. It must be on a file system that tells `File.spin` from `file.spin`: some cases hold names that differ only in case. On macOS the usual volume does not; make a case-sensitive one, for example with `hdiutil create -size 1g -fs 'Case-sensitive APFS' -volname cs cs.dmg` and `hdiutil attach cs.dmg`, and stage under `/Volumes/cs`. On Windows, `fsutil file setCaseSensitiveInfo <folder> enable` makes an empty folder case-sensitive. The checker refuses a folder that does not tell them apart.
- `-sanitizer` may be left out. The legs that rest on undefined behaviour can then show an issue still there, by missing their expected files, but never show it corrected.
- `-area CON-tests,EXCEPT-tests` and `-case name` narrow the run, and `-every 10` takes every tenth whole program.
- A sanitizer run of a large program can take gigabytes, so keep `-jobs` low where memory is short. The whole corpus took 41 seconds at four jobs on a 24-core arm64 Linux machine.

The checker reads the corpus from `testdata/p1`, under the folder it is run from, and writes nothing into it. It runs every run of every case with your OpenSpin, makes the run's goldens by the rules the goldens were captured with, and compares them with the stored ones. The banner's build time, version and copyright year are left out of the comparison, so a new version number is not a change.

## Reading the report

Lines from the report on OpenSpin 1.00.81 itself:

```text
candidate: OpenSpin 1.00.81
NOT AS EXPECTED entry 25 CON-tests/div_zero [top.spin listing quiet]: top.v.errout.EXPECT is not made
SANITIZER entry 25 CON-tests/div_zero [top.spin listing quiet]: ExpressionResolver.cpp:847 division by zero; ...
entry 25: STILL SHOWN (2 runs: 2 show it, 0 corrected, 0 changed otherwise)
entry 26: STILL SHOWN (2 runs: 2 show it, 0 corrected, 0 changed otherwise)
entry 29: CHANGED, judge by its acceptance (10 runs: 2 show it, 8 corrected, 0 changed otherwise)
900 runs with no ledger marker: 900 give their goldens, 0 changed
```

Every run of the corpus belongs to one of two kinds.

- **A run with no ledger marker** must give its goldens, byte for byte. One that does not is printed as `REGRESSION`, and the checker exits 1. **This is the bar for a fix: fixing an issue changes the runs marked with its entry, and nothing else.**
- **A run marked with entries** (`corrects=<n>` or `no-golden=<n>` in its `MANIFEST`) shows those issues. Where it has goldens, they hold OpenSpin's wrong output; its expected files hold what PNut-Fusion writes in its place. A run marked `no-golden=` rests on undefined or host-dependent behaviour, so it has no goldens: it is judged on its expected files and on the sanitizer build.

A run is printed when it is worth reading:

| Line | Meaning |
| --- | --- |
| `REGRESSION` | a run with no marker no longer gives its goldens |
| `CHANGED` | a marked run with goldens gives neither them nor its expected files |
| `NOT AS EXPECTED` | a `no-golden=` leg misses its expected files, or crashes: the issue is still shown |
| `SANITIZER` | a `no-golden=` leg's sanitizer report holds a finding that differs from one host to another: the issue is still shown |

Each entry gets one line:

| Verdict | Meaning |
| --- | --- |
| `STILL SHOWN` | every run of the entry shows the issue as before |
| `CORRECTED` | every run gives its expected files, and every `no-golden=` leg also runs clean on the sanitizer build |
| `CHANGED, judge by its acceptance` | some runs changed, and not all into the expected files. Read the `CHANGED` lines and judge them by the entry's acceptance, below: often this is a correct fix with its own wording |
| `NOT JUDGED` | the entry's legs need the sanitizer build to be judged: give `-sanitizer` |

Without `-sanitizer`, a `no-golden=` leg that gives its expected files counts as not judged, for undefined behaviour can give the right output on one host by chance.

Entry 29 reads `CHANGED` on OpenSpin 1.00.81 itself on arm64 Linux. Plain `char` is unsigned there, so two of its legs show the issue (the byte-order mark is never matched) and eight already give the corrected output. Where `char` is signed, the share should reverse; until the entry is fixed, it reads `CHANGED` on some hosts.

## What a fix must achieve

The expected files are PNut-Fusion's answer. Where Parallax's own compiler, Propeller Tool, gives an answer, PNut-Fusion gives that one, and so should a fixed OpenSpin. But the expected files also hold PNut-Fusion's wording and choices where Parallax gives none, and a fix need not copy those. So each entry has an acceptance:

| Acceptance | A fixed OpenSpin must |
| --- | --- |
| byte-exact | write the image the expected file holds: Parallax's compiler writes it |
| refuse-at-line | refuse the program at the line the expected file names; the message is OpenSpin's own |
| accept | compile the program, which it refused, to the image given |
| sanitizer-clean | run clean on the sanitizer build; what it writes is otherwise its own |
| output-text | print the report or message right, and exit as the expected file says; the wording is its own |
| none | nothing: the behaviour is Parallax's compiler's own, or has no visible effect |

| # | Issue | Acceptance |
| --- | --- | --- |
| 1 | `-u` rejects a program that depends on `OBJ` order | accept: the `-u` image equals the plain compile's |
| 2 | `-t`, `-s`, `-f` exit 1; `-f` lists nothing | output-text: exit 0, `-f` lists each file once (the path form is PNut-Fusion's) |
| 3 | `-u` rejects `obj#CONST` of a removed child | accept |
| 4 | `-u` string scan reads string bytes as calls | sanitizer-clean |
| 5 | `-u` merges two files with identical images | accept |
| 6 | `-u` object-name index drift | sanitizer-clean, and accept |
| 7 | `-u` crash for a child 32 KiB or more away | sanitizer-clean, and accept |
| 8 | an image of 64 KiB or more is truncated, exit 0 | refuse-at-line, with OpenSpin's own size message |
| 9 | a child of 32 KiB or more is read at a negative offset | accept, and sanitizer-clean |
| 10 | a bad child object is named wrongly, with no position | output-text: name the object (the position is PNut-Fusion's choice) |
| 11 | negative array sizes accepted | refuse-at-line |
| 12 | the message says 4096 where the limit is 8192 | output-text |
| 13 | a negative `_STACK` plus `_FREE` accepted | refuse-at-line |
| 14 | documentation mode prints negative sizes | output-text |
| 15 | documentation mode drops result names | output-text |
| 16 | "Object exceeds 128k" for any `-M` | output-text |
| 17 | 256 `case` lines and a larger block stack, where Parallax allows 64 | refuse-at-line |
| 18 | a ninth block level overruns the block stack | refuse-at-line at the ninth, and sanitizer-clean |
| 19 | a 257th string overruns the string table | refuse-at-line, and sanitizer-clean |
| 20 | name, scope and list limits; a 256-character label overruns a buffer | refuse-at-line, and sanitizer-clean |
| 21 | negative DAT operands accepted | refuse-at-line |
| 22 | a negative `ORG` accepted | refuse-at-line |
| 23 | float and integer messages crossed | output-text: one message for every mix, as Parallax's compiler |
| 24 | a float literal beyond 3.4e38 accepted | refuse-at-line, with the existing range message |
| 25 | constant divide by zero | refuse-at-line, and sanitizer-clean |
| 26 | constant `**` loses its carry | byte-exact |
| 27 | constant shift and rotate counts of 32 or more | byte-exact (count modulo 32), and sanitizer-clean |
| 28 | float to integer out of range; the sign of NaN | refuse-at-line ("Floating-point overflow"), and sanitizer-clean |
| 29 | plain `char` signedness | byte-exact, on every host |
| 30 | the `%2` message | output-text |
| 31 | `4294967296` wraps | refuse-at-line |
| 32 | line-1 columns and indentation | refuse-at-line, with the right column |
| 33 | `-M` value overflow | output-text: the usage text, exit 1 |
| 34 | an unwritable output file is silent | output-text: a message, exit 1 |
| 35 | UTF-8 decode reads past the buffer | sanitizer-clean, and refuse-at-line |
| 36 | `-o -D` parsing | accept: the image is named `-D` |
| 37 | `strcpy` overruns on a path of 256 characters or more | sanitizer-clean; no corpus case, the ledger says how to make one |
| 38 | `-u -t` shows only the top file | output-text: the `-t` tree |
| 39 | the preprocessor, D2 to D15 | by part, as the ledger entry's table says: accept (D2, D3, D4, D13), refuse-at-line (D5, D9), byte-exact (D6), sanitizer-clean (D8), output-text (D10 to D12, D14, D15) |
| 40 | more than 32 pending operators overrun an array; 10 values where Parallax holds 16 | refuse-at-line at the 33rd operator, accept 11 to 16 values, and sanitizer-clean |
| 41 | an expression stack read one slot before its start | none visible; sanitizer-clean if fixed |
| 42 | data after a `res` placed as if the `res` space did not exist | none: Parallax's compiler does the same |
| 43 | a local array sized by a child constant is "Undefined symbol" | none: Parallax's compiler does the same |
| 44 | `-u` prints preprocessor messages twice | output-text |
| 45 | `ina` as a destination | none: Parallax's compiler does the same |
| 46 | `-d -v` prints another object's leftover documentation | output-text |
| 47 | a name of another hash key hides the older one | output-text (the listing), and accept |
| 48 | `^^` of an integer reads its operand signed | byte-exact |
| 49 | float arithmetic and `float()` round to even | byte-exact |
| 50 | a float literal is read as the nearest float | byte-exact |
| 51 | `round` adds a half in single precision | byte-exact |
| 52 | a float below the smallest normal rounds to nearest | byte-exact |
| 53 | a filename character judged by its low byte; DEL accepted | refuse-at-line |
| 54 | `><` past 32 reads copies of the sign | byte-exact |
| 55 | an object with children is loaded again after them | output-text: messages once; no corpus case, the ledger says how to make one |

## What the corpus does not cover

- **`-u` is OpenSpin's own.** The 175 runs with `unused` hold OpenSpin's unused method elimination, and their goldens are its output. PNut-Fusion's `-u` is a different removal, so where an expected file of a `-u` run differs from what PNut-Fusion prints today, the expected file stands for a fixed OpenSpin's `-u`.
- **Several errors in one compile.** PNut-Fusion's `--max-errors` cases are not in this package: OpenSpin stops at its first error.
- **Hosts.** The goldens were made with OpenSpin 1.00.81 on arm64 Linux. The runs whose output depends on the host are marked `no-golden=` and carry no goldens.
