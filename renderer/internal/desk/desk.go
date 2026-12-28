// Package desk is the host.Host that all desktops share: a window's worth of
// buttons, text fields, scrolling lists and everything else package scene
// describes, drawn with a graphics API and moved by mouse and keyboard.
//
// Phones and browsers have views of their own that do most of that. A
// desktop's cannot be turned, faded, rounded or swiped alike on macOS, Windows
// and Linux, if at all. So here is one set of them, in plain Go, that behaves
// like the web's: host.js of internal/web is the model for most of what
// follows. That also makes it possible to test all of it without a window.
//
// What does differ is in a Platform, of which there is one per system: the
// window, the text engine, the clipboard and the graphics API.
//
// The files: scene.go applies batches, view.go is what a view is and how it
// moves, paint.go draws, input.go is about mouse and touch, keys.go about the
// keyboard, field.go is a text editor, and the rest is what it is called.
package desk

import (
	"math"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/host"
)

// Platform is what a desktop system has to provide. Its methods are called
// on the UI thread, but for Wake and Stop. It calls the methods of Host that
// report what happens, likewise. Positions and sizes are in layout units,
// unless they are said to be pixels.
type Platform interface {
	// Run shows the window until Stop is called or the user closes it. It
	// first calls SetAppearance and Resize.
	Run(h *Host) error
	Stop()
	// Wake has Host.Tick called soon. It is safe from any goroutine, and
	// before Run and after it.
	Wake()

	// DefineFont makes a font available as id, or changes what id is.
	DefineFont(id int32, f host.Font) Metrics
	// RegisterFont makes the font in a TTF or OTF file available as family.
	RegisterFont(family string, data []byte)
	// TextWidth returns how wide s is, on one line.
	TextWidth(font int32, s string) float64
	// Clusters returns where each character of s is, on one line, in the
	// order they are in s.
	Clusters(font int32, s string) []Cluster
	// DrawText makes a picture of s, on one line, at scale pixels per unit.
	DrawText(font int32, s string, ink microui.Color, scale float64) Glyphs

	// Present shows f.
	Present(f *gpu.Frame)
	host.Switcher

	SetCursor(c Cursor)
	SetClipboard(text string)
	// ReadClipboard has Host.Paste called with the clipboard's text, now or
	// later.
	ReadClipboard()
	// SetTextInput says whether what is typed goes into a text field, and if
	// so where on the window its caret is, for an input method to be near.
	SetTextInput(on bool, caret Rect)
}

// Metrics is how far a font's letters go above and below the line.
type Metrics struct{ Ascent, Descent float64 }

// Cluster is a character as the user sees it, which can be several runes. In
// text that goes from right to left, it starts at its Right.
type Cluster struct {
	Start, End  int // in bytes
	Left, Right float64
	RTL         bool
}

// Split divides clusters that are several letters. Some fonts have one glyph
// for "fi", but a caret has to be able to go in between.
func Split(s string, all []Cluster) (out []Cluster) {
	for _, c := range all {
		n := 0
		for _, r := range s[c.Start:c.End] {
			if !unicode.IsLetter(r) || r >= 0x1100 && r < 0x1200 { // parts of Korean syllables
				n = 0
				break
			}
			n++
		}
		if n < 2 {
			out = append(out, c)
			continue
		}
		i, w := 0, (c.Right-c.Left)/float64(n)
		for at, r := range s[c.Start:c.End] {
			p := Cluster{Start: c.Start + at, End: c.Start + at + utf8.RuneLen(r), RTL: c.RTL}
			if p.Left = c.Left + float64(i)*w; c.RTL {
				p.Left = c.Right - float64(i+1)*w
			}
			p.Right = p.Left + w
			out = append(out, p)
			i++
		}
	}
	return out
}

// Glyphs is a picture of text. All of it is in pixels.
type Glyphs struct {
	// Left and Top are where the picture goes, relative to where the text
	// begins on the line its letters stand on. Top is usually negative.
	Left, Top int
	W, H      int
	Pix       []byte // RGBA, premultiplied
}

