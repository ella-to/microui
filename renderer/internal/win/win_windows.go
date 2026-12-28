// Package win is the desktop on Windows: a plain window, with DirectWrite for
// text and Direct3D, OpenGL or Vulkan to draw. What is in the window is
// package desk's. All of it is Go calling Windows, without a C compiler.
package win

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync/atomic"
	"syscall"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/desk"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/vulkan"
	"ella.to/microui/renderer/internal/host"
)

// A window belongs to the thread that made it.
func init() { runtime.LockOSThread() }

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	imm32    = syscall.NewLazyDLL("imm32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")

	registerClass     = user32.NewProc("RegisterClassExW")
	createWindow      = user32.NewProc("CreateWindowExW")
	destroyWindow     = user32.NewProc("DestroyWindow")
	defWindowProc     = user32.NewProc("DefWindowProcW")
	showWindow        = user32.NewProc("ShowWindow")
	setWindowPos      = user32.NewProc("SetWindowPos")
	getClientRect     = user32.NewProc("GetClientRect")
	adjustRect        = user32.NewProc("AdjustWindowRectEx")
	adjustRectDPI     = user32.NewProc("AdjustWindowRectExForDpi")
	getMessage        = user32.NewProc("GetMessageW")
	peekMessage       = user32.NewProc("PeekMessageW")
	translateMessage  = user32.NewProc("TranslateMessage")
	dispatchMessage   = user32.NewProc("DispatchMessageW")
	postMessage       = user32.NewProc("PostMessageW")
	postQuit          = user32.NewProc("PostQuitMessage")
	getDC             = user32.NewProc("GetDC")
	releaseDC         = user32.NewProc("ReleaseDC")
	validateRect      = user32.NewProc("ValidateRect")
	loadCursor        = user32.NewProc("LoadCursorW")
	setCursor         = user32.NewProc("SetCursor")
	loadIcon          = user32.NewProc("LoadIconW")
	setCapture        = user32.NewProc("SetCapture")
	releaseCapture    = user32.NewProc("ReleaseCapture")
	trackMouse        = user32.NewProc("TrackMouseEvent")
	getKeyState       = user32.NewProc("GetKeyState")
	screenToClient    = user32.NewProc("ScreenToClient")
	systemParameters  = user32.NewProc("SystemParametersInfoW")
	getDPIForWindow   = user32.NewProc("GetDpiForWindow")
	setDPIAwareness   = user32.NewProc("SetProcessDpiAwarenessContext")
	setDPIAware       = user32.NewProc("SetProcessDPIAware")
	getPointerType    = user32.NewProc("GetPointerType")
	openClipboard     = user32.NewProc("OpenClipboard")
	closeClipboard    = user32.NewProc("CloseClipboard")
	emptyClipboard    = user32.NewProc("EmptyClipboard")
	setClipboardData  = user32.NewProc("SetClipboardData")
	getClipboardData  = user32.NewProc("GetClipboardData")
	getDeviceCaps     = gdi32.NewProc("GetDeviceCaps")
	getModuleHandle   = kernel32.NewProc("GetModuleHandleW")
	globalAlloc       = kernel32.NewProc("GlobalAlloc")
	globalFree        = kernel32.NewProc("GlobalFree")
	globalLock        = kernel32.NewProc("GlobalLock")
	globalUnlock      = kernel32.NewProc("GlobalUnlock")
	regGetValue       = advapi32.NewProc("RegGetValueW")
	dwmSetAttribute   = dwmapi.NewProc("DwmSetWindowAttribute")
	immGetContext     = imm32.NewProc("ImmGetContext")
	immReleaseContext = imm32.NewProc("ImmReleaseContext")
	immGetString      = imm32.NewProc("ImmGetCompositionStringW")
	immSetComposition = imm32.NewProc("ImmSetCompositionWindow")
	immSetCandidate   = imm32.NewProc("ImmSetCandidateWindow")
	immAssociate      = imm32.NewProc("ImmAssociateContextEx")
)

