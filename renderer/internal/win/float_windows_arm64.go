package win

import (
	"math"
	"syscall"
)

// withFloats is the address of the code in float_windows_arm64.s.
var withFloats uintptr

// callFloats calls fn with ints, of which there can be eight, and one or two
// floats. On ARM these go into registers of their own, whatever their place
// among the arguments, which Go's system calls know nothing of.
//
//go:uintptrescapes
func callFloats(fn uintptr, at int, floats []float32, pair bool, ints ...uintptr) uintptr {
	var a [10]uintptr
	if copy(a[:8], ints) < len(ints) {
		panic("too many arguments")
	}
	a[8] = fn
	a[9] = uintptr(math.Float32bits(floats[0]))
	if len(floats) > 1 {
		a[9] |= uintptr(math.Float32bits(floats[1])) << 32
	}
	r, _, _ := syscall.SyscallN(withFloats, a[:]...)
	return r
}
