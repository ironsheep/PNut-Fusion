VAR
  long x, y, stk[16]
PUB main
  x := cognew(foo(1), @stk 5)
PUB foo(a)
  return a
