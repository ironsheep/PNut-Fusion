{ The unary operators, and the punctuation forms: post-clear, post-set, random,
  increment, decrement, address, absolute address and the abort trap. }
VAR
  long v, list[4]
  byte c, str[8]

PUB main : x | a, b
  a := 100
  b := 7

  x := -a
  x := !a
  x := ||a
  x := >|a
  x := |<b
  x := ^^a
  x := NOT a
  x := - -a
  x := +a
  x := !!a

  a~
  a~~
  b?
  ?b
  x := a?
  x := ?a
  x := b~
  x := b~~
  v~
  v~~
  c~
  c~~
  list[1]~
  list[2]~~
  byte[@str][3]~
  str[1]~~
  v?
  list[1]?

  ++a
  a++
  --a
  a--
  x := ++a
  x := a++
  x := --a
  x := a--
  ++v
  v--
  ++c
  list[2]++
  --list[3]
  x := ++list[1]
  x := str[2]--

  x := @a
  x := @v
  x := @list
  x := @list[2]
  x := @str
  x := @@a
  x := @@v
  x := @@list[1]
  x := @@str[2]
  x := word[@v]
  x := long[@@v]
  x := @entry
  x := @@entry

  \helper(a)
  x := \helper(a)
  \helper(a)
  \helper(b)

PRI helper(n) : r
  r := n
  abort r

DAT
entry   long    0
