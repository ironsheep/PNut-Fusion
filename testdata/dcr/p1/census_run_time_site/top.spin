VAR
  byte buffer[8]
VAR
  byte neighbour[8]

PUB main | n
  n := cnt & 15
  bytefill(@buffer, 0, n)
  repeat
