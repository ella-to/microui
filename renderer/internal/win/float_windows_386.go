package win

import (
	"math"
	"slices"
	"syscall"
)

// callFloats calls fn with ints and, before the one at the given place, one or
// two floats. All of them are on the stack, one after the other.
//
//go:uintptrescapes
func callFloats(fn uintptr, at int, floats []float32, pair bool, ints ...uintptr) uintptr {
	var f []uintptr
	for _, v := range floats {
		f = append(f, uintptr(math.Float32bits(v)))
	}
	r, _, _ := syscall.SyscallN(fn, slices.Insert(ints, at, f...)...)
	return r
}
