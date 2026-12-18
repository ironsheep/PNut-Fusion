package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// absences is what an object's source uses that is not there, kept so that each
// cause is reported once however many places meet it: the names the object does
// not define, or defines with no value the compile knows, the members a child
// lacks, and the children whose file was not found.
//
// A use of anything in it is unknown: its value takes part in no check, and the
// use is silent. The record is the object's own: a name another object lacks is
// that object's to report.
type absences struct {
	// names are the names known to be missing, or defined with no known value,
	// each reported once, in upper case.
	names map[string]struct{}
	// members are the members a child lacks.
	members map[memberRef]struct{}
	// children are the numbers of the files of the children that were not found,
	// and of the children whose OBJ line failed. Such a child is a wildcard:
	// every member it is asked for is there.
	children map[int]struct{}
	// items are the CON items that failed, by the index of the token each starts
	// at, to the index of the token that ends it. Every reading of the CON blocks
	// passes them over.
	items map[int]int
	// skipped is set when a method's header failed: its body is not compiled, so
	// the object's program is not whole.
	skipped bool
	// wild is the number of OBJ lines that failed, each a child with a file
	// number of its own.
	wild int
}

// wildFile is the file number of the first child whose OBJ line failed, past
// every number the object's children and dropped children have.
const wildFile = 0x80

// memberRef names a member of a child, by the number of its file.
type memberRef struct {
	file int
	name string
}

// report gives err, an error found where the compile can go on past it, to the
// compile's errors, and says whether the compile goes on. An error that stands
// for one reported already (token.Error.Recorded) adds nothing. A compile with
// no Report ends at its first error, which is returned as it is.
func (o *Object) report(err *token.Error) bool {
	if o.Report == nil {
		return false
	}
	return err.Recorded || o.Report(err)
}

// absence returns what an expression is told of the names it uses that are not
// there, or nil for a compile that ends at its first error.
func (o *Object) absence() expr.Absences {
	if o.Report == nil {
		return nil
	}
	return absent{o}
}

// newReader returns a reader of the object's text that the object's compile
// goes on past what the text uses and the object does not have.
func (o *Object) newReader() *reader {
	r := newReader(o.Text, o.Symbols)
	r.absent, r.forms, r.unnamed = o.absence(), o.placeForms(), o.unnamed()
	return r
}

// newDeclReader is newReader for a block that writes nothing in the image,
// whose forms are recorded outside it.
func (o *Object) newDeclReader() *reader {
	r := o.newReader()
	r.forms = o.declareForms()
	return r
}

// placeForms returns what an expression is to tell of the forms it is made of
// (expr.Options.Forms), nil for a compile that records none. They are recorded
// where the image ends, as what the value is for is written next.
func (o *Object) placeForms() func([]langform.Key) {
	if o.Image.forms == nil {
		return nil
	}
	return func(keys []langform.Key) {
		for _, k := range keys {
			o.Image.forms.Place(k, o.Image.Len())
		}
	}
}

// declareForms is placeForms for an expression of a block that writes nothing
// in the image: its forms are recorded outside it.
func (o *Object) declareForms() func([]langform.Key) {
	if o.Image.forms == nil {
		return nil
	}
	return func(keys []langform.Key) {
		for _, k := range keys {
			o.Image.forms.Declare(k)
		}
	}
}

// isGone reports whether name is known to be missing, or to have no known value.
func (o *Object) isGone(name string) bool {
	_, gone := o.gone.names[name]
	return gone
}

// markGone records that name has no value the compile knows, so that its uses
// are unknown and silent.
func (o *Object) markGone(name string) {
	if o.gone.names == nil {
		o.gone.names = make(map[string]struct{})
	}
	o.gone.names[name] = struct{}{}
}

// useMissing is the error of a use of name, a name the object does not define,
// which is err: it is reported the first time, and the use is unknown, so the
// compile goes on, and a later use of the name is silent. It returns false when
// the compile ends at err instead.
func (o *Object) useMissing(name string, err *token.Error) bool {
	if o.Report == nil {
		return false
	}
	if o.isGone(name) {
		return true
	}
	if !o.report(err) {
		return false
	}
	o.markGone(name)
	return true
}

// seenGone is for a statement or line that fails on name, a name the object does
// not define, and whose error the statement or line reports itself as it is
// passed over. It reports whether the name has been met before, which makes the
// error silent, and notes it if not.
func (o *Object) seenGone(name string) bool {
	if o.Report == nil {
		return false
	}
	if o.isGone(name) {
		return true
	}
	o.markGone(name)
	return false
}

