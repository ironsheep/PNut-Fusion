PUB main
  return

DAT
        org     0
        mov     a, b                    ' 1
        if_z    mov a, #5 wz,wc         ' 2
        and     a, b                    ' 3
        or      a, b nr                 ' 4
        waitcnt a, #1                   ' 5
        cogid   a                       ' 6
        cogstop a wc                    ' 7
        clkset  a                       ' 8
        jmp     a                       ' 9
        jmp     #subr                   ' 10
        call    #subr                   ' 11
subr    add     a, b wr,nr              ' 12
subr_ret ret wz                         ' 13
        rdlong  a, b                    ' 14
        wrbyte  a, #3                   ' 15
        hubop   a, #4                   ' 16
        mov     a, par                  ' 17
        mov     a, #$                   ' 18
        mov     a, $                    ' 19
        if_never mov a, b               ' 20
a       long    0
b       long    1
