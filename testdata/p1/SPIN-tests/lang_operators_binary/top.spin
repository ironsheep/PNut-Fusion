{ Every binary operator evaluated at run time, and every operator's
  assignment form. }
VAR
  long v, w
  word h
  byte c

PUB main : x | a, b
  a := 100
  b := 7

  x := a -> b
  x := a <- b
  x := a >> b
  x := a << b
  x := a ~> b
  x := a >< b
  x := a #> b
  x := a <# b
  x := a & b
  x := a | b
  x := a ^ b
  x := a + b
  x := a - b
  x := a * b
  x := a ** b
  x := a / b
  x := a // b
  x := a < b
  x := a > b
  x := a <> b
  x := a == b
  x := a =< b
  x := a => b
  x := a AND b
  x := a OR b

  a ->= b
  a <-= b
  a >>= b
  a <<= b
  a ~>= b
  a ><= b
  a #>= b
  a <#= b
  a &= b
  a |= b
  a ^= b
  a += b
  a -= b
  a *= b
  a **= b
  a /= b
  a //= b
  a <= b
  a >= b
  a <>= b
  a === b
  a =<= b
  a =>= b
  a AND= b
  a OR= b

  v := a + b * w - h / 3
  h += c
  c -= v
  w := (a + b) * (a - b) // 5
  x := a + b - b + a - b
