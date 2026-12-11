package renderer

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/host"
)

// fakeHost is a platform whose characters are 8 units wide and lines 16 tall.
// Tests drive it by calling the handler.
type fakeHost struct {
	h         host.Handler
	requests  int // RequestFrame calls not yet served
	applied   int // batches
	measured  []string
	fonts     []host.Font
	stopped   bool
	images    []int32
	icons     []string
	clipboard string
	script    func()
}

func (f *fakeHost) DefineFont(id int32, font host.Font) float64 {
	f.fonts = append(f.fonts, font)
	return 15.2
}

func (f *fakeHost) TextWidth(_ int32, s string) float64 {
	f.measured = append(f.measured, s)
	return float64(8 * len([]rune(s)))
}

func (f *fakeHost) DefineImage(id int32, data []byte) { f.images = append(f.images, id) }
func (f *fakeHost) DefineIcon(id int32, path string, solid bool) {
	f.icons = append(f.icons, path)
}
func (f *fakeHost) RegisterFont(family string, data []byte) {}
func (f *fakeHost) SetURL(path string, delta int)           {}
func (f *fakeHost) SetClipboard(s string)                   { f.clipboard = s }

func (f *fakeHost) Apply([]byte)  { f.applied++ }
func (f *fakeHost) RequestFrame() { f.requests++ }
func (f *fakeHost) Stop()         { f.stopped = true }
func (f *fakeHost) Run(h host.Handler) error {
	f.h = h
	f.script()
	return nil
}

// settle serves frame requests until there are none, returning how many ticks
// that took.
func (f *fakeHost) settle(t *testing.T) int {
	t.Helper()
	for n := 0; ; n++ {
		if f.requests == 0 {
			return n
		}
		if n > 50 {
			t.Fatal("the UI never settles")
		}
		f.requests = 0
		f.h.Frame()
	}
}

// runNative runs ui on a 300x600 fake platform while script plays the user.
func runNative(t *testing.T, ui func(*microui.Context), script func(*fakeHost, *Native), opts ...RunOption) {
	t.Helper()
	f := &fakeHost{}
	n := newNative(f)
	f.script = func() {
		f.h.Event(host.Event{Kind: host.Viewport, A: 300, B: 600, C: 20, E: 10})
		f.settle(t)
		script(f, n)
	}
	if err := Run(n, ui, opts...); err != nil {
		t.Fatal(err)
	}
}

// slotOf finds the view slot of a control.
func slotOf(t *testing.T, n *Native, id microui.ID) int32 {
	t.Helper()
	for s := range int32(1000) {
		if got, ok := n.scene.Lookup(s); ok && got == id {
			return s
		}
	}
	t.Fatalf("no view for control %v", id)
	return 0
}

func TestNativeButton(t *testing.T) {
	presses, loading := 0, false
	var id microui.ID
	ui := func(c *microui.Context) {
		if c.BeginScreen("s").Active() {
			c.Label(fmt.Sprint("presses: ", presses)) // drawn before the press is known
			if c.ButtonLoading("Go", loading).Submitted() {
				presses++
			}
			id = c.LastID()
			c.EndScreen()
		}
	}
	runNative(t, ui, func(f *fakeHost, n *Native) {
		press := func() { f.h.Event(host.Event{Kind: host.Action, Slot: slotOf(t, n, id), A: 50, B: 50, C: 1}) }
		f.applied = 0
		press()
		if presses != 1 {
			t.Fatalf("%d presses right after the event, want 1", presses)
		}
		f.settle(t)
		if f.applied == 0 {
			t.Fatal("the label drawn before the button was never updated")
		}
		press()
		press()
		f.settle(t)
		if presses != 3 {
			t.Fatalf("%d presses, want 3", presses)
		}

		loading = true
		f.requests++
		f.settle(t)
		press() // was in flight when loading began
		f.settle(t)
		if presses != 3 {
			t.Fatal("a loading button was pressed")
		}
		// A press during loading does not linger until loading ends.
		loading = false
		f.requests++
		f.settle(t)
		if presses != 3 {
			t.Fatal("an ignored press came back")
		}
		f.h.Event(host.Event{Kind: host.Action, Slot: 999}) // a view long gone
		f.settle(t)
	})
}

