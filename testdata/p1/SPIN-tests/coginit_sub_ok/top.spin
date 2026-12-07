PUB main | x, stk[10]
  coginit(1, worker(x, 2), @stk)
  coginit(x, worker2, @stk)

PRI worker(a, b) | y
  y := a + b

PRI worker2 | y
  y := 1
