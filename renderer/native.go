package renderer

import (
	"math"
	"time"
	"unsafe"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/host"
	"ella.to/microui/renderer/internal/scene"
)

// Font selects a typeface on native renderers. Use it as Style.Font; nil means
// DefaultFont. The terminal ignores fonts.
//
//	ctx.Style.Font = renderer.Font{Size: 28, Weight: 700}
//	ctx.Label("A heading")
//	ctx.Style.Font = nil
type Font struct {
	Family string  // "" is the platform's UI font
	Size   float64 // 0 is DefaultFont.Size
	Weight int     // 100 (thin) to 900 (black); 0 is 400 (regular)
	Italic bool
}

// DefaultFont is the font native renderers use when Style.Font is nil.
var DefaultFont = Font{Size: 16, Weight: 400}

// Native is a Driver that shows the UI with real platform views: UIKit on iOS,
// android.view on Android and the DOM on the web. Create one with NewNative
// and drive it with Run. The unit is the platform's logical pixel (a point,
// a dp, a CSS pixel).
//
// Buttons, text fields and scrolling containers are the platform's own, so
// presses, momentum, editing and accessibility behave as they do in any other
// app. Everything
// else a UI draws becomes plain native views.
//
// On macOS, Windows and Linux, in programs built with the tag "desktop", it
// is a window. All that is in it is drawn with a graphics API, and behaves
// alike on each: see Window.
//
// Frames run on the UI thread, at the display's refresh rate, only while
// something is changing: after input, during an animation (a frame that
// differs from the last is followed by another), after RequestFrame and after
// Invalidate. Each sends the platform just what changed since the one before.
// An idle UI does not run at all.
type Native struct {
	// BG is the background color. A UI may change it at any time.
	BG microui.Color

	host  host.Host
	scene scene.Differ
	w, h  int
	safe  microui.Insets
	bar   int // room scrollbars take

	keyboard, corners int
	dark              bool
	textScale         float64 // of fonts, or 0 if not known

	// input waiting for a frame
	queue   []nativeEvent
	scrolls []nativeEvent

	// loop state
	ctx     *microui.Context
	frame   func() (quit bool)
	inFrame bool
	changed bool // the current tick changed the screen
	quit    bool
	alarm   *time.Timer // requests a frame later

	icons      map[microui.Icon]bool // those the host has been told of
	images     map[int32]bool
	newFonts   []newFont
	lastFontID int32
	fonts      map[Font]fontInfo
	lastFont   Font
	lastInfo   fontInfo // of lastFont; zero until the first lookup
	widths     [2]map[textKey]int
	recent     [256]recentWidth // the latest widths, by where their text is
}

// fontInfo is a font as the host knows it.
type fontInfo struct {
	id     int32
	height int
}

type textKey struct {
	font int32
	str  string
}

// maxWidths bounds each generation of the text measurement cache.
const maxWidths = 4096

// newNative returns a Native on h.
func newNative(h host.Host) *Native {
	return &Native{
		BG:     NativeBackground,
		host:   h,
		icons:  map[microui.Icon]bool{},
		images: map[int32]bool{},
		fonts:  map[Font]fontInfo{},
		widths: [2]map[textKey]int{{}, {}},
	}
}

// Invalidate requests a frame. Call it, from any goroutine, after changing
// something the UI shows; nothing else tells an idle UI to redraw.
func (n *Native) Invalidate() { n.host.RequestFrame() }

// SetClipboard implements Clipboarder.
func (n *Native) SetClipboard(text string) { n.host.SetClipboard(text) }

// SetURL implements URLer.
func (n *Native) SetURL(path string, delta int) { n.host.SetURL(path, delta) }

// ---- Renderer ---------------------------------------------------------------

