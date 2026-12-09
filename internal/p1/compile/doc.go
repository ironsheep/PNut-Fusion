// Package compile is the Spin1 compiler proper: it turns one object's tokens
// into the object's image, and assembles the image's DAT blocks and PASM1.
//
// Its state is split by how long it lives:
//
//   - Object is one object's compile: its tokens, its symbols, the files its
//     DAT blocks include, and its Image. The object's stages are its methods,
//     each writing the image on from where the one before left it.
//   - Image is the object's bytes, the most it may hold, and the line table
//     that says which source line wrote which of them.
//   - datPass is one pass of the assembler over the object's DAT blocks:
//     where in the image and in the cog it is, the scope of its local labels,
//     and the size the line before it left.
//   - reader walks an object's tokens, finds each name among the object's
//     symbols, and holds the bytes of the element read last, which an error
//     blames.
//
// OpenSpin's order of steps is kept inside this structure, never as it: each
// stage is a method of the state it runs on, called in OpenSpin's order by
// the pass that owns it.
package compile
