// Package ffi calls C functions found while the program runs, so that it
// starts without the libraries they are in. Arguments are whole numbers and
// pointers only: OpenGL and Vulkan can be used without passing a float.
//
// A pointer has to be converted right in the call, as in
//
//	ffi.Call(fn, uintptr(unsafe.Pointer(&x)))
//
// for what it points to to stay where it is meanwhile.
package ffi
