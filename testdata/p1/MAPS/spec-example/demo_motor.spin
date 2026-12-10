{ demo_motor: declared twice, so both copies share one image }
VAR
  long  speed
  word  limit

OBJ
  log : "demo_buf"

PUB go(delta)
  speed += delta
  log.put(speed)
