{ Integer constant folding: every operator, 32-bit wrap, shift and rotate counts
  taken as (count & $FF) then mod 32, divide by zero, unsigned-high ** with its lost carry.
  The values land in DAT so the output bytes show the folded constants. }
PUB main
DAT
  long 1 << 32
  long 1 << 33
  long 1 << 255
  long $80000000 >> 32
  long $80000000 ~> 32
  long $80000000 ~> 40
  long $12345678 -> 0
  long $12345678 -> 32
  long $12345678 -> 36
  long $12345678 -> 255
  long $12345678 <- 0
  long $12345678 <- 32
  long $12345678 <- 36
  long $12345678 <- 255
  long |< 32
  long |< 33
