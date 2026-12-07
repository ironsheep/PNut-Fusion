' the define set by this file must not survive into the second reading
#ifdef ONCE
this line is not valid Spin
#else
#define ONCE
OBJ
  c : "child"
#endif

PUB main
  c.go
