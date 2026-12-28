//go:build cgo && desktop && ((linux && !android) || (darwin && !ios))

package opengl

import (
	"runtime"
	"testing"
	"unsafe"

	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/ffi"
	"ella.to/microui/renderer/internal/gpu/gputest"
)

// TestDraw compares pictures. There is a context for each system, as a file
// of its own.
func TestDraw(t *testing.T) {
	for _, api := range kinds {
		t.Run(api, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			lookup := context(t, api)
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
