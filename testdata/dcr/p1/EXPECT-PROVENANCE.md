# The expected files of the P1 DCR cases

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a case whose OpenSpin output is
wrong, in place of OpenSpin's output, which its golden keeps. The case's run carries `corrects=<entry>`, and the entry
of `../../p1/OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's
output. `make regress` holds PNut-Fusion's `-u` build to the expected file; `make regress-dcr-ref` holds OpenSpin to
the image gold, made from the committed `pruned/` tree, and never reads an expected file.

A file is derived by one of the methods of `../../p1/CON-tests/EXPECT-PROVENANCE.md`, named by its letter.

## The files

| Expected file | Entry | Class | Authority |
| --- | --- | --- | --- |
| `prog_MPU-9150_Driver_Spin/MPU-9150_Spin.spin.bin.EXPECT` | 49, 50 | G | the entries, and `../../p1/PROGRAMS/EXPECT-PROVENANCE.md` (float constants of four tops): the image gold with the float constant `0.285` pushed as `$3E91EB86` |

## `MPU-9150_Spin`: entries 49 and 50

The image gold is OpenSpin's image of the case's `pruned/` tree. Of the float constants the entries correct, the pruned
program holds one, `0.285` (`mMIN` and `cMagFS`), pushed in code as `$3B` and four bytes, high byte first: OpenSpin
writes `$3E91EB85`, the correctly read value is `$3E91EB86`. It is pushed in three places. The file is the gold with
the byte `$85` of each of those three runs `3B 3E 91 EB 85` written `$86`, and the checksum, byte 5, lowered by three
so that the image sums as before (class G, the rule of the PROGRAMS area's four tops, applied to this tree).

To derive it again: build the gold with `make regress-dcr-ref DCR_PARALLEL=8` (it is OpenSpin's image of `pruned/`), then
apply the edit above with any byte editor, or a scratch program that replaces the five-byte run and subtracts the count
from byte 5. Check by hand: `cmp -l` of the gold and the file lists four bytes, byte 5 (`$D4` against `$D1`) and the
three `$85` against `$86`.
