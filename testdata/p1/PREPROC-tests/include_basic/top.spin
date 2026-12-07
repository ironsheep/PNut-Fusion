' first line is not a directive
#include "inc.spin"
#include "empty.spin"
#include "missing.spin"
CON
  total = inc_val + SHARED

PUB main
  return total
