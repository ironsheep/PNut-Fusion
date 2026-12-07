OBJ
  j : "jobj"

VAR
  long stack[32]

PUB start
  cognew(worker, @stack)

PRI worker
  j.run
