//go:build cgo && desktop && !android

package opengl

import (
	"runtime"
	"testing"
	"unsafe"

	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/ffi"
	"ella.to/microui/renderer/internal/gpu/gputest"
)

// context makes an OpenGL context without a window, with EGL, and returns
// how to look up functions in it.
func context(t *testing.T, es bool) func(string) uintptr {
	lib, err := ffi.Open("libEGL.so.1")
	if err != nil {
		t.Skip(err)
	}
	sym := func(name string) uintptr { return ffi.Symbol(lib, name) }
	ptr := func(name string) uintptr {
		return ffi.Call(sym("eglGetProcAddress"), uintptr(unsafe.Pointer(unsafe.StringData(name+"\x00"))))
	}
	const platformSurfaceless = 0x31DD
	d := ffi.Call(ptr("eglGetPlatformDisplayEXT"), platformSurfaceless, 0, 0)
	if d == 0 || ffi.Call(sym("eglInitialize"), d, 0, 0)&0xff == 0 {
		t.Skip("no EGL display")
	}
	api, bit, version := uintptr(0x30A2), int32(8), []int32{0x3098, 3, 0x30FB, 3, 0x30FD, 1, 0x3038} // core profile 3.3
	if es {
		api, bit, version = 0x30A0, 0x40, []int32{0x3098, 3, 0x3038}
	}
	ffi.Call(sym("eglBindAPI"), api)
	attrs := []int32{0x3033, 1, 0x3040, bit, 0x3038} // a pbuffer, renderable
	config, n := new(uintptr), new(int32)
	if ffi.Call(sym("eglChooseConfig"), d, uintptr(unsafe.Pointer(&attrs[0])), uintptr(unsafe.Pointer(config)), 1, uintptr(unsafe.Pointer(n))); *n == 0 {
		t.Skip("no EGL config")
	}
	c := ffi.Call(sym("eglCreateContext"), d, *config, 0, uintptr(unsafe.Pointer(&version[0])))
	if c == 0 {
		t.Skip("no OpenGL context")
	}
	if ffi.Call(sym("eglMakeCurrent"), d, 0, 0, c)&0xff == 0 {
		t.Skip("cannot use an OpenGL context without a surface")
	}
	t.Cleanup(func() {
		ffi.Call(sym("eglMakeCurrent"), d, 0, 0, 0)
		ffi.Call(sym("eglDestroyContext"), d, c)
	})
	return ptr
}

func TestDraw(t *testing.T) {
	for _, api := range []string{"opengl", "opengl-es"} {
		t.Run(api, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			lookup := context(t, api == "opengl-es")
			b, err := New(lookup)
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			t.Log(b.Version())
			gl := &b.gl

			// Something to take the place of a window.
			tex, fbo := b.texture(gputest.W, gputest.H, nil), gen(gl.GenFramebuffers)
			ffi.Call(gl.BindFramebuffer, glFramebuffer, uintptr(fbo))
			ffi.Call(gl.FramebufferTexture2D, glFramebuffer, glColorAttachment0, glTexture2D, uintptr(tex), 0)

			f := gputest.Frame()
			got := &gpu.Pixels{W: gputest.W, H: gputest.H, Pix: make([]byte, gputest.W*gputest.H*4)}
			for range 3 { // the second time, everything is there already
				ffi.Call(gl.BindFramebuffer, glFramebuffer, uintptr(fbo))
				if err := b.Draw(f); err != nil {
					t.Fatal(err)
				}
			}
			ffi.Call(lookup("glReadPixels"), 0, 0, gputest.W, gputest.H, glRGBA, glUnsignedByte, uintptr(unsafe.Pointer(&got.Pix[0])))
			// A window's rows go from the bottom up.
			row := gputest.W * 4
			for y := range gputest.H / 2 {
				a, z := got.Pix[y*row:(y+1)*row], got.Pix[(gputest.H-1-y)*row:(gputest.H-y)*row]
				for i := range a {
					a[i], z[i] = z[i], a[i]
				}
			}
			want, _ := new(gpu.Software).Render(f)
			gputest.Compare(t, api, got, want)
		})
	}
}
