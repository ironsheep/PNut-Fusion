'' Top doc line one
'' Top doc line two

CON
  x = 1

PUB first(a, b, c) : result1 | l
'' First method doc
  return a

PUB second : RESULT
  return 0

PRI hidden(z)
  return z

PUB third(p)
{{ block doc
   two lines }}
  return p

PUB   fourth  (  q ,  r  )  :  OUTV
  return q
