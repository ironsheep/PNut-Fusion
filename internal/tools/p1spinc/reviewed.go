package main

// The tops outside the research's first spinc run, which was over the plain
// tree, were run again afterwards, each with the include folders it needs and
// with the library its package lacks. This is the class of each of their
// disagreements, read from the differing bytes, the compilers' messages and
// the removal lists of OpenSpin's unused compile, by the rules that gave the
// classes of the first run:
//
//   - a default leg whose bytes differ only where a pi constant, a DAT label
//     alone on its line, or a non-ASCII character in a string is, is PI, LABEL
//     or CHARSET;
//   - an unused leg of a top whose default leg differs has that class again
//     (carry); where its size also differs by more than the default leg's did,
//     as in two of the USB and Bluetooth Host Stack tops, that further
//     difference is not classified separately, as the research did not;
//   - an unused leg of a top whose default leg agrees, and whose images differ
//     in size, is U-STUB where the difference is exactly 8 bytes for each
//     object OpenSpin removed (spinc keeps a stub for each), and otherwise
//     U-OPENSPIN-MORE where spinc's image is the larger and U-SPINC-MORE where
//     it is the smaller; no spinc image of these calls a method it removed.
//
// The outcome of every leg is checked against the research's record of it, so
// a leg listed here that agrees, or one that differs and is not listed, stops
// the generation.

// legReview is the class of one leg of a reviewed top.
type legReview struct {
	classes []string
	larger  bool // for a leg that differs in size: spinc's image is the larger
	smaller bool // for a leg that differs in size: spinc's image is the smaller
	carry   bool // the leg has the classes, and size order, of the default leg
}

// as is a leg of the given classes whose kind follows from its outcome.
func as(classes ...string) legReview { return legReview{classes: classes} }

// more is a leg that differs in size, spinc's image the larger.
func more(classes ...string) legReview { return legReview{classes: classes, larger: true} }

// less is a leg that differs in size, spinc's image the smaller.
func less(classes ...string) legReview { return legReview{classes: classes, smaller: true} }

// carry is an unused leg that differs as the default leg does.
var carry = legReview{carry: true}

// reviewedTop is the review of both legs of a top; a zero leg agrees.
type reviewedTop struct{ def, unused legReview }

const (
	pec    = "Propeller Experiment Controller/Sample Experiment Codes/"
	usbBT  = "USB and Bluetooth Host Stack/"
	jetEng = "JET Engine Tile & Sprite driver/"
)