// Trim returns what is to be seen of a picture of text: pix, which is w by h.
// x and y say where in it the text begins, on the line its letters stand on.
func Trim(pix []byte, w, h, x, y int) Glyphs {
	x0, y0, x1, y1 := w, h, 0, 0
	for j := range h {
		row := pix[j*w*4 : (j+1)*w*4]
		for i := range w {
			if row[i*4+3] != 0 {
				x0, x1 = min(x0, i), max(x1, i+1)
				y0, y1 = min(y0, j), j+1
			}
		}
	}
	if x0 >= x1 {
		return Glyphs{}
	}
	g := Glyphs{Left: x0 - x, Top: y0 - y, W: x1 - x0, H: y1 - y0}
	g.Pix = make([]byte, 0, g.W*g.H*4)
	for j := y0; j < y1; j++ {
		g.Pix = append(g.Pix, pix[(j*w+x0)*4:(j*w+x1)*4]...)
	}
	return g
}

// Rect is a rectangle in layout units.
type Rect struct{ X, Y, W, H float64 }

func (r Rect) contains(x, y float64) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Cursor is what the mouse's pointer looks like.
type Cursor int

const (
	Arrow Cursor = iota
	Hand
	IBeam
	Grab
	Grabbing
)

// Appearance is how the user likes things.
type Appearance struct {
	Dark      bool
	TextScale float64
	Calm      bool          // no large movements
	Accent    microui.Color // the system's color, or none
	Refresh   float64       // how often the display shows something new, per second
}

// System selects between the habits of desktops.
type System int

const (
	Linux System = iota
	Windows
	Mac
)

// Host is the window.
type Host struct {
	p       Platform
	sys     System
	handler host.Handler
	look    Appearance
	clock   Clock

	// The surface.
	w, h   float64
	pw, ph int
	scale  float64
	bg     microui.Color
	active bool // it is the window being used

	// What is on it.
	root    *view
	views   []*view // by slot
	fonts   map[int32]*font
	icons   map[int32]*icon
	images  map[int32]*picture
	urls    map[string]*picture
	texts   map[textKey]*text
	masks   map[maskKey]*mask
	surface map[int32]host.Surface
	frames  [2]gpu.Frame
	shown   int // which frame is on screen
	painted int // how many frames there have been
	stale   bool

	// What is happening. See the files named after each.
	pointers  pointers
	focus     *view
	ring      bool // the focus came by keyboard, and shows
	mods      Mods
	focusOn   *view // once the batch is applied
	focusOff  *view
	popup     popup
	lifted    *gesture // the view being dragged
	cursor    Cursor
	typing    bool
	caretAt   Rect
	animating bool
	flings    []*fling
	pasteInto *view

	timers []*timer

	mu      sync.Mutex
	want    bool // a frame is requested
	posts   []func()
	last    time.Time // when the last Tick was
	alarm   func()    // stops it
	alarmAt time.Time
	closed  bool
	ended   bool // the same, for the UI thread
}

// Clock is how a Host knows what time it is. Tests have one that they turn.
type Clock interface {
	Now() time.Time
	// AfterFunc calls f, on any goroutine, once d has passed.
	AfterFunc(d time.Duration, f func()) (stop func())
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }
func (realClock) AfterFunc(d time.Duration, f func()) func() {
	t := time.AfterFunc(d, f)
	return func() { t.Stop() }
}

// New returns a window on p. Nothing shows until Run.
func New(p Platform, sys System) *Host { return NewAt(p, sys, realClock{}) }