// font resolves a style's font, defining it on first use.
func (n *Native) font(f microui.Font) fontInfo {
	var want Font
	switch f := f.(type) {
	case nil:
		want = DefaultFont
	case Font:
		want = f
	case *Font:
		want = *f
	default:
		want = DefaultFont
	}
	if want == n.lastFont && n.lastInfo.id != 0 {
		return n.lastInfo
	}
	info, ok := n.fonts[want]
	if !ok {
		def := want
		if def.Size <= 0 {
			def.Size = 16
			if DefaultFont.Size > 0 {
				def.Size = DefaultFont.Size
			}
		}
		if def.Weight <= 0 {
			def.Weight = 400
		}
		if n.textScale > 0 {
			def.Size *= n.textScale
		}
		n.lastFontID++
		info.id = n.lastFontID
		info.height = int(math.Ceil(n.host.DefineFont(info.id, host.Font(def))))
		n.fonts[want] = info
	}
	n.lastFont, n.lastInfo = want, info
	return info
}

// forgetFonts has every font defined, and all text measured, again.
func (n *Native) forgetFonts() {
	clear(n.fonts)
	clear(n.widths[0])
	clear(n.widths[1])
	clear(n.recent[:])
	n.lastInfo = fontInfo{}
}

// RegisterFont makes the font in a TTF or OTF file available as a Font's
// Family. Call it before Run, or from the UI.
func (n *Native) RegisterFont(family string, data []byte) {
	// Not before the platform's UI is up, and on its thread.
	n.newFonts = append(n.newFonts, newFont{family, data})
	n.host.RequestFrame()
}

// newFont is a font the host has yet to be told of.
type newFont struct {
	family string
	data   []byte
}

// TextWidth measures str as the platform will render it. Results are cached,
// so only text that has not been seen lately crosses into native code.
func (n *Native) TextWidth(font microui.Font, str string) int {
	if str == "" {
		return 0
	}
	return n.textWidth(n.font(font).id, str)
}

func (n *Native) textWidth(font int32, str string) int {
	// The same strings are measured frame after frame, and each twice: to lay
	// it out and to draw it. Most are found here by where they are, without
	// hashing them. The comparison is quick for a string and itself.
	p := unsafe.StringData(str)
	slot := &n.recent[int((uintptr(unsafe.Pointer(p))>>4^uintptr(len(str))*0x9e37)&uintptr(len(n.recent)-1))]
	if slot.font == font && slot.str == str {
		return slot.width
	}
	w := n.mapWidth(font, str)
	*slot = recentWidth{str, font, w}
	return w
}

// recentWidth is a width textWidth found lately.
type recentWidth struct {
	str   string
	font  int32
	width int
}

// mapWidth returns the width of str, from the cache or the platform.
func (n *Native) mapWidth(font int32, str string) int {
	k := textKey{font, str}
	if w, ok := n.widths[0][k]; ok {
		return w
	}
	w, ok := n.widths[1][k]
	if !ok {
		w = int(math.Ceil(n.host.TextWidth(font, str)))
	}
	if len(n.widths[0]) >= maxWidths {
		// Two generations: text still in use is copied back as it is asked
		// for, so a full cache never makes a frame measure everything again.
		n.widths[0], n.widths[1] = n.widths[1], n.widths[0]
		clear(n.widths[0])
	}
	n.widths[0][k] = w
	return w
}

// TextHeight returns the font's line height.
func (n *Native) TextHeight(font microui.Font) int { return n.font(font).height }

// Size reports the surface size in logical pixels.
func (n *Native) Size() (w, h int) { return n.w, n.h }

// SafeArea reports the insets covered by system chrome.
func (n *Native) SafeArea() microui.Insets { return n.safe }

// Clear begins a frame.
func (n *Native) Clear(bg microui.Color) { n.scene.Begin(bg) }

// SetClip clips following text and icons to rect. Widgets are clipped by
// their containers instead.
func (n *Native) SetClip(rect microui.Rect) { n.scene.SetClip(rect) }

// FillRect adds a filled rectangle.
func (n *Native) FillRect(rect microui.Rect, color microui.Color) { n.scene.Box(rect, color) }

// DrawText adds a line of text.
func (n *Native) DrawText(font microui.Font, str string, pos microui.Vec2, color microui.Color) {
	f := n.font(font)
	if str != "" {
		n.scene.Text(str, f.id, microui.Rect{X: pos.X, Y: pos.Y, W: n.textWidth(f.id, str), H: f.height}, color)
	}
}

// DrawIcon adds a built-in icon.
func (n *Native) DrawIcon(id microui.Icon, rect microui.Rect, color microui.Color) {
	if !n.icons[id] {
		n.icons[id] = true
		path, solid := id.Path()
		n.host.DefineIcon(int32(id), path, solid)
	}
	n.scene.Icon(id, rect, color)
}

