VAR
  long stack[16]

PUB start
  cognew(run, @stack)

PRI run
  repeat
    waitcnt(cnt + 1000)

PRI spare
  repeat
