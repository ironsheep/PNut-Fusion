{ map_demo: an OBJ array, two identical copies, and two files that compile to one image }
CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000

VAR
  byte  flag
  long  ticks
  word  count

OBJ
  led[3] : "demo_led"
  left   : "demo_motor"
  right  : "demo_motor"
  trace  : "demo_twin"

PUB main | i
  cognew(@blink, 0)
  repeat
    repeat i from 0 to 2
      led[i].toggle
    left.go(1)
    right.go(-1)
    trace.put(ticks++)

DAT
version byte    1, 0
        org     0
blink   mov     dira, #1
        xor     outa, #1
        jmp     #blink
