# Coverage of the P2 language: Error messages, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

228 of 228 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Message | Cases | One case | Since 0.4.1 |
| --- | ---: | --- | --- |
| "&#36;" (DAT origin) is only allowed in DAT blocks | 1 | [EXCEPT/gen\_err\_c\_dioa][1] |  |
| "&#36;&#36;" (DITTO index) is only allowed within a DITTO block, inside a DAT block | 1 | [EXCEPT/gen\_err\_c\_diioa][2] |  |
| "}" must be preceeded by "{" to form a comment | 3 | [EXCEPT-debug/debug\_gen\_exc\_dbg\_tick\_brace\_t4][3] |  |
| "…" requires {Spin2\_v…} or later | 9 | [EXCEPT/gen\_err\_b\_requires\_version][4] |  |
| @ is not allowed for bitfields, use ^@ to get field pointer | 1 | [EXCEPT/gen\_err\_c\_ainafbf][5] |  |
| @"string"/STRING/LSTRING data cannot exceed 254 bytes | 3 | [EXCEPT/gen\_err\_c\_sdcx\_m520][6] |  |
| @register is not allowed, use ^@ to get field pointer | 1 | [EXCEPT/gen\_err\_c\_arina][7] |  |
| ALIGNW/ALIGNL not allowed within inline assembly code | 1 | [EXCEPT/gen\_err\_d\_aanawiac][8] |  |
| Address must not exceed &#36;FFFFF | 2 | [EXCEPT/gen\_err\_d\_amnex\_m000][9] |  |
| BYTE/WORD/LONG data cannot exceed 255 bytes | 1 | [EXCEPT/gen\_err\_c\_bwldcx][10] |  |
| BYTEFIT values must range from -&#36;80 to &#36;FF | 1 | [EXCEPT/gen\_err\_d\_bmbft][11] |  |
| Bit number exceeds BYTE/WORD/LONG boundary | 2 | [EXCEPT/gen\_err\_b2\_bnebwlb\_m680][12] |  |
| Bitfields are only allowed for BYTE/WORD/LONG members | 1 | [EXCEPT/gen\_err\_b2\_bfaoa][13] |  |
| Block designator must be in first column | 1 | [EXCEPT/gen\_err\_b\_bdmbifc][14] |  |
| CASE\_FAST block exceeds 64KB | 1 | [EXCEPT/gen\_err\_b\_cfbex][15] |  |
| CASE\_FAST index is not unique | 1 | [EXCEPT/gen\_err\_b\_cfiinu][16] |  |
| CASE\_FAST values must be within 255 of each other | 1 | [EXCEPT/gen\_err\_b\_cfvmbw][17] |  |
| CLKMODE\_ and CLKFREQ\_ cannot be declared, since they are set by the compiler | 1 | [EXCEPT/gen\_err\_e\_cccbd][18] |  |
| Cannot find … | 1 | [MULTI-ERROR/two\_missing\_objects][19] |  |
| Child Object exceeds 24576KB | 1 | [EXCEPT/gen\_err\_f\_child\_object\_m490][20] |  |
| Cog address exceeds &#36;400 limit | 2 | [EXCEPT/gen\_err\_d\_caexl\_m120][21] |  |
| Cog address exceeds FIT limit | 1 | [EXCEPT/gen\_err\_d\_caefl][22] |  |
| Cog address exceeds limit | 6 | [EXCEPT/gen\_err\_d\_cael\_m110][23] |  |
| Cog symbol must be long-aligned | 1 | [EXCEPT/gen\_err\_d\_csmbla][24] |  |
| Conflicting or deficient \_CLKFREQ/\_XTLFREQ/\_XINFREQ/\_RCFAST/\_RCSLOW symbols found | 1 | [EXCEPT/gen\_err\_e\_codcssf][25] |  |
| Constant exceeds 32 bits | 5 | [EXCEPT/gen\_err\_a\_ce32b][26] |  |
| Constant must be from 0 to 255 | 1 | [EXCEPT/gen\_err\_d\_cmbf0t255][27] |  |
| Constant must be from 0 to 511 | 2 | [EXCEPT/gen\_err\_c\_cmbf0t511\_m130][28] |  |
| Constant must be from 1 to 15 | 1 | [EXCEPT/gen\_err\_c\_cmbf1t15][29] |  |
| D register must be PA/PB/PTRA/PTRB | 5 | [EXCEPT/gen\_err\_d\_drmbpppp\_m160][30] |  |
| DAT file not found \[…\] (preload) | 1 | [LANG-EXCEPT/dat\_file\_missing][31] | new |
| DAT structure must be preceded by a symbol | 1 | [EXCEPT/gen\_err\_d\_dsmbpbas][32] |  |
| DAT structures can only be declared in ORGH mode | 1 | [EXCEPT/gen\_err\_d\_dscobd][33] |  |
| DEBUG data is too long | 5 | [EXCEPT-debug/debug\_gen\_err\_c\_dditl\_m150][34] |  |
| DEBUG mask bit-number must be 0..31 | 1 | [EXCEPT-debug/debug\_gen\_err\_c\_dmbmb][35] |  |
| DEBUG requires at least 10 MHz of crystal/external clocking | 1 | [LANG-EXCEPT/debug\_clock\_below\_10\_mhz][36] | new |
| DEBUG\_BAUD can only be defined as an integer constant | 1 | [EXCEPT/gen\_err\_e\_debugbaud][37] |  |
| DEBUG\_COGS can only be defined as an integer constant | 1 | [LANG-EXCEPT/debug\_cogs\_float][38] | new |
| DEBUG\_DELAY can only be defined as an integer constant | 1 | [LANG-EXCEPT/debug\_delay\_float][39] | new |
| DEBUG\_DISABLE can only be defined as an integer constant | 1 | [EXCEPT/gen\_err\_e\_ddcobd][40] |  |
| DEBUG\_MASK can only be defined as an integer constant | 1 | [EXCEPT/gen\_err\_e\_dmcobd][41] |  |
| DEBUG\_MASK symbol must be defined for DEBUG\[0..31\] usage | 1 | [EXCEPT-debug/debug\_gen\_err\_c\_dmmbd][42] |  |
| DEBUG\_PIN can only be defined as an integer constant | 1 | [EXCEPT/gen\_err\_e\_debugpin][43] |  |
| DEBUG\_PIN\_RX can only be defined as an integer constant | 1 | [EXCEPT/gen\_err\_e\_debugprx][44] |  |
| DEBUG\_PIN\_TX can only be defined as an integer constant | 1 | [EXCEPT/gen\_err\_e\_debugptx][45] |  |
| DITTO count must be a positive integer or zero | 1 | [EXCEPT/gen\_err\_d\_dcmbapi][46] |  |
| DOWNLOAD\_BAUD can only be defined as an integer constant | 1 | [EXCEPT/gen\_err\_e\_downbaud][47] |  |
| Data structure-definitions limit exceeded | 1 | [EXCEPT/gen\_err\_b\_dsdle][48] |  |
| Divide by zero | 7 | [EXCEPT/gen\_err\_c\_dbz\_m141][49] |  |
| Division overflow | 1 | [EXCEPT/gen\_err\_c\_divo][50] |  |
| Empty string | 6 | [EXCEPT-debug/debug\_empty\_str][51] |  |
| Expected "#" | 1 | [EXCEPT/gen\_err\_c\_epound][52] |  |
| Expected "(" | 1 | [EXCEPT/gen\_err\_c\_eleft][53] |  |
| Expected "(" or "=" | 1 | [EXCEPT/gen\_err\_b\_eloe][54] |  |
| Expected ")" | 2 | [EXCEPT/gen\_err\_c\_eright\_m300][55] |  |
| Expected "," | 1 | [EXCEPT/gen\_err\_c\_ecomma][56] |  |
| Expected "," or ")" | 4 | [EXCEPT-debug/debug\_gen\_err\_b\_struct\_name\_runtime\_index\_debug][57] |  |
| Expected "," or end of line | 2 | [EXCEPT/gen\_err\_c\_ecoeol][58] |  |
| Expected "." | 1 | [EXCEPT/gen\_err\_c\_edot][59] |  |
| Expected ":" | 3 | [EXCEPT/gen\_err\_c\_ecolon\_case][60] |  |
| Expected ":=" | 1 | [EXCEPT/gen\_err\_c\_eassign][61] |  |
| Expected ":=", ":=:", "\~", or "\~\~" | 2 | [EXCEPT/gen\_err\_b\_struct\_name\_runtime\_index\_multi\_assign][62] |  |
| Expected "=" | 1 | [EXCEPT/gen\_err\_c\_eequal][63] |  |
| Expected "=", "\[" ",", or end of line | 2 | [EXCEPT/gen\_err\_b\_eelcoeol][64] |  |
| Expected "==" or "\<\>" | 1 | [EXCEPT/gen\_err\_c\_eeone][65] |  |
| Expected "?", ".", "(", "&#36;", "%", "#", or DEBUG command | 1 | [EXCEPT-debug/debug\_gen\_err\_c\_ebackcmd][66] |  |
| Expected "\[" | 1 | [EXCEPT/gen\_err\_c\_eleftb][67] |  |
| Expected "\]" | 2 | [EXCEPT/gen\_err\_c\_erightb\_m310][68] |  |
| Expected "\|" or end of line | 1 | [EXCEPT/gen\_err\_c\_epoeol][69] |  |
| Expected "}" | 5 | [EXCEPT-debug/debug\_gen\_exc\_dbg\_tick\_brace\_mid][70] |  |
| Expected "}}" | 2 | [EXCEPT/gen\_err\_a\_erbb][71] |  |
| Expected BYTE, WORD, LONG, or STRUCT name | 1 | [EXCEPT/gen\_err\_d\_ebwls][72] |  |
| Expected DITTO END | 3 | [EXCEPT/gen\_err\_d\_edend\_m260][73] |  |
| Expected END | 2 | [EXCEPT/gen\_err\_d\_eend\_m270][74] |  |
| Expected FROM | 1 | [EXCEPT/gen\_err\_c\_efrom][75] |  |
| Expected SEND data | 1 | [EXCEPT/gen\_err\_c\_esendd][76] |  |
| Expected STEP or end of line | 1 | [EXCEPT/gen\_err\_c\_esoeol][77] |  |
| Expected TO | 1 | [EXCEPT/gen\_err\_c\_eto][78] |  |
| Expected WC, WZ, ANDC, ANDZ, ORC, ORZ, XORC, or XORZ | 1 | [EXCEPT/gen\_err\_d\_ewaox][79] |  |
| Expected WC, WZ, or WCZ | 1 | [EXCEPT/gen\_err\_d\_ewcwzwcz][80] |  |
| Expected a DAT symbol | 1 | [EXCEPT/gen\_err\_c\_eads][81] |  |
| Expected a constant name | 1 | [EXCEPT/gen\_err\_c\_eacn][82] |  |
| Expected a constant, unary operator, or "(" | 5 | [EXCEPT/exception\_test\_008][83] |  |
| Expected a local symbol | 1 | [EXCEPT/gen\_err\_d\_eals][84] |  |
| Expected a method name | 3 | [EXCEPT/gen\_err\_c\_eamn\_m180][85] |  |
| Expected a method, object, or method pointer | 1 | [EXCEPT/gen\_err\_c\_eamomp][86] |  |
| Expected a method, object, or variable | 1 | [EXCEPT/gen\_err\_c\_eamoov][87] |  |
| Expected a register symbol | 2 | [EXCEPT/gen\_err\_c\_eregsym][88] |  |
| Expected a string character | 2 | [EXCEPT/gen\_err\_c\_esc\_m320][89] |  |
| Expected a string, variable, method, or object | 1 | [EXCEPT/gen\_err\_c\_easvmoo][90] |  |
| Expected a structure member name | 3 | [EXCEPT/gen\_err\_b2\_easmn\_bitfield][91] |  |
| Expected a structure name | 3 | [EXCEPT/gen\_err\_b\_easn\_m200][92] |  |
| Expected a symbol | 3 | [EXCEPT/gen\_err\_b2\_eas\_bitfield][93] |  |
| Expected a terminating quote | 1 | [EXCEPT/gen\_err\_a\_eatq][94] |  |
| Expected a unique STRUCT name | 1 | [EXCEPT/gen\_err\_b\_eausn][95] |  |
| Expected a unique constant name, "#", or STRUCT | 3 | [EXCEPT/gen\_err\_b\_eaucnpos\_dup][96] |  |
| Expected a unique method name | 1 | [EXCEPT/gen\_err\_b\_eaumn][97] |  |
| Expected a unique name, BYTE, WORD, LONG, or assembly instruction | 4 | [EXCEPT/gen\_err\_b\_dat\_line\_starts\_flex][98] |  |
| Expected a unique object name | 1 | [EXCEPT/gen\_err\_b\_eauon][99] |  |
| Expected a unique parameter name | 2 | [EXCEPT/gen\_err\_b\_eaupn\_m220][100] |  |
| Expected a unique result name | 2 | [EXCEPT/gen\_err\_b\_eaurn\_m230][101] |  |
| Expected a unique variable name | 1 | [EXCEPT/gen\_err\_b\_eauvn][102] |  |
| Expected a unique variable name, STRUCT name, BYTE, WORD, LONG, "^", ALIGNW, or ALIGNL | 3 | [EXCEPT/gen\_err\_b\_eauvnsa\_m240][103] |  |
| Expected a variable | 2 | [EXCEPT/gen\_err\_c\_eav\_m250][104] |  |
| Expected an assembly effect or end of line | 1 | [EXCEPT/gen\_err\_d\_eaaeoeol][105] |  |
| Expected an assembly instruction | 1 | [EXCEPT/gen\_err\_d\_eaasmi][106] |  |
| Expected an even number of parameters | 1 | [EXCEPT-debug/debug\_gen\_err\_c\_eaenop][107] |  |
| Expected an existing STRUCT name | 2 | [EXCEPT/gen\_err\_b\_eaesn\_m640][108] |  |
| Expected an expression term | 22 | [EXCEPT-debug/debug\_gen\_err\_c\_eaet\_m170][109] |  |
| Expected an instruction or variable | 3 | [EXCEPT/gen\_err\_c\_eaiov][110] |  |
| Expected an object constant, structure, or method | 4 | [EXCEPT/gen\_err\_c\_eaocsom][111] |  |
| Expected end of line | 6 | [EXCEPT/gen\_err\_b\_eeol\_struct\_name\_runtime\_index][112] |  |
| Expected instruction, directive, BYTE/WORD/LONG, or END | 1 | [EXCEPT/gen\_err\_d\_eidbwloe][113] |  |
| Expected integer constant or structure (for size) | 1 | [EXCEPT/gen\_err\_b\_eiconos][114] |  |
| Expected number of parameters exceeded | 2 | [EXCEPT/gen\_err\_b\_struct\_name\_runtime\_index\_whole\_read][115] |  |
| Expected pointer variable | 1 | [EXCEPT/gen\_err\_c\_eptr][116] |  |
| Expected pointer variable, "++", or "--" | 1 | [EXCEPT/gen\_err\_c\_eptrid][117] |  |
| Expression terms must return a single result | 1 | [EXCEPT/gen\_err\_c\_etmrasr][118] |  |
| FVAR/FVARS data is too big | 2 | [EXCEPT/fvars\_too\_big][119] |  |
| Filename too long | 1 | [EXCEPT/gen\_err\_b\_ftl][120] |  |
| Floating-point constant must be positive | 3 | [EXCEPT/gen\_err\_c\_fpcmbp\_log\_neg][121] |  |
| Floating-point constant must be within +/- 3.4e+38 | 3 | [EXCEPT/gen\_err\_a\_fpcmbw][122] |  |
| Floating-point not allowed in integer expression | 4 | [EXCEPT/gen\_err\_c\_fpnaiie][123] |  |
| Floating-point overflow | 8 | [EXCEPT/gen\_err\_c\_fpo\_exp\_pack][124] |  |
| For access via inline assembly, a local variable must be either a long, a structure, or a pointer, and be both within the first 16 longs and long-aligned | 2 | [EXCEPT/gen\_err\_c\_lvmb\_m450][125] |  |
| Hub address below &#36;400 limit | 1 | [EXCEPT/gen\_err\_d\_habxl][126] |  |
| Hub address cannot decrease | 1 | [EXCEPT/gen\_err\_d\_hacd][127] |  |
| Hub address exceeds &#36;100000 ceiling | 2 | [EXCEPT/gen\_err\_d\_haec\_m360][128] |  |
| Hub address exceeds FIT limit | 1 | [EXCEPT/gen\_err\_d\_haefl][129] |  |
| Hub address exceeds limit | 3 | [EXCEPT/exception\_test\_006][130] |  |
| Indexed structures cannot exceed &#36;FFFF bytes in size | 3 | [EXCEPT/gen\_err\_b\_iscexb\_m400][131] |  |
| Inline cog address exceeds &#36;11F limit | 2 | [EXCEPT/gen\_err\_d\_icaexl\_m380][132] |  |
| Instance count cannot be less than 1 | 2 | [EXCEPT/gen\_err\_b\_iccbl][133] |  |
| Instance count cannot exceed &#36;10000 | 1 | [EXCEPT/gen\_err\_b\_icce][134] |  |
| Integer not allowed in floating-point expression | 1 | [EXCEPT/gen\_err\_c\_inaifpe][135] |  |
| Integer operator not allowed in floating-point expression | 1 | [EXCEPT/gen\_err\_c\_ionaifpe][136] |  |
| Invalid double-binary number | 3 | [EXCEPT/gen\_err\_a\_idbn][137] |  |
| Invalid escape character | 2 | [EXCEPT/gen\_err\_c\_iec\_m390][138] |  |
| Invalid filename character | 1 | [EXCEPT/gen\_err\_b\_ifc][139] |  |
| Invalid filename, use "FilenameInQuotes" | 1 | [EXCEPT/gen\_err\_b\_ifufiq][140] |  |
| Invalid filename: "…" is a preprocessor symbol (from -D or #pragma exportdef); such symbols carry presence only and cannot be used as a value here -- use a quoted filename | 1 | [EXCEPT/gen\_err\_b\_exportdef\_filename][141] |  |
| LSTRING characters must range from 0 to 255 | 1 | [EXCEPT/gen\_err\_c\_lscmrf][142] |  |
| Limit of 1024 OBJ instances exceeded | 2 | [EXCEPT/gen\_err\_b\_loxoie][143] |  |
| Limit of 1024 PUB/PRI methods exceeded | 1 | [EXCEPT/gen\_err\_b\_loxppme][144] |  |
| Limit of 10k DAT symbols exceeded | 1 | [EXCEPT/gen\_err\_d\_loxdse][145] |  |
| Limit of 127 parameters exceeded | 2 | [EXCEPT/gen\_err\_b\_loxpe\_m430][146] |  |
| Limit of 15 results exceeded | 2 | [EXCEPT/gen\_err\_b\_loxre\_m440][147] |  |
| Limit of 256 CASE elements exceeded | 1 | [EXCEPT/gen\_err\_b\_loxcase][148] |  |
| Limit of 256 CASE\_FAST elements exceeded | 1 | [EXCEPT/gen\_err\_b\_loxcasef][149] |  |
| Limit of 256 ELSEIF/ELSEIFNOTs exceeded | 1 | [EXCEPT/gen\_err\_b\_loxee][150] |  |
| Limit of 3 runtime structure index expressions exceeded | 1 | [EXCEPT/gen\_err\_b\_loxrs][151] |  |
| Limit of 32 unique objects exceeded | 1 | [EXCEPT/gen\_err\_b\_loxuoe][152] |  |
| Limit of 4096 data structure definitions exceeded | 2 | [EXCEPT/gen\_err\_b\_loxdsde\_m621][153] |  |
| Limit of 64KB of local variables exceeded | 1 | [EXCEPT/gen\_err\_b\_loxlve][154] |  |
| Lower bit number cannot exceed upper bit number | 1 | [EXCEPT/gen\_err\_b2\_lbnceubn][155] |  |
| Method pointers must be long variables without bitfields | 1 | [EXCEPT/gen\_err\_c\_mpmblv][156] |  |
| NEXT/QUIT is not sufficiently nested within REPEAT block(s) | 1 | [EXCEPT/gen\_err\_b\_nqinsn][157] |  |
| NEXT/QUIT level must be from 1 to 15 | 1 | [EXCEPT/gen\_err\_b\_nqlcmb][158] |  |
| NOP cannot have a condition or \_RET\_ | 1 | [EXCEPT/gen\_err\_d\_nchcor][159] |  |
| No PUB method or DAT block found | 1 | [EXCEPT/exception\_test\_010][160] |  |
| No cases encountered | 2 | [EXCEPT/gen\_err\_b\_nce\_m460][161] |  |
| No more than 4 characters can be packed into a long | 1 | [EXCEPT/gen\_err\_a\_nmt4c][162] |  |
| OBJ data exceeds 24576k limit | 1 | [EXCEPT/gen\_err\_f\_obj\_data\_m691][163] |  |
| OFFSETOF() is only allowed in DAT, VAR, PUB, and PRI blocks | 1 | [EXCEPT/gen\_err\_c\_ooioa][164] |  |
| ORG not allowed within a DITTO block | 1 | [EXCEPT/gen\_err\_d\_onawads][165] |  |
| ORG not allowed within inline assembly code | 1 | [EXCEPT/gen\_err\_d\_onawiac][166] |  |
| ORGF is not allowed in ORGH mode | 1 | [EXCEPT/gen\_err\_d\_oinaiom][167] |  |
| ORGH inline block exceeds &#36;FFFF longs (including the added RET instruction) | 1 | [EXCEPT/gen\_err\_d\_isil][168] |  |
| ORGH not allowed within a DITTO block | 1 | [EXCEPT/gen\_err\_d\_ohnawads][169] |  |
| ORGH not allowed within inline assembly code | 1 | [EXCEPT/gen\_err\_d\_ohnawiac][170] |  |
| OTHER must be last case | 2 | [EXCEPT/gen\_err\_b\_omblc\_m470][171] |  |
| Object count must be from 1 to 255 | 2 | [EXCEPT/gen\_err\_b\_ocmbf1tx][172] |  |
| Object index is not allowed before constants and structures | 1 | [EXCEPT/gen\_err\_c\_oiina][173] |  |
| Object nesting exceeds 16 levels - illegal circular reference may exist | 1 | [EXCEPT/gen\_err\_b\_object\_nesting][174] |  |
| Only @ operator can be applied to a structure | 1 | [EXCEPT/gen\_err\_b\_oaocbats][175] |  |
| Open string | 1 | [EXCEPT-debug/debug\_gen\_err\_c\_os][176] |  |
| Origin already exceeds target | 1 | [EXCEPT/gen\_err\_d\_oaet][177] |  |
| PLL settings could not be achieved per \_CLKFREQ | 1 | [EXCEPT/gen\_err\_e\_pllscnba][178] |  |
| PTRA/PTRB index constant must range from -32 to 31 | 1 | [EXCEPT/gen\_err\_d\_picmr6b][179] |  |
| PTRA/PTRB index constant must range from 1 to 16 | 1 | [EXCEPT/gen\_err\_d\_picmr116][180] |  |
| PUB/CON list overflow | 1 | [EXCEPT/gen\_err\_f\_pclo][181] |  |
| Pins must belong to the same port | 1 | [EXCEPT/gen\_err\_c\_pmbttsp][182] |  |
| Pointers cannot be arrays | 2 | [EXCEPT/gen\_err\_b\_pcba\_m480][183] |  |
| Program exceeds 24576KB | 1 | [EXCEPT/gen\_err\_f\_image\_m491][184] |  |
| Program requirement exceeds 512KB hub RAM by … bytes | 1 | [EXCEPT/gen\_err\_f\_hub\_ram][185] |  |
| RECV() can be used only as a term and \\RECV() is not allowed | 1 | [EXCEPT/gen\_err\_c\_recvcbu][186] |  |
| REP block end is out of alignment | 1 | [EXCEPT/gen\_err\_d\_rbeiooa][187] |  |
| REP block end is out of range | 1 | [EXCEPT/gen\_err\_d\_rbeioor][188] |  |
| RES is not allowed in ORGH mode | 1 | [EXCEPT/gen\_err\_d\_rinaiom][189] |  |
| Register cannot exceed &#36;1FF | 1 | [EXCEPT/gen\_err\_d\_rcex][190] |  |
| Register is not allowed here | 1 | [EXCEPT/gen\_err\_c\_register\_in\_array\_size][191] |  |
| Register parameter cannot exceed &#36;3FF | 1 | [EXCEPT-debug/debug\_gen\_err\_c\_rpcx][192] |  |
| Relative address is not aligned with instruction | 2 | [EXCEPT/gen\_err\_d\_rainawi\_m500][193] |  |
| Relative address is out of range | 1 | [EXCEPT/gen\_err\_d\_raioor][194] |  |
| Relative addresses cannot cross between cog and hub domains | 1 | [EXCEPT/gen\_err\_d\_racc][195] |  |
| SEND parameter methods cannot return multiple values | 3 | [EXCEPT/gen\_err\_c\_spmcrmv\_m590][196] |  |
| SEND() can be used only as an instruction and \\SEND() is not allowed | 1 | [EXCEPT/gen\_err\_c\_sendcbu][197] |  |
| SIZEOF() is only allowed in DAT, VAR, PUB, and PRI blocks | 1 | [EXCEPT/gen\_err\_c\_soioa][198] |  |
| STRING characters must range from 1 to 255 | 2 | [EXCEPT/gen\_err\_c\_esc\_zero][199] |  |
| Selector must be 0 to 1 | 2 | [EXCEPT/gen\_err\_d\_smb0t1\_m550][200] |  |
| Selector must be 0 to 3 | 2 | [EXCEPT/gen\_err\_d\_smb0t3\_m560][201] |  |
| Selector must be 0 to 7 | 2 | [EXCEPT/gen\_err\_d\_smb0t7\_m570][202] |  |
| Structure does not contain this BYTE/WORD/LONG/STRUCT name | 1 | [EXCEPT/gen\_err\_b\_sdnctn\_m660][203] |  |
| Structure does not contain this name | 3 | [EXCEPT/gen\_err\_b\_sdnctn\_m661][204] |  |
| Structure exceeds hub range of &#36;FFFFF | 9 | [EXCEPT/gen\_err\_b\_sehr\_m530][205] |  |
| Structure index must be from 0 to &#36;FFFF | 2 | [EXCEPT/gen\_err\_b\_simbf\_m670][206] |  |
| Structures must be same size | 2 | [EXCEPT/gen\_err\_b\_smbss\_m580][207] |  |
| Structures transferred on the stack must not exceed 15 longs | 1 | [EXCEPT/gen\_err\_b\_stosmne][208] |  |
| Symbol exceeds 30 characters | 1 | [EXCEPT/symbol\_length\_test\_30max][209] |  |
| Symbol is already defined | 4 | [EXCEPT/gen\_err\_b\_siad\_m540][210] |  |
| This directive cannot be preceded by a symbol | 1 | [EXCEPT/gen\_err\_d\_tdcbpbas][211] |  |
| This effect is not allowed for this instruction | 1 | [EXCEPT/gen\_err\_d\_teinafti][212] |  |
| This instruction can only be used as an expression term, since it returns results | 1 | [EXCEPT/gen\_err\_c\_ticobu][213] |  |
| This method returns multiple result longs | 1 | [EXCEPT/gen\_err\_c\_tmrmr][214] |  |
| This method returns no results | 1 | [EXCEPT/gen\_err\_c\_tmrnr][215] |  |
| This operator cannot be used for assignment | 3 | [EXCEPT/gen\_err\_c\_tocbufa\_m610][216] |  |
| Too many object parameters | 1 | [EXCEPT/gen\_err\_b\_tmop][217] |  |
| Too much variable space is declared | 6 | [EXCEPT/gen\_err\_b\_tmvsid\_m600][218] |  |
| Unable to read DAT file \[…\] | 1 | [LANG-EXCEPT/dat\_file\_unreadable][219] | new |
| Undefined symbol | 8 | [EXCEPT/gen\_err\_c\_us][220] |  |
| Unrecognized character | 1 | [EXCEPT/gen\_err\_a\_uc][221] |  |
| Variable needs an operator | 2 | [EXCEPT/gen\_err\_b\_struct\_name\_runtime\_index\_assign][222] |  |
| WORDFIT values must range from -&#36;8000 to &#36;FFFF | 1 | [EXCEPT/gen\_err\_d\_wmbft][223] |  |
| \_AUTOCLK can only be defined as an integer constant | 1 | [LANG-EXCEPT/autoclk\_float][224] | new |
| \_CLKFREQ must be from 3\_333\_333 to 500\_000\_000 | 1 | [EXCEPT/gen\_err\_e\_clkfreq\_range][225] |  |
| \_CLKFREQ, \_XTLFREQ, \_XINFREQ, \_ERRFREQ, \_RCFAST, \_RCSLOW can only be defined as integer constants | 1 | [EXCEPT/gen\_err\_e\_cfcobd][226] |  |
| \_XINFREQ must be from 250\_000 to 500\_000\_000 | 1 | [EXCEPT/gen\_err\_e\_xinfreq\_range][227] |  |
| … is a PASM file and cannot be used as a Spin2 object | 1 | [EXCEPT/gen\_err\_b\_pasm\_object][228] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_dioa.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_diioa.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_exc_dbg_tick_brace_t4.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_requires_version.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_ainafbf.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_sdcx_m520.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_arina.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_aanawiac.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_amnex_m000.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_bwldcx.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_bmbft.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b2_bnebwlb_m680.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b2_bfaoa.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_bdmbifc.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_cfbex.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_cfiinu.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_cfvmbw.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_cccbd.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/MULTI-ERROR-tests/two_missing_objects
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_f_child_object_m490.spin2
[21]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_caexl_m120.spin2
[22]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_caefl.spin2
[23]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_cael_m110.spin2
[24]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_csmbla.spin2
[25]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_codcssf.spin2
[26]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_a_ce32b.spin2
[27]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_cmbf0t255.spin2
[28]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_cmbf0t511_m130.spin2
[29]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_cmbf1t15.spin2
[30]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_drmbpppp_m160.spin2
[31]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/dat_file_missing.spin2
[32]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_dsmbpbas.spin2
[33]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_dscobd.spin2
[34]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_c_dditl_m150.spin2
[35]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_c_dmbmb.spin2
[36]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/debug_clock_below_10_mhz.spin2
[37]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_debugbaud.spin2
[38]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/debug_cogs_float.spin2
[39]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/debug_delay_float.spin2
[40]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_ddcobd.spin2
[41]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_dmcobd.spin2
[42]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_c_dmmbd.spin2
[43]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_debugpin.spin2
[44]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_debugprx.spin2
[45]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_debugptx.spin2
[46]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_dcmbapi.spin2
[47]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_downbaud.spin2
[48]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_dsdle.spin2
[49]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_dbz_m141.spin2
[50]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_divo.spin2
[51]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_empty_str.spin2
[52]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_epound.spin2
[53]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eleft.spin2
[54]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eloe.spin2
[55]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eright_m300.spin2
[56]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_ecomma.spin2
[57]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_b_struct_name_runtime_index_debug.spin2
[58]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_ecoeol.spin2
[59]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_edot.spin2
[60]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_ecolon_case.spin2
[61]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eassign.spin2
[62]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_struct_name_runtime_index_multi_assign.spin2
[63]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eequal.spin2
[64]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eelcoeol.spin2
[65]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eeone.spin2
[66]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_c_ebackcmd.spin2
[67]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eleftb.spin2
[68]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_erightb_m310.spin2
[69]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_epoeol.spin2
[70]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_exc_dbg_tick_brace_mid.spin2
[71]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_a_erbb.spin2
[72]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_ebwls.spin2
[73]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_edend_m260.spin2
[74]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_eend_m270.spin2
[75]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_efrom.spin2
[76]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_esendd.spin2
[77]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_esoeol.spin2
[78]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eto.spin2
[79]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_ewaox.spin2
[80]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_ewcwzwcz.spin2
[81]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eads.spin2
[82]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eacn.spin2
[83]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/exception_test_008.spin2
[84]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_eals.spin2
[85]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eamn_m180.spin2
[86]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eamomp.spin2
[87]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eamoov.spin2
[88]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eregsym.spin2
[89]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_esc_m320.spin2
[90]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_easvmoo.spin2
[91]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b2_easmn_bitfield.spin2
[92]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_easn_m200.spin2
[93]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b2_eas_bitfield.spin2
[94]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_a_eatq.spin2
[95]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eausn.spin2
[96]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eaucnpos_dup.spin2
[97]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eaumn.spin2
[98]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_dat_line_starts_flex.spin2
[99]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eauon.spin2
[100]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eaupn_m220.spin2
[101]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eaurn_m230.spin2
[102]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eauvn.spin2
[103]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eauvnsa_m240.spin2
[104]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eav_m250.spin2
[105]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_eaaeoeol.spin2
[106]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_eaasmi.spin2
[107]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_c_eaenop.spin2
[108]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eaesn_m640.spin2
[109]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_c_eaet_m170.spin2
[110]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eaiov.spin2
[111]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eaocsom.spin2
[112]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eeol_struct_name_runtime_index.spin2
[113]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_eidbwloe.spin2
[114]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_eiconos.spin2
[115]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_struct_name_runtime_index_whole_read.spin2
[116]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eptr.spin2
[117]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_eptrid.spin2
[118]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_etmrasr.spin2
[119]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/fvars_too_big.spin2
[120]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_ftl.spin2
[121]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_fpcmbp_log_neg.spin2
[122]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_a_fpcmbw.spin2
[123]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_fpnaiie.spin2
[124]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_fpo_exp_pack.spin2
[125]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_lvmb_m450.spin2
[126]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_habxl.spin2
[127]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_hacd.spin2
[128]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_haec_m360.spin2
[129]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_haefl.spin2
[130]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/exception_test_006.spin2
[131]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_iscexb_m400.spin2
[132]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_icaexl_m380.spin2
[133]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_iccbl.spin2
[134]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_icce.spin2
[135]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_inaifpe.spin2
[136]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_ionaifpe.spin2
[137]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_a_idbn.spin2
[138]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_iec_m390.spin2
[139]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_ifc.spin2
[140]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_ifufiq.spin2
[141]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_exportdef_filename.spin2
[142]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_lscmrf.spin2
[143]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxoie.spin2
[144]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxppme.spin2
[145]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_loxdse.spin2
[146]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxpe_m430.spin2
[147]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxre_m440.spin2
[148]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxcase.spin2
[149]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxcasef.spin2
[150]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxee.spin2
[151]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxrs.spin2
[152]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxuoe.spin2
[153]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxdsde_m621.spin2
[154]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_loxlve.spin2
[155]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b2_lbnceubn.spin2
[156]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_mpmblv.spin2
[157]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_nqinsn.spin2
[158]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_nqlcmb.spin2
[159]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_nchcor.spin2
[160]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/exception_test_010.spin2
[161]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_nce_m460.spin2
[162]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_a_nmt4c.spin2
[163]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_f_obj_data_m691.spin2
[164]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_ooioa.spin2
[165]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_onawads.spin2
[166]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_onawiac.spin2
[167]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_oinaiom.spin2
[168]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_isil.spin2
[169]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_ohnawads.spin2
[170]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_ohnawiac.spin2
[171]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_omblc_m470.spin2
[172]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_ocmbf1tx.spin2
[173]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_oiina.spin2
[174]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_object_nesting.spin2
[175]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_oaocbats.spin2
[176]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_c_os.spin2
[177]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_oaet.spin2
[178]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_pllscnba.spin2
[179]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_picmr6b.spin2
[180]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_picmr116.spin2
[181]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_f_pclo.spin2
[182]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_pmbttsp.spin2
[183]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_pcba_m480.spin2
[184]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_f_image_m491.spin2
[185]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_f_hub_ram.spin2
[186]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_recvcbu.spin2
[187]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_rbeiooa.spin2
[188]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_rbeioor.spin2
[189]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_rinaiom.spin2
[190]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_rcex.spin2
[191]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_register_in_array_size.spin2
[192]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/debug_gen_err_c_rpcx.spin2
[193]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_rainawi_m500.spin2
[194]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_raioor.spin2
[195]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_racc.spin2
[196]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_spmcrmv_m590.spin2
[197]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_sendcbu.spin2
[198]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_soioa.spin2
[199]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_esc_zero.spin2
[200]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_smb0t1_m550.spin2
[201]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_smb0t3_m560.spin2
[202]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_smb0t7_m570.spin2
[203]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_sdnctn_m660.spin2
[204]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_sdnctn_m661.spin2
[205]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_sehr_m530.spin2
[206]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_simbf_m670.spin2
[207]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_smbss_m580.spin2
[208]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_stosmne.spin2
[209]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/symbol_length_test_30max.spin2
[210]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_siad_m540.spin2
[211]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_tdcbpbas.spin2
[212]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_teinafti.spin2
[213]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_ticobu.spin2
[214]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_tmrmr.spin2
[215]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_tmrnr.spin2
[216]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_tocbufa_m610.spin2
[217]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_tmop.spin2
[218]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_tmvsid_m600.spin2
[219]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/dat_file_unreadable.spin2
[220]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_c_us.spin2
[221]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_a_uc.spin2
[222]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_struct_name_runtime_index_assign.spin2
[223]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_d_wmbft.spin2
[224]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-EXCEPT-tests/autoclk_float.spin2
[225]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_clkfreq_range.spin2
[226]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_cfcobd.spin2
[227]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_e_xinfreq_range.spin2
[228]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/EXCEPT-tests/gen_err_b_pasm_object.spin2
