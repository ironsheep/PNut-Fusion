' first line is not a directive
#define ONE 1
#define TWO ONE + 1
#define EMPTY
#define TWO 22
#define GONE 9
#undef GONE
#warn warn text here
#warning warning text here
#info info text here
#ifdef GONE
CON
  gone_yes = 1
#elseifdef ONE
CON
  one_yes = ONE
#else
CON
  neither = 1
#endif
#ifndef GONE
CON
  gone_no = 1
#endif
#ifdef MISSING
#ifdef ONE
CON
  nested_skipped = 1
#endif
#define INSKIPPED 5
#warn not shown
#error not shown
#include "nothere.spin"
#undef ONE
#elseifdef MISSING
CON
  not_taken = 1
#elseifndef MISSING
CON
  elseifndef_taken = TWO
#elseifdef ONE
CON
  skiprest_elseifdef = 1
#else
CON
  skiprest_else = 1
#endif
#ifdef ONE
CON
  first_branch = 1
#else
CON
  else_skipped = 1
#endif
#ifdef INSKIPPED
CON
  inskipped_leaked = 1
#endif
#ifdef __SPIN__
CON
  spin_defined = 1
#endif
#ifdef __TARGET__
CON
  target_defined = 1
#endif
#ifndef ONE
CON
  one_undefined = 1
#elseifdef MISSING
CON
  e1 = 1
#else
CON
  else_taken_after_skip = 1
#endif
CON
  b_val = ONE EMPTY

PUB main
  return one_yes + TWO
