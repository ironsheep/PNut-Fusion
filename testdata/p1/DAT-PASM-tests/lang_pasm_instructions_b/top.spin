' The PASM instructions of arithmetic, compares, jumps, waits and the cog and
' lock operations, each with a register source and an immediate source where
' it has a source.

PUB main
  return

DAT
        org     0

        add     a, b
        add     a, #5
        sub     a, b
        sub     a, #5
        addabs  a, b
        addabs  a, #5
        subabs  a, b
        subabs  a, #5
        addx    a, b
        addx    a, #5
        subx    a, b
        subx    a, #5
        adds    a, b
        adds    a, #5
        subs    a, b
        subs    a, #5
        addsx   a, b
        addsx   a, #5
        subsx   a, b
        subsx   a, #5

        sumc    a, b
        sumc    a, #5
        sumnc   a, b
        sumnc   a, #5
        sumz    a, b
        sumz    a, #5
        sumnz   a, b
        sumnz   a, #5

        cmp     a, b
        cmp     a, #5
        cmps    a, b
        cmps    a, #5
        cmpsx   a, b
        cmpsx   a, #5
        cmpx    a, b
        cmpx    a, #5
        cmpsub  a, b
        cmpsub  a, #5

loop    djnz    a, b
        djnz    a, #loop
        tjnz    a, b
        tjnz    a, #loop
        tjz     a, b
        tjz     a, #loop
        jmpret  a, b
        jmpret  a, #loop
        jmp     b
        jmp     #loop
        call    #func
        ret

func    mov     a, b
func_ret ret

        waitpeq a, b
        waitpeq a, #5
        waitpne a, b
        waitpne a, #5
        waitcnt a, b
        waitcnt a, #5
        waitvid a, b
        waitvid a, #5

        clkset  a
        cogid   a
        coginit a
        cogstop a
        locknew a
        lockret a
        lockset a
        lockclr a

a       long    0
b       long    1
