' The PASM instructions of memory, shifts, bit tests and logic, each with a
' register source and an immediate source.

PUB main
  return

DAT
        org     0

        wrbyte  a, b
        wrbyte  a, #5
        rdbyte  a, b
        rdbyte  a, #5
        wrword  a, b
        wrword  a, #5
        rdword  a, b
        rdword  a, #5
        wrlong  a, b
        wrlong  a, #5
        rdlong  a, b
        rdlong  a, #5
        hubop   a, b
        hubop   a, #4

        mul     a, b
        mul     a, #5
        muls    a, b
        muls    a, #5

        enc     a, b
        enc     a, #5
        ones    a, b
        ones    a, #5
        ror     a, b
        ror     a, #5
        rol     a, b
        rol     a, #5
        shr     a, b
        shr     a, #5
        shl     a, b
        shl     a, #5
        rcr     a, b
        rcr     a, #5
        rcl     a, b
        rcl     a, #5
        sar     a, b
        sar     a, #5
        rev     a, b
        rev     a, #5

        mins    a, b
        mins    a, #5
        maxs    a, b
        maxs    a, #5
        min     a, b
        min     a, #5
        max     a, b
        max     a, #5

        movs    a, b
        movs    a, #5
        movd    a, b
        movd    a, #5
        movi    a, b
        movi    a, #5
        mov     a, b
        mov     a, #5

        and     a, b
        and     a, #5
        andn    a, b
        andn    a, #5
        or      a, b
        or      a, #5
        xor     a, b
        xor     a, #5

        muxc    a, b
        muxc    a, #5
        muxnc   a, b
        muxnc   a, #5
        muxz    a, b
        muxz    a, #5
        muxnz   a, b
        muxnz   a, #5

        neg     a, b
        neg     a, #5
        abs     a, b
        abs     a, #5
        absneg  a, b
        absneg  a, #5
        negc    a, b
        negc    a, #5
        negnc   a, b
        negnc   a, #5
        negz    a, b
        negz    a, #5
        negnz   a, b
        negnz   a, #5

        test    a, b
        test    a, #5
        testn   a, b
        testn   a, #5

a       long    0
b       long    1
