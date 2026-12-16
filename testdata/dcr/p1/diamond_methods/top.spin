PUB main
  left
  right
  repeat

PRI left
  bottom

PRI right
  bottom

PRI bottom
  waitcnt(cnt + 1000)

PRI dead
  bottom