func TestNativeIdleDoesNothing(t *testing.T) {
	frames := 0
	ui := func(c *microui.Context) {
		frames++
		if c.BeginScreen("s").Active() {
			c.Label("hello")
			c.ButtonLoading("busy", true) // animated by the platform
			c.EndScreen()
		}
	}
	runNative(t, ui, func(f *fakeHost, n *Native) {
		frames, f.applied, f.measured = 0, 0, nil
		if got := f.settle(t); got != 0 || frames != 0 {
			t.Fatalf("an idle UI ran %d frames", frames)
		}
		n.Invalidate()
		f.settle(t)
		if frames != 1 {
			t.Fatalf("Invalidate ran %d frames, want 1", frames)
		}
		if f.applied != 0 || len(f.measured) != 0 {
			t.Fatalf("an unchanged frame made %d Apply calls and measured %q", f.applied, f.measured)
		}
	})
}

func TestNativeAnimatesUntilDone(t *testing.T) {
	x := 0
	ui := func(c *microui.Context) {
		x = min(x+1, 10)
		if c.BeginScreen("s").Active() {
			r := c.LayoutNext()
			r.X += x
			c.DrawRect(r, microui.Hex(0xff0000))
			c.EndScreen()
		}
	}
	runNative(t, ui, func(f *fakeHost, _ *Native) {
		if x != 10 {
			t.Fatalf("animation stopped at step %d of 10", x)
		}
	})
}

// TestNativeDrawnControls checks that controls without a native counterpart
// work by touch, including inside a scrolled container.
func TestNativeDrawnControls(t *testing.T) {
	var on [40]bool
	var at [40]microui.Rect
	ui := func(c *microui.Context) {
		if !c.BeginScreen("s").Active() {
			return
		}
		c.LayoutRow([]int{-1}, 200)
		c.BeginPanel("list")
		c.LayoutRow([]int{-1}, 40)
		for i := range on {
			// a control of the program's own
			id, r := c.GetID(i), c.LayoutNext()
			c.UpdateControl(id, r, 0)
			if c.MousePressed() == microui.MouseLeft && c.Focus() == id {
				on[i] = !on[i]
			}
			c.DrawControlFrame(id, r, microui.ColorBase, 0)
			at[i] = r
		}
		c.EndPanel()
		c.EndScreen()
	}
	runNative(t, ui, func(f *fakeHost, n *Native) {
		tap := func(x, y int) {
			p := host.Event{A: float32(x), B: float32(y), C: 1}
			for _, p.Kind = range []host.Kind{host.Down, host.Up} {
				f.h.Event(p)
			}
			f.settle(t)
		}
		mid := func(i, scroll int) (int, int) { p := at[i].Center(); return p.X, p.Y - scroll }
		tap(mid(1, 0))
		if !on[1] {
			t.Fatal("tapping a drawn control did nothing")
		}
		tap(mid(1, 0))
		if on[1] {
			t.Fatal("tapping again did nothing")
		}

		// Scroll by 400. What was at content y is now 400 higher on screen.
		var slot int32
		for s := range int32(1000) {
			if id, ok := n.scene.Lookup(s); ok && n.ctx != nil && id != 0 {
				slot = s // containers are the only identified views; the panel is innermost
			}
		}
		f.h.Event(host.Event{Kind: host.Scroll, Slot: slot, B: 400})
		f.settle(t)
		x, y := mid(9, 400)
		tap(x, y)
		if !on[9] {
			t.Fatalf("tapping (%d,%d) in a scrolled list missed row 9", x, y)
		}
		// Rows beyond the panel exist natively, ready to scroll in, but must
		// not react where they would be.
		x, y = mid(14, 400)
		tap(x, y)
		if on[14] {
			t.Fatal("tapped a row that is clipped away")
		}
		count := 0
		for _, v := range on {
			if v {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("%d rows on, want 1", count)
		}
	})
}

func TestNativeViewport(t *testing.T) {
	var screen microui.Rect
	ui := func(c *microui.Context) {
		if c.BeginScreen("s").Active() {
			screen = c.GetCurrentContainer().Rect
			c.EndScreen()
		}
	}
	runNative(t, ui, func(f *fakeHost, _ *Native) {
		if want := (microui.Rect{Y: 20, W: 300, H: 570}); screen != want {
			t.Fatalf("screen %v, want %v", screen, want)
		}
		f.h.Event(host.Event{Kind: host.Viewport, A: 600, B: 300, D: 44, F: 44}) // rotated
		f.settle(t)
		if want := (microui.Rect{X: 44, W: 512, H: 300}); screen != want {
			t.Fatalf("after rotating: screen %v, want %v", screen, want)
		}
	})
}

func TestNativeReattach(t *testing.T) {
	ui := func(c *microui.Context) {
		if c.BeginScreen("s").Active() {
			c.Button("Go")
			c.EndScreen()
		}
	}
	runNative(t, ui, func(f *fakeHost, _ *Native) {
		f.applied = 0
		f.h.Event(host.Event{Kind: host.Attach})
		f.settle(t)
		if f.applied != 1 {
			t.Fatalf("a new surface got %d batches, want 1", f.applied)
		}
	})
}

func TestNativeStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ui := func(c *microui.Context) {}
	f := &fakeHost{}
	done := make(chan struct{})
	stop := &stopHost{fakeHost: f, done: done}
	f.script = func() { cancel(); <-done }
	if err := Run(newNative(stop), ui, WithContext(ctx)); err != nil {
		t.Fatal(err)
	}
}

