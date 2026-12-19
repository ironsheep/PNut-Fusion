' Forms of Spin and PASM that few programs use, each written once and each with
' its part in the image: operators that assign inside an expression, ways to
' name a value or an object, IFNOT and ELSEIFNOT, constants beside the edge of a
' shorter encoding, and DAT lines that a label or a directive changes.

CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000

  #4, FIRST, SECOND                     ' a list that starts with its first value

CON
  ZIP, UNIT                             ' a list with no start, so it begins at 0

OBJ
  c    : "child"
  d[2] : "child"

VAR
  long v[4]
  byte bytes[8]

PUB main(i) | x, y, big[40], z[4], n

  ' Binary operators that assign, with the result used

  x := (y #>= i)
  x := (y *= i)
  x := (y **= i)
  x := (y /= i)
  x := (y //= i)
  x := (y <#= i)
  x := (y <<= i)
  x := (y <>= i)
  x := (y =<= i)
  x := (y === i)
  x := (y =>= i)
  x := (y >= i)
  x := (y ><= i)
  x := (y >>= i)
  x := (y and= i)
  x := (y or= i)
  x := (y ^= i)
  x := (y |= i)
  x := (y ~>= i)

  ' Unary operators that assign, as whole statements

  >|x
  ^^x
  |<x

  ' A child's float constant, the address of a byte in memory, and elements of a
  ' local array that starts far from the method's first local

  x := c#RATE
  x := constant(c#RATE)
  x := @byte[y]
  x := @z[i]
  z[i] += 3

  ' LOCKNEW with its result dropped, and calls that trap an abort in an array of
  ' objects, with the result used and dropped

  locknew
  x := \d[i].get(1)
  \d[i].get(2)

  ' IFNOT and ELSEIFNOT, with an ELSE and without one

  ifnot x
    y := 1
  elseif y
    y := 2
  elseifnot i
    y := 3
  else
    y := 4
  ifnot x
    y := ZIP
  elseif y
    y := UNIT

  ' NEXT inside a CASE, which has to drop what the CASE holds on the stack

  repeat n from 0 to 9
    case n
      1: next
      2: x := SECOND
    y += FIRST

  ' Constants beside the edge of a shorter encoding

  x := -255
  x := -258
  x := -65535
  x := -65538
  x := 16777214
  x := 16777217
  x := 65534
  x := 65537

DAT
empty         byte                      ' a label with a size and no value
wide          byte    long 1            ' one value of another size than its line
narrow        byte    byte 1            ' and one of the same size

              org     0
              rdlong  one, two wc       ' the carry flag on a read of hub memory
              jmp     #$                ' a jump to itself
one           long    0
two           long    0

              orgx                      ' from here a label's cog address is 0
              long    0
after         long    @after
              mov     one, #after
