{ Floating-point constant folding: single-precision literals via strtod then (float),
  float()/round()/trunc(), float operators, compares and logic returning 1.0/0.0,
  infinities, NaN, negative zero. The values land in DAT so the output bytes show them. }
PUB main
DAT
  long round(3.0e9)
  long trunc(3.0e9)
  long trunc(-3.0e9)
  long trunc(1.0e20)
  long 0.0 / 0.0
