PUB main | i, v
  i := cnt & 7
  repeat
    v := byte[@first][i]

DAT
first   byte 1, 2, 3, 4

DAT
second  byte 5, 6, 7, 8
