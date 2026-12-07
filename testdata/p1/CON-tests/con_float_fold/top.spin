{ Floating-point constant folding: single-precision literals via strtod then (float),
  float()/round()/trunc(), float operators, compares and logic returning 1.0/0.0,
  infinities, NaN, negative zero. The values land in DAT so the output bytes show them. }
PUB main
DAT
  long 1.5
  long 0.1
  long 3.4e38
  long 1.0e-45
  long 1e-50
  long 16777217.0
  long 1.00000017881393432617187499
  long float(3)
  long float(-3)
  long float($7fffffff)
  long float($1000001)
  long float($ffffff01)
  long round(2.5)
  long round(-2.5)
  long round(-0.6)
  long round(-1.6)
  long round(1.4)
  long trunc(-2.7)
  long trunc(2.7)
  long 1.5 + 2.25
  long 1.0 / 3.0
  long 1.0 / 0.0
  long -1.0
  long -(1.0)
  long ||(-2.5)
  long ^^2.0
  long 1.0 < 2.0
  long 2.0 < 1.0
  long 2.0 #> 1.0
  long 2.0 <# 1.0
  long NOT 0.0
  long NOT 1.5
  long 1.5 AND 2.0
  long 0.0 AND 2.0
  long 0.0 OR 2.0
  long 0.0 OR 0.0
  long float(1) / float(3)
  long PI * 2.0
  long PI
  long 1.0 == 1.0
  long 1.0 <> 1.0
  long 3.0e38 * 10.0
  long -3.0e38 * 10.0
  long 1.0e38 * 1.0e38 - 1.0e38 * 1.0e38
  long 0.0 - 0.0
  long -0.0
  long NOT -0.0
  long (1.0/0.0) == (1.0/0.0)
  long 0.0 / 0.0 == 0.0 / 0.0
  long 0.0 / 0.0 < 1.0
  long 1.0 + 1.0e-8 + 1.0e-8
  long 2.0 * 3.0 + 1.0
  long 1.0 + 2.0 * 3.0
  long 10.0 - 4.0 - 3.0
  long 0.1 + 0.2
  long 100.0 / 7.0
  long 1_000.5
  long 1e3
  long 1E+3
  long 5.0e-1
  long 1.5 =< 1.5
  long 1.5 => 2.5
  long 1.5 > 0.5
  long 1.5 <> 1.5