// Widgets implements NativeRenderer.
func (n *Native) Widgets() microui.WidgetSet {
	return microui.Widgets(microui.WidgetGroup, microui.WidgetClip, microui.WidgetScroll,
		microui.WidgetButton, microui.WidgetTextbox, microui.WidgetTextarea, microui.WidgetView, microui.WidgetImage,
		microui.WidgetSlider, microui.WidgetDate)
}

// DrawWidget implements NativeRenderer.
func (n *Native) DrawWidget(w *microui.Widget) {
	if w.Kind != microui.WidgetImage {
		n.scene.Control(w, n.font(w.Font).id)
		return
	}
	if showView3D != nil && showView3D(n, w) {
		return
	}
	if id := w.Image.ID(); w.Image.URL() == "" && !n.images[id] {
		n.images[id] = true
		n.host.DefineImage(id, w.Image.Data())
	}
	n.scene.Image(w)
}

// BeginWidget implements NativeRenderer.
func (n *Native) BeginWidget(w *microui.Widget) { n.scene.Open(w) }

// EndWidget implements NativeRenderer.
func (n *Native) EndWidget(*microui.Widget) { n.scene.Close() }

// Present sends the frame's changes, if any, to the platform.
func (n *Native) Present() {
	if ops := n.scene.Commit(); ops != nil {
		n.changed = true
		n.host.Apply(ops)
	}
}

// ---- Driver -----------------------------------------------------------------

// Style returns NativeStyle.
func (n *Native) Style() microui.Style { return NativeStyle() }

// Background returns BG.
func (n *Native) Background() microui.Color { return n.BG }

// Close does nothing: the platform tears the UI down.
func (n *Native) Close() error { return nil }

// nativeEvent is an input event bound to the control it concerns, or a frame
// boundary (step) that must separate the events around it.
type nativeEvent struct {
	kind  host.Kind // 0 is a step
	id    microui.ID
	slot  int32 // the view that reported it
	x, y  int
	text  string
	value float32
	btn   microui.MouseButton
}

// Poll feeds pending input to ctx. microui sees input once per frame, so it
// stops wherever one frame could not tell what came first (a press and its
// release, say); the tick then runs another frame straight away.
func (n *Native) Poll(ctx *microui.Context) bool {
	if n.quit {
		return true
	}
	for _, f := range n.newFonts {
		n.host.RegisterFont(f.family, f.data)
		n.forgetFonts()
	}
	n.newFonts = nil
	ctx.InputScrollbar(n.bar)
	ctx.InputKeyboard(n.keyboard)
	ctx.InputCorners(n.corners)
	ctx.InputAppearance(n.dark, n.textScale)
	for _, e := range n.scrolls {
		ctx.InputWidgetScroll(e.id, e.x, e.y)
	}
	n.scrolls = n.scrolls[:0]
	used := 0
loop:
	for _, e := range n.queue {
		used++
		switch e.kind {
		case host.Move:
			ctx.InputMouseMove(e.x, e.y)
		case host.Down:
			ctx.InputMouseDown(e.x, e.y, e.btn)
			break loop
		case host.Up:
			ctx.InputMouseUp(e.x, e.y, e.btn)
			break loop
		case host.Action:
			ctx.InputMouseMove(e.x, e.y) // where a popup it opens belongs
			ctx.InputAction(e.id)
			break loop
		case host.Gesture:
			var res microui.Result
			if e.x&1 != 0 {
				res |= microui.ResLongPress
			}
			ctx.InputGesture(e.id, res|microui.ResSwipe(microui.Swipe(e.x>>1)))
			break loop
		case host.Dismiss:
			ctx.InputDismiss()
		case host.Key:
			if e.y != 0 {
				ctx.InputKeyDown(microui.Key(e.x))
			} else {
				ctx.InputKeyUp(microui.Key(e.x))
			}
			break loop
		case host.Type:
			ctx.InputText(e.text)
			break loop
		case host.Drag:
			ctx.InputDrag(e.id, microui.DragPhase(e.value), e.x, e.y)
			break loop
		case host.Pull:
			ctx.InputPull(e.id, microui.Pull(e.x))
			break loop
		case host.Slide:
			if id, _ := n.scene.Lookup(e.slot); id == e.id {
				n.scene.NoteSlide(e.slot, e.value)
			}
			ctx.InputSlide(e.id, e.value)
			break loop
		case host.URL:
			ctx.InputURL(e.text)
			break loop
		case host.Edit:
			// The scene learns of it along with the UI, not when it happened:
			// a frame in between would take the old value for a correction.
			if id, _ := n.scene.Lookup(e.slot); id == e.id {
				n.scene.NoteEdit(e.slot, e.text)
			}
			ctx.InputEdit(e.id, e.text)
			break loop
		case host.Focus:
			if id, _ := n.scene.Lookup(e.slot); id == e.id {
				n.scene.NoteFocus(e.slot, e.x != 0)
			}
			ctx.InputFocus(e.id, e.x != 0)
		default:
			break loop
		}
	}
	n.queue = append(n.queue[:0], n.queue[used:]...)
	return false
}

