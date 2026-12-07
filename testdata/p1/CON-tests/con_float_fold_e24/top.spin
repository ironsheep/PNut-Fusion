{ Floating-point constant folding: single-precision literals via strtod then (float),
  float()/round()/trunc(), float operators, compares and logic returning 1.0/0.0,
  infinities, NaN, negative zero. The values land in DAT so the output bytes show them. }
PUB main
DAT
  long 3.5e38
