{ Every operator folded in a constant expression: the integer operators, the
  float operators, the float words, CONSTANT and STRING. The folded values
  land in DAT, so the output bytes show them. }
CON
  mask = $f0f0
  count = 4

PUB main : s
  s := constant(mask & $ff + count)
  s := constant(float(3) * 2.5)
  s := string("one", 13, 10, "two")

DAT
  long 1 << 4
  long $80000000 >> 4
  long $80000000 ~> 4
  long $12345678 -> 8
  long $12345678 <- 8
  long $12345678 >< 8
  long 5 #> 7
  long 7 #> 5
  long 5 <# 7
  long 7 <# 5
  long -5 #> 7
  long -7 #> -5
  long -5 <# 7
  long -7 <# -5
  long $f0 & $3c
  long $f0 | $3c
  long $f0 ^ $3c
  long 10 + 3
  long 10 - 3
  long 10 * 3
  long 1_000_000 ** 5_000_000
  long 100 / 7
  long -100 / 7
  long 100 // 7
  long -100 // 7
  long 3 < 4
  long 4 < 3
  long 4 > 3
  long 3 > 4
  long 3 <> 3
  long 3 <> 4
  long 3 == 3
  long 3 == 4
  long 3 =< 3
  long 4 =< 3
  long 3 => 3
  long 3 => 4
  long 5 AND 7
  long 5 AND 0
  long 0 OR 9
  long 0 OR 0
  long !5
  long ||(-5)
  long >| $ffff
  long |< 12
  long ^^1000
  long NOT 0
  long NOT 5
  long -(5)
  long +5
  long 1 + 2 * 3 - 4 / 2
  long (1 + 2) * (3 - 4)
  long 1 | 2 & 3 ^ 4
  long 1 + 2 < 4 AND 3 > 2 OR 0

  long float(3)
  long float(-3)
  long round(2.4)
  long round(3.7)
  long trunc(2.7)
  long trunc(-2.7)
  long 1.5 + 2.25
  long 5.5 - 2.25
  long 1.5 * 4.0
  long 7.0 / 2.0
  long 1.5 < 2.5
  long 2.5 < 1.5
  long 2.5 > 1.5
  long 1.5 > 2.5
  long 1.5 == 1.5
  long 1.5 <> 1.5
  long 1.5 =< 1.5
  long 1.5 => 2.5
  long 2.0 #> 1.0
  long 1.0 #> 2.0
  long 2.0 <# 1.0
  long 1.0 <# 2.0
  long -(1.5)
  long ||(-2.5)
  long ^^4.0
  long NOT 0.0
  long NOT 1.5
  long 1.5 AND 2.0
  long 0.0 AND 2.0
  long 0.0 OR 2.0
  long 0.0 OR 0.0
  long float(mask) / 4.0
  long float(count) * 0.5
