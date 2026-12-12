#define LIMIT 10
CON ' modes {Spin2_Doc_CON}
  SHOWN = LIMIT                 ' a value the define on line 1 gives
#ifdef LIMIT
  KEPT = 1                      ' kept: LIMIT is defined
#endif
#ifndef LIMIT
  DROPPED = 2
#endif
PUB go
'' Does nothing.