const (
	wmSize            = 0x0005
	wmActivate        = 0x0006
	wmPaint           = 0x000F
	wmClose           = 0x0010
	wmQuit            = 0x0012
	wmEraseBackground = 0x0014
	wmSettingChange   = 0x001A
	wmSetCursor       = 0x0020
	wmGetMinMaxInfo   = 0x0024
	wmDisplayChange   = 0x007E
	wmNCHitTest       = 0x0084
	wmKeyDown         = 0x0100
	wmKeyUp           = 0x0101
	wmChar            = 0x0102
	wmSysKeyDown      = 0x0104
	wmSysKeyUp        = 0x0105
	wmIMEStart        = 0x010D
	wmIMEEnd          = 0x010E
	wmIMEComposition  = 0x010F
	wmMouseMove       = 0x0200
	wmLeftDown        = 0x0201
	wmLeftUp          = 0x0202
	wmLeftDouble      = 0x0203
	wmRightDown       = 0x0204
	wmRightUp         = 0x0205
	wmMiddleDown      = 0x0207
	wmMiddleUp        = 0x0208
	wmMouseWheel      = 0x020A
	wmXDown           = 0x020B
	wmXUp             = 0x020C
	wmMouseHWheel     = 0x020E
	wmCaptureChanged  = 0x0215
	wmPointerUpdate   = 0x0245
	wmPointerDown     = 0x0246
	wmPointerUp       = 0x0247
	wmPointerLost     = 0x024C
	wmIMESetContext   = 0x0281
	wmMouseLeave      = 0x02A3
	wmDPIChanged      = 0x02E0
	wmWake            = 0x8000
	wmStop            = 0x8001
)

type rect struct{ left, top, right, bottom int32 }

type point struct{ x, y int32 }

type message struct {
	window  uintptr
	what    uint32
	w, l    uintptr
	time    uint32
	at      point
	private uint32
}

// Window says what the window is like.
type Window struct {
	Title               string
	Width, Height       int
	MinWidth, MinHeight int
	Graphics            string
}

type platform struct {
	desk.Engine
	w       Window
	h       *desk.Host
	text    *textEngine
	window  atomic.Uintptr
	stopped atomic.Bool
	woken   atomic.Bool // before there was a window
	dpi     uint32

	msg     message // the one being handled
	cursor  uintptr
	mods    desk.Mods
	inside  bool // the mouse is, and we will hear when it leaves
	buttons int  // how many are down
	high    rune // the first half of a character
	typing  bool
	caret   desk.Rect
	draws   uintptr // the canvas
}

// app is the one window there is.
var app *platform

// New returns a host with a window, which shows once it runs.
func New(w Window) (*desk.Host, error) {
	if app != nil && !app.h.Ended() {
		return nil, errors.New("renderer: there can be only one window at a time")
	}
	const perMonitorV2 = ^uintptr(3) // -4
	if setDPIAwareness.Find() != nil {
		setDPIAware.Call()
	} else {
		setDPIAwareness.Call(perMonitorV2)
	}
	text, err := newTextEngine()
	if err != nil {
		return nil, fmt.Errorf("renderer: %w", err)
	}
	p := &platform{w: w, text: text, dpi: 96}
	p.Names = []string{desk.Direct3D, desk.OpenGL, desk.Vulkan, desk.Software}
	p.Open = p.open
	p.h = desk.New(p, desk.Windows)
	app = p
	return p.h, nil
}

func (p *platform) scale() float64 { return float64(p.dpi) / 96 }

type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	extra, windowExtra                 int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	smallIcon                          uintptr
}

const (
	overlapped   = 0x00CF0000
	clipChildren = 0x02000000
)

// outer returns how large a window is whose content is w by h pixels.
func (p *platform) outer(w, h int32) (int32, int32) {
	r := &rect{0, 0, w, h}
	if adjustRectDPI.Find() == nil {
		adjustRectDPI.Call(uintptr(unsafe.Pointer(r)), overlapped, 0, 0, uintptr(p.dpi))
	} else {
		adjustRect.Call(uintptr(unsafe.Pointer(r)), overlapped, 0, 0)
	}
	return r.right - r.left, r.bottom - r.top
}

