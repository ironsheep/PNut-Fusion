// Package compile is the Spin1 compiler proper: it turns one object's tokens
// into the object's image: its method table, its DAT blocks and PASM1, and
// its methods' Spin bytecode.
//
// Its state is split by how long it lives:
//
//   - Options are the settings of a whole compile, which every object in it
//     shares.
//   - Object is one object's compile: its tokens, its symbols, the files its
//     DAT blocks include, the methods it keeps, and its Image. The object's
//     stages are its methods, each writing the image on from where the one
//     before left it, and what they leave for the object's compile result is
//     in its fields: its variables, its methods with their places, and the
//     edges of its calls.
//   - Image is the object's bytes, the most it may hold, and the line table
//     that says which source line wrote which of them.
//   - datPass is one pass of the assembler over the object's DAT blocks:
//     where in the image and in the cog it is, the scope of its local labels,
//     and the size the line before it left.
//   - methodPass is the compile of one method's body: its open flow-control
//     blocks and its string pool. A block's slots live through the passes
//     that compile it until its size settles.
//   - reader walks an object's tokens, finds each name among the object's
//     symbols, and holds the bytes of the element read last, which an error
//     blames, and an error a step left pending for the next constant
//     expression, which lives through all of an object's methods.
//
// OpenSpin's order of steps is kept inside this structure, never as it: each
// stage is a method of the state it runs on, called in OpenSpin's order by
// the pass that owns it.
package compile
