{ Constant values whose bits depend on how the compiler reads a float
  literal and folds float arithmetic. Every line compiles, and the image
  holds each long in order. }
PUB main
DAT
' Float literals. The first six are the floats nearest to their values.
  long 1.5
  long 0.1
  long 2.5
  long 100.0
  long 1.0e10
  long 6.02214076e23
  long 9.4
  long 5.2
  long 0.98
  long 0.18
  long 3.14159265
  long 20518719.0
  long 20518719
  long 0.663e-2
  long 8.8e26
  long 901156.9660
  long 33205.362898e-37
  long 3647556667.2176
  long 0.587e33
' A written exponent of 255.
  long 1e-255
' Float arithmetic, and round of float.
  long 1.5 + 2.25
  long 1.0 / 3.0
  long float(1) / float(3)
  long 0.7 + 1.1
  long 0.7 - 2.2
  long 0.7 - 1.7
  long 1.1 - 3.3
  long 2.2 + 5.5
  long round(float(8388609))
  long round(float(8388611))
  long round(float(16777215))
  long round(float(-8388609))
' Literals below the smallest normal float, one too small for any float,
' and one exactly halfway between two floats.
  long 7.0e-45
  long 2.1e-45
  long 1.0e-39
  long 1e-50
  long 1.000000059604644775390625
