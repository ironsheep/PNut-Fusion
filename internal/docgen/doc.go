// Package docgen writes the interface document of a Spin or Spin2 object
// (--doc): the text a programmer reads to use the object without reading its
// source.
//
// The document has the comments at the top of the file, the object's name,
// the language version the file asks for, the conditional features in force,
// and summaries then details of the public constants, structures and
// methods. Constants, enumerations and structures come only from CON blocks
// marked {Spin2_Doc_CON}. Every line ends with LF, on every host. A method's
// doc comments end at the next PUB or PRI. A constant section whose
// continuation indent would be wider than a line is written with each line
// whole.
//
// Every fact the document states that the source does not state as written
// is the compile's, which the caller gives (Facts); the package works none of
// them out:
//
//   - Each enumerated name takes the value the compile gave it. A CON line is
//     read as the compiler reads it, item by item between commas, so every
//     enumeration the compiler reads is listed.
//   - Each structure takes the size the compile gave it.
//   - The version the document says the object requires is the one the
//     compile read.
//   - The document reads only the lines the compile's preprocessor recorded as
//     active, so a directive, and a line on a side of a conditional the
//     compile left out, are not read, and a '#' line the compile read as
//     source is.
//   - Which lines begin inside a block comment, and of which kind, { } or
//     {{ }}, is the compile's record, from the part of the compile that
//     decides comments, so a method inside a comment, however its braces
//     nest, is no method. Where such a comment closes on a line, the text
//     after it is the compiler's to find (Facts.After), and is read as any
//     other text.
//   - The features the document names are the symbols the compile's
//     conditionals tested: those found defined, or, when none was, that no
//     feature is active.
//   - A NAME = value constant's value is the code the compiler reads, with its
//     comments cut by the compiler's own comment rules (Facts.Code).
//
// Portions of this package are derived from the Spin2 VS Code extension, MIT
// License, Copyright (c) 2025 Iron Sheep Productions, LLC. The licence's full
// text is in THIRD-PARTY-NOTICES.md at the root of the repository.
package docgen