// nativeHandler keeps the host's callbacks out of Native's public API.
type nativeHandler struct{ n *Native }

func (h nativeHandler) Event(e host.Event) { h.n.event(e) }
func (h nativeHandler) Frame()             { h.n.tick() }
func (h nativeHandler) Back() bool         { return h.n.back() }

// back handles a request to go back.
func (n *Native) back() bool {
	if n.ctx == nil || !n.ctx.CanGoBack() {
		return false
	}
	n.ctx.InputBack()
	n.queue = append(n.queue, nativeEvent{}, nativeEvent{}) // a frame to act, one to show it
	n.tick()
	return true
}

// event handles something that happened on the platform.
func (n *Native) event(e host.Event) {
	x, y := int(math.Floor(float64(e.A))), int(math.Floor(float64(e.B)))
	touch := e.C != 0
	ev := nativeEvent{kind: e.Kind, slot: e.Slot, x: x, y: y, btn: microui.MouseLeft}
	var step nativeEvent
	// A finger leaves nothing hovered behind.
	away := nativeEvent{kind: host.Move, x: -1 << 20, y: -1 << 20}

	switch e.Kind {
	case host.Attach:
		n.scene.Reset()
		n.queue, n.scrolls = n.queue[:0], n.scrolls[:0]
	case host.Viewport:
		n.w, n.h = x, y
		up := func(f float32) int { return int(math.Ceil(float64(f))) }
		n.safe = microui.Insets{Top: up(e.C), Right: up(e.D), Bottom: up(e.E), Left: up(e.F)}
	case host.Keyboard:
		if n.keyboard = int(math.Round(float64(e.A))); n.w > 0 {
			n.tick() // now, to move with it
		}
		return
	case host.Appearance:
		n.dark = e.A != 0
		n.textScale = min(max(float64(e.B), 0.8), 1.6) // beyond that, layouts break
		n.forgetFonts()
	case host.Corners:
		n.corners = int(math.Round(float64(e.A)))
	case host.Scrollbar:
		n.bar = int(math.Ceil(float64(e.A)))
	case host.Action:
		id, ok := n.scene.Lookup(e.Slot)
		if !ok {
			return
		}
		ev.id = id
		n.queue = append(n.queue, ev, step)
		if touch {
			n.queue = append(n.queue, away)
		}
		n.tick() // respond within this display refresh, not the next
		return
	case host.Slide:
		id, ok := n.scene.Lookup(e.Slot)
		if !ok {
			return
		}
		ev.id, ev.value = id, e.A
		if i := len(n.queue) - 1; i >= 0 && n.queue[i].kind == host.Slide && n.queue[i].id == id {
			n.queue[i] = ev // only where it is now matters
		} else {
			n.queue = append(n.queue, ev)
		}
	case host.URL:
		ev.text = e.Text
		n.queue = append(n.queue, ev, step)
	case host.Drag:
		id, ok := n.scene.Lookup(e.Slot)
		if !ok {
			return
		}
		ev.id, ev.value = id, e.C
		move := func(v nativeEvent) bool {
			return v.kind == host.Drag && v.id == id && v.value == float32(microui.DragMove)
		}
		if i := len(n.queue) - 1; i >= 0 && move(ev) && move(n.queue[i]) {
			n.queue[i] = ev // only the latest position matters
			return
		}
		n.queue = append(n.queue, ev)
		if !move(ev) {
			n.queue = append(n.queue, step)
			n.tick() // it is picked up or put down at once
			return
		}
	case host.Pull:
		id, ok := n.scene.Lookup(e.Slot)
		if !ok {
			return
		}
		ev.id = id
		n.queue = append(n.queue, ev, step)
		n.tick() // what is revealed has to be there
		return
	case host.Gesture:
		id, ok := n.scene.Lookup(e.Slot)
		if !ok {
			return
		}
		ev.id = id
		n.queue = append(n.queue, ev, step)
		n.tick() // the view springs back unless the UI now says otherwise
		return
	case host.Edit:
		id, ok := n.scene.Lookup(e.Slot)
		if !ok {
			return
		}
		ev.id, ev.text = id, e.Text
		// The second frame shows what the first did in response, so a program
		// that amends the edit does so before anyone sees it.
		n.queue = append(n.queue, ev, step)
		n.tick()
		return
	case host.Focus:
		id, ok := n.scene.Lookup(e.Slot)
		if !ok {
			return
		}
		ev.id = id
		n.queue = append(n.queue, ev)
	case host.Scroll:
		id, ok := n.scene.Lookup(e.Slot)
		if !ok {
			return
		}
		n.scene.NoteScroll(e.Slot, x, y)
		ev.id = id
		n.scrolls = append(n.scrolls, ev)
	case host.Dismiss:
		n.queue = append(n.queue, ev)
	case host.Move:
		if i := len(n.queue) - 1; i >= 0 && n.queue[i].kind == host.Move {
			n.queue[i] = ev // only the latest position matters
		} else {
			n.queue = append(n.queue, ev)
		}
	case host.Key:
		n.queue = append(n.queue, ev)
	case host.Type:
		ev.text = e.Text
		n.queue = append(n.queue, ev)
	case host.Down:
		if b := microui.MouseButton(e.D); b != 0 {
			ev.btn = b
		}
		// A control must be hovered before it can be pressed, which takes two
		// frames: one to find the window under the pointer, one the control.
		hover := ev
		hover.kind = host.Move
		n.queue = append(n.queue, hover, step, step, ev)
	case host.Up:
		if b := microui.MouseButton(e.D); b != 0 {
			ev.btn = b
		}
		n.queue = append(n.queue, ev)
		if touch {
			n.queue = append(n.queue, step, away)
		}
	}
	n.host.RequestFrame()
}

