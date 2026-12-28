//go:build cgo && desktop && !ios

// Package mac is the desktop on macOS: an AppKit window, with CoreText for
// text and Metal or OpenGL to draw. What is in the window is package desk's.
package mac

/*
#cgo CFLAGS: -fobjc-arc -Wall -mmacosx-version-min=10.13
#cgo LDFLAGS: -framework Cocoa -framework QuartzCore -framework CoreText -framework CoreGraphics -framework Metal -framework OpenGL
#include <stdlib.h>
#include "mac_darwin.h"
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/desk"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/ffi"
	"ella.to/microui/renderer/internal/gpu/opengl"
	"ella.to/microui/renderer/internal/host"
)

// AppKit must run on the process's first thread. Goroutine 1 starts there;
// this keeps it there.
func init() { runtime.LockOSThread() }

// Window says what the window is like.
type Window struct {
	Title               string
	Width, Height       int
	MinWidth, MinHeight int
	Graphics            string
}

type platform struct {
	desk.Engine
	w      Window
	h      *desk.Host
	hidden bool
	fonts  map[int32]desk.Metrics
}

// app is the one window there is.
var app *platform

// New returns a host with a window, which shows once it runs.
func New(w Window) (*desk.Host, error) {
	if app != nil && !app.h.Ended() {
		return nil, errors.New("renderer: there can be only one window at a time")
	}
	p := &platform{w: w, fonts: map[int32]desk.Metrics{}}
	p.Names = []string{desk.Metal, desk.OpenGL, desk.Software}
	p.Open = p.open
	p.h = desk.New(p, desk.Mac)
	app = p
	return p.h, nil
}

func (p *platform) Run(h *desk.Host) error {
	title := C.CString(p.w.Title)
	C.muiOpen(title, C.int(p.w.Width), C.int(p.w.Height), C.int(p.w.MinWidth), C.int(p.w.MinHeight))
	C.free(unsafe.Pointer(title))
	defer func() {
		h.End()
		p.Engine.Close()
		C.muiClose()
	}()
	if err := p.Start(p.w.Graphics); err != nil {
		return err
	}
	C.muiRun()
	return nil
}

func (p *platform) Wake() { C.muiWake() }
func (p *platform) Stop() { C.muiStop() }

// ---- drawing ------------------------------------------------------------------------

func (p *platform) Present(f *gpu.Frame) {
	if !p.hidden {
		p.Draw(f)
	}
}

func (p *platform) open(name string) (gpu.Backend, error) {
	switch name {
	case desk.Metal:
		v := C.muiMetalView()
		m, err := newMetal(v)
		if err != nil {
			C.muiCloseView(v)
			return nil, err
		}
		return m, nil
	case desk.OpenGL:
		v := C.muiGLView()
		if v == nil {
			return nil, errors.New("opengl: there is no driver")
		}
		lib, err := ffi.Open("/System/Library/Frameworks/OpenGL.framework/OpenGL")
		if err != nil {
			C.muiCloseView(v)
			return nil, err
		}
		b, err := opengl.New(func(name string) uintptr { return ffi.Symbol(lib, name) })
		if err != nil {
			C.muiCloseView(v)
			return nil, err
		}
		return &glView{b, v}, nil
	}
	v := C.muiPictureView()
	return &pictureView{desk.Shown(new(gpu.Software), func(pix *gpu.Pixels) error {
		C.muiShowPicture(v, unsafe.Pointer(&pix.Pix[0]), C.int(pix.W), C.int(pix.H))
		return nil
	}), v}, nil
}

type glView struct {
	*opengl.Backend
	view unsafe.Pointer
}

func (g *glView) Draw(f *gpu.Frame) error {
	C.muiGLCurrent(g.view)
	if err := g.Backend.Draw(f); err != nil {
		return err
	}
	C.muiGLFlush(g.view)
	return nil
}

func (g *glView) Close() {
	C.muiGLCurrent(g.view)
	g.Backend.Close()
	C.muiCloseView(g.view)
}

type pictureView struct {
	gpu.Backend
	view unsafe.Pointer
}

func (p *pictureView) Close() {
	p.Backend.Close()
	C.muiCloseView(p.view)
}

// ---- text ------------------------------------------------------------------------------

// chars returns s for C to read, without copying it.
func chars(s string) (*C.char, C.int) {
	return (*C.char)(unsafe.Pointer(unsafe.StringData(s))), C.int(len(s))
}

func (p *platform) DefineFont(id int32, f host.Font) desk.Metrics {
	family := C.CString(f.Family)
	defer C.free(unsafe.Pointer(family))
	italic := C.int(0)
	if f.Italic {
		italic = 1
	}
	var m C.MuiMetrics
	C.muiDefineFont(C.int(id), family, C.double(f.Size), C.int(f.Weight), italic, &m)
	p.fonts[id] = desk.Metrics{Ascent: float64(m.ascent), Descent: float64(m.descent)}
	return p.fonts[id]
}

func (p *platform) RegisterFont(family string, data []byte) {
	name := C.CString(family)
	defer C.free(unsafe.Pointer(name))
	if len(data) == 0 || C.muiRegisterFont(name, unsafe.Pointer(&data[0]), C.int(len(data))) == 0 {
		println("microui: not a font:", family)
	}
}

func (p *platform) TextWidth(font int32, s string) float64 {
	if s == "" {
		return 0
	}
	c, n := chars(s)
	return float64(C.muiTextWidth(C.int(font), c, n))
}

func (p *platform) Clusters(font int32, s string) []desk.Cluster {
	if s == "" {
		return nil
	}
	c, n := chars(s)
	raw := make([]C.MuiCluster, len(s))
	raw = raw[:C.muiClusters(C.int(font), c, n, &raw[0], C.int(len(raw)))]
	out := make([]desk.Cluster, len(raw))
	for i, r := range raw {
		out[i] = desk.Cluster{Start: int(r.start), End: len(s), Left: float64(r.left), Right: float64(r.right), RTL: r.rtl != 0}
		if i > 0 {
			out[i-1].End = int(r.start)
		}
	}
	return out
}

func (p *platform) DrawText(font int32, s string, ink microui.Color, scale float64) desk.Glyphs {
	if s == "" {
		return desk.Glyphs{}
	}
	f := p.fonts[font]
	// Letters may reach beyond their line: it is cut to size after.
	pad := int((f.Ascent+f.Descent)*scale/2) + 2
	w := int(p.TextWidth(font, s)*scale) + 2*pad + 1
	h := int((f.Ascent+f.Descent)*scale) + 2*pad + 1
	base := pad + int(f.Ascent*scale+0.5)
	pix := make([]byte, w*h*4)
	c, n := chars(s)
	rgba := uint32(ink.R)<<24 | uint32(ink.G)<<16 | uint32(ink.B)<<8 | uint32(ink.A)
	C.muiDrawText(C.int(font), c, n, C.double(scale), C.uint32_t(rgba), C.int(pad), C.int(base), C.int(w), C.int(h), unsafe.Pointer(&pix[0]))
	return desk.Trim(pix, w, h, pad, base)
}

// ---- the window ----------------------------------------------------------------------------

func (p *platform) SetCursor(c desk.Cursor) { C.muiSetCursor(C.int(c)) }

func (p *platform) SetClipboard(s string) {
	if s == "" {
		return
	}
	c, n := chars(s)
	C.muiSetClipboard(c, n)
}

func (p *platform) ReadClipboard() { C.muiReadClipboard() }

func (p *platform) SetTextInput(on bool, r desk.Rect) {
	v := C.int(0)
	if on {
		v = 1
	}
	C.muiTextInput(v, C.double(r.X), C.double(r.Y), C.double(r.W), C.double(r.H))
}

// ---- what AppKit reports ----------------------------------------------------------------------

//export goTick
func goTick() { app.h.Tick() }

//export goResize
func goResize(w, h C.int, scale C.double) { app.h.Resize(int(w), int(h), float64(scale)) }

//export goAppearance
func goAppearance(dark, calm C.int, accent C.uint32_t, hz C.double) {
	c := microui.Color{A: uint8(accent >> 24), R: uint8(accent >> 16), G: uint8(accent >> 8), B: uint8(accent)}
	app.h.SetAppearance(desk.Appearance{Dark: dark != 0, TextScale: 1, Calm: calm != 0, Accent: c, Refresh: float64(hz)})
}

//export goActive
func goActive(on C.int) { app.h.SetActive(on != 0) }

//export goVisible
func goVisible(on C.int) {
	was := app.hidden
	app.hidden = on == 0
	if was && !app.hidden {
		app.h.Redraw()
	}
}

//export goPointer
func goPointer(what C.int, x, y C.double, button C.int) {
	h, fx, fy := app.h, float64(x), float64(y)
	switch what {
	case 0:
		h.PointerDown(0, fx, fy, int(button), false)
	case 1:
		h.PointerMove(0, fx, fy, false)
	case 2:
		h.PointerUp(0, fx, fy, int(button), false)
	}
}

//export goLeave
func goLeave() { app.h.PointerLeave() }

//export goWheel
func goWheel(dx, dy C.double, fine C.int) { app.h.Wheel(float64(dx), float64(dy), fine != 0) }

//export goMagnify
func goMagnify(by C.double) { app.h.Magnify(float64(by)) }

//export goMods
func goMods(m C.int) { app.h.SetMods(desk.Mods(m)) }

// keys are the keys that type nothing, as AppKit has them.
var keys = map[rune]desk.Key{
	0x0d: desk.KeyEnter, 0x03: desk.KeyEnter, 0x09: desk.KeyTab, 0x19: desk.KeyTab, 0x1b: desk.KeyEscape,
	0x7f: desk.KeyBackspace, 0x08: desk.KeyBackspace, 0xF728: desk.KeyDelete, 0xF727: desk.KeyInsert,
	0xF700: desk.KeyUp, 0xF701: desk.KeyDown, 0xF702: desk.KeyLeft, 0xF703: desk.KeyRight,
	0xF729: desk.KeyHome, 0xF72B: desk.KeyEnd, 0xF72C: desk.KeyPageUp, 0xF72D: desk.KeyPageDown,
}

//export goKey
func goKey(c, m, down C.int) C.int {
	k, ok := keys[rune(c)]
	if !ok {
		if c < ' ' || c >= 0xF700 && c <= 0xF8FF {
			return 0
		}
		k = desk.Key(c)
	}
	if down == 0 {
		app.h.KeyUp(k, desk.Mods(m))
		return 0
	}
	if app.h.KeyDown(k, desk.Mods(m)) {
		return 1
	}
	return 0
}

//export goText
func goText(what C.int, s *C.char, n, caret C.int) {
	text := C.GoStringN(s, n)
	switch what {
	case 0:
		app.h.Type(text)
	case 1:
		app.h.Compose(text, int(caret))
	case 2:
		app.h.Paste(text)
	}
}

//export goCommand
func goCommand(name *C.char) { app.h.Selector(C.GoString(name)) }
