PUB main
  return

DAT
        org     0
one     mov     a, b
:loop   djnz    a, #:loop
two     mov     a, b
:loop   djnz    a, #:loop
        jmp     #:fwd
:fwd    jmp     #one
a       long    0
b       long    1
