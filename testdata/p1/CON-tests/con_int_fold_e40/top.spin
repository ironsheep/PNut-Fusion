{ Integer constant folding: every operator, 32-bit wrap, shift and rotate counts
  taken as (count & $FF) then mod 32, divide by zero, unsigned-high ** with its lost carry.
  The values land in DAT so the output bytes show the folded constants. }
PUB main
DAT
  long !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!5
  long - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - 5
