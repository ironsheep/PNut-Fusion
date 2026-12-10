# P1 LISTINGS

Expected annotated listings, the `.lst` that `--list-verbose` writes, for six programs of the P1 corpus.

| Filename | Purpose | Description |
|---|---|---|
| [Pause.lst](Pause.lst) | Spin methods | **PROGRAMS/Pause/Pause.spin**: the first long, the method table, and a line whose bytes run onto a second row. |
| [data_label_refs.lst](data_label_refs.lst) | DAT data | **DAT-PASM-tests/data_label_refs/top.spin**: longs, words and bytes, labels and their addresses as data. |
| [dat_directives.lst](dat_directives.lst) | cog PASM directives | **DAT-PASM-tests/dat_directives/top.spin**: `org`, `res`, `fit` and `orgx`, which move the cog address or put nothing in the image. |
| [encodings.lst](encodings.lst) | PASM instructions | **DAT-PASM-tests/encodings/top.spin**: one instruction per line with conditions and effects. |
| [txxdemo.lst](txxdemo.lst) | a program with a child object | **PROGRAMS/Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin/txxdemo.spin** and **txx.spin**: two images, strings, and the child's PASM. |
| [map_demo.lst](map_demo.lst) | distilled objects | **MAPS/spec-example/map_demo.spin** and its four objects: child tables, and two sources whose images are equal kept as one image, which names both. |

A test stages each program's sources alone, builds it with `--list-verbose` and compares the listing with the file here, byte for byte. The six are P1's own kinds: Spin methods, DAT data, cog PASM directives, PASM instructions, a program with a child, and distilled images.

These listings are not goldens of a reference compiler: OpenSpin writes no listing. Each was written once from this compiler's output. The regression harness checks the same facts on every run it compiles: it reads the rendered listing back, places each row's bytes at its hub address, and requires the result to be the image, with a row for every source line that put bytes in it.

- [Top README](../../../README.md) - Return to the top-level README for this repository
