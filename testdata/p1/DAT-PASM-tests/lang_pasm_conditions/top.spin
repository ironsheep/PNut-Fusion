' Every condition word that can head a PASM instruction, with each of its
' alternative spellings.

PUB main
  return

DAT
        org     0

        if_always       mov     a, b
        if_never        mov     a, b

        if_a           mov     a, b
        if_nc_and_nz    mov     a, b
        if_nz_and_nc    mov     a, b

        if_nc_and_z     mov     a, b
        if_z_and_nc     mov     a, b

        if_nc           mov     a, b
        if_ae           mov     a, b

        if_c_and_nz     mov     a, b
        if_nz_and_c     mov     a, b

        if_nz           mov     a, b
        if_ne           mov     a, b

        if_c_ne_z       mov     a, b
        if_z_ne_c       mov     a, b

        if_nc_or_nz     mov     a, b
        if_nz_or_nc     mov     a, b

        if_c_and_z      mov     a, b
        if_z_and_c      mov     a, b

        if_c_eq_z       mov     a, b
        if_z_eq_c       mov     a, b

        if_z            mov     a, b
        if_e            mov     a, b

        if_nc_or_z      mov     a, b
        if_z_or_nc      mov     a, b

        if_c            mov     a, b
        if_b            mov     a, b

        if_c_or_nz      mov     a, b
        if_nz_or_c      mov     a, b

        if_c_or_z       mov     a, b
        if_z_or_c       mov     a, b
        if_be           mov     a, b

a       long    0
b       long    1
