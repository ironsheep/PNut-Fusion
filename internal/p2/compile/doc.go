// Package compile is the Spin2 compiler proper: it turns one object's tokens
// into the object's image, symbols and interface, and assembles the image's
// DAT and inline PASM2.
//
// Its state is split by how long it lives:
//
//   - Session is one compile of a program, from the first object compiled to
//     the last: the symbol sequence that orders the listing, and the few
//     values PNut lets one object leave to the next.
//   - object is one object's compile: its cursor over its tokens, its symbol
//     tables, interface, clock and VAR layout, and its image.
//   - datAssembler is one pass of the assembler over the object's DAT
//     blocks, or over one inline ORG/ORGH block of a method.
//   - cursor walks an object's tokens and holds the token read last, where
//     an error is reported.
//
// PNut's order of steps is kept inside this structure, never as it: each
// stage is a method of the state it runs on, called in PNut's order by the
// pass that owns it.
package compile
