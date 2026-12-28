#include "textflag.h"

// The first eight arguments are in registers already, where the function wants
// them. Those after are on the stack: the function, then two floats, which
// go into the first two registers for these.
TEXT ·floats(SB), NOSPLIT|NOFRAME, $0
	MOVD	0(RSP), R16
	MOVD	8(RSP), R17
	FMOVS	R17, F0
	LSR	$32, R17, R17
	FMOVS	R17, F1
	JMP	(R16)

DATA ·withFloats(SB)/8, $·floats(SB)
GLOBL ·withFloats(SB), NOPTR, $8
