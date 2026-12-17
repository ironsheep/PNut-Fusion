// Package p1run holds the rules the P1 golden capture and the P1 regression
// harness must share, so that a golden is always judged by the rules it was
// captured under:
//
//   - which golden files hold a manifest run's expected output (NamesOf),
//     and which image a raw run's arguments make OpenSpin write;
//   - how a run is written on OpenSpin's command line (OpenSpinArgs), and on
//     PNut-Fusion's unified command line (UnifiedArgs, UnifiedOutputs);
//   - how PNut-Fusion's stderr under --openspin, whose usage text names
//     PNut-Fusion, is read against OpenSpin's (OwnStderr);
//   - how a run's inputs are staged outside the corpus, generated inputs and
//     the other spellings an ALIASES file names included (Stage);
//   - how OpenSpin's banner, which carries its build time, is kept out of
//     every golden (StripBanner), and which version it reports
//     (BannerVersion);
//   - how an eeprom image follows from its program part, so only the program
//     part is kept (DeriveEeprom, ProgramPart);
//   - which part of a PROGRAMS removal leg's stdout, OpenSpin's unused method
//     elimination block, is kept, and the grammar it must follow
//     (RemovalBlock);
//   - which golden files an outcome of a run makes (Names.Goldens), what a
//     default compile is (DefaultCompile) and the eeprom compile that proves
//     the derivation rule for it (DerivedEepromRun);
//   - which compiler level the corpus stamps, and how a compiler is held to it
//     (ReadReference, CheckLevel).
//
// The manifest (package p1corpus) says what a run is. This package says how
// a run is carried out and where its expectations live. Neither the harness
// (package regress) nor the capture tool keeps a rule of its own for any of
// these.
package p1run
