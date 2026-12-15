{ Bit reverse of a constant past 32 bits. The values land in DAT so the output
  bytes show the folded constants. }
PUB main
DAT
' Bit reverse past 32 on values with the top bit set. The first two are
' controls.
  long $12345678 >< 32
  long $12345678 >< 8
  long -1 >< 33
  long -1 >< 40
  long $80000000 >< 40
