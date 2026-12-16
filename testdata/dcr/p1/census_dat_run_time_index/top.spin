PUB main | i, v
  i := cnt & 7
  v := byte[@table][i]
  repeat

DAT
table   byte 1, 2, 3, 4

DAT
beside  byte 5, 6, 7, 8
