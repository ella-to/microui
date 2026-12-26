// Package desktest is a desktop without a screen, for tests: a mouse, a
// keyboard and a clock to be moved by hand, and a window that is a picture in
// memory. What is in the window is all as on a real one, but for the text:
// each character is a block, half as wide as the font is large.
package desktest

import (
	"errors"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/desk"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/host"
)

// Desktop is a desk.Platform and a desk.Clock.
type Desktop struct {
	T testing.TB
	*desk.Host
	Script func() // plays the user, once the window is there

	W, H  int
	Scale float64

	Frame     *gpu.Frame
	Presents  int // how many frames were shown
	Clipboard string
	Cursor    desk.Cursor
	Typing    bool
	Caret     desk.Rect
	Used      string // the graphics API

	fonts  map[int32]host.Font
	mu     sync.Mutex
	time   time.Time
	alarms []*alarm
	woken  bool
	soft   gpu.Software
}

type alarm struct {
	at time.Time
	f  func()
}

// New returns a desktop with a window w by h.
func New(t testing.TB, sys desk.System, w, h int, scale float64) *Desktop {
	d := &Desktop{T: t, W: w, H: h, Scale: scale, Used: "software", fonts: map[int32]host.Font{},
		time: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	d.Host = desk.NewAt(d, sys, d)
	return d
}

// ---- desk.Clock --------------------------------------------------------------------

func (d *Desktop) Now() time.Time {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.time
}

func (d *Desktop) AfterFunc(t time.Duration, f func()) func() {
	d.mu.Lock()
	defer d.mu.Unlock()
	a := &alarm{d.time.Add(t), f}
	d.alarms = append(d.alarms, a)
	return func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		a.f = nil
	}
}

// Wait lets time pass, and all happen that is to happen meanwhile.
func (d *Desktop) Wait(t time.Duration) {
	end := d.Now().Add(t)
	for n := 0; ; n++ {
		if n > 20000 {
			d.T.Fatal("too much happens")
		}
		d.mu.Lock()
		woken := d.woken
		d.woken = false
		d.mu.Unlock()
		if woken {
			d.Tick()
			continue
		}
		d.mu.Lock()
		d.alarms = slices.DeleteFunc(d.alarms, func(a *alarm) bool { return a.f == nil })
		sort.SliceStable(d.alarms, func(i, j int) bool { return d.alarms[i].at.Before(d.alarms[j].at) })
		if len(d.alarms) == 0 || d.alarms[0].at.After(end) {
			d.time = end
			d.mu.Unlock()
			return
		}
		a := d.alarms[0]
		d.alarms = d.alarms[1:]
		if a.at.After(d.time) {
			d.time = a.at
		}
		d.mu.Unlock()
		a.f()
	}
}

// Settle waits until all animations are over.
func (d *Desktop) Settle() { d.Wait(2 * time.Second) }

// Until waits for something that happens in the background, such as a
// picture being decoded.
func (d *Desktop) Until(what string, ok func() bool) {
	d.T.Helper()
	for range 500 {
		d.Wait(20 * time.Millisecond)
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	d.T.Fatal("never happened: ", what)
}

// ---- the user ------------------------------------------------------------------------

// Move moves the mouse.
func (d *Desktop) Move(x, y float64) {
	d.PointerMove(0, x, y, false)
	d.Wait(20 * time.Millisecond)
}

// Down and Up press and release its left button.
func (d *Desktop) Down(x, y float64) {
	d.Move(x, y)
	d.PointerDown(0, x, y, desk.ButtonLeft, false)
	d.Wait(20 * time.Millisecond)
}

func (d *Desktop) Up(x, y float64) {
	d.PointerUp(0, x, y, desk.ButtonLeft, false)
	d.Wait(20 * time.Millisecond)
}

// Click clicks, some time after what was before.
func (d *Desktop) Click(x, y float64) {
	d.Wait(600 * time.Millisecond)
	d.Down(x, y)
	d.Up(x, y)
}

// Drag presses the button at one place and moves the mouse to another, where
// it stays pressed.
func (d *Desktop) Drag(x0, y0, x1, y1 float64) {
	d.Down(x0, y0)
	const steps = 10
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		d.Move(x0+(x1-x0)*t, y0+(y1-y0)*t)
	}
}

// Swipe moves a finger from one place to another, in so long.
func (d *Desktop) Swipe(x0, y0, x1, y1 float64, in time.Duration) {
	d.PointerDown(1, x0, y0, desk.ButtonLeft, true)
	const steps = 10
	for i := 1; i <= steps; i++ {
		d.Wait(in / steps)
		t := float64(i) / steps
		d.PointerMove(1, x0+(x1-x0)*t, y0+(y1-y0)*t, true)
	}
	d.PointerUp(1, x1, y1, desk.ButtonLeft, true)
	d.Wait(20 * time.Millisecond)
}