type stopHost struct {
	*fakeHost
	done chan struct{}
}

func (s *stopHost) Stop() { close(s.done) }

func TestNativeFonts(t *testing.T) {
	f := &fakeHost{}
	n := newNative(f)
	big := Font{Size: 30, Weight: 700}
	n.TextWidth(nil, "a")
	n.TextWidth(big, "a")
	n.TextWidth(&big, "a")
	n.TextWidth(nil, "a")
	n.TextWidth(Font{}, "a") // all defaults
	if h := n.TextHeight(nil); h != 16 {
		t.Fatalf("line height %d, want 15.2 rounded up", h)
	}
	want := []host.Font{{Size: 16, Weight: 400}, {Size: 30, Weight: 700}, {Size: 16, Weight: 400}}
	if fmt.Sprint(f.fonts) != fmt.Sprint(want) {
		t.Fatalf("defined %v, want %v", f.fonts, want)
	}
	if len(f.measured) != 3 {
		t.Fatalf("measured %q; each font's text should be measured once", f.measured)
	}
}

func TestNativeWidthCache(t *testing.T) {
	f := &fakeHost{}
	n := newNative(f)
	n.TextWidth(nil, "in use")
	for i := range 5 * maxWidths {
		n.TextWidth(nil, fmt.Sprint(i))
		if i%100 == 0 {
			n.TextWidth(nil, "in use")
		}
	}
	if got := len(n.widths[0]) + len(n.widths[1]); got > 2*maxWidths {
		t.Fatalf("cache holds %d widths", got)
	}
	if c := strings.Count(strings.Join(f.measured, "\n"), "in use"); c != 1 {
		t.Fatalf("text in constant use was measured %d times", c)
	}
}

func TestTerminalGetsNoWidgets(t *testing.T) {
	term := NewHeadless(40, 10)
	c := microui.New()
	Connect(c, term)
	if c.Widgets != 0 {
		t.Fatalf("a terminal was connected with widgets %b", c.Widgets)
	}
}

// BenchmarkNativeFrame is a whole frame of a 1000-row list: layout, commands,
// diffing. Nothing changes, so nothing is sent.
func BenchmarkNativeFrame(b *testing.B) {
	f := &fakeHost{}
	n := newNative(f)
	n.w, n.h = 400, 800
	c := microui.New()
	Connect(c, n)
	st := n.Style()
	c.Style = &st
	labels := make([]string, 1000)
	for i := range labels {
		labels[i] = fmt.Sprint("Row ", i)
	}
	frame := func() {
		c.InputViewport(400, 800, microui.Insets{})
		c.Begin()
		if c.BeginScreen("s").Active() {
			c.LayoutRow([]int{microui.Fr(1), 96}, 0)
			for i, l := range labels {
				c.PushID(i)
				c.Label(l)
				c.Button("Open")
				c.PopID()
			}
			c.EndScreen()
		}
		c.End()
		Paint(n, c, n.BG)
	}
	b.ReportAllocs()
	for b.Loop() {
		frame()
	}
}

