{ demo_twin: the same bytes as demo_buf under other names, so the two make one image }
DAT
store   byte    0[8]
last    long    0

PUB put(value)
  last := value
  store[0] := value
