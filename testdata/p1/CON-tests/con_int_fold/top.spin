{ Integer constant folding: every operator, 32-bit wrap, shift and rotate counts
  taken as (count & $FF) then mod 32, divide by zero, unsigned-high ** with its lost carry.
  The values land in DAT so the output bytes show the folded constants. }
PUB main
DAT
  long 1 << 31
  long 1 << 256
  long $80000000 >> 1
  long $80000000 ~> 1
  long $12345678 -> 4
  long $12345678 <- 4
  long |< 0
  long |< 31
  long >| 0
  long >| 1
  long >| $80000000
  long >| $ffff
  long $12345678 >< 8
  long $12345678 >< 32
  long $12345678 >< 0
  long $12345678 >< 40
  long -$80000000
  long ||(-5)
  long ||$80000000
  long !5
  long ^^15
  long ^^$7fffffff
  long ^^(-1)
  long ^^$ffffffff
  long 7 // 3
  long -7 // 3
  long 7 // -3
  long -7 / 2
  long $7fffffff * 2
  long 5 #> 7
  long 5 <# 7
  long -5 #> 7
  long -5 <# -7
  long 3 < 4
  long 4 < 3
  long -1 > 1
  long 3 == 3
  long 3 <> 3
  long 3 =< 3
  long 3 => 4
  long 5 AND 0
  long 5 AND 7
  long 0 OR 0
  long 0 OR 9
  long NOT 0
  long NOT 5
  long $f0 & $3c
  long $f0 | $3c
  long $f0 ^ $3c
  long 1 + 2 * 3
  long 10 - 3 - 2
  long 2 * 3 << 1
  long 1 | 2 & 3
  long 1 + 2 < 4
  long NOT 1 + 1
  long -2147483648
  long $7fffffff + 1
  long 100 // 7 * 7
  long 1+(1+(1+(1+(1+(1+(1+(1+1)))))))
  long +5 + +3
  long -(-(-(3)))
  long 5 OR 0
