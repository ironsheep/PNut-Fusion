' first line is not a directive
#define A B
#define B 6
CON
  w = B
  v = A

PUB main
  return v + w
