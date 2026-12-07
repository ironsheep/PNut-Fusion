{ Integer constant folding: every operator, 32-bit wrap, shift and rotate counts
  taken as (count & $FF) then mod 32, divide by zero, unsigned-high ** with its lost carry.
  The values land in DAT so the output bytes show the folded constants. }
PUB main
DAT
  long $ffff0000 ** $ffff0000
  long $12345678 ** $9abcdef0
  long -1 ** -1
  long $80000000 ** 2
  long $ffffffff ** $ffffffff
  long $0000ffff ** $0001ffff
  long $7fffffff ** $7fffffff
