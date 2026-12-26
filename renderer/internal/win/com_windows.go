package win

import (
	"fmt"
	"syscall"
	"unsafe"
)

// object is a COM object: a pointer to a table of its methods.
type object struct{ methods *[256]uintptr }

// call calls a method by its place in the table: see the headers of the
// Windows SDK.
//
//go:uintptrescapes
func (o *object) call(method int, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(o.methods[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return r
}

// try is call for methods that return an HRESULT.
//
//go:uintptrescapes
func (o *object) try(what string, method int, args ...uintptr) error {
	r, _, _ := syscall.SyscallN(o.methods[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return result(what, r)
}

func (o *object) release() {
	if o != nil {
		o.call(2)
	}
}

// query returns the object's interface iid.
func (o *object) query(iid *guid) (*object, error) {
	out := new(*object)
	err := o.try("asking for an interface", 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(out)))
	return *out, err
}

// result turns an HRESULT into an error.
func result(what string, r uintptr) error {
	if int32(r) >= 0 {
		return nil
	}
	return fmt.Errorf("%s: error %#x", what, uint32(r))
}

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

func wide(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("")
	}
	return p
}
