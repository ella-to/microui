package win

import (
	"errors"
	"syscall"
	"unsafe"

	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/opengl"
)

// Each graphics API draws in a window of its own that fills the actual one,
// since Windows does not let two take turns on the same. Such a window is
// called a canvas here.

var (
	opengl32          = syscall.NewLazyDLL("opengl32.dll")
	wglCreateContext  = opengl32.NewProc("wglCreateContext")
	wglDeleteContext  = opengl32.NewProc("wglDeleteContext")
	wglMakeCurrent    = opengl32.NewProc("wglMakeCurrent")
	wglGetProcAddress = opengl32.NewProc("wglGetProcAddress")
	choosePixelFormat = gdi32.NewProc("ChoosePixelFormat")
	setPixelFormat    = gdi32.NewProc("SetPixelFormat")
	swapBuffers       = gdi32.NewProc("SwapBuffers")
	setDIBits         = gdi32.NewProc("SetDIBitsToDevice")
)

// wgl draws in a canvas with OpenGL.
type wgl struct {
	*opengl.Backend
	canvas, dc, ctx uintptr
}

func newWGL(canvas uintptr) (*wgl, error) {
	g := &wgl{canvas: canvas}
	if err := g.start(); err != nil {
		g.Close()
		return nil, err
	}
	return g, nil
}

func (g *wgl) start() error {
	if err := wglCreateContext.Find(); err != nil {
		return err
	}
	g.dc, _, _ = getDC.Call(g.canvas)
	type pixelFormat struct {
		size, version       uint16
		flags               uint32
		kind, colorBits     uint8
		_                   [6]uint8
		alphaBits           uint8
		_                   [6]uint8
		depthBits, stencils uint8
		_                   [3]uint8
		_                   [3]uint32
	}
	pf := &pixelFormat{size: 40, version: 1, flags: 4 | 0x20 | 1, colorBits: 32, alphaBits: 8} // for a window, OpenGL, in turns
	n, _, _ := choosePixelFormat.Call(g.dc, uintptr(unsafe.Pointer(pf)))
	if ok, _, _ := setPixelFormat.Call(g.dc, n, uintptr(unsafe.Pointer(pf))); ok == 0 {
		return errors.New("opengl: no pixel format")
	}
	// Any context will do to ask for a modern one.
	old, _, _ := wglCreateContext.Call(g.dc)
	if old == 0 {
		return errors.New("opengl: there is no driver")
	}
	g.ctx = old
	wglMakeCurrent.Call(g.dc, old)
	lookup := func(name string) uintptr {
		s := append([]byte(name), 0)
		if p, _, _ := wglGetProcAddress.Call(uintptr(unsafe.Pointer(&s[0]))); p > 3 && p != ^uintptr(0) {
			return p
		}
		p, _ := syscall.GetProcAddress(syscall.Handle(opengl32.Handle()), name)
		return p
	}
	if create := lookup("wglCreateContextAttribsARB"); create != 0 {
		attrs := &[]int32{0x2091, 3, 0x2092, 3, 0x9126, 1, 0}[0] // version 3.3, core profile
		if c, _, _ := syscall.SyscallN(create, g.dc, 0, uintptr(unsafe.Pointer(attrs))); c != 0 {
			wglMakeCurrent.Call(g.dc, c)
			wglDeleteContext.Call(old)
			g.ctx = c
		}
	}
	if interval := lookup("wglSwapIntervalEXT"); interval != 0 {
		syscall.SyscallN(interval, 0) // package desk keeps the time
	}
	var err error
	g.Backend, err = opengl.New(lookup)
	return err
}

func (g *wgl) Draw(f *gpu.Frame) error {
	wglMakeCurrent.Call(g.dc, g.ctx)
	if err := g.Backend.Draw(f); err != nil {
		return err
	}
	swapBuffers.Call(g.dc)
	return nil
}

func (g *wgl) Close() {
	if g.ctx != 0 {
		wglMakeCurrent.Call(g.dc, g.ctx)
		if g.Backend != nil {
			g.Backend.Close()
		}
		wglMakeCurrent.Call(0, 0)
		wglDeleteContext.Call(g.ctx)
	}
	if g.dc != 0 {
		releaseDC.Call(g.canvas, g.dc)
	}
	g.ctx, g.dc = 0, 0
	destroyWindow.Call(g.canvas)
}

// pictures shows what a gpu.Painter makes in a canvas.
type pictures struct {
	gpu.Painter
	canvas uintptr
}

func (p *pictures) Draw(f *gpu.Frame) error {
	pix, err := p.Render(f)
	if err != nil {
		return err
	}
	// Red comes first, which only a header that says so allows.
	info := &struct {
		size                             uint32
		w, h                             int32
		planes, bits                     uint16
		compression, sizeImage           uint32
		xPels, yPels                     int32
		used, important                  uint32
		red, green, blue, alpha, spaceID uint32
		rest                             [12]uint32
	}{size: 108, w: int32(pix.W), h: -int32(pix.H), planes: 1, bits: 32, compression: 3, red: 0xff, green: 0xff00, blue: 0xff0000}
	dc, _, _ := getDC.Call(p.canvas)
	defer releaseDC.Call(p.canvas, dc)
	n, _, _ := setDIBits.Call(dc, 0, 0, uintptr(pix.W), uintptr(pix.H), 0, 0, 0, uintptr(pix.H),
		uintptr(unsafe.Pointer(&pix.Pix[0])), uintptr(unsafe.Pointer(info)), 0)
	if int32(n) <= 0 {
		return errors.New("cannot show a picture in the window")
	}
	return nil
}

func (p *pictures) Close() {
	p.Painter.Close()
	destroyWindow.Call(p.canvas)
}
