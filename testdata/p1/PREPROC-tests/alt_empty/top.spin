' first line is not a directive
#define NOVALUE
#define VALUED 5
#ifdef FOO
CON
  foo_defined = 1
#endif
#ifdef BAR
CON
  bar_defined = 1
#endif
CON
  total = VALUED NOVALUE

PUB main
  return foo_defined + bar_defined + total
