{ demo_buf: no VAR at all, so each instance's VAR block is empty }
DAT
buffer  byte    0[8]
tail    long    0

PUB put(value)
  tail := value
  buffer[0] := value
