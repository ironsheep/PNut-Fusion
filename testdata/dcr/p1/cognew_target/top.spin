VAR
  long stack[16]

PUB main
  cognew(worker(1), @stack)
  repeat

PRI worker(n)
  repeat
    n++

PRI idle
  repeat
