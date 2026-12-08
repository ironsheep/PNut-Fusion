' The child's constant copied into a constant of this object first, which
' then sizes the local array: OpenSpin rejects this form as well.

OBJ
  c : "child"

CON
  COUNT = c#SIZE

PUB init | params[COUNT]
  params[0] := 1
