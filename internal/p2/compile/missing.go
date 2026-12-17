package compile

import (
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// absences is what an object's source uses that is not there, kept so that
// each cause is reported once however many places meet it. It holds names the
// object does not define, names it defines with a value no part of the compile
// knows, the members a child object lacks, and the children whose file was
// not found.
//
// A use of anything in it is unknown: its value takes part in no check, and
// the use is silent. The record is the object's own: a name another object
// lacks is that object's to report.
type absences struct {
	// names are the names known to be missing, or defined with no known value,
	// each reported once, upper case.
	names map[string]struct{}
	// members are the members a child lacks, by the child's declaration number.
	members map[memberRef]struct{}
	// children are the declaration numbers of the OBJ lines whose file was not
	// found. Such a child is a wildcard: every member it is asked for is there.
	children map[int]struct{}
	// unlinked is set when a child of the object has no program to link: its
	// file was not found, or it ended past its errors without one.
	unlinked bool
}

// memberRef names a member of a child object.
type memberRef struct {
	child int
	name  string
}

// anyParams marks the value of a child's method that is a wildcard: it takes
// the parameters it is given, and gives the results its use needs. The bit is
// above every field of a method's value.
const anyParams uint32 = 1 << 31

// wildMethod reports whether v, the value of a child's method, is a wildcard.
func wildMethod(v uint32) bool { return v&anyParams != 0 }

// report gives err, an error found at the cursor that the compile can go on
// past, to the compile's errors. It returns nil when the compile is to go on.
// With no collector the compile ends at err, which is returned as it is, for
// its caller to give a place.
//
// An error the second assembler pass finds in a line the first one failed is not
// reported, as passDatLine does not report it: the line is the first pass's.
func (o *object) report(err error) error {
	if o.s.errs == nil {
		return err
	}
	if d := o.dat; d != nil && d.pass == 1 && !d.inline {
		if _, again := o.datFailed[d.line.start]; again {
			return nil
		}
	}
	return o.s.errs.Add(o.cur.at(err))
}

// isGone reports whether name is known to be missing, or to have no known value.
func (o *object) isGone(name string) bool {
	_, gone := o.gone.names[name]
	return gone
}

// markGone records that name has no value the compile knows, so that its uses
// are unknown and silent.
func (o *object) markGone(name string) {
	if o.gone.names == nil {
		o.gone.names = make(map[string]struct{})
	}
	o.gone.names[name] = struct{}{}
}

// useMissing is the error of a use of name, a name the object does not define:
// err is reported the first time, and the use is unknown, so the compile goes on
// with nil; a later use of the name is silent. With no collector the compile ends
// at err, which is returned as it is.
func (o *object) useMissing(name string, err error) error {
	if o.s.errs == nil {
		return err
	}
	if o.isGone(name) {
		return nil
	}
	if end := o.report(err); end != nil {
		return end
	}
	o.markGone(name)
	return nil
}

// unknownTerm is the error of a statement or term whose first token is not one
// the compiler can read: err. If the token is a name the object does not define,
// err is reported the first time, and the statement is passed over silently,
// here and wherever the name is met again; the statement is the unit of
// recovery, so an expression holding such a name is compiled no further.
func (o *object) unknownTerm(err error) error {
	t := o.cur.cur
	if o.s.errs == nil {
		return err
	}
	if o.unknownMember {
		// A member a child lacks, which is reported where it is first met.
		return errlist.ErrRecorded
	}
	if t.Type != spin2.TypeUndefined {
		return err
	}
	if end := o.useMissing(t.Name, err); end != nil {
		return end
	}
	return errlist.ErrRecorded
}

// missingMember is the error of a member name a child object does not have: it
// is reported once for the child and the member, and the member is then a
// wildcard, as a child whose file is missing has them all. With no collector
// the compile ends at the error, which is returned as it is.
func (o *object) missingMember(child int, name string) error {
	if o.s.errs == nil {
		return errtext.ExpectedObjectMember
	}
	ref := memberRef{child: child, name: name}
	if _, seen := o.gone.members[ref]; !seen {
		if end := o.report(errtext.ExpectedObjectMember); end != nil {
			return end
		}
		if o.gone.members == nil {
			o.gone.members = make(map[memberRef]struct{})
		}
		o.gone.members[ref] = struct{}{}
	}
	return nil
}

// absentChild reports whether the child declared as id is one whose file was
// not found.
func (o *object) absentChild(id int) bool {
	_, absent := o.gone.children[id]
	return absent
}

// markAbsent records that the child declared as id has no file.
func (o *object) markAbsent(id int) {
	if o.gone.children == nil {
		o.gone.children = make(map[int]struct{})
	}
	o.gone.children[id] = struct{}{}
	o.gone.unlinked = true
}

// unknownValue is the error of a part of the compile that cannot go on past a
// value it does not know, because what it lays out or checks depends on it. The
// error that made the value unknown is in the compile's errors already, so this
// one adds nothing to them.
var unknownValue = errlist.ErrRecorded
