#define LOUD
#ifdef LOUD
#warn the dropped child speaks
#endif

PUB go
  waitcnt(cnt + 1000)
