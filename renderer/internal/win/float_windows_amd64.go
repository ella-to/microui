package win

import (
	"math"
	"slices"
	"syscall"
)

// callFloats calls fn with ints and, before the one at the given place, one or
// two floats. pair says that these are one argument, a structure.
//
// Go puts a system call's first four arguments where C has floats as well as
// where it has whole numbers, so there is nothing special to be done.
//
//go:uintptrescapes
func callFloats(fn uintptr, at int, floats []float32, pair bool, ints ...uintptr) uintptr {
	var f []uintptr
	for _, v := range floats {
		f = append(f, uintptr(math.Float32bits(v)))
	}
	if pair {
		f = []uintptr{f[0] | f[1]<<32}
	}
	r, _, _ := syscall.SyscallN(fn, slices.Insert(ints, at, f...)...)
	return r
}
