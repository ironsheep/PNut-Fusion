{ The block designators and the structure statements: IF and its parts, CASE,
  every form of REPEAT, NEXT, QUIT, RETURN and ABORT. }
DEV
  PRECOMPILE "pre1"
  ARCHIVE "arc1"

CON
  limit = 5
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000

VAR
  long total

OBJ

PUB main : r | i, j
  if i
    r := 1

  if i == 1
    r := 1
  else
    r := 2

  if i == 1
    r := 1
  elseif i == 2
    r := 2
  elseif i == 3
    r := 3
  else
    r := 4

  ifnot i
    r := 1

  ifnot i
    r := 1
  elseifnot j
    r := 2
  elseifnot total
    r := 3
  else
    r := 4

  if i
    if j
      r := 1
    else
      r := 2

  case i
    0: r := 10
    1, 3: r := 11
    4..6: r := 12
    7, 9..11, 13: r := 13
    other: r := 14

  case i
    1:
      r := 1
      j := 2
    2: r := 3
    other:
      r := 4

  case i
    limit: r := 1

  repeat
    r++
    if r > limit
      quit

  repeat 4
    r++

  repeat limit
    r--

  repeat i from 1 to 10
    r += i

  repeat i from 10 to 1
    r += i

  repeat i from 1 to 10 step 3
    r += i

  repeat i from 10 to 1 step 3
    r += i

  repeat while i < limit
    i++

  repeat until i == 0
    i--

  repeat
    i++
  while i < limit

  repeat
    i--
  until i == 0

  repeat i from 1 to 10
    if i == 3
      next
    if i == 8
      quit
    r += i

  repeat
    repeat j from 1 to 3
      if j == 2
        next
      r += j
    if r > 100
      quit

  repeat while i < 3
    i++
    if i == 2
      next
    r++

  if r == limit
    return

  if r == 6
    return r + 1

  if r == 7
    abort

  if r == 8
    abort r * 2

  helper(r)
  r := helper(i)

PRI helper(n) : out
  if n
    return n
  abort 1
  out := total + 1
