' first line is not a directive
#else
#elseifdef X
#elseifndef X
#endif
#define
#define "quoted"
#undef
#undef 5x
#ifdef __SPIN__
#else
#else
#endif
#error stop here
CON
  v = 1

PUB main
  return v
#ifdef NEVER
