OBJ
  a : "gone1"
  b[X9] : "gone2"

PUB main | x
  a.start(1, 2)
  x := b[1].go + a.read(x)
  work(a.read(x))
  x := nosuch

PRI work(v)
  v := v
