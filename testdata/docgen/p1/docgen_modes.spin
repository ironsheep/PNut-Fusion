' docgen_modes: a P1 object whose documented CON block enumerates its modes
CON ' modes {Spin2_Doc_CON}
  ' the serial modes
  #0, MODE_IDLE, MODE_RX[2], MODE_TX ' after the receive pair
  MODE_LAST = MODE_TX ' the last mode
  MODE_SPARE ' after an assignment
  #$10, PORT_A, PORT_B

CON
  BUFFER_SIZE = 16

VAR
  long mode

PUB start(newMode)
'' Starts in newMode.
  mode := newMode

PUB current : value
'' Returns the mode.
  value := mode
