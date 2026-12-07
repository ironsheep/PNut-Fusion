''Top object doc line
CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000
  K = 42
  F = 1.5

VAR
  long v

OBJ
  c : "child"

PUB main(a, b) : r | t
''Main method doc
  r := a + b + K
  c.go(r)

PRI hidden
  v := 1

DAT
  org 0
start  mov val, #1
val    long 0
