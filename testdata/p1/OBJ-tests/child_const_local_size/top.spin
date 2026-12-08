' A local array sized by a child object's constant. OpenSpin sizes a
' method's locals before it compiles the child objects, so the child's
' constant is not yet known there.

OBJ
  c : "child"

PUB init | params[c#SIZE]
  params[0] := 1
