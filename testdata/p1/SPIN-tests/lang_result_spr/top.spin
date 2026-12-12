{ The RESULT variable, the special-purpose register array SPR, and size
  overrides on variables: the sizes of VAR and local declarations and the
  .byte, .word and .long forms. }
VAR
  long lv, la[4]
  word wv, wa[4]
  byte bv, ba[8]

PUB main : r | a, arr[4]
  result := 5
  r := result
  result += 1
  result := result * 2 + r

  spr[0] := 1
  r := spr[15]
  a := 3
  spr[a] := r
  r := spr[a]
  spr[a] += 1

  r := lv.byte[1]
  r := lv.word[1]
  r := lv.long[0]
  r := wv.byte[1]
  r := wv.word[0]
  r := bv.byte[0]
  r := la.word[1]
  r := wa.byte[1]
  r := ba.byte[0]
  lv.byte[2] := 7
  lv.word[1] := $1234
  lv.long[0] := $12345678
  wv.byte[1] := 3
  la.byte[3] := 9
  la.word[0] := 5

  a.byte[1] := 2
  a.word[1] := 3
  r := a.byte[2]
  r := a.word[0]
  r.byte[3] := 1
  a.long[0] := 4

  bv := 255
  wv := 65535
  lv := -1
  ba[3] := bv
  wa[1] := wv
  la[1] := lv
  r := ba[3] + wa[1] + la[1]
  ba[2]++
  wa[0] += 2
  la[0] *= 3
  arr[1] := r
  arr[a] := arr[0]
  r := arr.byte[0] + arr.word[3]
  r := byte[@arr][5]

  r := byte[@lv][2]
  r := word[@lv][1]
  r := long[@lv]
  r := byte[@ba]
  byte[@ba][1] := 4
  word[@wa][1] := 5
  long[@la][1] := 6
  r := byte[a]
  word[a] := r
  long[a][2] := r

  r := helper
  r := helper2(1)

PRI helper
  result := 3

PRI helper2(n)
  result := n
  result++
