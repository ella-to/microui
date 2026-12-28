//go:build cgo && desktop && !ios

package opengl

import (
	"testing"
	"unsafe"

	"ella.to/microui/renderer/internal/gpu/ffi"
)

var kinds = []string{"opengl"}

// context makes an OpenGL context without a window, with CGL, and returns
// how to look up functions in it. Without a graphics card, as on a virtual
// machine, macOS draws with the processor.
func context(t *testing.T, _ string) func(string) uintptr {
	lib, err := ffi.Open("/System/Library/Frameworks/OpenGL.framework/OpenGL")
	if err != nil {
		t.Skip(err)
	}
	sym := func(name string) uintptr { return ffi.Symbol(lib, name) }
	const profile, core41, colorSize = 99, 0x4100, 8
	attrs := []int32{profile, core41, colorSize, 24, 0}
	format, c, n := new(uintptr), new(uintptr), new(int32)
	ffi.Call(sym("CGLChoosePixelFormat"), uintptr(unsafe.Pointer(&attrs[0])), uintptr(unsafe.Pointer(format)), uintptr(unsafe.Pointer(n)))
	if *format == 0 {
		t.Skip("no OpenGL 4.1")
	}
	ffi.Call(sym("CGLCreateContext"), *format, 0, uintptr(unsafe.Pointer(c)))
	ffi.Call(sym("CGLDestroyPixelFormat"), *format)
	if *c == 0 {
		t.Skip("no OpenGL context")
	}
	ffi.Call(sym("CGLSetCurrentContext"), *c)
	t.Cleanup(func() {
		ffi.Call(sym("CGLSetCurrentContext"), 0)
		ffi.Call(sym("CGLDestroyContext"), *c)
	})
	return sym
}