func (p *platform) Run(h *desk.Host) error {
	defer p.text.close()
	instance, _, _ := getModuleHandle.Call(0)
	icon, _, _ := loadIcon.Call(instance, 1) // the program's own, if it has one
	if icon == 0 {
		icon, _, _ = loadIcon.Call(0, 32512)
	}
	for _, c := range []*windowClass{ // which Windows keeps after the window
		{proc: syscall.NewCallback(windowProc), name: wide("microui"), icon: icon},
		{proc: syscall.NewCallback(canvasProc), name: wide("microui canvas"), style: 0x20}, // a device context of its own
	} {
		c.size, c.instance = uint32(unsafe.Sizeof(*c)), instance
		const exists = syscall.Errno(1410)
		if r, _, err := registerClass.Call(uintptr(unsafe.Pointer(c))); r == 0 && err != exists {
			return fmt.Errorf("renderer: cannot open a window: %w", err)
		}
	}
	const useDefault = 0x80000000
	name, title := wide("microui"), wide(p.w.Title)
	w, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), overlapped|clipChildren,
		useDefault, useDefault, 100, 100, 0, 0, instance, 0)
	if w == 0 {
		return fmt.Errorf("renderer: cannot open a window: %w", err)
	}
	if getDPIForWindow.Find() == nil {
		if d, _, _ := getDPIForWindow.Call(w); d != 0 {
			p.dpi = uint32(d)
		}
	}
	// Now that it is known which display it is on.
	ow, oh := p.outer(int32(float64(p.w.Width)*p.scale()), int32(float64(p.w.Height)*p.scale()))
	const noMove, noOrder = 2, 4
	setWindowPos.Call(w, 0, 0, 0, uintptr(ow), uintptr(oh), noMove|noOrder)
	p.window.Store(w)
	defer func() {
		h.End()
		p.window.Store(0)
		p.Engine.Close()
		destroyWindow.Call(w)
		// The next window is not to find what stopped this one.
		const remove = 1
		for ok := uintptr(1); ok != 0; {
			ok, _, _ = peekMessage.Call(uintptr(unsafe.Pointer(&p.msg)), 0, wmQuit, wmQuit, remove)
		}
		p.stopped.Store(false)
	}()
	if err := p.Start(p.w.Graphics); err != nil {
		return err
	}

	p.appearance()
	cw, ch := clientSize(w)
	h.Resize(cw, ch, p.scale())
	const show = 5
	showWindow.Call(w, show)
	if p.woken.Swap(false) {
		p.Wake()
	}
	for !p.stopped.Load() {
		r, _, err := getMessage.Call(uintptr(unsafe.Pointer(&p.msg)), 0, 0, 0)
		if int32(r) == 0 {
			return nil
		}
		if int32(r) < 0 {
			return fmt.Errorf("renderer: %w", err)
		}
		// Not translated yet: windowProc does so to keys that do nothing else.
		dispatchMessage.Call(uintptr(unsafe.Pointer(&p.msg)))
	}
	return nil
}

func (p *platform) Wake() {
	if w := p.window.Load(); w != 0 {
		postMessage.Call(w, wmWake, 0, 0)
	} else {
		p.woken.Store(true)
	}
}

func (p *platform) Stop() {
	p.stopped.Store(true)
	if w := p.window.Load(); w != 0 {
		postMessage.Call(w, wmStop, 0, 0)
	}
}

func clientSize(w uintptr) (int, int) {
	r := new(rect)
	getClientRect.Call(w, uintptr(unsafe.Pointer(r)))
	return int(r.right), int(r.bottom)
}

// ---- drawing -----------------------------------------------------------------------------

func (p *platform) open(name string) (gpu.Backend, error) {
	w := p.window.Load()
	cw, ch := clientSize(w)
	instance, _, _ := getModuleHandle.Call(0)
	class := wide("microui canvas")
	const child, visible = 0x40000000, 0x10000000
	canvas, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, child|visible, 0, 0, uintptr(cw), uintptr(ch), w, 0, instance, 0)
	if canvas == 0 {
		return nil, fmt.Errorf("cannot make a canvas: %w", err)
	}
	b, err := func() (gpu.Backend, error) {
		switch name {
		case desk.Direct3D:
			return some(newD3D(canvas))
		case desk.OpenGL:
			return some(newWGL(canvas))
		case desk.Vulkan:
			v, err := vulkan.New()
			if err != nil {
				destroyWindow.Call(canvas)
				return nil, err
			}
			return &pictures{v, canvas}, nil
		}
		return &pictures{new(gpu.Software), canvas}, nil
	}()
	if err != nil {
		return nil, err
	}
	p.draws = canvas
	return b, nil
}