// reviewedTops are the reviewed tops by path under All/.
var reviewedTops = map[string]reviewedTop{
	"1-wire Routines/OW-SearchDemo.spin":                                         {unused: more("U-OPENSPIN-MORE")},
	"4Leds4Buttons4Games/GlowMe.spin":                                            {unused: more("U-STUB")},
	"ADC0834 Interface/CD_Test_ADC0834.spin":                                     {unused: more("U-OPENSPIN-MORE")},
	"DS1822 demo/DS1822_Temperature_sensor_demo.spin":                            {def: as("CHARSET"), unused: carry},
	"Humidity & Temperature Sensor TI HDC10x0/Float32Full.spin":                  {def: as("PI"), unused: carry},
	"Humidity & Temperature Sensor TI HDC10x0/HDC1000Demo.spin":                  {def: as("PI"), unused: carry},
	jetEng + "JETENGN1/demo.spin":                                                {def: as("LABEL"), unused: carry},
	jetEng + "JETENGN1/teststuff.spin":                                           {def: as("LABEL"), unused: carry},
	jetEng + "JETENGN2/aaedit.spin":                                              {def: as("REJ-DUPCONST"), unused: carry},
	jetEng + "JETENGN2/demo.spin":                                                {def: as("REJ-DUPCONST"), unused: carry},
	"KISS WAV Player Driver/V2-WAV/gun.spin":                                     {def: as("LABEL"), unused: carry},
	"KISS WAV Player Driver/V2-WAV/top.spin":                                     {def: as("LABEL"), unused: carry},
	"Kermit EEPROM Console/CommandParser_Kdemo-bst/CommandParser.spin":           {def: as("REJ-DOCCOMMENT"), unused: carry},
	"LCD-Wintek-wd-c2401p/LCD-wintek-wd-c2401p-complete.spin":                    {unused: more("U-STUB")},
	"LR3DriverDemo (1)/LR3DriverDemo_1.spin":                                     {unused: as("U-SUFFIX")},
	"LR3_DriverDemo (1)/LR3DriverDemo_1_1.spin":                                  {unused: as("U-SUFFIX")},
	"MD5 Hash (Spin)/MD5.spin":                                                   {def: as("REJ-DOCCOMMENT"), unused: carry},
	"Memory Stick Datalogger/Paul_USBDemo1_1/Paul_USBDemo1_1/Paul_USBDemo.spin":  {unused: more("U-OPENSPIN-MORE")},
	"Memory Stick Datalogger/Paul_USBDemo1_1/Paul_USBDemo1_1/Paul_USBdrive.spin": {unused: more("U-OPENSPIN-MORE")},
	"Memory Stick Datalogger/USBDataLogger/LCD_ezDisplay.spin":                   {unused: more("U-STUB")},
	"MultiCogSerialDebug/MultiCogSerialDebug.spin":                               {unused: more("U-STUB")},
	"Music Maker/MusicMaker.spin":                                                {unused: more("U-STUB")},
	"PWM_Nctrx/PWM_3ctrx_pasm_demo_0.spin":                                       {def: as("LABEL"), unused: carry},
	"Ping PASM/Ping_Fast.spin":                                                   {def: as("CHARSET"), unused: carry},

	pec + "Chaining.spin":                            {unused: less("U-SPINC-MORE")},
	pec + "ClassicalConditioning.spin":               {unused: less("U-SPINC-MORE")},
	pec + "ClassicalConditioningDiscrimination.spin": {unused: less("U-SPINC-MORE")},
	pec + "ClassicalConditioningTone.spin":           {unused: more("U-OPENSPIN-MORE")},
	pec + "ContinuousReinforcement.spin":             {unused: less("U-SPINC-MORE")},
	pec + "DifferentialReinforcementOfHighRate.spin": {unused: less("U-SPINC-MORE")},
	pec + "DifferentialReinforcementOfLowRate.spin":  {unused: less("U-SPINC-MORE")},
	pec + "Extinction.spin":                          {unused: less("U-SPINC-MORE")},
	pec + "FixedDuration.spin":                       {unused: less("U-SPINC-MORE")},
	pec + "FixedInterval.spin":                       {unused: less("U-SPINC-MORE")},
	pec + "FixedRatio.spin":                          {unused: less("U-SPINC-MORE")},
	pec + "FixedTime.spin":                           {unused: less("U-SPINC-MORE")},
	pec + "Habituation.spin":                         {unused: less("U-SPINC-MORE")},
	pec + "OperantDiscrimination.spin":               {unused: less("U-SPINC-MORE")},
	pec + "OperantDiscriminationAlternate.spin":      {unused: less("U-SPINC-MORE")},
	pec + "Shaping.spin":                             {unused: less("U-SPINC-MORE")},
	pec + "VariableDuration.spin":                    {unused: less("U-SPINC-MORE")},
	pec + "VariableHabituation.spin":                 {unused: less("U-SPINC-MORE")},
	pec + "VariableIntensityHabituation.spin":        {unused: less("U-SPINC-MORE")},
	pec + "VariableInterval.spin":                    {unused: less("U-SPINC-MORE")},
	pec + "VariableRatio.spin":                       {unused: less("U-SPINC-MORE")},
	pec + "VariableTime.spin":                        {unused: less("U-SPINC-MORE")},

	"Propeller_GPS/Propeller_GPS/Propeller_GPS.spin":                      {def: as("PI"), unused: carry},
	"Quad quadrature encoder object/encoder-test.spin":                    {def: as("OS-ENC"), unused: carry},
	"Stack Length 2/Stack_Length_2.spin":                                  {def: as("REJ-DOCCOMMENT"), unused: carry},
	"TLC1543 11 channel 5V 38k SPS serial ADC driver/BBTestsADC1543.spin": {unused: more("U-OPENSPIN-MORE")},
	"Tele-op Bot/MyLiteKit.spin":                                          {unused: more("U-OPENSPIN-MORE")},
	"Tele-op Bot/SensorControl.spin":                                      {unused: more("U-OPENSPIN-MORE")},
	"Tele-op Bot/ToF_edited.spin":                                         {unused: more("U-OPENSPIN-MORE")},
	"Tele-op Bot/Ultra.spin":                                              {unused: more("U-OPENSPIN-MORE")},

	usbBT + "bluetooth-keyring-test.spin":      {def: as("LABEL"), unused: less("LABEL")},
	usbBT + "serial-demo.spin":                 {def: as("LABEL"), unused: carry},
	usbBT + "test-bluetooth.spin":              {def: as("LABEL"), unused: carry},
	usbBT + "test-enumerate.spin":              {def: as("LABEL"), unused: carry},
	usbBT + "test-fsrw-usb.spin":               {def: as("LABEL"), unused: carry},
	usbBT + "test-ft232-loopback.spin":         {def: as("LABEL"), unused: carry},
	usbBT + "test-ft232.spin":                  {def: as("LABEL"), unused: carry},
	usbBT + "test-hid.spin":                    {def: as("LABEL"), unused: carry},
	usbBT + "test-modem.spin":                  {def: as("LABEL"), unused: carry},
	usbBT + "test-storage.spin":                {def: as("LABEL"), unused: carry},
	usbBT + "usb-fs-host-debug-bluetooth.spin": {def: as("LABEL"), unused: more("LABEL")},
	usbBT + "usb-fs-host-debug.spin":           {def: as("LABEL")},

	"WALTR - S2 - Logo - Bluetooth - Pen Lifter/Servo32v7.spin":                          {unused: more("U-OPENSPIN-MORE")},
	"WALTR - S2 - Logo - Bluetooth - Pen Lifter/WALTR_r01.spin":                          {def: as("REJ-OBJNAME")},
	"c3088 (cmucam) ASCII camera driver/propcamera_module_preproc_antbotlayout_pcb.spin": {unused: more("U-OPENSPIN-MORE")},
	"cogArrays/Debug_PC.spin":                    {unused: more("U-STUB")},
	"ezLCD-002/ezLCD-002.spin":                   {unused: more("U-STUB")},
	"mixingboard3.1.spin/mixingboard3.1.spin":    {def: as("LABEL"), unused: carry},
	"uOLED-128 LCD Driver/FullDuplexSerial.spin": {unused: more("U-STUB")},
	"uOLED-128 LCD Driver/uOLED_128.spin":        {unused: more("U-OPENSPIN-MORE")},
	"uOLED-128 LCD Driver/uOLED_128_DEMO.spin":   {unused: more("U-OPENSPIN-MORE")},
	"Sensirion Demo/SensirionDemo.spin":          {def: more("CHARSET"), unused: carry},

	// The three Simple_Serial v5 tops that compile with lib2/ ahead of lib/.
	"Dynamic Cog Loader/x_Main.spin": {unused: more("U-OPENSPIN-MORE")},
	"Memkey Driver/memkey.spin":      {unused: more("U-STUB")},
}

// withLib2 are the tops whose first record is a failure for a missing file:
// they were run again with lib2/ ahead of lib/, and this is the outcome of
// that run.
var withLib2 = map[string]otherRow{
	"Dynamic Cog Loader/x_Main.spin": {def: identical, unused: sizeDiffers},
	"Memkey Driver/memkey.spin":      {def: identical, unused: sizeDiffers},
	"PPC Driver/PPC_DriverV1.2.spin": {def: identical, unused: identical},
}
