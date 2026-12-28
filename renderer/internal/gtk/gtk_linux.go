//go:build cgo && desktop && !android

// Package gtk is the desktop on Linux: a GTK 4 window, on Wayland or X11. GTK
// provides the window, input, input methods and the clipboard, Pango shapes
// text, and OpenGL or Vulkan draws. What is in the window is package desk's.
package gtk

/*
#cgo pkg-config: gtk4 pangocairo pangoft2 fontconfig
#cgo CFLAGS: -DGLIB_DISABLE_DEPRECATION_WARNINGS
#cgo LDFLAGS: -ldl -lm
#include <stdlib.h>
#include <gdk/gdk.h>
#include "gtk_linux.h"
*/
import "C"

import (
	"errors"
	"os"
	"runtime"
	"unsafe"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/desk"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/opengl"
	"ella.to/microui/renderer/internal/gpu/vulkan"
	"ella.to/microui/renderer/internal/host"
)

// GTK, like most, wants to be used by one thread only.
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
	w     Window
	h     *desk.Host
	frame *gpu.Frame
	gl    *opengl.Backend
	files []string // of fonts
}

// app is the one window there is: GTK's callbacks have no other way to it.
var app *platform

// New returns a host with a window, which shows once it runs.
func New(w Window) (*desk.Host, error) {
	if app != nil && !app.h.Ended() {
		return nil, errors.New("renderer: there can be only one window at a time")
	}
	if C.muiInit() == 0 {
		return nil, errors.New("renderer: cannot open a window: neither WAYLAND_DISPLAY nor DISPLAY leads to a desktop")
	}
	p := &platform{w: w}
	p.Names = []string{desk.OpenGL, desk.Vulkan, desk.Software}
	p.Open = p.open
	p.h = desk.New(p, desk.Linux)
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
		for _, f := range p.files {
			os.Remove(f)
		}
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

func (p *platform) open(name string) (gpu.Backend, error) {
	show := func(pix *gpu.Pixels) error {
		C.muiShowPixels(unsafe.Pointer(&pix.Pix[0]), C.int(pix.W), C.int(pix.H))
		return nil
	}
	switch name {
	case desk.OpenGL:
		msg := make([]byte, 512)
		if C.muiOpenGL((*C.char)(unsafe.Pointer(&msg[0])), C.int(len(msg))) == 0 {
			return nil, errors.New("opengl: " + C.GoString((*C.char)(unsafe.Pointer(&msg[0]))))
		}
		b, err := opengl.New(func(name string) uintptr {
			s := C.CString(name)
			defer C.free(unsafe.Pointer(s))
			return uintptr(C.muiLookup(s))
		})
		if err != nil {
			C.muiCloseGL()
			return nil, err
		}
		p.gl = b
		return &area{p}, nil
	case desk.Vulkan:
		v, err := vulkan.New()
		if err != nil {
			return nil, err
		}
		return desk.Shown(v, show), nil
	}
	return desk.Shown(new(gpu.Software), show), nil
}

// area draws with OpenGL in a GtkGLArea, once GTK is ready for it.
type area struct{ p *platform }

func (a *area) Draw(f *gpu.Frame) error {
	C.muiQueueGL()
	return nil
}

func (a *area) Close() {
	C.muiCurrentGL()
	a.p.gl.Close()
	a.p.gl = nil
	C.muiCloseGL()
}

//export goRender
func goRender() {
	if p := app; p.gl != nil && p.frame != nil {
		if err := p.gl.Draw(p.frame); err != nil {
			println("microui:", err.Error())
		}
	}
}

func (p *platform) Present(f *gpu.Frame) {
	p.frame = f
	p.Draw(f)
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
	return desk.Metrics{Ascent: float64(m.ascent), Descent: float64(m.descent)}
}

func (p *platform) RegisterFont(family string, data []byte) {
	// Fontconfig only takes files.
	t, err := os.CreateTemp("", "microui-*.ttf")
	if err != nil {
		println("microui: cannot register a font:", err.Error())
		return
	}
	p.files = append(p.files, t.Name())
	_, err = t.Write(data)
	t.Close()
	name, file := C.CString(family), C.CString(t.Name())
	defer C.free(unsafe.Pointer(name))
	defer C.free(unsafe.Pointer(file))
	if err != nil || C.muiRegisterFont(name, file) == 0 {
		println("microui: not a font:", family)
	}
}

func (p *platform) TextWidth(font int32, s string) float64 {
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
	c, n := chars(s)
	var b C.MuiBox
	C.muiTextBox(C.int(font), c, n, C.double(scale), &b)
	if b.w <= 0 || b.h <= 0 {
		return desk.Glyphs{}
	}
	g := desk.Glyphs{Left: int(b.left), Top: int(b.top), W: int(b.w), H: int(b.h), Pix: make([]byte, int(b.w)*int(b.h)*4)}
	rgba := uint32(ink.R)<<24 | uint32(ink.G)<<16 | uint32(ink.B)<<8 | uint32(ink.A)
	C.muiDrawText(C.int(font), c, n, C.double(scale), C.uint32_t(rgba), &b, unsafe.Pointer(&g.Pix[0]))
	for i := 0; i < len(g.Pix); i += 4 { // cairo has blue first
		g.Pix[i], g.Pix[i+2] = g.Pix[i+2], g.Pix[i]
	}
	return g
}

// ---- the window ----------------------------------------------------------------------------

func (p *platform) SetCursor(c desk.Cursor) {
	s := C.CString([]string{"default", "pointer", "text", "grab", "grabbing"}[c])
	C.muiSetCursor(s)
	C.free(unsafe.Pointer(s))
}

func (p *platform) SetClipboard(s string) {
	c, n := chars(s)
	if n == 0 {
		c = (*C.char)(unsafe.Pointer(&[1]byte{}))
	}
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

// ---- what GTK reports ------------------------------------------------------------------------

//export goTick
func goTick() { app.h.Tick() }

//export goResize
func goResize(w, h C.int, scale C.double) { app.h.Resize(int(w), int(h), float64(scale)) }

//export goAppearance
func goAppearance(dark C.int, text C.double, calm C.int, accent C.uint32_t, hz C.double) {
	c := microui.Color{A: uint8(accent >> 24), R: uint8(accent >> 16), G: uint8(accent >> 8), B: uint8(accent)}
	app.h.SetAppearance(desk.Appearance{Dark: dark != 0, TextScale: float64(text), Calm: calm != 0, Accent: c, Refresh: float64(hz)})
}

//export goActive
func goActive(on C.int) { app.h.SetActive(on != 0) }

//export goPointer
func goPointer(what, id C.int, x, y C.double, button, touch C.int) {
	h, fx, fy := app.h, float64(x), float64(y)
	switch what {
	case 0:
		h.PointerDown(int(id), fx, fy, int(button), touch != 0)
	case 1:
		h.PointerMove(int(id), fx, fy, touch != 0)
	case 2:
		h.PointerUp(int(id), fx, fy, int(button), touch != 0)
	case 3:
		h.PointerCancel()
	}
}

//export goLeave
func goLeave() { app.h.PointerLeave() }

//export goWheel
func goWheel(dx, dy C.double, fine C.int) { app.h.Wheel(float64(dx), float64(dy), fine != 0) }

//export goFling
func goFling(vx, vy C.double) { app.h.Fling(float64(vx), float64(vy)) }

//export goMagnify
func goMagnify(by C.double) { app.h.Magnify(float64(by)) }

//export goMods
func goMods(m C.int) { app.h.SetMods(desk.Mods(m)) }

// keys are the keys that type nothing, by their GDK numbers. The second of
// each is on the number pad.
var keys = map[uint32]desk.Key{
	0xff0d: desk.KeyEnter, 0xff8d: desk.KeyEnter, 0xff09: desk.KeyTab, 0xfe20: desk.KeyTab, 0xff1b: desk.KeyEscape,
	0xff08: desk.KeyBackspace, 0xffff: desk.KeyDelete, 0xff9f: desk.KeyDelete, 0xff63: desk.KeyInsert, 0xff9e: desk.KeyInsert,
	0xff51: desk.KeyLeft, 0xff96: desk.KeyLeft, 0xff52: desk.KeyUp, 0xff97: desk.KeyUp,
	0xff53: desk.KeyRight, 0xff98: desk.KeyRight, 0xff54: desk.KeyDown, 0xff99: desk.KeyDown,
	0xff50: desk.KeyHome, 0xff95: desk.KeyHome, 0xff57: desk.KeyEnd, 0xff9c: desk.KeyEnd,
	0xff55: desk.KeyPageUp, 0xff9a: desk.KeyPageUp, 0xff56: desk.KeyPageDown, 0xff9b: desk.KeyPageDown,
	0xff80: desk.KeySpace, 0xffab: '+', 0xffad: '-', 0xffb0: '0',
}

//export goKey
func goKey(val C.uint, m, down C.int) C.int {
	k, ok := keys[uint32(val)]
	if !ok {
		if val >= 0xff00 || val < 0x20 {
			return 0
		}
		k = desk.Key(C.gdk_keyval_to_unicode(val))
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