// BenchmarkNativeText is a screenful of text in sight: 60 labels and a
// paragraph. Nothing changes, so nothing is sent.
func BenchmarkNativeText(b *testing.B) {
	f := &fakeHost{}
	n := newNative(f)
	n.w, n.h = 400, 3000
	c := microui.New()
	Connect(c, n)
	st := n.Style()
	c.Style = &st
	labels := make([]string, 60)
	for i := range labels {
		labels[i] = fmt.Sprint("A label of a list, number ", i)
	}
	para := strings.Repeat("Some words that wrap across the width of a phone. ", 30)
	frame := func() {
		c.InputViewport(400, 3000, microui.Insets{})
		c.Begin()
		if c.BeginScreen("s").Active() {
			c.LayoutRow([]int{-1}, 0)
			for _, l := range labels {
				c.Label(l)
			}
			c.Text(para)
			c.EndScreen()
		}
		c.End()
		Paint(n, c, n.BG)
	}
	frame()
	b.ReportAllocs()
	for b.Loop() {
		frame()
	}
}

func TestNativeTextField(t *testing.T) {
	x := &struct{ text, shout string }{}
	frames := 0
	var ids [2]microui.ID
	ui := func(c *microui.Context) {
		frames++
		if c.BeginScreen("s").Active() {
			c.Textbox(&x.text)
			ids[0] = c.LastID()
			if c.Textbox(&x.shout).Changed() {
				x.shout = strings.ToUpper(x.shout) // the program has the last word
			}
			ids[1] = c.LastID()
			c.EndScreen()
		}
	}
	runNative(t, ui, func(f *fakeHost, n *Native) {
		edit := func(i int, s string) {
			f.h.Event(host.Event{Kind: host.Edit, Slot: slotOf(t, n, ids[i]), Text: s})
		}
		focus := func(i int, on float32) {
			f.h.Event(host.Event{Kind: host.Focus, Slot: slotOf(t, n, ids[i]), A: on})
			f.settle(t)
		}
		f.applied = 0
		focus(0, 1)
		edit(0, "a")
		edit(0, "ab")
		if x.text != "ab" {
			t.Fatalf("value %q right after the edit, want ab", x.text)
		}
		f.settle(t)
		focus(0, 0)
		if f.applied != 0 {
			t.Fatalf("the user's own typing was sent back in %d batches", f.applied)
		}
		// Nor is it when other input is ahead of it in the queue, so that a
		// frame runs between its happening and the UI hearing of it.
		f.h.Event(host.Event{Kind: host.Up, A: 5, B: 5})
		f.h.Event(host.Event{Kind: host.Focus, Slot: slotOf(t, n, ids[0]), A: 1})
		edit(0, "abc")
		f.settle(t)
		f.h.Event(host.Event{Kind: host.Up, A: 5, B: 5})
		focus(0, 0)
		if f.applied != 0 || x.text != "abc" {
			t.Fatalf("behind other input: value %q, %d batches sent back", x.text, f.applied)
		}
		edit(1, "loud")
		if x.shout != "LOUD" || f.applied == 0 {
			t.Fatalf("value %q in %d batches; the program's change was not sent", x.shout, f.applied)
		}
		f.settle(t)
		n.ctx.Copy("copied")
		if f.clipboard != "copied" {
			t.Fatalf("clipboard holds %q", f.clipboard)
		}
		// Editing every frame measures nothing: the platform lays out fields.
		f.measured = nil
		edit(0, "abc")
		f.settle(t)
		if len(f.measured) != 0 {
			t.Fatalf("editing measured %q", f.measured)
		}
	})
}
