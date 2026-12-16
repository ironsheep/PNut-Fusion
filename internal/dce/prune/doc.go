// Package prune writes a program's source with every removal of dead-code
// removal deleted: the program a person would write who kept only what the
// removal keeps. Compiled without removal, the written tree makes the bytes
// the original makes with it.
//
// The package reads what package dce decided (a Result) and what a back end
// recorded of the OBJ lines the removal drops (Instance). It knows no chip's
// grammar beyond the two things the chips share: a line comment starts with
// ', a brace comment nests, a string is in double quotes; and the one thing
// they differ in, the character between an object and its constant (Input.Member).
// It imports only package dce and the standard library.
//
// # What is deleted
//
//   - A method: the lines of its block.
//   - A DAT region: its lines. A DAT keyword the region's first line holds is
//     kept alone when later lines of the same block follow.
//   - An OBJ declaration: its line and the lines that continue it, with the
//     same rule for an OBJ keyword on its line.
//   - A VAR statement whose variables are all removed: its lines, with the
//     same rule for a VAR keyword.
//   - A removed variable of a statement that keeps others: its declarator,
//     leaving the others. A type the declarator carried moves to the next one
//     that carries none.
//
// Kept text is never reformatted: a line is deleted whole, or loses a
// declarator, or has the names of a dropped object's constants put in place of
// the object's.
//
// # What a dropped object leaves
//
// A dropped OBJ line takes its object's constants and structures with it, and
// kept text may name them (obj.NAME on P2, obj#NAME on P1). Each such use is
// replaced by a name of the object that declares the line, and a CON block at
// the top of that object's file defines the name: an integer as its value, a
// float and a structure as the Constant's Source writes them. The CON block
// goes before the first line of the file that is code, so a version tag in the
// comments before it still comes first. A float is written as the decimal text
// the chip's own literal reader reads as the same bits (FloatLiteral), or, for
// a value that only arithmetic gives and no text reaches, as an expression of
// exact steps. A dropped P2
// object that set DOWNLOAD_BAUD, and was the last to set it among its parent's
// objects, has the value written there too, unless the parent sets its own.
//
// # What cannot be written
//
// A construct this package cannot write stops the whole write with an
// *UnwritableError naming it; no tree is returned in part. They are: a removed
// variable declared in a list continued over lines, a removed item that begins
// on a continuation line, a dropped object of which no interface was recorded,
// a constant its Source cannot write (a float that is no number, the minus
// zero), and a source file with NUL bytes that is not UTF-16.
package prune
