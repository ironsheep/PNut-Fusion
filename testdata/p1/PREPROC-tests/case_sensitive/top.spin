' first line is not a directive
#define Foo 1
#ifdef FOO
CON
  upper_defined = 1
#endif
#ifdef Foo
CON
  v = foo
#endif

PUB main
  return v
