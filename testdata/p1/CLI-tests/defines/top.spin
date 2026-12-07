CON
#ifdef FOO
  a = 1
#else
  a = 2
#endif
#ifdef BAR
  b = 10
#else
  b = 20
#endif
#ifdef __SPIN__
  c = 100
#endif
#ifdef __TARGET__
  d = 200
#endif
#ifdef FOO
  e = FOO
#endif

PUB main
  return
