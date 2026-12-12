' The result effects, the PASM directives, the data sizes and FILE. The fields
' of the instruction lines are separated by tab characters.

PUB main
  return

DAT
	org	0
start	mov	a, b	wz	' one effect
	add	a, b	wc
	sub	a, #1	wz,wc
	cmp	a, b	wz,wc
	and	a, b	wr
	or	a, #2	nr
	xor	a, b	wz,nr
	if_z	mov	a, #3	wz
	if_nc	add	a, #4	wc,wz	' two effects, a condition
	djnz	a, #start
	nop
	nop
	call	#func
	jmp	#start
func	mov	a, b
func_ret	ret

bytes	byte	1, 2, $3
words	word	$1234, 5
longs	long	$12345678, 9
dbl	long	0[2]
text	byte	"text", 0
data	file	"data.bin"

a	long	0
b	long	1
c	res	1
d	res
e	res	4
	fit	$1F0
	fit
	org	$20
f	long	2
	orgx
g	long	3
	nop
	org
h	long	4