// Press presses a key, as platforms do: what types something is typed if it
// does nothing else.
func (d *Desktop) Press(k desk.Key, m desk.Mods) {
	if !d.KeyDown(k, m) && k < 0x110000 && m&^desk.Shift == 0 {
		r := rune(k)
		if m&desk.Shift != 0 {
			r = unicode.ToUpper(r)
		}
		d.Host.Type(string(r))
	}
	d.KeyUp(k, 0)
	d.Wait(20 * time.Millisecond)
}

// Write types s, a key at a time.
func (d *Desktop) Write(s string) {
	for _, r := range s {
		k, m := desk.Key(unicode.ToLower(r)), desk.Mods(0)
		if unicode.IsUpper(r) {
			m = desk.Shift
		}
		if r == '\n' {
			k = desk.KeyEnter
		}
		d.Press(k, m)
	}
}

// ---- the window --------------------------------------------------------------------------

// Pixels returns what the window shows.
func (d *Desktop) Pixels() *gpu.Pixels {
	p, err := d.soft.Render(d.Frame)
	if err != nil {
		d.T.Fatal(err)
	}
	return p
}

// At returns the color of the window at a place, in units.
func (d *Desktop) At(x, y float64) microui.Color {
	c := d.Pixels().At(int(x*d.Scale), int(y*d.Scale))
	return microui.Color{R: c[0], G: c[1], B: c[2], A: c[3]}
}

// ---- desk.Platform --------------------------------------------------------------------------

func (d *Desktop) Run(h *desk.Host) error {
	d.SetAppearance(desk.Appearance{Dark: true, TextScale: 1, Refresh: 60})
	d.Resize(d.W, d.H, d.Scale)
	d.Settle()
	d.Script()
	return nil
}

func (d *Desktop) Stop() {}

func (d *Desktop) Wake() {
	d.mu.Lock()
	d.woken = true
	d.mu.Unlock()
}

func (d *Desktop) DefineFont(id int32, f host.Font) desk.Metrics {
	d.fonts[id] = f
	return desk.Metrics{Ascent: f.Size * 0.8, Descent: f.Size * 0.2}
}

func (d *Desktop) RegisterFont(string, []byte) {}

func (d *Desktop) TextWidth(font int32, s string) float64 {
	return float64(utf8.RuneCountInString(s)) * d.fonts[font].Size / 2
}

// Clusters has Hebrew go from right to left, if it is all there is.
func (d *Desktop) Clusters(font int32, s string) (out []desk.Cluster) {
	w := d.fonts[font].Size / 2
	total := d.TextWidth(font, s)
	r, _ := utf8.DecodeRuneInString(s)
	rtl := r >= 0x590 && r < 0x600
	x := 0.0
	for i, r := range s {
		c := desk.Cluster{Start: i, End: i + utf8.RuneLen(r), Left: x, Right: x + w, RTL: rtl}
		if rtl {
			c.Left, c.Right = total-x-w, total-x
		}
		out = append(out, c)
		x += w
	}
	return out
}

func (d *Desktop) DrawText(font int32, s string, ink microui.Color, scale float64) desk.Glyphs {
	size := d.fonts[font].Size * scale
	g := desk.Glyphs{Top: -int(size * 0.7), W: int(d.TextWidth(font, s)*scale + 0.5), H: int(size * 0.7)}
	g.Pix = make([]byte, g.W*g.H*4)
	a := int(ink.A)
	i := 0
	for _, r := range s {
		x0, x1 := int(float64(i)*size/2), int(float64(i)*size/2+size/2-1)
		i++
		if r == ' ' {
			continue
		}
		for y := range g.H {
			for x := x0; x < min(x1, g.W); x++ {
				copy(g.Pix[(y*g.W+x)*4:], []byte{byte(int(ink.R) * a / 255), byte(int(ink.G) * a / 255), byte(int(ink.B) * a / 255), byte(a)})
			}
		}
	}
	return g
}

func (d *Desktop) Present(f *gpu.Frame) {
	d.Frame = f
	d.Presents++
}

func (d *Desktop) Graphics() (string, []string) { return d.Used, []string{"software", "other"} }

func (d *Desktop) SetGraphics(name string) error {
	if name != "software" && name != "other" {
		return errors.New("no such graphics: " + name)
	}
	d.Used = name
	return nil
}

func (d *Desktop) SetCursor(c desk.Cursor)               { d.Cursor = c }
func (d *Desktop) SetClipboard(s string)                 { d.Clipboard = s }
func (d *Desktop) ReadClipboard()                        { d.Paste(d.Clipboard) }
func (d *Desktop) SetTextInput(on bool, caret desk.Rect) { d.Typing, d.Caret = on, caret }
