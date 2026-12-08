' The same child constant sizing a VAR array, which OpenSpin accepts.

OBJ
  c : "child"

VAR
  long held[c#SIZE]

PUB init
  held[0] := 1