// NewAt is New with a clock.
func NewAt(p Platform, sys System, c Clock) *Host {
	h := &Host{
		p: p, sys: sys, clock: c, scale: 1, active: true,
		fonts: map[int32]*font{}, icons: map[int32]*icon{}, images: map[int32]*picture{}, urls: map[string]*picture{},
		texts: map[textKey]*text{}, masks: map[maskKey]*mask{}, surface: map[int32]host.Surface{},
		look: Appearance{TextScale: 1, Refresh: 60},
	}
	h.root = &view{kind: kindGroup}
	h.views = []*view{h.root}
	h.pointers.init()
	return h
}

// font is a font as defined, and its measures.
type font struct {
	spec    host.Font
	height  float64 // of a line
	metrics Metrics
}

// baseline returns how far below the top of a box of height h the letters
// stand, if they are in the middle of it.
func (f *font) baseline(h float64) float64 {
	return (h-f.metrics.Ascent-f.metrics.Descent)/2 + f.metrics.Ascent
}

// ---- host.Host ------------------------------------------------------------------------

// DefineFont implements host.Host.
func (h *Host) DefineFont(id int32, f host.Font) float64 {
	d := &font{spec: f, height: math.Ceil(f.Size * 1.25), metrics: h.p.DefineFont(id, f)}
	h.fonts[id] = d
	return d.height
}

// RegisterFont implements host.Host.
func (h *Host) RegisterFont(family string, data []byte) {
	h.p.RegisterFont(family, data)
	// Fonts of that name may have been something else until now.
	for id, f := range h.fonts {
		f.metrics = h.p.DefineFont(id, f.spec)
	}
	clear(h.texts)
}

// TextWidth implements host.Host.
func (h *Host) TextWidth(font int32, s string) float64 { return h.p.TextWidth(font, s) }

// SetClipboard implements host.Host.
func (h *Host) SetClipboard(text string) { h.p.SetClipboard(text) }

// SetURL implements host.Host. There is nowhere to show it.
func (h *Host) SetURL(string, int) {}

// SetSurface implements host.Surfacer.
func (h *Host) SetSurface(id int32, s host.Surface) {
	h.surface[id] = s
	h.refresh()
}

// Graphics implements host.Switcher.
func (h *Host) Graphics() (string, []string) { return h.p.Graphics() }

// SetGraphics implements host.Switcher.
func (h *Host) SetGraphics(name string) error {
	err := h.p.SetGraphics(name)
	h.stale = true
	h.refresh()
	return err
}

// Run implements host.Host.
func (h *Host) Run(handler host.Handler) error {
	h.handler = handler
	defer h.End()
	return h.p.Run(h)
}

// End says that the window is about to go: nothing is drawn or reported from
// now on. A platform calls it before it takes apart what drawing needs.
func (h *Host) End() {
	h.handler, h.ended = nil, true
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	if h.alarm != nil {
		h.alarm()
		h.alarm = nil
	}
}

// Ended reports whether the window is gone, and there is room for another.
func (h *Host) Ended() bool { return h.ended }

// Stop implements host.Host.
func (h *Host) Stop() {
	h.mu.Lock()
	closed := h.closed
	h.mu.Unlock()
	if !closed { // or it would stop the window after it
		h.p.Stop()
	}
}

func (h *Host) send(e host.Event) {
	if h.handler != nil {
		h.handler.Event(e)
	}
}

func (h *Host) now() time.Time { return h.clock.Now() }

// ---- time -------------------------------------------------------------------------------

// RequestFrame implements host.Host.
func (h *Host) RequestFrame() {
	h.mu.Lock()
	h.want = true
	h.mu.Unlock()
	h.refresh()
}

// refresh has Tick called in time for the display's next refresh.
func (h *Host) refresh() { h.wake(h.now()) }

// post runs f on the UI thread. It is safe from any goroutine.
func (h *Host) post(f func()) {
	h.mu.Lock()
	h.posts = append(h.posts, f)
	h.mu.Unlock()
	h.refresh()
}

