{ demo_led: every element of an OBJ array shares this image }
VAR
  byte  state

PUB toggle
  state := !state
