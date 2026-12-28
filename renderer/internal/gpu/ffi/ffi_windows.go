package ffi

import (
	"fmt"
	"syscall"
)

// Call calls the C function at fn.
//
//go:uintptrescapes
func Call(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, args...)
	return r
}

// Open loads the first of the libraries that there is.
func Open(names ...string) (lib uintptr, err error) {
	for _, n := range names {
		if h, e := syscall.LoadLibrary(n); e == nil {
			return uintptr(h), nil
		}
	}
	return 0, fmt.Errorf("cannot load %s", names[0])
}

// Symbol returns the address of a function in a library, or 0.
func Symbol(lib uintptr, name string) uintptr {
	p, _ := syscall.GetProcAddress(syscall.Handle(lib), name)
	return p
}
