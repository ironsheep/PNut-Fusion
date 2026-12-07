PUB main
  return

DAT
        org     $10
start   mov     a, #1
        call    #subr
        jmp     #start
        jmp     start
:loop   djnz    a, #:loop
subr    add     a, b
subr_ret ret
        nop
a       long    1
b       res     1
c       res
d       res     3
        fit     $100
        fit
        org
e       long    2
        orgx
f       long    3
        nop
        org     $20
g       long    4
