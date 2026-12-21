# Coverage of the P2 language: Instructions, 0.5.1

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

359 of 359 names covered (100.0%), 1706 of 1706 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case |
| --- | --- | ---: | --- |
| `ABS` |  | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `ABS` | D register | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `ABS` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ABS` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `ABS` | S none | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `ABS` | S register | 16 | [DAT-PASM/spin2\_interpreter][4] |
| `ABS` | effect WC | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `ABS` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ABS` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `ABS` | effect none | 14 | [DAT-PASM/spin2\_interpreter][4] |
| `ADD` |  | 65 | [COV/coverage\_001][7] |
| `ADD` | D register | 65 | [COV/coverage\_001][7] |
| `ADD` | S # | 52 | [COV/coverage\_001][7] |
| `ADD` | S ## | 10 | [DAT-PASM/pnut-ts-augs-cond][8] |
| `ADD` | S register | 42 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `ADD` | effect WC | 16 | [DAT-PASM/spin2\_interpreter][4] |
| `ADD` | effect WCZ | 4 | [ENCODING/pasm\_encoding\_regexpr][10] |
| `ADD` | effect WZ | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `ADD` | effect none | 60 | [COV/coverage\_001][7] |
| `ADDCT1` |  | 5 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT1` | D register | 5 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT1` | S # | 1 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT1` | S ## | 1 | [LANG-VER/Spin2\_v51\_misc][12] |
| `ADDCT1` | S register | 4 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT2` |  | 2 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT2` | D register | 2 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT2` | S # | 1 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT2` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ADDCT2` | S register | 1 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT3` |  | 2 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT3` | D register | 2 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT3` | S # | 1 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDCT3` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ADDCT3` | S register | 1 | [ENCODING/pasm\_instr\_counter][11] |
| `ADDPIX` |  | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `ADDPIX` | D register | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `ADDPIX` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `ADDPIX` | S ## | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `ADDPIX` | S register | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `ADDS` |  | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDS` | D register | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDS` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDS` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ADDS` | S register | 9 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDS` | effect WC | 3 | [ENCODING/pasm\_encoding\_wc][15] |
| `ADDS` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ADDS` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `ADDS` | effect none | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDSX` |  | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDSX` | D register | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDSX` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDSX` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ADDSX` | S register | 5 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDSX` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `ADDSX` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ADDSX` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `ADDSX` | effect none | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ADDX` |  | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `ADDX` | D register | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `ADDX` | S # | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `ADDX` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ADDX` | S register | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `ADDX` | effect WC | 3 | [ENCODING/pasm\_encoding\_wc][15] |
| `ADDX` | effect WCZ | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ADDX` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `ADDX` | effect none | 9 | [DAT-PASM/Spin2\_debugger][1] |
| `AKPIN` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `AKPIN` | S # | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `AKPIN` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `AKPIN` | S register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `ALLOWI` |  | 1 | [ENCODING/pasm\_instr\_event][18] |
| `ALTB` |  | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTB` | D register | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTB` | S # | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTB` | S ## | 1 | [LANG/alt][19] |
| `ALTB` | S none | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTB` | S register | 1 | [LANG/alt][19] |
| `ALTD` |  | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTD` | D register | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTD` | S # | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTD` | S ## | 1 | [LANG/alt][19] |
| `ALTD` | S none | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTD` | S register | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTGB` |  | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTGB` | D register | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTGB` | S # | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTGB` | S ## | 1 | [LANG/alt][19] |
| `ALTGB` | S none | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTGB` | S register | 4 | [LARGE/HUB75/demo\_hub75\_7seg][21] |
| `ALTGN` |  | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTGN` | D register | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTGN` | S # | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTGN` | S ## | 1 | [LANG/alt][19] |
| `ALTGN` | S none | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTGN` | S register | 1 | [LANG/alt][19] |
| `ALTGW` |  | 2 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTGW` | D register | 2 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTGW` | S # | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTGW` | S ## | 1 | [LANG/alt][19] |
| `ALTGW` | S none | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTGW` | S register | 1 | [LANG/alt][19] |
| `ALTI` |  | 15 | [COV/coverage\_003\_v44][22] |
| `ALTI` | D register | 15 | [COV/coverage\_003\_v44][22] |
| `ALTI` | S # | 12 | [COV/coverage\_003\_v44][22] |
| `ALTI` | S ## | 1 | [LANG/alt][19] |
| `ALTI` | S none | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `ALTI` | S register | 1 | [COV/coverage\_003\_v44][22] |
| `ALTR` |  | 2 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTR` | D register | 2 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTR` | S # | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTR` | S ## | 1 | [LANG/alt][19] |
| `ALTR` | S none | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTR` | S register | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTS` |  | 26 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTS` | D register | 26 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTS` | S # | 25 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTS` | S ## | 1 | [LANG/alt][19] |
| `ALTS` | S none | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `ALTS` | S register | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSB` |  | 5 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSB` | D register | 5 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSB` | S # | 4 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSB` | S ## | 1 | [LANG/alt][19] |
| `ALTSB` | S none | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSB` | S register | 1 | [LANG/alt][19] |
| `ALTSN` |  | 2 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSN` | D register | 2 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSN` | S # | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSN` | S ## | 1 | [LANG/alt][19] |
| `ALTSN` | S none | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSN` | S register | 1 | [LANG/alt][19] |
| `ALTSW` |  | 2 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSW` | D register | 2 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSW` | S # | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSW` | S ## | 1 | [LANG/alt][19] |
| `ALTSW` | S none | 1 | [ENCODING/pasm\_instr\_alt][20] |
| `ALTSW` | S register | 1 | [LANG/alt][19] |
| `AND` |  | 33 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `AND` | D register | 33 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `AND` | S # | 25 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `AND` | S ## | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `AND` | S register | 23 | [DAT-PASM/spin2\_interpreter][4] |
| `AND` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `AND` | effect WCZ | 2 | [ENCODING/pasm\_encoding\_conditional][23] |
| `AND` | effect WZ | 10 | [ENCODING/pasm\_encoding\_wz][6] |
| `AND` | effect none | 30 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `ANDN` |  | 15 | [DAT-PASM/spin2\_interpreter][4] |
| `ANDN` | D register | 15 | [DAT-PASM/spin2\_interpreter][4] |
| `ANDN` | S # | 11 | [DAT-PASM/spin2\_interpreter][4] |
| `ANDN` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ANDN` | S register | 13 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ANDN` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `ANDN` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ANDN` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `ANDN` | effect none | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `ASMCLK` |  | 7 | [COV/coverage\_003\_v44][22] |
| `ASMCLK` | of one long | 2 | [COV/coverage\_pasmonly\_001][24] |
| `ASMCLK` | of six longs | 5 | [COV/coverage\_003\_v44][22] |
| `AUGD` |  | 4 | [DAT-PASM/pnut-ts-augs-cond][8] |
| `AUGD` | #value | 4 | [DAT-PASM/pnut-ts-augs-cond][8] |
| `AUGS` |  | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `AUGS` | #value | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `BITC` |  | 18 | [DAT-PASM/spin2\_interpreter][4] |
| `BITC` | D register | 18 | [DAT-PASM/spin2\_interpreter][4] |
| `BITC` | S # | 17 | [DAT-PASM/spin2\_interpreter][4] |
| `BITC` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITC` | S register | 1 | [EXT/spin2\_interpreter][26] |
| `BITC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `BITC` | effect none | 17 | [DAT-PASM/spin2\_interpreter][4] |
| `BITH` |  | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `BITH` | D register | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `BITH` | S # | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `BITH` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITH` | S register | 1 | [EXT/spin2\_interpreter][26] |
| `BITH` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `BITH` | effect none | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `BITL` |  | 21 | [DAT-PASM/Spin2\_debugger][1] |
| `BITL` | D register | 21 | [DAT-PASM/Spin2\_debugger][1] |
| `BITL` | S # | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `BITL` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITL` | S register | 1 | [EXT/spin2\_interpreter][26] |
| `BITL` | effect WCZ | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `BITL` | effect none | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `BITNC` |  | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNC` | D register | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNC` | S # | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNC` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITNC` | S register | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITNC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `BITNC` | effect none | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNOT` |  | 14 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNOT` | D register | 14 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNOT` | S # | 13 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNOT` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITNOT` | S register | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITNOT` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `BITNOT` | effect none | 13 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNZ` |  | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `BITNZ` | D register | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `BITNZ` | S # | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `BITNZ` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITNZ` | S register | 2 | [DAT-PASM/Spin2\_debugger][1] |
| `BITNZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `BITNZ` | effect none | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `BITRND` |  | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `BITRND` | D register | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `BITRND` | S # | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `BITRND` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITRND` | S register | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITRND` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `BITRND` | effect none | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `BITZ` |  | 11 | [ENCODING/pasm\_encoding\_immediate][2] |
| `BITZ` | D register | 11 | [ENCODING/pasm\_encoding\_immediate][2] |
| `BITZ` | S # | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `BITZ` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITZ` | S register | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `BITZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `BITZ` | effect none | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `BLNPIX` |  | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `BLNPIX` | D register | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `BLNPIX` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `BLNPIX` | S ## | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `BLNPIX` | S register | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `BMASK` |  | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `BMASK` | D register | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `BMASK` | S # | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `BMASK` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `BMASK` | S none | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `BMASK` | S register | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `BRK` |  | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `BRK` | D # | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `BRK` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `BRK` | D register | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `CALL` |  | 32 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `CALL` | #address | 31 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `CALL` | D register | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `CALL` | effect WC | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALL` | effect WCZ | 1 | [LANG/jumps\_and\_calls][29] |
| `CALL` | effect WZ | 1 | [LANG/jumps\_and\_calls][29] |
| `CALL` | effect none | 31 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `CALLA` |  | 5 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALLA` | #address | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALLA` | D register | 3 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALLA` | effect WC | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLA` | effect WCZ | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLA` | effect WZ | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLA` | effect none | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALLB` |  | 5 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALLB` | #address | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALLB` | D register | 3 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALLB` | effect WC | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLB` | effect WCZ | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLB` | effect WZ | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLB` | effect none | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `CALLD` |  | 9 | [COV/coverage\_003\_v44][22] |
| `CALLD` | #address | 8 | [COV/coverage\_003\_v44][22] |
| `CALLD` | D register | 9 | [COV/coverage\_003\_v44][22] |
| `CALLD` | S register | 3 | [COV/coverage\_003\_v44][22] |
| `CALLD` | effect WC | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLD` | effect WCZ | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLD` | effect WZ | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLD` | effect none | 8 | [COV/coverage\_003\_v44][22] |
| `CALLPA` |  | 15 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `CALLPA` | D # | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `CALLPA` | D ## | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLPA` | D register | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `CALLPA` | S # relative | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `CALLPA` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLPA` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLPB` |  | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `CALLPB` | D # | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `CALLPB` | D ## | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLPB` | D register | 9 | [LANG/jumps\_and\_calls][29] |
| `CALLPB` | S # relative | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `CALLPB` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `CALLPB` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `CMP` |  | 51 | [DAT-PASM/Spin2\_debugger][1] |
| `CMP` | D register | 51 | [DAT-PASM/Spin2\_debugger][1] |
| `CMP` | S # | 39 | [DAT-PASM/Spin2\_debugger][1] |
| `CMP` | S ## | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `CMP` | S register | 36 | [DAT-PASM/Spin2\_debugger][1] |
| `CMP` | effect WC | 27 | [DAT-PASM/Spin2\_debugger][1] |
| `CMP` | effect WCZ | 28 | [DAT-PASM/flash\_loader][30] |
| `CMP` | effect WZ | 37 | [DAT-PASM/Spin2\_debugger][1] |
| `CMP` | effect none | 2 | [ENCODING/pasm\_encoding\_conditional][23] |
| `CMPM` |  | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `CMPM` | D register | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `CMPM` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPM` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPM` | S register | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `CMPM` | effect WC | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `CMPM` | effect WCZ | 5 | [ENCODING/pasm\_encoding\_wcz][5] |
| `CMPM` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `CMPM` | effect none | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPR` |  | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPR` | D register | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPR` | S # | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `CMPR` | S ## | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPR` | S register | 5 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPR` | effect WC | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPR` | effect WCZ | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `CMPR` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `CMPR` | effect none | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPS` |  | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPS` | D register | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPS` | S # | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `CMPS` | S ## | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPS` | S register | 14 | [DAT-PASM/spin2\_interpreter][4] |
| `CMPS` | effect WC | 10 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPS` | effect WCZ | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `CMPS` | effect WZ | 4 | [ENCODING/pasm\_encoding\_wz][6] |
| `CMPS` | effect none | 2 | [ENCODING/pasm\_encoding\_conditional][23] |
| `CMPSUB` |  | 8 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPSUB` | D register | 8 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPSUB` | S # | 5 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `CMPSUB` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPSUB` | S register | 2 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPSUB` | effect WC | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `CMPSUB` | effect WCZ | 1 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `CMPSUB` | effect WZ | 1 | [LANG-VER/Spin2\_v51\_misc][12] |
| `CMPSUB` | effect none | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPSX` |  | 7 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPSX` | D register | 7 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPSX` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPSX` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPSX` | S register | 6 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPSX` | effect WC | 2 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPSX` | effect WCZ | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `CMPSX` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `CMPSX` | effect none | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPX` |  | 7 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPX` | D register | 7 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPX` | S # | 2 | [LANG-VER/Spin2\_v51\_misc][12] |
| `CMPX` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `CMPX` | S register | 6 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPX` | effect WC | 4 | [ENCODING/pasm\_encoding\_wc][15] |
| `CMPX` | effect WCZ | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `CMPX` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `CMPX` | effect none | 1 | [LANG/d\_and\_s\_operands][13] |
| `COGATN` |  | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `COGATN` | D # | 1 | [LANG/d\_only\_operands][27] |
| `COGATN` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `COGATN` | D register | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `COGBRK` |  | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `COGBRK` | D # | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `COGBRK` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `COGBRK` | D register | 2 | [DAT-PASM/Spin2\_debugger][1] |
| `COGID` |  | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `COGID` | D # | 1 | [LANG/d\_only\_operands][27] |
| `COGID` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `COGID` | D register | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `COGID` | effect WC | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `COGID` | effect none | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `COGINIT` |  | 10 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `COGINIT` | D # | 8 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `COGINIT` | D ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `COGINIT` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `COGINIT` | S # | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `COGINIT` | S ## | 3 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `COGINIT` | S register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `COGINIT` | effect WC | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `COGINIT` | effect none | 9 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `COGSTOP` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `COGSTOP` | D # | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `COGSTOP` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `COGSTOP` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `CRCBIT` |  | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `CRCBIT` | D register | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `CRCBIT` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `CRCBIT` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `CRCBIT` | S register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `CRCNIB` |  | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `CRCNIB` | D register | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `CRCNIB` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `CRCNIB` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `CRCNIB` | S register | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `DEBUG` |  | 10 | [COV/debug\_test\_003][34] |
| `DEBUG` | #constant of 14 bits | 3 | [COV/debug\_test\_003][34] |
| `DEBUG` | #constant of more bits | 1 | [COV/debug\_test\_003][34] |
| `DEBUG` | DLY, PC\_KEY or PC\_MOUSE | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | IF or IFNOT after another item | 1 | [LANG/debug\_forms\_pasm2][35] |
| `DEBUG` | IF or IFNOT first | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | UDEC and its like | 5 | [COV/debug\_test\_003][34] |
| `DEBUG` | UDEC\_ and its like | 5 | [COV/debug\_test\_003][34] |
| `DEBUG` | UDEC\_REG\_ARRAY and its like | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | UDEC\_REG\_ARRAY\_ and its like | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | \[bit\] | 1 | [LANG/debug\_forms\_pasm2][35] |
| `DEBUG` | \` string | 3 | [COV/debug\_test\_003][34] |
| `DEBUG` | \` string of several lines | 1 | [LANG/debug\_forms\_pasm2][35] |
| `DEBUG` | \`#(...) | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | \`&#36;(...) | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | \`%(...) | 1 | [LANG/debug\_forms\_pasm2][35] |
| `DEBUG` | \`(...) | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | \`.(...) | 1 | [LANG/debug\_forms\_pasm2][35] |
| `DEBUG` | \`?(...) | 1 | [LANG/debug\_forms\_pasm2][35] |
| `DEBUG` | \`IF or \`IFNOT | 1 | [COV/debug\_test\_003][34] |
| `DEBUG` | \`command(...) | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | alone | 1 | [DBG/debug\_test\_004][36] |
| `DEBUG` | empty list | 1 | [COV/debug\_test\_003][34] |
| `DEBUG` | register | 8 | [COV/debug\_test\_003][34] |
| `DEBUG` | string | 5 | [DBG/debug\_test\_004][36] |
| `DEBUG` | string after a \` command | 2 | [COV/debug\_test\_003][34] |
| `DEBUG` | under a condition | 2 | [LANG-VER/Spin2\_v50\_step][37] |
| `DEBUG` | value after another | 3 | [COV/debug\_test\_003][34] |
| `DEBUG` | value with no command | 1 | [COV/debug\_test\_003][34] |
| `DEBUG` | with a list | 10 | [COV/debug\_test\_003][34] |
| `DECMOD` |  | 3 | [ENCODING/pasm\_instr\_misc][33] |
| `DECMOD` | D register | 3 | [ENCODING/pasm\_instr\_misc][33] |
| `DECMOD` | S # | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `DECMOD` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `DECMOD` | S register | 1 | [LANG/d\_and\_s\_operands][13] |
| `DECMOD` | effect WC | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `DECMOD` | effect WCZ | 1 | [LANG/d\_and\_s\_operands][13] |
| `DECMOD` | effect WZ | 1 | [LANG/d\_and\_s\_operands][13] |
| `DECMOD` | effect none | 3 | [ENCODING/pasm\_instr\_misc][33] |
| `DECOD` |  | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `DECOD` | D register | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `DECOD` | S # | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `DECOD` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `DECOD` | S none | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `DECOD` | S register | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `DIRC` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRC` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRC` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DIRC` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRC` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRH` |  | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `DIRH` | D # | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `DIRH` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DIRH` | D register | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `DIRH` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRH` | effect none | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `DIRL` |  | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `DIRL` | D # | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `DIRL` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DIRL` | D register | 8 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRL` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRL` | effect none | 11 | [DAT-PASM/spin2\_interpreter][4] |
| `DIRNC` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNC` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNC` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DIRNC` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRNC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNC` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRNOT` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNOT` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNOT` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DIRNOT` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRNOT` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNOT` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRNZ` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNZ` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNZ` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DIRNZ` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRNZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRNZ` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRRND` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRRND` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRRND` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DIRRND` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRRND` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRRND` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRZ` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRZ` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRZ` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DIRZ` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DIRZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DIRZ` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `DJF` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `DJF` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `DJF` | S # relative | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `DJF` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `DJF` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `DJNF` |  | 8 | [DAT-PASM/Spin2\_debugger][1] |
| `DJNF` | D register | 8 | [DAT-PASM/Spin2\_debugger][1] |
| `DJNF` | S # relative | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `DJNF` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `DJNF` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `DJNZ` |  | 39 | [COV/coverage\_003\_v44][22] |
| `DJNZ` | D register | 39 | [COV/coverage\_003\_v44][22] |
| `DJNZ` | S # relative | 38 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `DJNZ` | S ## relative | 1 | [COV/coverage\_003\_v44][22] |
| `DJNZ` | S register | 2 | [COV/coverage\_003\_v44][22] |
| `DJZ` |  | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `DJZ` | D register | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `DJZ` | S # relative | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `DJZ` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `DJZ` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `DRVC` |  | 19 | [DAT-PASM/fs\_inline\_pasm][39] |
| `DRVC` | D # | 6 | [DAT-PASM/fs\_inline\_pasm][39] |
| `DRVC` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DRVC` | D register | 13 | [ENCODING/pasm\_instr\_pin][16] |
| `DRVC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVC` | effect none | 18 | [DAT-PASM/fs\_inline\_pasm][39] |
| `DRVH` |  | 30 | [DAT-PASM/blink\_pasm][40] |
| `DRVH` | D # | 12 | [DAT-PASM/blink\_pasm][40] |
| `DRVH` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DRVH` | D register | 19 | [DAT-PASM/spin2\_interpreter][4] |
| `DRVH` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVH` | effect none | 29 | [DAT-PASM/blink\_pasm][40] |
| `DRVL` |  | 45 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `DRVL` | D # | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `DRVL` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DRVL` | D register | 32 | [DAT-PASM/Spin2\_debugger][1] |
| `DRVL` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVL` | effect none | 44 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `DRVNC` |  | 11 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVNC` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVNC` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DRVNC` | D register | 9 | [ENCODING/pasm\_instr\_pin][16] |
| `DRVNC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVNC` | effect none | 10 | [ENCODING/pasm\_instr\_pin][16] |
| `DRVNOT` |  | 16 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `DRVNOT` | D # | 13 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `DRVNOT` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DRVNOT` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `DRVNOT` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVNOT` | effect none | 15 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `DRVNZ` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVNZ` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVNZ` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DRVNZ` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DRVNZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVNZ` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `DRVRND` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVRND` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVRND` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DRVRND` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DRVRND` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVRND` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `DRVZ` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVZ` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVZ` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `DRVZ` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `DRVZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `DRVZ` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `ENCOD` |  | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `ENCOD` | D register | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `ENCOD` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ENCOD` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `ENCOD` | S none | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `ENCOD` | S register | 10 | [DAT-PASM/Spin2\_debugger][1] |
| `ENCOD` | effect WC | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `ENCOD` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ENCOD` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `ENCOD` | effect none | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `EXECF` |  | 3 | [ENCODING/pasm\_encoding\_branch][28] |
| `EXECF` | D # | 1 | [LANG/d\_only\_operands][27] |
| `EXECF` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `EXECF` | D register | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `FBLOCK` |  | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `FBLOCK` | D # | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `FBLOCK` | D ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `FBLOCK` | D register | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `FBLOCK` | S # | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `FBLOCK` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `FBLOCK` | S register | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `FGE` |  | 8 | [DAT-PASM/flash\_loader][30] |
| `FGE` | D register | 8 | [DAT-PASM/flash\_loader][30] |
| `FGE` | S # | 4 | [DAT-PASM/flash\_loader][30] |
| `FGE` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `FGE` | S register | 4 | [ENCODING/pasm\_encoding\_immediate][2] |
| `FGE` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `FGE` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FGE` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `FGE` | effect none | 5 | [DAT-PASM/flash\_loader][30] |
| `FGES` |  | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `FGES` | D register | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `FGES` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `FGES` | S ## | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `FGES` | S register | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `FGES` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `FGES` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FGES` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `FGES` | effect none | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `FLE` |  | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `FLE` | D register | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `FLE` | S # | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `FLE` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `FLE` | S register | 10 | [DAT-PASM/Spin2\_debugger][1] |
| `FLE` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `FLE` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLE` | effect WZ | 9 | [ENCODING/pasm\_encoding\_wz][6] |
| `FLE` | effect none | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `FLES` |  | 18 | [DAT-PASM/spin2\_interpreter][4] |
| `FLES` | D register | 18 | [DAT-PASM/spin2\_interpreter][4] |
| `FLES` | S # | 11 | [DAT-PASM/spin2\_interpreter][4] |
| `FLES` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `FLES` | S register | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `FLES` | effect WC | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `FLES` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLES` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `FLES` | effect none | 15 | [DAT-PASM/spin2\_interpreter][4] |
| `FLTC` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTC` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTC` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `FLTC` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTC` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTH` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTH` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTH` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `FLTH` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTH` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTH` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTL` |  | 22 | [DAT-PASM/Spin2\_debugger][1] |
| `FLTL` | D # | 7 | [DAT-PASM/flash\_loader][30] |
| `FLTL` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `FLTL` | D register | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `FLTL` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTL` | effect none | 21 | [DAT-PASM/Spin2\_debugger][1] |
| `FLTNC` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNC` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNC` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `FLTNC` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTNC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNC` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTNOT` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNOT` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNOT` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `FLTNOT` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTNOT` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNOT` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTNZ` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNZ` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNZ` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `FLTNZ` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTNZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTNZ` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTRND` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTRND` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTRND` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `FLTRND` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTRND` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTRND` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTZ` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTZ` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTZ` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `FLTZ` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `FLTZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `FLTZ` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `GETBRK` |  | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `GETBRK` | D # | 1 | [LANG/d\_only\_operands][27] |
| `GETBRK` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `GETBRK` | D register | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `GETBRK` | effect WC | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `GETBRK` | effect WCZ | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `GETBRK` | effect WZ | 2 | [DAT-PASM/Spin2\_debugger][1] |
| `GETBYTE` |  | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `GETBYTE` | D register | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `GETBYTE` | S # | 1 | [LANG/nibbles\_bytes\_words][42] |
| `GETBYTE` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `GETBYTE` | S none | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `GETBYTE` | S register | 23 | [DAT-PASM/Spin2\_debugger][1] |
| `GETCT` |  | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `GETCT` | D register | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `GETCT` | effect WC | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `GETCT` | effect none | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `GETNIB` |  | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `GETNIB` | D register | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `GETNIB` | S # | 1 | [LANG/nibbles\_bytes\_words][42] |
| `GETNIB` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `GETNIB` | S none | 2 | [DAT-PASM/Spin2\_debugger][1] |
| `GETNIB` | S register | 13 | [DAT-PASM/spin2\_interpreter][4] |
| `GETPTR` |  | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `GETPTR` | D register | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `GETQX` |  | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `GETQX` | D register | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `GETQX` | effect WC | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `GETQX` | effect WCZ | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `GETQX` | effect WZ | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `GETQX` | effect none | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `GETQY` |  | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `GETQY` | D register | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `GETQY` | effect WC | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `GETQY` | effect WCZ | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `GETQY` | effect WZ | 9 | [ENCODING/pasm\_instr\_cordic][43] |
| `GETQY` | effect none | 7 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `GETRND` |  | 6 | [COV/coverage\_001][7] |
| `GETRND` | D none | 4 | [COV/coverage\_001][7] |
| `GETRND` | D register | 3 | [COV/coverage\_003\_v44][22] |
| `GETRND` | effect WC | 3 | [COV/coverage\_001][7] |
| `GETRND` | effect WCZ | 1 | [LANG/d\_only\_operands][27] |
| `GETRND` | effect WZ | 1 | [COV/coverage\_003\_v44][22] |
| `GETRND` | effect none | 3 | [COV/coverage\_003\_v44][22] |
| `GETSCP` |  | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `GETSCP` | D register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `GETWORD` |  | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `GETWORD` | D register | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `GETWORD` | S # | 1 | [LANG/nibbles\_bytes\_words][42] |
| `GETWORD` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `GETWORD` | S none | 1 | [LANG/nibbles\_bytes\_words][42] |
| `GETWORD` | S register | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `GETXACC` |  | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `GETXACC` | D register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `HUBSET` |  | 9 | [DAT-PASM/Spin2\_debugger][1] |
| `HUBSET` | D # | 4 | [DAT-PASM/flash\_loader][30] |
| `HUBSET` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `HUBSET` | D register | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `IJNZ` |  | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `IJNZ` | D register | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `IJNZ` | S # relative | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `IJNZ` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `IJNZ` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `IJZ` |  | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `IJZ` | D register | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `IJZ` | S # relative | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `IJZ` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `IJZ` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `INCMOD` |  | 20 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `INCMOD` | D register | 20 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `INCMOD` | S # | 12 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `INCMOD` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `INCMOD` | S register | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `INCMOD` | effect WC | 19 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `INCMOD` | effect WCZ | 1 | [LANG/d\_and\_s\_operands][13] |
| `INCMOD` | effect WZ | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `INCMOD` | effect none | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `JATN` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JATN` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JATN` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JATN` | S register | 1 | [LANG/event\_jumps][45] |
| `JCT1` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JCT1` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JCT1` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JCT1` | S register | 1 | [LANG/event\_jumps][45] |
| `JCT2` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JCT2` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JCT2` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JCT2` | S register | 1 | [LANG/event\_jumps][45] |
| `JCT3` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JCT3` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JCT3` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JCT3` | S register | 1 | [LANG/event\_jumps][45] |
| `JFBW` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JFBW` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JFBW` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JFBW` | S register | 1 | [LANG/event\_jumps][45] |
| `JINT` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JINT` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JINT` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JINT` | S register | 1 | [LANG/event\_jumps][45] |
| `JMP` |  | 59 | [COV/debug\_test\_003][34] |
| `JMP` | #address | 57 | [COV/debug\_test\_003][34] |
| `JMP` | D register | 8 | [DAT-PASM/Spin2\_debugger][1] |
| `JMP` | effect WC | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `JMP` | effect WCZ | 1 | [LANG/jumps\_and\_calls][29] |
| `JMP` | effect WZ | 1 | [LANG/jumps\_and\_calls][29] |
| `JMP` | effect none | 58 | [COV/debug\_test\_003][34] |
| `JMPREL` |  | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `JMPREL` | D # | 1 | [LANG/d\_only\_operands][27] |
| `JMPREL` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `JMPREL` | D register | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `JNATN` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNATN` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNATN` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNATN` | S register | 1 | [LANG/event\_jumps][45] |
| `JNCT1` |  | 6 | [COV/coverage\_003\_v44][22] |
| `JNCT1` | S # relative | 4 | [ENCODING/pasm\_instr\_jump][44] |
| `JNCT1` | S ## relative | 2 | [COV/coverage\_003\_v44][22] |
| `JNCT1` | S register | 1 | [LANG/event\_jumps][45] |
| `JNCT2` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNCT2` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNCT2` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNCT2` | S register | 1 | [LANG/event\_jumps][45] |
| `JNCT3` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNCT3` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNCT3` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNCT3` | S register | 1 | [LANG/event\_jumps][45] |
| `JNFBW` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNFBW` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNFBW` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNFBW` | S register | 1 | [LANG/event\_jumps][45] |
| `JNINT` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNINT` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNINT` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNINT` | S register | 1 | [LANG/event\_jumps][45] |
| `JNPAT` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNPAT` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNPAT` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNPAT` | S register | 1 | [LANG/event\_jumps][45] |
| `JNQMT` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNQMT` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNQMT` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNQMT` | S register | 1 | [LANG/event\_jumps][45] |
| `JNSE1` |  | 3 | [COV/coverage\_003\_v44][22] |
| `JNSE1` | S # relative | 2 | [COV/coverage\_003\_v44][22] |
| `JNSE1` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNSE1` | S register | 1 | [LANG/event\_jumps][45] |
| `JNSE2` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNSE2` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNSE2` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNSE2` | S register | 1 | [LANG/event\_jumps][45] |
| `JNSE3` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNSE3` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNSE3` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNSE3` | S register | 1 | [LANG/event\_jumps][45] |
| `JNSE4` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNSE4` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNSE4` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNSE4` | S register | 1 | [LANG/event\_jumps][45] |
| `JNXFI` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNXFI` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNXFI` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNXFI` | S register | 1 | [LANG/event\_jumps][45] |
| `JNXMT` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNXMT` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNXMT` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNXMT` | S register | 1 | [LANG/event\_jumps][45] |
| `JNXRL` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNXRL` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNXRL` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNXRL` | S register | 1 | [LANG/event\_jumps][45] |
| `JNXRO` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JNXRO` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JNXRO` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JNXRO` | S register | 1 | [LANG/event\_jumps][45] |
| `JPAT` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JPAT` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JPAT` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JPAT` | S register | 1 | [LANG/event\_jumps][45] |
| `JQMT` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JQMT` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JQMT` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JQMT` | S register | 1 | [LANG/event\_jumps][45] |
| `JSE1` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JSE1` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JSE1` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JSE1` | S register | 1 | [LANG/event\_jumps][45] |
| `JSE2` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JSE2` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JSE2` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JSE2` | S register | 1 | [LANG/event\_jumps][45] |
| `JSE3` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JSE3` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JSE3` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JSE3` | S register | 1 | [LANG/event\_jumps][45] |
| `JSE4` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JSE4` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JSE4` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JSE4` | S register | 1 | [LANG/event\_jumps][45] |
| `JXFI` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JXFI` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JXFI` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JXFI` | S register | 1 | [LANG/event\_jumps][45] |
| `JXMT` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JXMT` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JXMT` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JXMT` | S register | 1 | [LANG/event\_jumps][45] |
| `JXRL` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JXRL` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JXRL` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JXRL` | S register | 1 | [LANG/event\_jumps][45] |
| `JXRO` |  | 2 | [ENCODING/pasm\_instr\_jump][44] |
| `JXRO` | S # relative | 1 | [ENCODING/pasm\_instr\_jump][44] |
| `JXRO` | S ## relative | 1 | [LANG/event\_jumps][45] |
| `JXRO` | S register | 1 | [LANG/event\_jumps][45] |
| `LOC` |  | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `LOC` | #address | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `LOC` | D register | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKNEW` |  | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKNEW` | D register | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKNEW` | effect WC | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `LOCKNEW` | effect none | 2 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKREL` |  | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKREL` | D # | 2 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKREL` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `LOCKREL` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `LOCKREL` | effect WC | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `LOCKREL` | effect none | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKRET` |  | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKRET` | D # | 1 | [LANG/d\_only\_operands][27] |
| `LOCKRET` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `LOCKRET` | D register | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKTRY` |  | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKTRY` | D # | 2 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKTRY` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `LOCKTRY` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `LOCKTRY` | effect WC | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `LOCKTRY` | effect none | 1 | [LANG/d\_only\_operands][27] |
| `MERGEB` |  | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MERGEB` | D register | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MERGEW` |  | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MERGEW` | D register | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MIXPIX` |  | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `MIXPIX` | D register | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `MIXPIX` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `MIXPIX` | S ## | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `MIXPIX` | S register | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `MODC` |  | 7 | [COV/coverage\_003\_v44][22] |
| `MODC` | effect WC | 6 | [COV/coverage\_003\_v44][22] |
| `MODC` | effect none | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `MODCZ` |  | 8 | [CON/const\_modcz][46] |
| `MODCZ` | effect WC | 5 | [CON/const\_modcz][46] |
| `MODCZ` | effect WCZ | 4 | [CON/const\_modcz][46] |
| `MODCZ` | effect WZ | 4 | [CON/const\_modcz][46] |
| `MODCZ` | effect none | 2 | [CON/const\_modcz][46] |
| `MODZ` |  | 10 | [COV/coverage\_003\_v44][22] |
| `MODZ` | effect WZ | 9 | [COV/coverage\_003\_v44][22] |
| `MODZ` | effect none | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `MOV` |  | 73 | [COV/coverage\_001][7] |
| `MOV` | D register | 73 | [COV/coverage\_001][7] |
| `MOV` | S # | 65 | [COV/coverage\_001][7] |
| `MOV` | S ## | 26 | [DAT-PASM/spin2\_interpreter][4] |
| `MOV` | S register | 52 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `MOV` | effect WC | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `MOV` | effect WCZ | 11 | [ENCODING/pasm\_encoding\_conditional][23] |
| `MOV` | effect WZ | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `MOV` | effect none | 70 | [COV/coverage\_001][7] |
| `MOVBYTS` |  | 23 | [DAT-PASM/Spin2\_debugger][1] |
| `MOVBYTS` | D register | 23 | [DAT-PASM/Spin2\_debugger][1] |
| `MOVBYTS` | S # | 22 | [DAT-PASM/Spin2\_debugger][1] |
| `MOVBYTS` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MOVBYTS` | S register | 12 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MUL` |  | 19 | [DAT-PASM/spin2\_interpreter][4] |
| `MUL` | D register | 19 | [DAT-PASM/spin2\_interpreter][4] |
| `MUL` | S # | 13 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MUL` | S ## | 3 | [LARGE/PnlLtMeas/isp\_hub75\_display][47] |
| `MUL` | S register | 15 | [DAT-PASM/spin2\_interpreter][4] |
| `MUL` | effect WZ | 9 | [ENCODING/pasm\_encoding\_wz][6] |
| `MUL` | effect none | 18 | [DAT-PASM/spin2\_interpreter][4] |
| `MULPIX` |  | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `MULPIX` | D register | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `MULPIX` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `MULPIX` | S ## | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `MULPIX` | S register | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `MULS` |  | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `MULS` | D register | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `MULS` | S # | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `MULS` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MULS` | S register | 13 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MULS` | effect WZ | 2 | [ENCODING/pasm\_encoding\_wz][6] |
| `MULS` | effect none | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `MUXC` |  | 21 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXC` | D register | 21 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXC` | S # | 13 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MUXC` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXC` | S register | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXC` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `MUXC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `MUXC` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `MUXC` | effect none | 18 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNC` |  | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNC` | D register | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNC` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MUXNC` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXNC` | S register | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNC` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `MUXNC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `MUXNC` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `MUXNC` | effect none | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNIBS` |  | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `MUXNIBS` | D register | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `MUXNIBS` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXNIBS` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXNIBS` | S register | 1 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `MUXNITS` |  | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `MUXNITS` | D register | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `MUXNITS` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXNITS` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXNITS` | S register | 1 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `MUXNZ` |  | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNZ` | D register | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNZ` | S # | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNZ` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXNZ` | S register | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXNZ` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `MUXNZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `MUXNZ` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `MUXNZ` | effect none | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXQ` |  | 20 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXQ` | D register | 20 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXQ` | S # | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXQ` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXQ` | S register | 19 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXZ` |  | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXZ` | D register | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXZ` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `MUXZ` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `MUXZ` | S register | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `MUXZ` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `MUXZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `MUXZ` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `MUXZ` | effect none | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `NEG` |  | 20 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `NEG` | D register | 20 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `NEG` | S # | 14 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `NEG` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEG` | S none | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `NEG` | S register | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `NEG` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `NEG` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `NEG` | effect WZ | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `NEG` | effect none | 17 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `NEGC` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `NEGC` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `NEGC` | S # | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGC` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGC` | S none | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `NEGC` | S register | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGC` | effect WC | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGC` | effect WCZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGC` | effect WZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGC` | effect none | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `NEGNC` |  | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGNC` | D register | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGNC` | S # | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNC` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNC` | S none | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNC` | S register | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGNC` | effect WC | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNC` | effect WCZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNC` | effect WZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNC` | effect none | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGNZ` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `NEGNZ` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `NEGNZ` | S # | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNZ` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNZ` | S none | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `NEGNZ` | S register | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGNZ` | effect WC | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNZ` | effect WCZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNZ` | effect WZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGNZ` | effect none | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `NEGZ` |  | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGZ` | D register | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGZ` | S # | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGZ` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGZ` | S none | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGZ` | S register | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NEGZ` | effect WC | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGZ` | effect WCZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGZ` | effect WZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `NEGZ` | effect none | 2 | [ENCODING/pasm\_instr\_signed\_mux][48] |
| `NIXINT1` |  | 1 | [ENCODING/pasm\_instr\_event][18] |
| `NIXINT2` |  | 1 | [ENCODING/pasm\_instr\_event][18] |
| `NIXINT3` |  | 1 | [ENCODING/pasm\_instr\_event][18] |
| `NOP` |  | 45 | [COV/coverage\_001][7] |
| `NOT` |  | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `NOT` | D register | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `NOT` | S # | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `NOT` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `NOT` | S none | 13 | [DAT-PASM/loader\_demo][49] |
| `NOT` | S register | 10 | [DAT-PASM/Spin2\_debugger][1] |
| `NOT` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `NOT` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `NOT` | effect WZ | 2 | [ENCODING/pasm\_encoding\_wz][6] |
| `NOT` | effect none | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `ONES` |  | 13 | [DAT-PASM/spin2\_interpreter][4] |
| `ONES` | D register | 13 | [DAT-PASM/spin2\_interpreter][4] |
| `ONES` | S # | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `ONES` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `ONES` | S none | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `ONES` | S register | 4 | [LANG/d\_and\_optional\_s][3] |
| `ONES` | effect WC | 10 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `ONES` | effect WCZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `ONES` | effect WZ | 1 | [LANG/d\_and\_optional\_s][3] |
| `ONES` | effect none | 11 | [DAT-PASM/spin2\_interpreter][4] |
| `OR` |  | 44 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `OR` | D register | 44 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `OR` | S # | 24 | [DAT-PASM/Spin2\_debugger][1] |
| `OR` | S ## | 3 | [ENCODING/pasm\_encoding\_augs\_chain][50] |
| `OR` | S register | 32 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `OR` | effect WC | 6 | [ENCODING/pasm\_encoding\_conditional][23] |
| `OR` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OR` | effect WZ | 12 | [ENCODING/pasm\_encoding\_wz][6] |
| `OR` | effect none | 41 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `OUTC` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTC` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTC` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `OUTC` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTC` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTH` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTH` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTH` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `OUTH` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTH` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTH` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTL` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTL` | D # | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTL` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `OUTL` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTL` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTL` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTNC` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNC` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNC` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `OUTNC` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTNC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNC` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTNOT` |  | 7 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNOT` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNOT` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `OUTNOT` | D register | 5 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTNOT` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNOT` | effect none | 6 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTNZ` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNZ` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNZ` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `OUTNZ` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTNZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTNZ` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTRND` |  | 6 | [DAT-PASM/blink\_pasm][40] |
| `OUTRND` | D # | 4 | [DAT-PASM/blink\_pasm][40] |
| `OUTRND` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `OUTRND` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTRND` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTRND` | effect none | 5 | [DAT-PASM/blink\_pasm][40] |
| `OUTZ` |  | 3 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTZ` | D # | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTZ` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `OUTZ` | D register | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `OUTZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `OUTZ` | effect none | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `POLLATN` |  | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `POLLATN` | effect WC | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `POLLATN` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLATN` | effect WZ | 4 | [LANG/event\_polls\_and\_waits][51] |
| `POLLATN` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT1` |  | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `POLLCT1` | effect WC | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `POLLCT1` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT1` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT1` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT2` |  | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `POLLCT2` | effect WC | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `POLLCT2` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT2` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT2` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT3` |  | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `POLLCT3` | effect WC | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `POLLCT3` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT3` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLCT3` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLFBW` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLFBW` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLFBW` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLFBW` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLFBW` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLINT` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLINT` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLINT` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLINT` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLINT` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLPAT` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLPAT` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLPAT` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLPAT` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLPAT` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLQMT` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLQMT` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLQMT` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLQMT` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLQMT` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE1` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLSE1` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLSE1` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE1` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE1` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE2` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLSE2` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLSE2` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE2` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE2` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE3` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLSE3` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLSE3` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE3` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE3` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE4` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLSE4` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLSE4` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE4` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLSE4` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXFI` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLXFI` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLXFI` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXFI` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXFI` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXMT` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLXMT` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLXMT` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXMT` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXMT` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXRL` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLXRL` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLXRL` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXRL` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXRL` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXRO` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLXRO` | effect WC | 2 | [ENCODING/pasm\_instr\_event][18] |
| `POLLXRO` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXRO` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POLLXRO` | effect none | 1 | [LANG/event\_polls\_and\_waits][51] |
| `POP` |  | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `POP` | D register | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `POP` | effect WC | 1 | [LANG/push\_pop\_return][52] |
| `POP` | effect WCZ | 1 | [LANG/push\_pop\_return][52] |
| `POP` | effect WZ | 1 | [LANG/push\_pop\_return][52] |
| `POP` | effect none | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `POPA` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `POPA` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `POPA` | effect WC | 1 | [LANG/push\_pop\_return][52] |
| `POPA` | effect WCZ | 1 | [LANG/push\_pop\_return][52] |
| `POPA` | effect WZ | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `POPA` | effect none | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `POPB` |  | 3 | [COV/coverage\_003\_v44][22] |
| `POPB` | D register | 3 | [COV/coverage\_003\_v44][22] |
| `POPB` | effect WC | 1 | [LANG/push\_pop\_return][52] |
| `POPB` | effect WCZ | 1 | [LANG/push\_pop\_return][52] |
| `POPB` | effect WZ | 1 | [LANG/push\_pop\_return][52] |
| `POPB` | effect none | 2 | [COV/coverage\_003\_v44][22] |
| `PUSH` |  | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `PUSH` | D # | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `PUSH` | D ## | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `PUSH` | D register | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `PUSHA` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `PUSHA` | D # | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `PUSHA` | D ## | 1 | [LANG/push\_pop\_return][52] |
| `PUSHA` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `PUSHB` |  | 3 | [COV/coverage\_003\_v44][22] |
| `PUSHB` | D # | 1 | [COV/coverage\_003\_v44][22] |
| `PUSHB` | D ## | 1 | [LANG/push\_pop\_return][52] |
| `PUSHB` | D register | 2 | [COV/coverage\_003\_v44][22] |
| `QDIV` |  | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `QDIV` | D # | 1 | [LANG/cordic][53] |
| `QDIV` | D ## | 1 | [LANG/cordic][53] |
| `QDIV` | D register | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `QDIV` | S # | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `QDIV` | S ## | 1 | [LANG/cordic][53] |
| `QDIV` | S register | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `QEXP` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `QEXP` | D # | 1 | [LANG/d\_only\_operands][27] |
| `QEXP` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `QEXP` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `QFRAC` |  | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `QFRAC` | D # | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `QFRAC` | D ## | 1 | [LANG/cordic][53] |
| `QFRAC` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `QFRAC` | S # | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `QFRAC` | S ## | 1 | [LANG/cordic][53] |
| `QFRAC` | S register | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `QLOG` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `QLOG` | D # | 1 | [LANG/d\_only\_operands][27] |
| `QLOG` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `QLOG` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `QMUL` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `QMUL` | D # | 1 | [LANG/cordic][53] |
| `QMUL` | D ## | 1 | [LANG/cordic][53] |
| `QMUL` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `QMUL` | S # | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `QMUL` | S ## | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `QMUL` | S register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `QROTATE` |  | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `QROTATE` | D # | 1 | [LANG/cordic][53] |
| `QROTATE` | D ## | 1 | [LANG/cordic][53] |
| `QROTATE` | D register | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `QROTATE` | S # | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `QROTATE` | S ## | 1 | [LANG/cordic][53] |
| `QROTATE` | S register | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `QSQRT` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `QSQRT` | D # | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `QSQRT` | D ## | 1 | [LANG/cordic][53] |
| `QSQRT` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `QSQRT` | S # | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `QSQRT` | S ## | 1 | [LANG/cordic][53] |
| `QSQRT` | S register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `QVECTOR` |  | 5 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `QVECTOR` | D # | 1 | [LANG/cordic][53] |
| `QVECTOR` | D ## | 1 | [LANG/cordic][53] |
| `QVECTOR` | D register | 5 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `QVECTOR` | S # | 1 | [ENCODING/pasm\_instr\_cordic][43] |
| `QVECTOR` | S ## | 1 | [LANG/cordic][53] |
| `QVECTOR` | S register | 4 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `RCL` |  | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `RCL` | D register | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `RCL` | S # | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `RCL` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `RCL` | S register | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `RCL` | effect WC | 4 | [ENCODING/pasm\_encoding\_wc][15] |
| `RCL` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `RCL` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `RCL` | effect none | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `RCR` |  | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `RCR` | D register | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `RCR` | S # | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `RCR` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `RCR` | S register | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `RCR` | effect WC | 4 | [ENCODING/pasm\_encoding\_wc][15] |
| `RCR` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `RCR` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `RCR` | effect none | 7 | [DAT-PASM/spin2\_interpreter][4] |
| `RCZL` |  | 2 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `RCZL` | D register | 2 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `RCZL` | effect WC | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RCZL` | effect WCZ | 2 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `RCZL` | effect WZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RCZL` | effect none | 1 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `RCZR` |  | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `RCZR` | D register | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `RCZR` | effect WC | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RCZR` | effect WCZ | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `RCZR` | effect WZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RCZR` | effect none | 1 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `RDBYTE` |  | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `RDBYTE` | D register | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `RDBYTE` | S # | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDBYTE` | S ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDBYTE` | S pointer | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `RDBYTE` | S register | 25 | [DAT-PASM/Spin2\_debugger][1] |
| `RDBYTE` | effect WC | 1 | [EXT/spin2\_interpreter][26] |
| `RDBYTE` | effect WCZ | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDBYTE` | effect WZ | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `RDBYTE` | effect none | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `RDFAST` |  | 22 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `RDFAST` | D # | 20 | [DAT-PASM/flash\_loader][30] |
| `RDFAST` | D ## | 2 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `RDFAST` | D register | 1 | [ENCODING/pasm\_instr\_streamer][41] |
| `RDFAST` | S # | 2 | [DAT-PASM/flash\_loader][30] |
| `RDFAST` | S ## | 2 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `RDFAST` | S register | 19 | [DAT-PASM/fs\_inline\_pasm][39] |
| `RDLONG` |  | 42 | [COV/coverage\_003\_v44][22] |
| `RDLONG` | D register | 42 | [COV/coverage\_003\_v44][22] |
| `RDLONG` | S # | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `RDLONG` | S ## | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `RDLONG` | S pointer | 38 | [COV/coverage\_003\_v44][22] |
| `RDLONG` | S register | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `RDLONG` | effect WC | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDLONG` | effect WCZ | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDLONG` | effect WZ | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `RDLONG` | effect none | 41 | [COV/coverage\_003\_v44][22] |
| `RDLUT` |  | 15 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `RDLUT` | D register | 15 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `RDLUT` | S # | 2 | [DAT-PASM/gen\_acc\_dat\_rdlut\_imm\_range][56] |
| `RDLUT` | S ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDLUT` | S pointer | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `RDLUT` | S register | 13 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `RDLUT` | effect WC | 9 | [ENCODING/pasm\_instr\_lut][57] |
| `RDLUT` | effect WCZ | 1 | [ENCODING/pasm\_instr\_lut][57] |
| `RDLUT` | effect WZ | 1 | [ENCODING/pasm\_instr\_lut][57] |
| `RDLUT` | effect none | 15 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `RDPIN` |  | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `RDPIN` | D register | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `RDPIN` | S # | 3 | [DBG/debug\_test\_018b][58] |
| `RDPIN` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `RDPIN` | S register | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `RDPIN` | effect WC | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `RDPIN` | effect none | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `RDWORD` |  | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `RDWORD` | D register | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `RDWORD` | S # | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDWORD` | S ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDWORD` | S pointer | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `RDWORD` | S register | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `RDWORD` | effect WC | 1 | [LANG/hub\_and\_lut\_access][55] |
| `RDWORD` | effect WCZ | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `RDWORD` | effect WZ | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `RDWORD` | effect none | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `REP` |  | 45 | [DAT-PASM/Spin2\_debugger][1] |
| `REP` | D # | 31 | [DAT-PASM/Spin2\_debugger][1] |
| `REP` | D ## | 1 | [LANG/rep][59] |
| `REP` | D @label | 31 | [DAT-PASM/Spin2\_debugger][1] |
| `REP` | D register | 1 | [LANG/rep][59] |
| `REP` | S # | 40 | [DAT-PASM/Spin2\_debugger][1] |
| `REP` | S ## | 1 | [LANG/rep][59] |
| `REP` | S register | 21 | [DAT-PASM/Spin2\_debugger][1] |
| `RESI0` |  | 2 | [COV/coverage\_003\_v44][22] |
| `RESI1` |  | 2 | [COV/coverage\_003\_v44][22] |
| `RESI2` |  | 2 | [COV/coverage\_003\_v44][22] |
| `RESI3` |  | 2 | [COV/coverage\_003\_v44][22] |
| `RET` |  | 67 | [CON/const\_event][60] |
| `RET` | effect WC | 1 | [LANG/push\_pop\_return][52] |
| `RET` | effect WCZ | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `RET` | effect WZ | 1 | [LANG/push\_pop\_return][52] |
| `RET` | effect none | 66 | [CON/const\_event][60] |
| `RETA` |  | 6 | [COV/coverage\_003\_v44][22] |
| `RETA` | effect WC | 1 | [LANG/push\_pop\_return][52] |
| `RETA` | effect WCZ | 1 | [LANG/push\_pop\_return][52] |
| `RETA` | effect WZ | 1 | [LANG/push\_pop\_return][52] |
| `RETA` | effect none | 5 | [COV/coverage\_003\_v44][22] |
| `RETB` |  | 6 | [COV/coverage\_003\_v44][22] |
| `RETB` | effect WC | 1 | [LANG/push\_pop\_return][52] |
| `RETB` | effect WCZ | 1 | [LANG/push\_pop\_return][52] |
| `RETB` | effect WZ | 1 | [LANG/push\_pop\_return][52] |
| `RETB` | effect none | 5 | [COV/coverage\_003\_v44][22] |
| `RETI0` |  | 3 | [COV/coverage\_003\_v44][22] |
| `RETI1` |  | 11 | [COV/coverage\_003\_v44][22] |
| `RETI2` |  | 11 | [COV/coverage\_003\_v44][22] |
| `RETI3` |  | 11 | [COV/coverage\_003\_v44][22] |
| `REV` |  | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `REV` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `RFBYTE` |  | 6 | [DAT-PASM/fs\_inline\_pasm][39] |
| `RFBYTE` | D register | 6 | [DAT-PASM/fs\_inline\_pasm][39] |
| `RFBYTE` | effect WC | 1 | [ENCODING/pasm\_instr\_streamer][41] |
| `RFBYTE` | effect WCZ | 1 | [EXT/spin2\_interpreter][26] |
| `RFBYTE` | effect WZ | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `RFBYTE` | effect none | 6 | [DAT-PASM/fs\_inline\_pasm][39] |
| `RFLONG` |  | 11 | [DAT-PASM/flash\_loader][30] |
| `RFLONG` | D register | 11 | [DAT-PASM/flash\_loader][30] |
| `RFLONG` | effect WC | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `RFLONG` | effect WCZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RFLONG` | effect WZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RFLONG` | effect none | 10 | [DAT-PASM/flash\_loader][30] |
| `RFVAR` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `RFVAR` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `RFVAR` | effect WC | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `RFVAR` | effect WCZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RFVAR` | effect WZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RFVAR` | effect none | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `RFVARS` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `RFVARS` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `RFVARS` | effect WC | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `RFVARS` | effect WCZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RFVARS` | effect WZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RFVARS` | effect none | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `RFWORD` |  | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `RFWORD` | D register | 4 | [DAT-PASM/spin2\_interpreter][4] |
| `RFWORD` | effect WC | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `RFWORD` | effect WCZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RFWORD` | effect WZ | 1 | [LANG/rotate\_flags\_and\_fifo\_reads][54] |
| `RFWORD` | effect none | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `RGBEXP` |  | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `RGBEXP` | D register | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `RGBSQZ` |  | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `RGBSQZ` | D register | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROL` |  | 27 | [DAT-PASM/spin2\_interpreter][4] |
| `ROL` | D register | 27 | [DAT-PASM/spin2\_interpreter][4] |
| `ROL` | S # | 25 | [DAT-PASM/spin2\_interpreter][4] |
| `ROL` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ROL` | S register | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `ROL` | effect WC | 9 | [ENCODING/pasm\_encoding\_wc][15] |
| `ROL` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ROL` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `ROL` | effect none | 24 | [DAT-PASM/spin2\_interpreter][4] |
| `ROLBYTE` |  | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `ROLBYTE` | D register | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `ROLBYTE` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROLBYTE` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `ROLBYTE` | S none | 3 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `ROLBYTE` | S register | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `ROLNIB` |  | 4 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROLNIB` | D register | 4 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROLNIB` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROLNIB` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `ROLNIB` | S none | 1 | [LANG/nibbles\_bytes\_words][42] |
| `ROLNIB` | S register | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROLWORD` |  | 4 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROLWORD` | D register | 4 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROLWORD` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROLWORD` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `ROLWORD` | S none | 1 | [LANG/nibbles\_bytes\_words][42] |
| `ROLWORD` | S register | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `ROR` |  | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `ROR` | D register | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `ROR` | S # | 26 | [DAT-PASM/Spin2\_debugger][1] |
| `ROR` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ROR` | S register | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `ROR` | effect WC | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `ROR` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ROR` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `ROR` | effect none | 25 | [DAT-PASM/Spin2\_debugger][1] |
| `RQPIN` |  | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `RQPIN` | D register | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `RQPIN` | S # | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `RQPIN` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `RQPIN` | S register | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `RQPIN` | effect WC | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `RQPIN` | effect none | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `SAL` |  | 2 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `SAL` | D register | 2 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `SAL` | S # | 2 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `SAL` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SAL` | S register | 1 | [LANG/d\_and\_s\_operands][13] |
| `SAL` | effect WC | 1 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `SAL` | effect WCZ | 1 | [LANG/d\_and\_s\_operands][13] |
| `SAL` | effect WZ | 1 | [LANG/d\_and\_s\_operands][13] |
| `SAL` | effect none | 2 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `SAR` |  | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `SAR` | D register | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `SAR` | S # | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `SAR` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SAR` | S register | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `SAR` | effect WC | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `SAR` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SAR` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SAR` | effect none | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `SCA` |  | 4 | [COV/coverage\_003\_v44][22] |
| `SCA` | D register | 4 | [COV/coverage\_003\_v44][22] |
| `SCA` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SCA` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SCA` | S register | 3 | [COV/coverage\_003\_v44][22] |
| `SCA` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SCA` | effect none | 3 | [COV/coverage\_003\_v44][22] |
| `SCAS` |  | 4 | [COV/coverage\_003\_v44][22] |
| `SCAS` | D register | 4 | [COV/coverage\_003\_v44][22] |
| `SCAS` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SCAS` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SCAS` | S register | 3 | [COV/coverage\_003\_v44][22] |
| `SCAS` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SCAS` | effect none | 3 | [COV/coverage\_003\_v44][22] |
| `SETBYTE` |  | 23 | [DAT-PASM/Spin2\_debugger][1] |
| `SETBYTE` | D none | 3 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `SETBYTE` | D register | 21 | [DAT-PASM/Spin2\_debugger][1] |
| `SETBYTE` | S # | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `SETBYTE` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `SETBYTE` | S register | 22 | [DAT-PASM/Spin2\_debugger][1] |
| `SETCFRQ` |  | 10 | [ENCODING/pasm\_instr\_misc][33] |
| `SETCFRQ` | D # | 1 | [LANG/d\_only\_operands][27] |
| `SETCFRQ` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETCFRQ` | D register | 9 | [ENCODING/pasm\_instr\_misc][33] |
| `SETCI` |  | 10 | [ENCODING/pasm\_instr\_misc][33] |
| `SETCI` | D # | 1 | [LANG/d\_only\_operands][27] |
| `SETCI` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETCI` | D register | 9 | [ENCODING/pasm\_instr\_misc][33] |
| `SETCMOD` |  | 11 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SETCMOD` | D # | 2 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SETCMOD` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETCMOD` | D register | 9 | [ENCODING/pasm\_instr\_misc][33] |
| `SETCQ` |  | 10 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETCQ` | D # | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETCQ` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETCQ` | D register | 9 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETCY` |  | 10 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETCY` | D # | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETCY` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETCY` | D register | 9 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETD` |  | 24 | [DAT-PASM/Spin2\_debugger][1] |
| `SETD` | D register | 24 | [DAT-PASM/Spin2\_debugger][1] |
| `SETD` | S # | 21 | [DAT-PASM/Spin2\_debugger][1] |
| `SETD` | S ## | 8 | [LARGE/HUB75/demo\_hub75\_7seg][21] |
| `SETD` | S register | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `SETDACS` |  | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `SETDACS` | D # | 1 | [LANG/d\_only\_operands][27] |
| `SETDACS` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETDACS` | D register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `SETINT1` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `SETINT1` | D # | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETINT1` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETINT1` | D register | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETINT2` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `SETINT2` | D # | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETINT2` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETINT2` | D register | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETINT3` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `SETINT3` | D # | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETINT3` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETINT3` | D register | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETLUTS` |  | 2 | [ENCODING/pasm\_instr\_lut][57] |
| `SETLUTS` | D # | 1 | [ENCODING/pasm\_instr\_lut][57] |
| `SETLUTS` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETLUTS` | D register | 1 | [ENCODING/pasm\_instr\_lut][57] |
| `SETNIB` |  | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `SETNIB` | D none | 1 | [LANG/nibbles\_bytes\_words][42] |
| `SETNIB` | D register | 14 | [DAT-PASM/Spin2\_debugger][1] |
| `SETNIB` | S # | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SETNIB` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `SETNIB` | S register | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `SETPAT` |  | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `SETPAT` | D # | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `SETPAT` | D ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `SETPAT` | D register | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `SETPAT` | S # | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `SETPAT` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `SETPAT` | S register | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `SETPIV` |  | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `SETPIV` | D # | 1 | [LANG/d\_only\_operands][27] |
| `SETPIV` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETPIV` | D register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `SETPIX` |  | 2 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETPIX` | D # | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETPIX` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETPIX` | D register | 1 | [ENCODING/pasm\_instr\_pixel][14] |
| `SETQ` |  | 33 | [DAT-PASM/Spin2\_debugger][1] |
| `SETQ` | D # | 24 | [DAT-PASM/Spin2\_debugger][1] |
| `SETQ` | D ## | 10 | [DAT-PASM/Spin2\_debugger][1] |
| `SETQ` | D register | 22 | [DAT-PASM/Spin2\_debugger][1] |
| `SETQ2` |  | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `SETQ2` | D # | 15 | [DAT-PASM/flash\_loader][30] |
| `SETQ2` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETQ2` | D register | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `SETR` |  | 18 | [ENCODING/pasm\_instr\_misc][33] |
| `SETR` | D register | 18 | [ENCODING/pasm\_instr\_misc][33] |
| `SETR` | S # | 16 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `SETR` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SETR` | S register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `SETS` |  | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `SETS` | D register | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `SETS` | S # | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `SETS` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SETS` | S register | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `SETSCP` |  | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `SETSCP` | D # | 1 | [LANG/d\_only\_operands][27] |
| `SETSCP` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETSCP` | D register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `SETSE1` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE1` | D # | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE1` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETSE1` | D register | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE2` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE2` | D # | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE2` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETSE2` | D register | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE3` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE3` | D # | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE3` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETSE3` | D register | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE4` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE4` | D # | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETSE4` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SETSE4` | D register | 1 | [ENCODING/pasm\_instr\_event][18] |
| `SETWORD` |  | 15 | [DAT-PASM/flash\_loader][30] |
| `SETWORD` | D none | 1 | [LANG/nibbles\_bytes\_words][42] |
| `SETWORD` | D register | 15 | [DAT-PASM/flash\_loader][30] |
| `SETWORD` | S # | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SETWORD` | S ## | 1 | [LANG/nibbles\_bytes\_words][42] |
| `SETWORD` | S register | 14 | [DAT-PASM/flash\_loader][30] |
| `SETXFRQ` |  | 13 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SETXFRQ` | D # | 1 | [LANG/d\_only\_operands][27] |
| `SETXFRQ` | D ## | 2 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SETXFRQ` | D register | 11 | [DAT-PASM/flash\_loader][30] |
| `SEUSSF` |  | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `SEUSSF` | D register | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `SEUSSR` |  | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SEUSSR` | D register | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SHL` |  | 49 | [DAT-PASM/Spin2\_debugger][1] |
| `SHL` | D register | 49 | [DAT-PASM/Spin2\_debugger][1] |
| `SHL` | S # | 45 | [DAT-PASM/Spin2\_debugger][1] |
| `SHL` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SHL` | S register | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `SHL` | effect WC | 20 | [DAT-PASM/fs\_inline\_pasm][39] |
| `SHL` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SHL` | effect WZ | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `SHL` | effect none | 43 | [DAT-PASM/Spin2\_debugger][1] |
| `SHR` |  | 36 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SHR` | D register | 36 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SHR` | S # | 34 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SHR` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SHR` | S register | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `SHR` | effect WC | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `SHR` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SHR` | effect WZ | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `SHR` | effect none | 33 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SIGNX` |  | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `SIGNX` | D register | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `SIGNX` | S # | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `SIGNX` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SIGNX` | S register | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `SIGNX` | effect WC | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `SIGNX` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SIGNX` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SIGNX` | effect none | 9 | [DAT-PASM/Spin2\_debugger][1] |
| `SKIP` |  | 10 | [DAT-PASM/flash\_loader][30] |
| `SKIP` | D # | 10 | [DAT-PASM/flash\_loader][30] |
| `SKIP` | D ## | 1 | [DAT-PASM/spin2\_interpreter][4] |
| `SKIP` | D register | 1 | [EXT/spin2\_interpreter][26] |
| `SKIPF` |  | 10 | [ENCODING/pasm\_encoding\_branch][28] |
| `SKIPF` | D # | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `SKIPF` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `SKIPF` | D register | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `SPLITB` |  | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SPLITB` | D register | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SPLITW` |  | 11 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SPLITW` | D register | 11 | [ENCODING/pasm\_encoding\_immediate][2] |
| `STALLI` |  | 10 | [ENCODING/pasm\_instr\_event][18] |
| `SUB` |  | 40 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SUB` | D register | 40 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SUB` | S # | 31 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SUB` | S ## | 9 | [ENCODING/pasm\_encoding\_augs\_chain][50] |
| `SUB` | S register | 32 | [DAT-PASM/Spin2\_debugger][1] |
| `SUB` | effect WC | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `SUB` | effect WCZ | 4 | [DAT-PASM/flash\_loader][30] |
| `SUB` | effect WZ | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `SUB` | effect none | 34 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `SUBR` |  | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `SUBR` | D register | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `SUBR` | S # | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `SUBR` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUBR` | S register | 14 | [DAT-PASM/spin2\_interpreter][4] |
| `SUBR` | effect WC | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUBR` | effect WCZ | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `SUBR` | effect WZ | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUBR` | effect none | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `SUBS` |  | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `SUBS` | D register | 12 | [DAT-PASM/spin2\_interpreter][4] |
| `SUBS` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUBS` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUBS` | S register | 11 | [DAT-PASM/spin2\_interpreter][4] |
| `SUBS` | effect WC | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `SUBS` | effect WCZ | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `SUBS` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SUBS` | effect none | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUBSX` |  | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUBSX` | D register | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUBSX` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUBSX` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUBSX` | S register | 5 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUBSX` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `SUBSX` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SUBSX` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SUBSX` | effect none | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUBX` |  | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `SUBX` | D register | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `SUBX` | S # | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `SUBX` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUBX` | S register | 10 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUBX` | effect WC | 3 | [ENCODING/pasm\_encoding\_wc][15] |
| `SUBX` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SUBX` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SUBX` | effect none | 10 | [DAT-PASM/Spin2\_debugger][1] |
| `SUMC` |  | 8 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMC` | D register | 8 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMC` | S # | 4 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMC` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUMC` | S register | 4 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMC` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `SUMC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SUMC` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SUMC` | effect none | 5 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMNC` |  | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMNC` | D register | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMNC` | S # | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMNC` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUMNC` | S register | 4 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMNC` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `SUMNC` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SUMNC` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SUMNC` | effect none | 3 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMNZ` |  | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `SUMNZ` | D register | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `SUMNZ` | S # | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMNZ` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUMNZ` | S register | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `SUMNZ` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `SUMNZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SUMNZ` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SUMNZ` | effect none | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `SUMZ` |  | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `SUMZ` | D register | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `SUMZ` | S # | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `SUMZ` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `SUMZ` | S register | 6 | [DAT-PASM/spin2\_interpreter][4] |
| `SUMZ` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `SUMZ` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `SUMZ` | effect WZ | 1 | [ENCODING/pasm\_encoding\_wz][6] |
| `SUMZ` | effect none | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `TEST` |  | 26 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `TEST` | D register | 26 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `TEST` | S # | 20 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `TEST` | S ## | 1 | [LANG/d\_and\_optional\_s][3] |
| `TEST` | S none | 10 | [DAT-PASM/spin2\_interpreter][4] |
| `TEST` | S register | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `TEST` | effect WC | 12 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `TEST` | effect WCZ | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `TEST` | effect WZ | 20 | [DAT-PASM/Spin2\_debugger][1] |
| `TEST` | effect none | 3 | [ENCODING/pasm\_encoding\_conditional][23] |
| `TESTB` |  | 41 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTB` | D register | 41 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTB` | S # | 36 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTB` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `TESTB` | S register | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTB` | effect ANDC | 4 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `TESTB` | effect ANDZ | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `TESTB` | effect ORC | 4 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `TESTB` | effect ORZ | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `TESTB` | effect WC | 39 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTB` | effect WZ | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTB` | effect XORC | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `TESTB` | effect XORZ | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `TESTBN` |  | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTBN` | D register | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTBN` | S # | 19 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTBN` | S ## | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `TESTBN` | S register | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `TESTBN` | effect ANDC | 3 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `TESTBN` | effect ANDZ | 1 | [ENCODING/pasm\_instr\_rotate\_test][32] |
| `TESTBN` | effect ORC | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `TESTBN` | effect ORZ | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `TESTBN` | effect WC | 15 | [DAT-PASM/spin2\_interpreter][4] |
| `TESTBN` | effect WZ | 13 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTBN` | effect XORC | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `TESTBN` | effect XORZ | 1 | [LANG/bits\_and\_bit\_tests][25] |
| `TESTN` |  | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `TESTN` | D register | 6 | [ENCODING/pasm\_encoding\_immediate][2] |
| `TESTN` | S # | 1 | [ENCODING/pasm\_encoding\_immediate][2] |
| `TESTN` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `TESTN` | S register | 5 | [ENCODING/pasm\_encoding\_immediate][2] |
| `TESTN` | effect WC | 2 | [ENCODING/pasm\_encoding\_wc][15] |
| `TESTN` | effect WCZ | 2 | [ENCODING/pasm\_encoding\_wcz][5] |
| `TESTN` | effect WZ | 2 | [ENCODING/pasm\_encoding\_wz][6] |
| `TESTN` | effect none | 2 | [ENCODING/pasm\_encoding\_immediate][2] |
| `TESTP` |  | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTP` | D # | 6 | [DAT-PASM/flash\_loader][30] |
| `TESTP` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTP` | D register | 23 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTP` | effect ANDC | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTP` | effect ANDZ | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTP` | effect ORC | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTP` | effect ORZ | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTP` | effect WC | 28 | [DAT-PASM/Spin2\_debugger][1] |
| `TESTP` | effect WZ | 1 | [ENCODING/pasm\_instr\_pin][16] |
| `TESTP` | effect XORC | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTP` | effect XORZ | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTPN` |  | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `TESTPN` | D # | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTPN` | D ## | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTPN` | D register | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `TESTPN` | effect ANDC | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTPN` | effect ANDZ | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTPN` | effect ORC | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTPN` | effect ORZ | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTPN` | effect WC | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `TESTPN` | effect WZ | 2 | [ENCODING/pasm\_instr\_pin][16] |
| `TESTPN` | effect XORC | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TESTPN` | effect XORZ | 1 | [LANG/pins\_and\_pin\_tests][38] |
| `TJF` |  | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJF` | D register | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJF` | S # relative | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJF` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `TJF` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `TJNF` |  | 3 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJNF` | D register | 3 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJNF` | S # relative | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJNF` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `TJNF` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `TJNS` |  | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `TJNS` | D register | 4 | [DAT-PASM/Spin2\_debugger][1] |
| `TJNS` | S # relative | 3 | [DAT-PASM/Spin2\_debugger][1] |
| `TJNS` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `TJNS` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `TJNZ` |  | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `TJNZ` | D register | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `TJNZ` | S # relative | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `TJNZ` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `TJNZ` | S register | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJS` |  | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `TJS` | D register | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `TJS` | S # relative | 11 | [DAT-PASM/Spin2\_debugger][1] |
| `TJS` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `TJS` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `TJV` |  | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJV` | D register | 2 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJV` | S # relative | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `TJV` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `TJV` | S register | 1 | [LANG/jumps\_and\_calls][29] |
| `TJZ` |  | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `TJZ` | D register | 7 | [DAT-PASM/Spin2\_debugger][1] |
| `TJZ` | S # relative | 6 | [DAT-PASM/Spin2\_debugger][1] |
| `TJZ` | S ## relative | 1 | [LANG/jumps\_and\_calls][29] |
| `TJZ` | S register | 1 | [ENCODING/pasm\_encoding\_branch][28] |
| `TRGINT1` |  | 1 | [ENCODING/pasm\_instr\_event][18] |
| `TRGINT2` |  | 1 | [ENCODING/pasm\_instr\_event][18] |
| `TRGINT3` |  | 1 | [ENCODING/pasm\_instr\_event][18] |
| `WAITATN` |  | 14 | [COV/coverage\_003\_v44][22] |
| `WAITATN` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITATN` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITATN` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITATN` | effect none | 14 | [COV/coverage\_003\_v44][22] |
| `WAITCT1` |  | 5 | [ENCODING/pasm\_encoding\_branch][28] |
| `WAITCT1` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT1` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT1` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT1` | effect none | 5 | [ENCODING/pasm\_encoding\_branch][28] |
| `WAITCT2` |  | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `WAITCT2` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT2` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT2` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT2` | effect none | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `WAITCT3` |  | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `WAITCT3` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT3` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT3` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITCT3` | effect none | 4 | [ENCODING/pasm\_encoding\_branch][28] |
| `WAITFBW` |  | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITFBW` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITFBW` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITFBW` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITFBW` | effect none | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITINT` |  | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITINT` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITINT` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITINT` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITINT` | effect none | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITPAT` |  | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITPAT` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITPAT` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITPAT` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITPAT` | effect none | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITSE1` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `WAITSE1` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE1` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE1` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE1` | effect none | 2 | [ENCODING/pasm\_instr\_event][18] |
| `WAITSE2` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `WAITSE2` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE2` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE2` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE2` | effect none | 2 | [ENCODING/pasm\_instr\_event][18] |
| `WAITSE3` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `WAITSE3` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE3` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE3` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE3` | effect none | 2 | [ENCODING/pasm\_instr\_event][18] |
| `WAITSE4` |  | 2 | [ENCODING/pasm\_instr\_event][18] |
| `WAITSE4` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE4` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE4` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITSE4` | effect none | 2 | [ENCODING/pasm\_instr\_event][18] |
| `WAITX` |  | 38 | [DAT-PASM/Spin2\_debugger][1] |
| `WAITX` | D # | 14 | [DAT-PASM/flash\_loader][30] |
| `WAITX` | D ## | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `WAITX` | D register | 23 | [DAT-PASM/Spin2\_debugger][1] |
| `WAITX` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITX` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITX` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITX` | effect none | 38 | [DAT-PASM/Spin2\_debugger][1] |
| `WAITXFI` |  | 6 | [DAT-PASM/flash\_loader][30] |
| `WAITXFI` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXFI` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXFI` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXFI` | effect none | 6 | [DAT-PASM/flash\_loader][30] |
| `WAITXMT` |  | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITXMT` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXMT` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXMT` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXMT` | effect none | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITXRL` |  | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITXRL` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXRL` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXRL` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXRL` | effect none | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITXRO` |  | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WAITXRO` | effect WC | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXRO` | effect WCZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXRO` | effect WZ | 1 | [LANG/event\_polls\_and\_waits][51] |
| `WAITXRO` | effect none | 3 | [ENCODING/pasm\_instr\_event][18] |
| `WFBYTE` |  | 5 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WFBYTE` | D # | 1 | [LANG/d\_only\_operands][27] |
| `WFBYTE` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `WFBYTE` | D register | 4 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WFLONG` |  | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `WFLONG` | D # | 1 | [LANG/d\_only\_operands][27] |
| `WFLONG` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `WFLONG` | D register | 1 | [ENCODING/pasm\_instr\_streamer][41] |
| `WFWORD` |  | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `WFWORD` | D # | 1 | [LANG/d\_only\_operands][27] |
| `WFWORD` | D ## | 1 | [LANG/d\_only\_operands][27] |
| `WFWORD` | D register | 1 | [ENCODING/pasm\_instr\_streamer][41] |
| `WMLONG` |  | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `WMLONG` | D register | 2 | [ENCODING/pasm\_instr\_misc][33] |
| `WMLONG` | S # | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WMLONG` | S ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WMLONG` | S pointer | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WMLONG` | S register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `WRBYTE` |  | 26 | [DAT-PASM/spin2\_interpreter][4] |
| `WRBYTE` | D # | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `WRBYTE` | D ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRBYTE` | D register | 26 | [DAT-PASM/spin2\_interpreter][4] |
| `WRBYTE` | S # | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRBYTE` | S ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRBYTE` | S pointer | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `WRBYTE` | S register | 23 | [DAT-PASM/spin2\_interpreter][4] |
| `WRC` |  | 13 | [DAT-PASM/spin2\_interpreter][4] |
| `WRC` | D register | 13 | [DAT-PASM/spin2\_interpreter][4] |
| `WRFAST` |  | 8 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRFAST` | D # | 6 | [DAT-PASM/flash\_loader][30] |
| `WRFAST` | D ## | 1 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRFAST` | D register | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `WRFAST` | S # | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `WRFAST` | S ## | 4 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRFAST` | S register | 4 | [DBG/debug\_test\_011b][61] |
| `WRLONG` |  | 38 | [DAT-PASM/Spin2\_debugger][1] |
| `WRLONG` | D # | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `WRLONG` | D ## | 5 | [DAT-PASM/spin2\_interpreter][4] |
| `WRLONG` | D register | 30 | [DAT-PASM/Spin2\_debugger][1] |
| `WRLONG` | S # | 4 | [DAT-PASM/flash\_loader][30] |
| `WRLONG` | S ## | 1 | [ENCODING/pasm\_encoding\_augs\_chain][50] |
| `WRLONG` | S pointer | 25 | [DAT-PASM/Spin2\_debugger][1] |
| `WRLONG` | S register | 27 | [DAT-PASM/Spin2\_debugger][1] |
| `WRLUT` |  | 13 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRLUT` | D # | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `WRLUT` | D ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRLUT` | D register | 13 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRLUT` | S # | 1 | [ENCODING/pasm\_instr\_lut][57] |
| `WRLUT` | S ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRLUT` | S pointer | 8 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][31] |
| `WRLUT` | S register | 5 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRNC` |  | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `WRNC` | D register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `WRNZ` |  | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `WRNZ` | D register | 1 | [ENCODING/pasm\_instr\_misc][33] |
| `WRPIN` |  | 39 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRPIN` | D # | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `WRPIN` | D ## | 21 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRPIN` | D register | 26 | [DAT-PASM/spin2\_interpreter][4] |
| `WRPIN` | S # | 8 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `WRPIN` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `WRPIN` | S register | 31 | [DAT-PASM/Spin2\_debugger][1] |
| `WRWORD` |  | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `WRWORD` | D # | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRWORD` | D ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRWORD` | D register | 9 | [DAT-PASM/spin2\_interpreter][4] |
| `WRWORD` | S # | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRWORD` | S ## | 1 | [LANG/hub\_and\_lut\_access][55] |
| `WRWORD` | S pointer | 8 | [DAT-PASM/spin2\_interpreter][4] |
| `WRWORD` | S register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `WRZ` |  | 10 | [ENCODING/pasm\_instr\_misc][33] |
| `WRZ` | D register | 10 | [ENCODING/pasm\_instr\_misc][33] |
| `WXPIN` |  | 22 | [DAT-PASM/Spin2\_debugger][1] |
| `WXPIN` | D # | 6 | [DAT-PASM/flash\_loader][30] |
| `WXPIN` | D ## | 3 | [DBG/debug\_test\_011b][61] |
| `WXPIN` | D register | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `WXPIN` | S # | 9 | [DAT-PASM/flash\_loader][30] |
| `WXPIN` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `WXPIN` | S register | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `WYPIN` |  | 18 | [DAT-PASM/Spin2\_debugger][1] |
| `WYPIN` | D # | 10 | [DAT-PASM/flash\_loader][30] |
| `WYPIN` | D ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `WYPIN` | D register | 15 | [DAT-PASM/Spin2\_debugger][1] |
| `WYPIN` | S # | 8 | [DAT-PASM/flash\_loader][30] |
| `WYPIN` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `WYPIN` | S register | 12 | [DAT-PASM/Spin2\_debugger][1] |
| `XCONT` |  | 12 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XCONT` | D # | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `XCONT` | D ## | 2 | [ENCODING/pasm\_instr\_streamer][41] |
| `XCONT` | D register | 11 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XCONT` | S # | 2 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XCONT` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `XCONT` | S register | 12 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XINIT` |  | 6 | [DAT-PASM/flash\_loader][30] |
| `XINIT` | D # | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `XINIT` | D ## | 3 | [DBG/debug\_test\_011b][61] |
| `XINIT` | D register | 4 | [DAT-PASM/flash\_loader][30] |
| `XINIT` | S # | 4 | [DAT-PASM/flash\_loader][30] |
| `XINIT` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `XINIT` | S register | 5 | [DAT-PASM/flash\_loader][30] |
| `XOR` |  | 28 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XOR` | D register | 28 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XOR` | S # | 10 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XOR` | S ## | 1 | [ENCODING/pasm\_encoding\_augs\_chain][50] |
| `XOR` | S register | 26 | [DAT-PASM/spin2\_interpreter][4] |
| `XOR` | effect WC | 1 | [ENCODING/pasm\_encoding\_wc][15] |
| `XOR` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `XOR` | effect WZ | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `XOR` | effect none | 25 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XORO32` |  | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `XORO32` | D register | 3 | [DAT-PASM/spin2\_interpreter][4] |
| `XSTOP` |  | 2 | [COV/coverage\_003\_v44][22] |
| `XZERO` |  | 11 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XZERO` | D # | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `XZERO` | D ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `XZERO` | D register | 11 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `XZERO` | S # | 1 | [ENCODING/pasm\_instr\_streamer][41] |
| `XZERO` | S ## | 1 | [LANG/streamer\_and\_pin\_commands][17] |
| `XZERO` | S register | 11 | [DAT-PASM/HDMI\_Spiral\_Demo\_800\_x\_480][9] |
| `ZEROX` |  | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `ZEROX` | D register | 17 | [DAT-PASM/Spin2\_debugger][1] |
| `ZEROX` | S # | 16 | [DAT-PASM/Spin2\_debugger][1] |
| `ZEROX` | S ## | 1 | [LANG/d\_and\_s\_operands][13] |
| `ZEROX` | S register | 5 | [DAT-PASM/Spin2\_debugger][1] |
| `ZEROX` | effect WC | 2 | [DAT-PASM/spin2\_interpreter][4] |
| `ZEROX` | effect WCZ | 1 | [ENCODING/pasm\_encoding\_wcz][5] |
| `ZEROX` | effect WZ | 11 | [DAT-PASM/spin2\_interpreter][4] |
| `ZEROX` | effect none | 14 | [DAT-PASM/Spin2\_debugger][1] |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/Spin2_debugger.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_encoding_immediate.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/d_and_optional_s.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/spin2_interpreter.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_encoding_wcz.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_encoding_wz.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/COV-tests/coverage_001.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/pnut-ts-augs-cond.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/HDMI_Spiral_Demo_800_x_480.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_encoding_regexpr.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_counter.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-VER-tests/Spin2_v51_misc.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/d_and_s_operands.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_pixel.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_encoding_wc.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_pin.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/streamer_and_pin_commands.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_event.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/alt.spin2
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_alt.spin2
[21]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LARGE-tests/HUB75/demo_hub75_7seg.spin2
[22]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/COV-tests/coverage_003_v44.spin2
[23]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_encoding_conditional.spin2
[24]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/COV-tests/coverage_pasmonly_001.spin2
[25]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/bits_and_bit_tests.spin2
[26]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/EXT-tests/spin2_interpreter.spin2
[27]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/d_only_operands.spin2
[28]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_encoding_branch.spin2
[29]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/jumps_and_calls.spin2
[30]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/flash_loader.spin2
[31]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LARGE-tests/BLDC-Motor-drv/demo_dual_motor_rc_hdmi.spin2
[32]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_rotate_test.spin2
[33]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_misc.spin2
[34]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/COV-tests/debug_test_003.spin2
[35]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/debug_forms_pasm2.spin2
[36]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DBG-tests/debug_test_004.spin2
[37]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-VER-tests/Spin2_v50_step.spin2
[38]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/pins_and_pin_tests.spin2
[39]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/fs_inline_pasm.spin2
[40]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/blink_pasm.spin2
[41]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_streamer.spin2
[42]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/nibbles_bytes_words.spin2
[43]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_cordic.spin2
[44]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_jump.spin2
[45]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/event_jumps.spin2
[46]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/CON-tests/const_modcz.spin2
[47]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LARGE-tests/PnlLtMeas/isp_hub75_display.spin2
[48]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_signed_mux.spin2
[49]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/loader_demo.spin2
[50]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_encoding_augs_chain.spin2
[51]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/event_polls_and_waits.spin2
[52]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/push_pop_return.spin2
[53]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/cordic.spin2
[54]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/rotate_flags_and_fifo_reads.spin2
[55]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/hub_and_lut_access.spin2
[56]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DAT-PASM-tests/gen_acc_dat_rdlut_imm_range.spin2
[57]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/ENCODING-tests/pasm_instr_lut.spin2
[58]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DBG-tests/debug_test_018b.spin2
[59]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/LANG-tests/rep.spin2
[60]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/CON-tests/const_event.spin2
[61]: https://github.com/ironsheep/PNut-Fusion/blob/v0.5.1/testdata/p2/DBG-tests/debug_test_011b.spin2
