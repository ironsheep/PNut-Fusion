PUB main | x, stk[10]
  coginit(1, worker(x, 2), @stk)

PRI worker(a, b) | y
  y := a + b

PRI neverused
  return 1
