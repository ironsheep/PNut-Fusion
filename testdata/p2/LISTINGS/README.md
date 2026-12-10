# P2 LISTINGS

Expected annotated listings, the `.lst` that `--list-verbose` writes, for six programs of the P2 corpus.

| Filename | Purpose | Description |
|---|---|---|
| [spin_control_with.lst](spin_control_with.lst) | Spin methods | **SPIN-tests/spin_control_with.spin2**: nested `REPEAT ... WITH` blocks, the method table and a line whose bytes run onto a second row. |
| [fvar_fvars_encoding.lst](fvar_fvars_encoding.lst) | DAT data | **DAT-PASM-tests/fvar_fvars_encoding.spin2**: a DAT-only program whose lines put one to seven bytes each. |
| [blink_pasm.lst](blink_pasm.lst) | cog PASM | **DAT-PASM-tests/blink_pasm.spin2**: a PASM-only program, with cog addresses, and an `asmclk` line that fills three rows. |
| [fs_inline_pasm.lst](fs_inline_pasm.lst) | inline PASM | **DAT-PASM-tests/fs_inline_pasm.spin2**: an `org`...`end` block inside a method. |
| [debug_test_000.lst](debug_test_000.lst) | DEBUG | **DBG-tests/debug_test_000.spin2**, built with `-d`: the DEBUG figures in the header and the DEBUG data after the image. |
| [map_demo.lst](map_demo.lst) | objects | **MAP-tests/spec-example/map_demo.spin2** and its three objects: child tables, and one image that two instances share. |

A test stages each program's sources alone, builds it with `--list-verbose` (and `-d` where the table says so) and compares the listing with the file here, byte for byte.

These listings are not goldens of a reference compiler: PNut-TS has no `--list-verbose`. Each was written once from this compiler's output. The regression harness checks the same facts on every case it compiles: it reads the rendered listing back, places each row's bytes at its hub address, and requires the result to be the image, with a row for every source line that put bytes in it.

- [Top README](../../../README.md) - Return to the top-level README for this repository
