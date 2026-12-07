{{ Top of file doc comment.
   Second line of the block. }}
CON
  x = 1  ' plain comment, not doc

PUB main(a, b) : r | t
'' Short doc line for main.
{{ Block doc comment
   for main. }}
  r := a + b + x
  ' ordinary comment

PRI helper
'' A private method comment.
  return 0

PUB second(c)
  return c
