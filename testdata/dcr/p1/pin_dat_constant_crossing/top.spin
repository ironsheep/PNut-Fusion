VAR
  byte copy[8]

PUB main
  bytemove(@copy, @first, 8)
  repeat

DAT
first   byte 1, 2, 3, 4

DAT
second  byte 5, 6, 7, 8

DAT
gone    byte 9, 10, 11, 12
