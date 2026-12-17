PUB main | x
  x := 1

DAT
        org     0
a       long    0
start   mov     a, #1
bad1    mov     a, a c
        add     a, a c
bad2    sub     a, a c
        jmp     #bad1
        jmp     #bad2
        mov     a, nosuch
