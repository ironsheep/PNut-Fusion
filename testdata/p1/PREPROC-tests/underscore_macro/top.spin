' first line is not a directive
#define _X 1
#ifdef _X
CON
  v = _X
#endif

PUB main
  return v
