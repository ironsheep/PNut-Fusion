CON
  A = 5

PUB main | x
  x := A
  x := nosuch1
  x := helper(x)

PUB second | y
  y := A +
  y := 1

PRI helper(v) : r
  r := v * 2
  r := nosuch3 + v
