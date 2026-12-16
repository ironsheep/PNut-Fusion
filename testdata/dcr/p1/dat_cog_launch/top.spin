PUB main
  coginit(1, @entry, 0)
  repeat

DAT
        org 0
entry   mov dira, #1
        xor outa, #1
        jmp #entry

DAT
gone    long 2