// seenMember is seenGone for the member name of the child whose file number is
// file, which the child does not have. Every member of a child whose file was
// not found is there.
func (o *Object) seenMember(file int, name string) bool {
	if o.Report == nil {
		return false
	}
	if o.absentChild(file) {
		return true
	}
	ref := memberRef{file: file, name: name}
	if _, seen := o.gone.members[ref]; seen {
		return true
	}
	if o.gone.members == nil {
		o.gone.members = make(map[memberRef]struct{})
	}
	o.gone.members[ref] = struct{}{}
	return false
}

// useMissingMember is the error of a use of the member name of the child whose
// file number is file, which the child does not have, and is err: it is reported
// once for the child and the member, and the use is then unknown. It returns
// false when the compile ends at err instead.
func (o *Object) useMissingMember(file int, name string, err *token.Error) bool {
	if o.Report == nil {
		return false
	}
	return o.seenMember(file, name) || o.report(err)
}

// MarkAbsent records that the child whose file number is file was not found,
// which is reported already: every member of it is there, with any parameters.
func (o *Object) MarkAbsent(file int) {
	if o.gone.children == nil {
		o.gone.children = make(map[int]struct{})
	}
	o.gone.children[file] = struct{}{}
}

// HasAbsent reports whether any child of the object was not found, or its OBJ
// line failed.
func (o *Object) HasAbsent() bool { return len(o.gone.children) > 0 }

// Unfinished reports whether the object's program is not whole, so that it ends
// before it is linked: a child of it is not there, or the body of a method was
// not compiled.
func (o *Object) Unfinished() bool { return o.HasAbsent() || o.gone.skipped }

// markFailed records that the definition of each of names failed, those of them
// that nothing defines: every use of one is unknown and silent.
func (o *Object) markFailed(names []string) {
	for _, name := range names {
		if e, ok := o.Symbols.Find(name); !ok || e.Type == symbols.Undefined {
			o.markGone(name)
		}
	}
}

// itemFailed reports err, the error of the CON item that starts at the token at
// index at and ends at the token at index end, and records that its names have no
// value. It says whether the compile goes on.
func (o *Object) itemFailed(err *token.Error, at, end int, names []string) bool {
	if !o.report(err) {
		return false
	}
	if o.gone.items == nil {
		o.gone.items = make(map[int]int)
	}
	o.gone.items[at] = end
	o.markFailed(names)
	return true
}

// resumeAt moves the reader to the end of the line the element it read last is
// on, which is where it goes on after a definition that failed.
func (r *reader) resumeAt() {
	r.cur.Seek(lineEnd(r.f.Tokens, max(r.cur.Mark()-1, 0)))
}

// failure is the error err of a definition that the compile can go on past, and
// reports it: it returns false when the compile ends at err instead.
func (o *Object) failure(err *token.Error) bool {
	return o.Report != nil && errtext.PerItem(err.Msg) && o.report(err)
}

// absentChild reports whether the child whose file number is file was not found.
func (o *Object) absentChild(file int) bool {
	_, ok := o.gone.children[file]
	return ok
}

// absent is the object as the Absences of an expression.
type absent struct{ o *Object }

func (a absent) Name(name string, err *token.Error) bool { return a.o.useMissing(name, err) }

func (a absent) Member(file int, name string, err *token.Error) bool {
	return a.o.useMissingMember(file, name, err)
}

func (a absent) NoValue(name string) { a.o.markGone(name) }

func (a absent) Failed(err *token.Error, at, end int, names []string) bool {
	return a.o.itemFailed(err, at, end, names)
}

func (a absent) Gone(name string) bool { return a.o.isGone(name) }

func (a absent) Failure(at int) (end int, failed bool) {
	end, failed = a.o.gone.items[at]
	return end, failed
}

// unknown is the error of a statement, line or item that cannot go on past a
// value it does not know, because what it lays out or checks depends on it. The
// error that made the value unknown is reported already, so this one adds
// nothing to what is.
func (r *reader) unknown() *token.Error {
	return &token.Error{Recorded: true, Start: r.start, End: r.end, Pos: r.f.Position(r.start)}
}

// missing is the error of the element tok, which is not an expression term or a
// variable, where msg says one is wanted. If tok is a name the object does not
// define, the error is reported the first time, as the statement is passed over,
// and the statement is passed over silently wherever the name is met again.
func (p *methodPass) missing(tok token.Token, msg errtext.Error) *token.Error {
	if tok.Type == symbols.Undefined && tok.Name != "" && p.o.seenGone(tok.Name) {
		return p.unknown()
	}
	return p.fail(msg)
}