// some returns b as an interface that is nil if there is an error.
func some[T gpu.Backend](b T, err error) (gpu.Backend, error) {
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (p *platform) Present(f *gpu.Frame) { p.Draw(f) }

func canvasProc(w uintptr, what uint32, wp, lp uintptr) uintptr {
	switch what {
	case wmNCHitTest:
		return ^uintptr(0) // the mouse is the window's
	case wmEraseBackground:
		return 1
	case wmPaint:
		validateRect.Call(w, 0)
		app.h.Redraw()
		return 0
	}
	r, _, _ := defWindowProc.Call(w, uintptr(what), wp, lp)
	return r
}

// ---- text ----------------------------------------------------------------------------------

func (p *platform) DefineFont(id int32, f host.Font) desk.Metrics { return p.text.define(id, f) }

func (p *platform) RegisterFont(family string, data []byte) {
	if err := p.text.register(family, data); err != nil {
		println("microui: cannot register the font", family+":", err.Error())
	}
}

func (p *platform) TextWidth(font int32, s string) float64 { return p.text.width(font, s) }

func (p *platform) Clusters(font int32, s string) []desk.Cluster { return p.text.clusters(font, s) }

func (p *platform) DrawText(font int32, s string, ink microui.Color, scale float64) desk.Glyphs {
	return p.text.render(font, s, ink, scale)
}

// ---- the window's messages --------------------------------------------------------------------

func low(v uintptr) int  { return int(int16(v)) }
func high(v uintptr) int { return int(int16(v >> 16)) }

// units returns a point in pixels in layout units.
func (p *platform) units(x, y int) (float64, float64) {
	return float64(x) / p.scale(), float64(y) / p.scale()
}

func (p *platform) client(lp uintptr) (float64, float64) {
	at := &point{int32(low(lp)), int32(high(lp))}
	screenToClient.Call(p.window.Load(), uintptr(unsafe.Pointer(at)))
	return p.units(int(at.x), int(at.y))
}

func windowProc(w uintptr, what uint32, wp, lp uintptr) uintptr {
	p := app
	if p.window.Load() == w {
		if r, ok := p.handle(w, what, wp, lp); ok {
			return r
		}
	}
	r, _, _ := defWindowProc.Call(w, uintptr(what), wp, lp)
	return r
}

func (p *platform) handle(w uintptr, what uint32, wp, lp uintptr) (result uintptr, handled bool) {
	h := p.h
	switch what {
	case wmWake:
		// Windows hands out what is posted before the mouse and keyboard. When
		// drawing takes long that would leave them waiting for ever.
		const remove, input = 1, 0x0407 << 16
		for range 32 {
			if ok, _, _ := peekMessage.Call(uintptr(unsafe.Pointer(&p.msg)), 0, 0, 0, remove|input); ok == 0 {
				break
			}
			if p.msg.what == wmQuit {
				postQuit.Call(p.msg.w)
				return 0, true
			}
			dispatchMessage.Call(uintptr(unsafe.Pointer(&p.msg)))
		}
		h.Tick()
	case wmStop, wmClose:
		// Windows keeps the word to quit until nothing else is posted, which
		// is never while something moves. It is for the loops within ours,
		// like that of a window being dragged.
		p.stopped.Store(true)
		postQuit.Call(0)
	case wmEraseBackground:
		return 1, true
	case wmPaint:
		validateRect.Call(w, 0)
		h.Redraw()
	case wmSize:
		const minimized = 1
		if wp != minimized {
			cw, ch := int(uint16(lp)), int(uint16(lp>>16))
			setWindowPos.Call(p.draws, 0, 0, 0, uintptr(cw), uintptr(ch), 0x4|0x10) // without order or focus
			h.Resize(cw, ch, p.scale())
		}
	case wmDPIChanged:
		p.dpi = uint32(uint16(wp))
		r := (*rect)(at(lp))
		setWindowPos.Call(w, 0, uintptr(r.left), uintptr(r.top), uintptr(r.right-r.left), uintptr(r.bottom-r.top), 0x4|0x10)
		cw, ch := clientSize(w)
		h.Resize(cw, ch, p.scale())
	case wmGetMinMaxInfo:
		if p.w.MinWidth > 0 || p.w.MinHeight > 0 {
			info := (*[5]point)(at(lp))
			info[3].x, info[3].y = p.outer(int32(float64(p.w.MinWidth)*p.scale()), int32(float64(p.w.MinHeight)*p.scale()))
		}
	case wmSettingChange, wmDisplayChange:
		p.appearance()
		return 0, false
	case wmActivate:
		p.mods = 0
		h.SetActive(uint16(wp) != 0)
		return 0, false

	case wmSetCursor:
		const inside = 1
		if low(lp) != inside {
			return 0, false
		}
		setCursor.Call(p.cursor)
		return 1, true
	case wmMouseMove:
		if !p.inside {
			p.inside = true
			const leave = 2
			t := &struct {
				size, flags uint32
				window      uintptr
				hover       uint32
			}{flags: leave, window: w}
			t.size = uint32(unsafe.Sizeof(*t))
			trackMouse.Call(uintptr(unsafe.Pointer(t)))
		}
		x, y := p.units(low(lp), high(lp))
		h.PointerMove(0, x, y, false)
	case wmMouseLeave:
		p.inside = false
		h.PointerLeave()
	case wmLeftDown, wmRightDown, wmMiddleDown, wmXDown:
		if p.buttons++; p.buttons == 1 {
			setCapture.Call(w)
		}
		p.setMods()
		x, y := p.units(low(lp), high(lp))
		h.PointerDown(0, x, y, button(what, wp), false)
		if what == wmXDown {
			return 1, true
		}
	case wmLeftUp, wmRightUp, wmMiddleUp, wmXUp:
		x, y := p.units(low(lp), high(lp))
		h.PointerUp(0, x, y, button(what, wp), false)
		if p.buttons = max(p.buttons-1, 0); p.buttons == 0 {
			releaseCapture.Call()
		}
		if what == wmXUp {
			return 1, true
		}
	case wmCaptureChanged:
		if p.buttons > 0 { // something else took the mouse
			p.buttons = 0
			h.PointerCancel()
		}
	case wmMouseWheel, wmMouseHWheel:
		p.setMods()
		d := high(wp)
		// A wheel turns in steps of 120, a touchpad by less.
		by := float64(d) / 120 * 60
		if what == wmMouseWheel {
			h.Wheel(0, -by, d%120 != 0)
		} else {
			h.Wheel(by, 0, d%120 != 0)
		}

	case wmPointerDown, wmPointerUpdate, wmPointerUp, wmPointerLost:
		id := uintptr(uint16(wp))
		kind := new(uint32)
		getPointerType.Call(id, uintptr(unsafe.Pointer(kind)))
		const touch, pen = 2, 3
		if *kind != touch && *kind != pen {
			return 0, false
		}
		x, y := p.client(lp)
		finger := int(id) + 1
		switch what {
		case wmPointerDown:
			h.PointerDown(finger, x, y, desk.ButtonLeft, true)
		case wmPointerUpdate:
			h.PointerMove(finger, x, y, true)
		case wmPointerUp:
			h.PointerUp(finger, x, y, desk.ButtonLeft, true)
		case wmPointerLost:
			h.PointerCancel()
		}

	case wmKeyDown, wmSysKeyDown:
		return p.keyDown(what, wp)
	case wmKeyUp, wmSysKeyUp:
		h.KeyUp(keyOf(wp), p.held())
		return 0, what == wmKeyUp
	case wmChar:
		p.char(rune(wp))
	case wmIMESetContext:
		// What is being composed is shown in the text, not in a window of its
		// own.
		const showComposition = 0x80000000
		r, _, _ := defWindowProc.Call(w, uintptr(what), wp, lp&^showComposition)
		return r, true
	case wmIMEStart:
	case wmIMEComposition:
		p.composed(lp)
	case wmIMEEnd:
		h.Compose("", 0)
	default:
		return 0, false
	}
	return 0, true
}

// at returns the address Windows passed as a number.
func at(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

func button(what uint32, wp uintptr) int {
	switch what {
	case wmRightDown, wmRightUp:
		return desk.ButtonRight
	case wmMiddleDown, wmMiddleUp:
		return desk.ButtonMiddle
	case wmXDown, wmXUp:
		return desk.ButtonBack
	}
	return desk.ButtonLeft
}

// ---- the keyboard -------------------------------------------------------------------------------

func (p *platform) held() (m desk.Mods) {
	for _, k := range []struct {
		key uintptr
		m   desk.Mods
	}{{0x10, desk.Shift}, {0x11, desk.Ctrl}, {0x12, desk.Alt}, {0x5B, desk.Super}, {0x5C, desk.Super}} {
		if s, _, _ := getKeyState.Call(k.key); s&0x8000 != 0 {
			m |= k.m
		}
	}
	return m
}

func (p *platform) setMods() {
	if m := p.held(); m != p.mods {
		p.mods = m
		p.h.SetMods(m)
	}
}

var virtualKeys = map[uintptr]desk.Key{
	0x08: desk.KeyBackspace, 0x09: desk.KeyTab, 0x0D: desk.KeyEnter, 0x1B: desk.KeyEscape, 0x20: desk.KeySpace,
	0x21: desk.KeyPageUp, 0x22: desk.KeyPageDown, 0x23: desk.KeyEnd, 0x24: desk.KeyHome,
	0x25: desk.KeyLeft, 0x26: desk.KeyUp, 0x27: desk.KeyRight, 0x28: desk.KeyDown, 0x2D: desk.KeyInsert, 0x2E: desk.KeyDelete,
	0x6B: '+', 0x6D: '-', 0x60: '0', 0xBB: '=', 0xBD: '-', 0xDB: '[', 0xDD: ']', 0xBC: ',', 0xBE: '.', 0xBF: '/', 0xBA: ';',
}

func keyOf(vk uintptr) desk.Key {
	switch {
	case vk >= 'A' && vk <= 'Z':
		return desk.Key(vk + 'a' - 'A')
	case vk >= '0' && vk <= '9':
		return desk.Key(vk)
	}
	return virtualKeys[vk]
}

func (p *platform) keyDown(what uint32, vk uintptr) (uintptr, bool) {
	const processed = 0xE5 // by an input method
	k, m := keyOf(vk), p.held()
	if vk != processed && k != 0 && p.h.KeyDown(k, m) {
		return 0, true
	}
	if vk != processed && k == 0 {
		p.setMods()
	}
	// It types something, perhaps: that comes as another message.
	translateMessage.Call(uintptr(unsafe.Pointer(&p.msg)))
	return 0, what == wmKeyDown // or Alt and F4 would do nothing
}

func (p *platform) char(r rune) {
	switch {
	case r >= 0xD800 && r < 0xDC00:
		p.high = r
		return
	case r >= 0xDC00 && r < 0xE000:
		r = utf16.DecodeRune(p.high, r)
	case r < ' ' || r == 0x7f:
		return // Ctrl and a letter
	}
	p.h.Type(string(r))
}

// ---- input methods

func (p *platform) composed(what uintptr) {
	const result, composing, caret = 0x800, 0x8, 0x80
	w := p.window.Load()
	ctx, _, _ := immGetContext.Call(w)
	if ctx == 0 {
		return
	}
	defer immReleaseContext.Call(w, ctx)
	get := func(what uintptr) []uint16 {
		n, _, _ := immGetString.Call(ctx, what, 0, 0)
		if int32(n) <= 0 {
			return nil
		}
		buf := make([]uint16, n/2+1)
		immGetString.Call(ctx, what, uintptr(unsafe.Pointer(&buf[0])), n)
		return buf[:n/2]
	}
	if what&result != 0 {
		p.h.Type(string(utf16.Decode(get(result))))
	}
	if what&composing != 0 {
		s := get(composing)
		n, _, _ := immGetString.Call(ctx, caret, 0, 0)
		at := min(max(int(int32(n)), 0), len(s))
		before := 0
		for _, r := range utf16.Decode(s[:at]) {
			before += utf8.RuneLen(r)
		}
		p.h.Compose(string(utf16.Decode(s)), before)
	}
}

func (p *platform) SetTextInput(on bool, r desk.Rect) {
	w := p.window.Load()
	if on != p.typing {
		p.typing = on
		const byDefault = 0x10
		if on {
			immAssociate.Call(w, 0, byDefault)
		} else {
			immAssociate.Call(w, 0, 0)
		}
	}
	if !on {
		return
	}
	ctx, _, _ := immGetContext.Call(w)
	if ctx == 0 {
		return
	}
	defer immReleaseContext.Call(w, ctx)
	s := p.scale()
	at := point{int32(r.X * s), int32(r.Y * s)}
	below := rect{at.x, at.y, at.x + 2, int32((r.Y + r.H) * s)}
	const byPoint, exclude = 2, 0x80
	immSetComposition.Call(ctx, uintptr(unsafe.Pointer(&struct {
		style uint32
		at    point
		area  rect
	}{byPoint, at, rect{}})))
	immSetCandidate.Call(ctx, uintptr(unsafe.Pointer(&struct {
		index, style uint32
		at           point
		area         rect
	}{0, exclude, at, below})))
}

// ---- the rest ---------------------------------------------------------------------------------------

func (p *platform) SetCursor(c desk.Cursor) {
	// Windows has no grabbing hand: the one for moving things has to do.
	id := []uintptr{32512, 32649, 32513, 32646, 32646}[c]
	p.cursor, _, _ = loadCursor.Call(0, id)
	if p.inside {
		setCursor.Call(p.cursor)
	}
}

const unicodeText = 13

func (p *platform) SetClipboard(s string) {
	if ok, _, _ := openClipboard.Call(p.window.Load()); ok == 0 {
		return // another program has it
	}
	defer closeClipboard.Call()
	emptyClipboard.Call()
	u := append(utf16.Encode([]rune(s)), 0)
	const movable = 2
	m, _, _ := globalAlloc.Call(movable, uintptr(len(u)*2))
	if m == 0 {
		return
	}
	to, _, _ := globalLock.Call(m)
	copy(unsafe.Slice((*uint16)(at(to)), len(u)), u)
	globalUnlock.Call(m)
	if ok, _, _ := setClipboardData.Call(unicodeText, m); ok == 0 {
		globalFree.Call(m)
	}
}

func (p *platform) ReadClipboard() {
	if ok, _, _ := openClipboard.Call(p.window.Load()); ok == 0 {
		return
	}
	s := ""
	if m, _, _ := getClipboardData.Call(unicodeText); m != 0 {
		if from, _, _ := globalLock.Call(m); from != 0 {
			q := (*uint16)(at(from))
			n := 0
			for *(*uint16)(unsafe.Add(unsafe.Pointer(q), n*2)) != 0 {
				n++
			}
			s = string(utf16.Decode(unsafe.Slice(q, n)))
			globalUnlock.Call(m)
		}
	}
	closeClipboard.Call()
	p.h.Paste(s)
}

// setting reads a number from the user's part of the registry.
func setting(key, name string) (uint32, bool) {
	const currentUser, number = 0x80000001, 0x10
	k, n := wide(key), wide(name)
	v, size := new(uint32), new(uint32)
	*size = 4
	r, _, _ := regGetValue.Call(currentUser, uintptr(unsafe.Pointer(k)), uintptr(unsafe.Pointer(n)), number, 0,
		uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(size)))
	return *v, r == 0
}

// appearance finds out how the user likes things.
func (p *platform) appearance() {
	a := desk.Appearance{TextScale: 1, Refresh: 60}
	if light, ok := setting(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme"); ok {
		a.Dark = light == 0
	}
	if percent, ok := setting(`Software\Microsoft\Accessibility`, "TextScaleFactor"); ok && percent > 0 {
		a.TextScale = float64(percent) / 100
	}
	if c, ok := setting(`Software\Microsoft\Windows\DWM`, "AccentColor"); ok { // blue is before red
		a.Accent = microui.Color{R: uint8(c), G: uint8(c >> 8), B: uint8(c >> 16), A: 255}
	}
	const animations = 0x1042
	on := new(int32)
	if ok, _, _ := systemParameters.Call(animations, 0, uintptr(unsafe.Pointer(on)), 0); ok != 0 {
		a.Calm = *on == 0
	}
	w := p.window.Load()
	dc, _, _ := getDC.Call(w)
	const refresh = 116
	if hz, _, _ := getDeviceCaps.Call(dc, refresh); hz > 1 && hz <= math.MaxInt16 {
		a.Refresh = float64(hz)
	}
	releaseDC.Call(w, dc)
	if dwmSetAttribute.Find() == nil { // the title bar
		dark := new(int32)
		if a.Dark {
			*dark = 1
		}
		const immersiveDark = 20
		dwmSetAttribute.Call(w, immersiveDark, uintptr(unsafe.Pointer(dark)), 4)
	}
	p.h.SetAppearance(a)
}
