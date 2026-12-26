//go:build cgo && desktop && ((linux && !android) || (darwin && !ios))

package ffi

/*
#cgo linux LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdint.h>
#include <stdlib.h>

typedef uintptr_t u;

// Where numbers go does not depend on how many there are, so passing more
// than a function takes does no harm.
static u ffi_call(u fn, u *a, int n) {
	if (n <= 6) return ((u (*)(u, u, u, u, u, u))fn)(a[0], a[1], a[2], a[3], a[4], a[5]);
	return ((u (*)(u, u, u, u, u, u, u, u, u, u, u, u))fn)(
		a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9], a[10], a[11]);
}

static u ffi_symbol(u lib, char *name) { return (u)dlsym((void *)lib, name); }
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// Call calls the C function at fn.
//
//go:uintptrescapes
func Call(fn uintptr, args ...uintptr) uintptr {
	var a [12]uintptr
	copy(a[:], args)
	return uintptr(C.ffi_call(C.u(fn), (*C.u)(unsafe.Pointer(&a[0])), C.int(len(args))))
}

// Open loads the first of the libraries that there is.
func Open(names ...string) (lib uintptr, err error) {
	for _, n := range names {
		s := C.CString(n)
		h := C.dlopen(s, C.RTLD_NOW|C.RTLD_LOCAL)
		C.free(unsafe.Pointer(s))
		if h != nil {
			return uintptr(h), nil
		}
	}
	return 0, fmt.Errorf("cannot load %s", names[0])
}

// Symbol returns the address of a function in a library, or 0.
func Symbol(lib uintptr, name string) uintptr {
	s := C.CString(name)
	defer C.free(unsafe.Pointer(s))
	return uintptr(C.ffi_symbol(C.u(lib), s))
}
