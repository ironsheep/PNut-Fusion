PUB main
  repeat

DAT
        org 0
entry   mov dira, #1
        xor outa, #1
        jmp #entry