// wake has Tick called at t, or at the first refresh after it.
func (h *Host) wake(t time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	if next := h.last.Add(h.interval()); t.Before(next) {
		t = next
	}
	if !h.alarmAt.IsZero() && !t.Before(h.alarmAt) {
		return // it will be by then
	}
	h.alarmAt = t
	d := max(t.Sub(h.now()), 0)
	if h.alarm != nil {
		h.alarm()
		h.alarm = nil
	}
	if d == 0 {
		h.p.Wake()
		return
	}
	h.alarm = h.clock.AfterFunc(d, h.p.Wake)
}

// interval returns the time between two frames.
func (h *Host) interval() time.Duration {
	return time.Duration(float64(time.Second) / min(max(h.look.Refresh, 30), 360))
}

// timer is something to do later.
type timer struct {
	at time.Time
	f  func()
}

// after has f called once d has passed, unless the timer is stopped.
func (h *Host) after(d time.Duration, f func()) *timer {
	t := &timer{h.now().Add(d), f}
	h.timers = append(h.timers, t)
	h.wake(t.at)
	return t
}

func (t *timer) stop() {
	if t != nil {
		t.f = nil
	}
}

// Tick does what there is to do: the platform calls it after Wake.
func (h *Host) Tick() {
	now := h.now()
	h.mu.Lock()
	h.last = now
	h.alarmAt = time.Time{}
	want, posts := h.want, h.posts
	h.want, h.posts = false, nil
	h.mu.Unlock()
	if h.handler == nil || h.pw == 0 {
		// Not yet. Resize will draw.
		h.mu.Lock()
		h.want, h.posts = h.want || want, append(posts, h.posts...)
		h.mu.Unlock()
		return
	}
	for _, f := range posts {
		f()
	}
	due := h.timers
	h.timers = nil
	for _, t := range due {
		switch {
		case t.f == nil:
		case t.at.After(now):
			h.timers = append(h.timers, t)
		default:
			t.f()
		}
	}
	h.glide(now)
	if want {
		h.handler.Frame()
	}
	h.paint(now)
	if h.animating {
		h.refresh()
	}
	for _, t := range h.timers {
		if t.f != nil {
			h.wake(t.at)
		}
	}
}

// ---- what the platform reports ------------------------------------------------------------

// Resize reports how large the window's content is, in pixels, and how many
// of them there are per unit. What it shows is drawn anew before it returns,
// so that it is right as the window's edge moves.
func (h *Host) Resize(w, ph int, scale float64) {
	if w <= 0 || ph <= 0 || scale <= 0 {
		return
	}
	if scale != h.scale {
		clear(h.texts)
	}
	h.pw, h.ph, h.scale = w, ph, scale
	h.w, h.h = math.Floor(float64(w)/scale), math.Floor(float64(ph)/scale)
	h.root.w, h.root.h = h.w, h.h
	h.closePopup()
	h.send(host.Event{Kind: host.Viewport, A: float32(h.w), B: float32(h.h)})
	if h.handler != nil {
		h.handler.Frame()
		h.stale = true
		h.paint(h.now())
	}
}

// SetAppearance reports how the user likes things.
func (h *Host) SetAppearance(a Appearance) {
	if a.TextScale <= 0 {
		a.TextScale = 1
	}
	if a.Refresh <= 0 {
		a.Refresh = 60
	}
	was := h.look
	h.look = a
	if a.Dark != was.Dark || a.TextScale != was.TextScale || h.painted == 0 {
		dark := float32(0)
		if a.Dark {
			dark = 1
		}
		h.send(host.Event{Kind: host.Appearance, A: dark, B: float32(a.TextScale)})
	}
	h.refresh()
}

// SetActive reports whether the window is the one being used.
func (h *Host) SetActive(on bool) {
	h.active = on
	if !on {
		h.setMods(0)
		h.closePopup()
		h.PointerCancel()
	}
	if f := h.focusedField(); f != nil {
		f.blink = h.now()
	}
	h.refresh()
}

// Redraw reports that the window's content was lost.
func (h *Host) Redraw() {
	h.stale = true
	h.refresh()
}
