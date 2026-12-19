package program

import (
	"cmp"
	"errors"
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// The texts of the errors the walk of the object tree reports for an object
// as a whole (OpenSpin d1991aa CompileSpin.cpp:207-386).
const (
	msgNesting      = "Object nesting exceeds limit of 16 levels."
	msgCannotOpen   = "Can not find/open file."
	msgCircular     = "Illegal Circular Reference"
	msgObjFilesBig  = "Object files exceed 128k."
	msgDatFilesBig  = "DAT files exceed 128k."
	msgHeapOverflow = "Object Heap Overflow."
)

// msgRuntimeLimit is the text of an object that leaves too little of the
// EEPROM for its stack, over by longs longs.
func msgRuntimeLimit(longs uint32) string {
	return "Object exceeds runtime memory limit by " + strconv.FormatUint(uint64(longs), 10) + " longs."
}

// ErrStopped is a compile the preprocessor ended at an error it reported, as
// its Options say it does. The errors are among the Result's Messages, and
// there is no message but those.
var ErrStopped = errors.New("the preprocessor's errors ended the compile")

// Error is an error of one object of the program, as OpenSpin prints it.
type Error struct {
	// File is the name of the object's file, as OpenSpin names it: the top
	// file's as the command line gives it, a child's as its OBJ line gives
	// it, with ".spin" added when the name has none.
	File string
	// Msg is the error's text.
	Msg string
	// Text and At are the object's text and the error the compiler found in
	// it, with the place and the bytes it blames; both are nil for an error
	// of the object as a whole.
	Text *token.File
	At   *token.Error
	// Line is the line of File that an error with no Text is on, 0 when it is
	// of the object as a whole. OpenSpin's form has no place for it.
	Line int
	// Bare is set for a message OpenSpin prints alone, with no file name,
	// though File still names the object it is about.
	Bare bool
	// Encoding is set for a file whose text is in an encoding OpenSpin does
	// not read, which it says on a line of its own before the error.
	Encoding bool
	// placeOf names a line of Text by the file it came from and its number
	// there; when it is nil, each line of Text is the same line of File.
	placeOf func(n int) (file string, line int)
	// overLimit is set for the error of an object that leaves too little of the
	// EEPROM for its stack (msgRuntimeLimit), which removing code can cure.
	overLimit bool
}

// msgEncoding is the line OpenSpin prints before the error of a file it
// cannot read the text of (OpenSpin d1991aa CompileSpin.cpp:84).
const msgEncoding = "Unrecognized text encoding format!"

// Error is the error in the lines OpenSpin prints: the file, the place and
// the message, and, for an error the compiler found in the text, the line
// and the item it blames.
func (e *Error) Error() string {
	switch {
	case e.Bare:
		return e.Msg + "\n"
	case e.Encoding:
		return msgEncoding + "\n" + e.File + " : error : " + e.Msg + "\n"
	case e.At == nil:
		return e.File + " : error : " + e.Msg + "\n"
	}
	d := e.Detail()
	s := d.File + "(" + strconv.Itoa(d.Line) + ":" + strconv.Itoa(d.Column) + ") : error : " + e.Msg + "\n"
	if d.EndOfFile {
		return s + "Line:\nEnd Of File\nOffending Item: N/A\n"
	}
	line, item := "N/A", "N/A"
	if d.Item != "" {
		line, item = d.Source, d.Item
	}
	return s + "Line:\n" + line + "\nOffending Item: " + item + "\n"
}

// Detail is what an Error tells of its place in the object's text.
type Detail struct {
	// File and Line are the file the place is in and its line there, which
	// for a line an #include brought into the object's text is the included
	// file's own; Line and Column are each from 1. File is "" and both are 0
	// for an error of the object as a whole, and Column is 0 for one that
	// blames a whole line.
	File         string
	Line, Column int
	// EndOfFile is set for an error at the end of the text, which has no
	// line and no item to show.
	EndOfFile bool
	// Source is the text of the line, and Item the bytes the error blames,
	// both in Parallax's character set; both are "" when the error blames
	// no bytes.
	Source, Item string
}

// Detail returns what the error tells of its place.
func (e *Error) Detail() Detail {
	switch {
	case e.At == nil && e.Line > 0:
		return Detail{File: e.File, Line: e.Line}
	case e.At == nil:
		return Detail{}
	}
	d := Detail{File: e.File, Line: e.At.Pos.Line, Column: e.At.Pos.Col}
	src := e.Text.Src
	switch {
	case e.At.Start == e.At.End && e.At.Start >= len(src):
		d.EndOfFile = true
	case e.At.End > e.At.Start:
		ls, le := e.Text.LineBounds(e.At.Start)
		d.Source, d.Item = string(src[ls:le]), string(src[e.At.Start:e.At.End])
	}
	if e.placeOf != nil {
		d.File, d.Line = e.placeOf(d.Line)
	}
	return d
}

var _ errlist.Placed = (*Error)(nil)

// Place is the file, by name, the line and the column the error is reported
// at: its place in the object's text, in the file the line came from, or line
// 1 of the object's file, with no column, for an error of the object as a
// whole.
func (e *Error) Place() (file string, line, column int) {
	d := e.Detail()
	return cmp.Or(d.File, e.File), max(d.Line, 1), d.Column
}

// limit reports whether the error is the text of a limit the program goes
// past: of an object's image, strings, variables, distiller or listing, or of
// the files and heap the program's objects are kept in.
func (e *Error) limit() bool {
	switch e.Msg {
	case msgObjFilesBig, msgDatFilesBig, msgHeapOverflow:
		return true
	}
	return errtext.IsLimit(errtext.Error(e.Msg))
}

// stageError is the error a stage of the object src ended with at: the error
// the compiler found, or, for one that stands for errors reported already
// (token.Error.Recorded), errlist.ErrRecorded.
func stageError(src *loaded, at *token.Error) error {
	if at.Recorded {
		return errlist.ErrRecorded
	}
	return compileError(src, at)
}

// compileError is the error at the compiler found in the text of the object
// src, placed in the file and line the text came from.
func compileError(src *loaded, at *token.Error) *Error {
	return &Error{File: src.name, Msg: string(at.Msg), Text: src.text, At: at, placeOf: src.placeOf}
}
