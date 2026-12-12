{ The built-in methods of Spin: the cog and lock operations, the waits, the
  string and memory operations, the look-up family, the clock values and
  REBOOT. }
CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000

VAR
  long stack[16], buf[8]
  byte name[16]

PUB main : x | i, lock
  x := cognew(@entry, @buf)
  x := cognew(worker(1), @stack)
  coginit(2, @entry, @buf)
  coginit(4, @entry, 0)
  cogstop(x)
  x := cogid
  lock := locknew
  x := lockset(lock)
  x := lockclr(lock)
  lockset(lock)
  lockclr(lock)
  lockret(lock)

  clkset(%01101000, 12_000_000)
  waitcnt(cnt + 1000)
  waitpeq(%0100, %1100, 0)
  waitpne(%0000, %0100, 0)
  waitvid(x, i)

  x := strsize(@name)
  x := strcomp(@name, string("name"))
  x := strsize(string("a string"))

  bytefill(@name, 0, 16)
  wordfill(@buf, 1, 8)
  longfill(@buf, $55, 8)
  bytemove(@name, string("move"), 5)
  wordmove(@buf, @buf[4], 2)
  longmove(@buf, @buf[4], 4)

  x := lookup(i: 10, 20, 30)
  x := lookupz(i: 10, 20, 30)
  x := lookup(i: 1, 3..5, 9)
  x := lookupz(i: 1, 3..5, 9)
  x := lookdown(i: 10, 20, 30)
  x := lookdownz(i: 10, 20, 30)
  x := lookdown(i: 1, 3..5, 9)
  x := lookdownz(i: 1, 3..5, 9)

  x := clkmode
  x := clkfreq
  x := chipver
  x := clkmode + clkfreq + chipver

  if x
    reboot

PRI worker(n) | t
  t := cnt
  repeat
    waitcnt(t += n * clkfreq)

DAT
        org     0
entry   mov     a, par
        waitpeq a, a
        cogid   a
        cogstop a
        jmp     #entry
a       long    0