// loop implements looper.
func (n *Native) loop(cfg *runConfig, ctx *microui.Context, frame func() bool) error {
	n.ctx, n.frame = ctx, frame
	done := make(chan struct{})
	defer close(done)
	if cfg.ctx.Done() != nil {
		go func() {
			select {
			case <-cfg.ctx.Done():
				n.host.Stop()
			case <-done:
			}
		}()
	}
	if cfg.steady {
		go func() {
			t := time.NewTicker(time.Second / time.Duration(cfg.fps))
			defer t.Stop()
			for {
				select {
				case <-t.C:
					n.host.RequestFrame()
				case <-done:
					return
				}
			}
		}()
	}
	return n.host.Run(nativeHandler{n})
}

// maxCatchUp bounds how many frames one tick runs to drain queued input.
const maxCatchUp = 16

// tick runs the frames pending input calls for, and asks for another tick if
// the UI has not settled.
func (n *Native) tick() {
	if n.frame == nil || n.quit || n.w <= 0 || n.h <= 0 {
		return
	}
	if n.inFrame {
		n.host.RequestFrame() // the platform called back while applying one
		return
	}
	n.inFrame = true
	defer func() { n.inFrame = false }()

	n.changed = false
	input := len(n.queue) > 0 || len(n.scrolls) > 0
	for range maxCatchUp {
		if n.frame() {
			n.quit = true
			n.host.Stop()
			return
		}
		if len(n.queue) == 0 {
			break
		}
	}
	// Input may have changed state that was already drawn by then, and a
	// change on screen may be one step of an animation: either way look again.
	if input || n.changed || len(n.queue) > 0 || n.ctx.FrameRequested() {
		n.host.RequestFrame()
	}
	if d := n.ctx.FrameAfter(); d > 0 {
		if n.alarm == nil {
			n.alarm = time.AfterFunc(d, n.host.RequestFrame)
		} else {
			n.alarm.Reset(d)
		}
	}
}

