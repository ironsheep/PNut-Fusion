{ In-range constant folding: the control for the legs that fold out-of-range
  operands. The folded values land in DAT so the image shows them. }
PUB main
DAT
  long 7 / 2
  long 7 // 2
  long -7 / 2
  long -7 // 2
  long 1 << 31
  long 1 << 1
  long $80000000 ~> 8
  long $12345678 -> 4
  long round(3.0e3)
  long trunc(-3.0e3)
  long $ffff0000 ** $ffff0000
