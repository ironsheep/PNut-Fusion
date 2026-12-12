' The sixteen special registers, as PASM operands and in a Spin method.

PUB main : x
  x := par
  x := cnt
  x := ina
  x := inb
  x := outa
  x := outb
  x := dira
  x := dirb
  x := ctra
  x := ctrb
  x := frqa
  x := frqb
  x := phsa
  x := phsb
  x := vcfg
  x := vscl
  outa := x
  outb := x
  dira := x
  dirb := x
  ctra := x
  ctrb := x
  frqa := x
  frqb := x
  phsa := x
  phsb := x
  vcfg := x
  vscl := x
  outa[3..0] := x
  dira[7] := 1
  x := ina[7..4]

DAT
        org     0

        mov     a, par
        mov     a, cnt
        mov     a, ina
        mov     a, inb
        mov     a, outa
        mov     a, outb
        mov     a, dira
        mov     a, dirb
        mov     a, ctra
        mov     a, ctrb
        mov     a, frqa
        mov     a, frqb
        mov     a, phsa
        mov     a, phsb
        mov     a, vcfg
        mov     a, vscl

        mov     par, a
        mov     cnt, a
        mov     outa, a
        mov     outb, a
        mov     dira, a
        mov     dirb, a
        mov     ctra, a
        mov     ctrb, a
        mov     frqa, a
        mov     frqb, a
        mov     phsa, a
        mov     phsb, a
        mov     vcfg, a
        mov     vscl, a

        and     outa, mask
        or      dira, mask
        add     phsa, frqa
        waitpeq a, ina

a       long    0
mask    long    $FF
