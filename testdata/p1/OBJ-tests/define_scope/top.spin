' first line is not a directive
#define TOPDEF 1
OBJ
  a : "child1"
  b : "child2"

PUB main
  return a.v + b.v
#ifdef LEAK
#error top sees LEAK
#endif
#ifdef CHILD2DEF
#error top sees CHILD2DEF
#endif
