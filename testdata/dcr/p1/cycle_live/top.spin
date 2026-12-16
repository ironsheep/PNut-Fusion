PUB main
  ping(3)
  repeat

PRI ping(n)
  if n > 0
    pong(n - 1)

PRI pong(n)
  if n > 0
    ping(n - 1)
