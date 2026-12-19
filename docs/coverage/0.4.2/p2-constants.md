# Coverage of the P2 language: Constants, 0.4.2

[All releases](../README.md) · [Summary](README.md) · [P1 language](p1.md) · [P2 language](README.md#the-p2-language) · [Code no test runs](gaps.md)

258 of 258 names covered (100.0%), 28 of 28 forms covered (100.0%). What is not covered comes first. A row with no form is the name itself. "One case" is one of the cases that use it and pass.

| Name | Form | Cases | One case | Since 0.4.1 |
| --- | --- | ---: | --- | --- |
| `CLKMODE_` | no clock set | 345 | [CON/Snippet\_002][1] |  |
| `CLKMODE_` | no clock set, DEBUG | 28 | [COL/RepeatTest][2] |  |
| `COGEXEC` |  | 1 | [CON/const\_event][3] |  |
| `COGEXEC_NEW` |  | 8 | [CON/const\_event][3] |  |
| `COGEXEC_NEW_PAIR` |  | 1 | [CON/const\_event][3] |  |
| `DEBUG_BAUD` | set | 1 | [LANG/debug\_baud][4] | new |
| `DEBUG_COGINIT` | set | 1 | [DBG/gen\_cor\_dbg\_config\_symbols][5] |  |
| `DEBUG_COGS` | set | 1 | [DBG/gen\_cor\_dbg\_config\_symbols][5] |  |
| `DEBUG_DELAY` | set | 3 | [DBG/gen\_cor\_dbg\_config\_symbols][5] |  |
| `DEBUG_DISABLE` | set | 1 | [DBG/gen\_cor\_dbg\_disable][6] |  |
| `DEBUG_END_SESSION` |  | 2 | [V52A/v52a\_test\_all\_features][7] |  |
| `DEBUG_MAIN` | set | 1 | [DBG/gen\_cor\_dbg\_config\_symbols][5] |  |
| `DEBUG_MASK` | set | 4 | [LANG-VER/Spin2\_v46\_step][8] |  |
| `DEBUG_PIN` | set | 1 | [LANG/debug\_pin][9] | new |
| `DEBUG_PIN_RX` | set | 1 | [DBG/debug\_pin\_txrx][10] |  |
| `DEBUG_PIN_TX` | set | 1 | [DBG/debug\_pin\_txrx][10] |  |
| `DEBUG_TIMESTAMP` | set | 1 | [DBG/gen\_cor\_dbg\_config\_symbols][5] |  |
| `DOWNLOAD_BAUD` | set | 1 | [LANG/debug\_download\_baud][11] | new |
| `EVENT_ATN` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_CT1` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_CT2` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_CT3` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_FBW` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_INT` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_PAT` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_QMT` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_SE1` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_SE2` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_SE3` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_SE4` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_XFI` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_XMT` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_XRL` |  | 1 | [CON/const\_event][3] |  |
| `EVENT_XRO` |  | 1 | [CON/const\_event][3] |  |
| `FALSE` |  | 47 | [LANG-VER/Spin2\_v45\_step][12] |  |
| `HUBEXEC` |  | 3 | [CON/const\_event][3] |  |
| `HUBEXEC_NEW` |  | 1 | [CON/const\_event][3] |  |
| `HUBEXEC_NEW_PAIR` |  | 1 | [CON/const\_event][3] |  |
| `INT_OFF` |  | 1 | [CON/const\_event][3] |  |
| `NEGX` |  | 25 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][13] |  |
| `NEWCOG` |  | 16 | [CON/const\_event][3] |  |
| `NEWTASK` |  | 1 | [LANG-VER/Spin2\_v47\_step][14] |  |
| `PI` |  | 1 | [LANG-VER/Spin2\_v45\_step][12] |  |
| `POSX` |  | 27 | [LARGE/BLDC-Motor-drv/demo\_dual\_motor\_rc\_hdmi][13] |  |
| `P_ADC` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ADC_100X` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ADC_10X` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ADC_1X` |  | 4 | [CON/const\_smartpin][15] |  |
| `P_ADC_30X` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ADC_3X` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ADC_EXT` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ADC_FLOAT` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ADC_GIO` |  | 4 | [CON/const\_smartpin][15] |  |
| `P_ADC_SCOPE` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ADC_VIO` |  | 4 | [CON/const\_smartpin][15] |  |
| `P_AND_AB` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ASYNC_IO` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_ASYNC_RX` |  | 12 | [CON/const\_smartpin][15] |  |
| `P_ASYNC_TX` |  | 9 | [CON/const\_smartpin][15] |  |
| `P_BITDAC` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_CHANNEL` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_COMPARE_AB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_COMPARE_AB_FB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_COUNTER_HIGHS` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_COUNTER_PERIODS` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_COUNTER_TICKS` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_COUNT_HIGHS` |  | 4 | [CON/const\_smartpin][15] |  |
| `P_COUNT_RISES` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_DAC_124R_3V` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_DAC_600R_2V` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_DAC_75R_2V` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_DAC_990R_3V` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_DAC_DITHER_PWM` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_DAC_DITHER_RND` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_DAC_NOISE` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_EVENTS_TICKS` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_FILT0_AB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_FILT1_AB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_FILT2_AB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_FILT3_AB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_HIGH_100UA` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_HIGH_10UA` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_HIGH_150K` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_HIGH_15K` |  | 25 | [CON/const\_smartpin][15] |  |
| `P_HIGH_1K5` |  | 27 | [CON/const\_smartpin][15] |  |
| `P_HIGH_1MA` |  | 25 | [CON/const\_smartpin][15] |  |
| `P_HIGH_FAST` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_HIGH_FLOAT` |  | 25 | [CON/const\_smartpin][15] |  |
| `P_HIGH_TICKS` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_INVERT_A` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_INVERT_B` |  | 2 | [CON/const\_smartpin][15] |  |
| `P_INVERT_IN` |  | 6 | [CON/const\_smartpin][15] |  |
| `P_INVERT_OUT` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_INVERT_OUTPUT` |  | 2 | [LARGE/OctoSerial/demo\_octoSystem][17] |  |
| `P_LEVEL_A` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_LEVEL_A_FBN` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_LEVEL_B_FBN` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_LEVEL_B_FBP` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_LOCAL_A` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOCAL_B` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOGIC_A` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_LOGIC_A_FB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_LOGIC_B_FB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_LOW_100UA` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOW_10UA` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOW_150K` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOW_15K` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOW_1K5` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOW_1MA` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOW_FAST` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_LOW_FLOAT` |  | 3 | [CON/const\_smartpin][15] |  |
| `P_MINUS1_A` |  | 1 | [LANG-VER/Spin2\_v51\_misc][18] |  |
| `P_MINUS1_B` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_MINUS2_A` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_MINUS2_B` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_MINUS3_A` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_MINUS3_B` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_NCO_DUTY` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_NCO_FREQ` |  | 2 | [CON/const\_smartpin][15] |  |
| `P_NORMAL` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_OE` |  | 14 | [CON/const\_smartpin][15] |  |
| `P_OR_AB` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_OUTBIT_A` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_OUTBIT_B` |  | 1 | [LANG-VER/Spin2\_v51\_misc][18] |  |
| `P_PASS_AB` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_PERIODS_HIGHS` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_PERIODS_TICKS` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_PLUS1_A` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_PLUS1_B` |  | 2 | [LARGE/MultSrvo/demo\_quadEncTimiPca\_exerciser][19] |  |
| `P_PLUS2_A` |  | 2 | [LARGE/MultSrvo/demo\_quadEncTimiPca\_exerciser][19] |  |
| `P_PLUS2_B` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_PLUS3_A` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_PLUS3_B` |  | 2 | [LARGE/MultSrvo/demo\_quadEncTimiPca\_exerciser][19] |  |
| `P_PULSE` |  | 5 | [CON/const\_smartpin][15] |  |
| `P_PWM_SAWTOOTH` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_PWM_SMPS` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_PWM_TRIANGLE` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_QUADRATURE` |  | 3 | [CON/const\_smartpin][15] |  |
| `P_REG_UP` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_REG_UP_DOWN` |  | 1 | [LANG-VER/Spin2\_v51\_misc][18] |  |
| `P_REPOSITORY` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_SCHMITT_A` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_SCHMITT_A_FB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_SCHMITT_B_FB` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_STATE_TICKS` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_SYNC_IO` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_SYNC_RX` |  | 5 | [CON/const\_smartpin][15] |  |
| `P_SYNC_TX` |  | 5 | [CON/const\_smartpin][15] |  |
| `P_TRANSITION` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_TRUE_A` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_TRUE_B` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_TRUE_IN` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_TRUE_OUT` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_TRUE_OUTPUT` |  | 1 | [LANG/pin\_mode\_constants][16] | new |
| `P_TT_00` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_TT_01` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_TT_10` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_TT_11` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_USB_PAIR` |  | 1 | [CON/const\_smartpin][15] |  |
| `P_XOR_AB` |  | 1 | [CON/const\_smartpin][15] |  |
| `THISTASK` |  | 1 | [LANG-VER/Spin2\_v47\_step][14] |  |
| `TRUE` |  | 46 | [DBG-CROP/jm\_debug\_panel\_digits\_020][20] |  |
| `X_16P_2DAC8_WFWORD` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_16P_4DAC4_WFWORD` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_1ADC8_0P_1DAC8_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_1ADC8_8P_2DAC8_WFWORD` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_1P_1DAC1_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_2ADC8_0P_2DAC8_WFWORD` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_2ADC8_16P_4DAC8_WFLONG` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_2P_1DAC2_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_2P_2DAC1_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_32P_4DAC8_WFLONG` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_4ADC8_0P_4DAC8_WFLONG` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_4P_1DAC4_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_4P_2DAC2_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_4P_4DAC1_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_8P_1DAC8_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_8P_2DAC4_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_8P_4DAC2_WFBYTE` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_ALT_OFF` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_ALT_ON` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_DACS_0N0_0N0` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_0N0_X_X` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_0_0_0_0` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_0_0_X_X` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_0_X_X_X` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_1N1_0N0` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_DACS_1_0_1_0` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_DACS_1_0_X_X` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_DACS_3_2_1_0` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_DACS_OFF` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_X_0_X_X` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_X_X_0N0` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_X_X_0_0` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_X_X_0_X` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DACS_X_X_1_0` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_DACS_X_X_X_0` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DDS_GOERTZEL_SINC1` |  | 1 | [CON/const\_streamer][22] |  |
| `X_DDS_GOERTZEL_SINC2` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_16X2_1DAC2` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_16X2_2DAC1` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_16X2_LUT` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_1X32_4DAC8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_2X16_2DAC8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_2X16_4DAC4` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_32X1_1DAC1` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_32X1_LUT` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_4X8_1DAC8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_4X8_2DAC4` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_4X8_4DAC2` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_4X8_LUT` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_8X4_1DAC4` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_8X4_2DAC2` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_8X4_4DAC1` |  | 1 | [CON/const\_streamer][22] |  |
| `X_IMM_8X4_LUT` |  | 1 | [CON/const\_streamer][22] |  |
| `X_PINS_OFF` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_PINS_ON` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_RFBYTE_1P_1DAC1` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_2P_1DAC2` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_2P_2DAC1` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_4P_1DAC4` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_4P_2DAC2` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_4P_4DAC1` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_8P_1DAC8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_8P_2DAC4` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_8P_4DAC2` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_LUMA8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_RGB8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFBYTE_RGBI8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFLONG_16X2_LUT` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFLONG_32P_4DAC8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFLONG_32X1_LUT` |  | 2 | [CON/const\_streamer][22] |  |
| `X_RFLONG_4X8_LUT` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFLONG_8X4_LUT` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFLONG_RGB24` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFWORD_16P_2DAC8` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFWORD_16P_4DAC4` |  | 1 | [CON/const\_streamer][22] |  |
| `X_RFWORD_RGB16` |  | 1 | [CON/const\_streamer][22] |  |
| `X_WRITE_OFF` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `X_WRITE_ON` |  | 1 | [LANG/streamer\_mode\_constants][21] | new |
| `_AUTOCLK` | 0 | 1 | [LANG/autoclk\_zero][23] | new |
| `_AUTOCLK` | not 0 | 1 | [DAT-PASM/gen\_cor\_dat\_rcslow\_autoclk][24] |  |
| `_C` |  | 8 | [CON/const\_modcz][25] |  |
| `_CLKFREQ` | alone | 125 | [CON/Snippet\_001][26] |  |
| `_CLKFREQ` | with \_XINFREQ | 6 | [CON/gen\_acc\_con\_clkfreq\_max][27] |  |
| `_CLKFREQ` | with \_XTLFREQ below 16 MHz | 2 | [COV/coverage\_clock\_001][28] |  |
| `_CLKFREQ` | with \_XTLFREQ of 16 MHz or more | 7 | [COV/coverage\_clock\_013][29] |  |
| `_CLR` |  | 8 | [CON/const\_modcz][25] |  |
| `_C_AND_NZ` |  | 1 | [CON/const\_modcz][25] |  |
| `_C_AND_Z` |  | 1 | [CON/const\_modcz][25] |  |
| `_C_EQ_Z` |  | 1 | [CON/const\_modcz][25] |  |
| `_C_NE_Z` |  | 1 | [CON/const\_modcz][25] |  |
| `_C_OR_NZ` |  | 1 | [CON/const\_modcz][25] |  |
| `_C_OR_Z` |  | 1 | [CON/const\_modcz][25] |  |
| `_E` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_ERRFREQ` | set | 3 | [COV/coverage\_clock\_001][28] |  |
| `_GE` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_GT` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_LE` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_LT` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_NC` |  | 6 | [CON/const\_modcz][25] |  |
| `_NC_AND_NZ` |  | 1 | [CON/const\_modcz][25] |  |
| `_NC_AND_Z` |  | 1 | [CON/const\_modcz][25] |  |
| `_NC_OR_NZ` |  | 1 | [CON/const\_modcz][25] |  |
| `_NC_OR_Z` |  | 1 | [CON/const\_modcz][25] |  |
| `_NE` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_NZ` |  | 6 | [CON/const\_modcz][25] |  |
| `_NZ_AND_C` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_NZ_AND_NC` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_NZ_OR_C` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_NZ_OR_NC` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_RCFAST` | set | 1 | [LANG/rcfast\_clock][31] | new |
| `_RCSLOW` | set | 2 | [COV/coverage\_clock\_005][32] |  |
| `_SET` |  | 6 | [CON/const\_modcz][25] |  |
| `_XINFREQ` | alone | 1 | [COV/coverage\_clock\_004][33] |  |
| `_XTLFREQ` | 16 MHz or more | 1 | [COV/coverage\_clock\_014][34] |  |
| `_XTLFREQ` | below 16 MHz | 1 | [COV/coverage\_clock\_012][35] |  |
| `_Z` |  | 3 | [CON/const\_modcz][25] |  |
| `_Z_AND_C` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_Z_AND_NC` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_Z_EQ_C` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_Z_NE_C` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_Z_OR_C` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `_Z_OR_NC` |  | 1 | [LANG/flag\_name\_constants][30] | new |
| `object.constant` | float | 6 | [COV/coverage\_001][36] |  |
| `object.constant` | integer | 44 | [COV/coverage\_001][36] |  |

[1]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/Snippet_002.spin2
[2]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COL-tests/RepeatTest.spin2
[3]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_event.spin2
[4]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/debug_baud.spin2
[5]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/gen_cor_dbg_config_symbols.spin2
[6]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/gen_cor_dbg_disable.spin2
[7]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/V52A-tests/v52a_test_all_features.spin2
[8]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v46_step.spin2
[9]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/debug_pin.spin2
[10]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-tests/debug_pin_txrx.spin2
[11]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/debug_download_baud.spin2
[12]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v45_step.spin2
[13]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/BLDC-Motor-drv/demo_dual_motor_rc_hdmi.spin2
[14]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v47_step.spin2
[15]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_smartpin.spin2
[16]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/pin_mode_constants.spin2
[17]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/OctoSerial/demo_octoSystem.spin2
[18]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-VER-tests/Spin2_v51_misc.spin2
[19]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LARGE-tests/MultSrvo/demo_quadEncTimiPca_exerciser.spin2
[20]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DBG-CROP-tests/jm_debug_panel_digits_020.spin2
[21]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/streamer_mode_constants.spin2
[22]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_streamer.spin2
[23]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/autoclk_zero.spin2
[24]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/DAT-PASM-tests/gen_cor_dat_rcslow_autoclk.spin2
[25]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/const_modcz.spin2
[26]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/Snippet_001.spin2
[27]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/CON-tests/gen_acc_con_clkfreq_max.spin2
[28]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_clock_001.spin2
[29]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_clock_013.spin2
[30]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/flag_name_constants.spin2
[31]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/LANG-tests/rcfast_clock.spin2
[32]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_clock_005.spin2
[33]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_clock_004.spin2
[34]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_clock_014.spin2
[35]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_clock_012.spin2
[36]: https://github.com/ironsheep/PNut-Fusion/blob/v0.4.2/testdata/p2/COV-tests/coverage_001.spin2