// ---- style --------------------------------------------------------------------

// NativeBackground is the color Native.BG starts at.
var NativeBackground = microui.Hex(0x101218)

// NativeTheme returns NativeStyle with dark or light colors, and a background
// to match. To follow what the user has chosen for their device:
//
//	func ui(ctx *microui.Context) {
//	    *ctx.Style, d.BG = renderer.NativeTheme(ctx.Dark())
//	    ...
//
// where d is what NewNative returned.
func NativeTheme(dark bool) (style microui.Style, background microui.Color) {
	st := NativeStyle()
	if dark {
		return st, NativeBackground
	}
	c := &st.Colors
	c[microui.ColorText] = microui.Hex(0x14161d)
	c[microui.ColorWindowBG] = microui.Hex(0xffffff)
	c[microui.ColorTitleBG] = microui.Hex(0xe9ebf0)
	c[microui.ColorTitleText] = microui.Hex(0x14161d)
	c[microui.ColorPanelBG] = microui.Hex(0xe9ebf0)
	c[microui.ColorButton] = microui.Hex(0xb9cdff)
	c[microui.ColorButtonHover] = microui.Hex(0x2f6bff)
	c[microui.ColorButtonFocus] = microui.Hex(0x9ab6ff)
	c[microui.ColorBase] = microui.Hex(0xffffff)
	c[microui.ColorBaseHover] = microui.Hex(0xf7f8fa)
	c[microui.ColorBaseFocus] = microui.Hex(0xdfe3ec)
	c[microui.ColorScrollBase] = microui.Hex(0xe9ebf0)
	c[microui.ColorScrollThumb] = microui.Hex(0xb6bcc9)
	c[microui.ColorSelection] = microui.Hex(0xc3d4ff)
	return st, microui.Hex(0xf2f3f7)
}

// NativeStyle returns a style for touch screens: finger-sized controls and
// dark colors that look the same on every platform.
func NativeStyle() microui.Style {
	st := microui.DefaultStyle()
	st.Size = microui.Vec2{X: 96, Y: 24}
	st.Padding = 12 // controls are 24 + 2*12 = 48 tall, a comfortable target
	st.Spacing = 8
	st.LineSpacing = 2
	st.Indent = 20
	st.TitleHeight = 48
	st.ScrollbarSize = 12
	st.ThumbSize = 24
	st.MinWidth = 160
	st.MinHeight = 120
	st.Radius = 12
	st.IconSize = 24
	st.TitleFont = Font{Size: 17, Weight: 600}
	c := &st.Colors
	c[microui.ColorText] = microui.Hex(0xf2f4f8)
	c[microui.ColorBorder] = microui.Color{}
	c[microui.ColorWindowBG] = microui.Hex(0x1b1e27)
	c[microui.ColorTitleBG] = microui.Hex(0x14161d)
	c[microui.ColorTitleText] = microui.Hex(0xf2f4f8)
	c[microui.ColorPanelBG] = microui.Hex(0x181b23)
	c[microui.ColorButton] = microui.Hex(0x2f6bff)
	c[microui.ColorButtonHover] = microui.Hex(0x4a7fff)
	c[microui.ColorButtonFocus] = microui.Hex(0x2454d1)
	c[microui.ColorBase] = microui.Hex(0x232733)
	c[microui.ColorBaseHover] = microui.Hex(0x2a2f3d)
	c[microui.ColorBaseFocus] = microui.Hex(0x313747)
	c[microui.ColorScrollBase] = microui.Hex(0x181b23)
	c[microui.ColorScrollThumb] = microui.Hex(0x3a4052)
	c[microui.ColorSelection] = microui.Hex(0x2a4a8f)
	return st
}

var _ interface {
	Driver
	NativeRenderer
	Clipboarder
	SafeAreaer
	looper
} = (*Native)(nil)
