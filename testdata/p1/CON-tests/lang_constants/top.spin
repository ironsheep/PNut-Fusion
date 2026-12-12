' The predefined constants: the clock-mode words, which are bit values and
' add into a clock mode, and the value constants.

CON
  _clkmode = xtal3 + pll4x
  _xinfreq = 12_000_000

  mode_rcfast = rcfast
  mode_rcslow = rcslow
  mode_xinput = xinput
  mode_xtal1 = xtal1
  mode_xtal2 = xtal2
  mode_xtal3 = xtal3
  mode_pll1x = pll1x
  mode_pll2x = pll2x
  mode_pll4x = pll4x
  mode_pll8x = pll8x
  mode_pll16x = pll16x
  mode_all = rcfast | rcslow | xinput | xtal1 | xtal2 | xtal3 | pll1x | pll2x | pll4x | pll8x | pll16x

  v_false = false
  v_true = true
  v_negx = negx
  v_posx = posx
  v_pi = pi

PUB main : x
  x := v_true
  x += v_false
  x += v_negx
  x += v_posx
  x += mode_all
  x += mode_rcfast + mode_rcslow + mode_xinput + mode_xtal1 + mode_xtal2
  x += mode_xtal3 + mode_pll1x + mode_pll2x + mode_pll4x + mode_pll8x
  x += mode_pll16x
