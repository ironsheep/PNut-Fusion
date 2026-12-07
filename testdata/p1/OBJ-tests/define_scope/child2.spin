' child2
#ifdef LEAK
#warn child2 sees LEAK from sibling child1
#endif
#ifdef TOPDEF
#info child2 sees TOPDEF
#endif
#define CHILD2DEF 1
PUB v
  return 2
