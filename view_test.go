package microui

import (
	"math"
	"testing"
	"time"
)

// viewCtx is layoutCtx with native views.
func viewCtx() *Context {
	c := layoutCtx()
	c.Widgets = Widgets(WidgetGroup, WidgetClip, WidgetScroll, WidgetButton, WidgetView)
	return c
}

// widgetNamed returns the first widget of a kind in the last frame.
func widgetOfKind(c *Context, k WidgetKind) *Widget {
	for cmd := range c.Commands() {
		if w := c.WidgetOf(cmd); w != nil && w.Kind == k {
			return w
		}
	}
	return nil
}

func TestViewGrowsToFit(t *testing.T) {
	for name, c := range map[string]*Context{"drawn": layoutCtx(), "native": viewCtx()} {
		t.Run(name, func(t *testing.T) {
			screen(c, func() {
				c.LayoutRow([]int{Fr(1), Fr(1)}, 1)
				c.BeginView("a", View{Padding: 5, Fill: Hex(0xff0000)})
				c.LayoutRow([]int{-1}, 20)
				got := next(c, 2)
				c.EndView()
				if got[1] != (Rect{X: 5, Y: 35, W: 150, H: 20}) {
					t.Errorf("second cell in the view is %v", got[1])
				}
				if want := (Rect{W: 160, H: 60}); c.LastRect != want {
					t.Errorf("view is %v, want %v", c.LastRect, want)
				}
				c.BeginView("b", View{Padding: -1}) // beside it, and empty
				c.EndView()
				if want := (Rect{X: 170, W: 160, H: 1}); c.LastRect != want {
					t.Errorf("empty view is %v, want %v", c.LastRect, want)
				}
				if r := c.LayoutNext(); r.Y != 70 {
					t.Errorf("the next row is at %d, want 70", r.Y)
				}
			})
			// With enough room, a view is exactly its cell.
			screen(c, func() {
				c.LayoutRow([]int{-1}, 100)
				c.BeginView("a", View{})
				c.LayoutRow([]int{-1}, -1)
				inner := c.LayoutNext()
				c.EndView()
				if c.LastRect.H != 100 || inner.H != 100 {
					t.Errorf("view %v holding %v", c.LastRect, inner)
				}
			})
		})
	}
}

func TestViewDrawn(t *testing.T) {
	c := layoutCtx()
	screen(c, func() {
		c.LayoutRow([]int{100}, 1)
		c.BeginView("a", View{Fill: Hex(0x123456)})
		c.LayoutRow([]int{-1}, 40)
		c.Label("hi")
		c.EndView()
	})
	for cmd := range c.Commands() {
		if cmd.Type == CommandRect {
			if cmd.Rect != (Rect{W: 100, H: 40}) || cmd.Color != Hex(0x123456) {
				t.Fatalf("drew %v in %v", cmd.Rect, cmd.Color)
			}
			return // and it comes before what is in it
		}
		if cmd.Type == CommandText {
			t.Fatal("the content was drawn under the view")
		}
	}
	t.Fatal("nothing drawn")
}

func TestViewPressed(t *testing.T) {
	// drawn
	c := layoutCtx()
	outer, inner := 0, 0
	ui := func() {
		c.LayoutRow([]int{-1}, 100)
		if c.BeginView("card", View{Pressable: true}).Submitted() {
			outer++
		}
		c.LayoutRow([]int{50}, 20)
		if c.Button("in").Submitted() {
			inner++
		}
		c.EndView()
	}
	click := func(x, y int) {
		c.InputMouseMove(x, y)
		screen(c, ui)
		screen(c, ui)
		c.InputMouseDown(x, y, MouseLeft)
		screen(c, ui)
		c.InputMouseUp(x, y, MouseLeft)
		screen(c, ui)
	}
	screen(c, ui)
	click(200, 80)
	if outer != 1 || inner != 0 {
		t.Fatalf("clicking the card: card %d, button %d", outer, inner)
	}
	click(10, 10)
	if inner != 1 {
		t.Fatal("a button in a card cannot be clicked")
	}
	if outer != 1 {
		t.Fatal("clicking a button in a card clicked the card")
	}
}

func TestViewGestures(t *testing.T) {
	c := viewCtx()
	var id ID
	var res Result
	v := View{Pressable: true, Swipe: SwipeLeft}
	frame := func() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, 20)
			res = c.BeginView("row", v)
			c.EndView()
			id = c.LastID()
		})
	}
	frame()
	c.InputGesture(id, ResSwipe(SwipeLeft))
	frame()
	if !res.Swiped(SwipeLeft) || !res.Swiped(SwipeLeft|SwipeRight) || res.Swiped(SwipeRight) || res.Submitted() {
		t.Fatalf("after a swipe left: %b", res)
	}
	c.InputGesture(id, ResLongPress)
	frame()
	if !res.LongPressed() || res.Swiped(SwipeLeft) {
		t.Fatalf("after a long press: %b", res)
	}
	c.InputAction(id)
	frame()
	if !res.Submitted() {
		t.Fatal("pressing did nothing")
	}
	frame()
	if res != 0 {
		t.Fatalf("a gesture happened twice: %b", res)
	}
	v.Inert = true
	c.InputAction(id)
	c.InputGesture(id, ResLongPress)
	frame()
	if res != 0 {
		t.Fatalf("an inert view responded: %b", res)
	}
}

func TestViewMovesItsContent(t *testing.T) {
	c := viewCtx()
	screen(c, func() {
		c.beginView(c.GetID("x"), Rect{X: 10, Y: 0, W: 50, H: 1}, &View{Padding: -1})
		c.LayoutRow([]int{-1}, 30)
		c.Label("hi")
		c.placeView(Rect{X: 10, Y: 100, W: 50, H: c.viewHeightForTest()})
	})
	w := widgetOfKind(c, WidgetView)
	if w.Rect.Y != 100 || w.Shift != (Vec2{Y: 100}) {
		t.Fatalf("placed at %v, shifted %v", w.Rect, w.Shift)
	}
}

func (c *Context) viewHeightForTest() int { return c.viewHeight() }

func TestOffscreenViewsCostNothing(t *testing.T) {
	c := viewCtx()
	var id ID
	ui := func() {
		id = c.GetCurrentContainer().idForTest(c)
		for i := range 1000 {
			c.PushID(i)
			c.LayoutRow([]int{-1}, 1)
			c.BeginView("card", View{Fill: Hex(1)})
			c.LayoutRow([]int{-1}, 40)
			c.Label("x")
			c.EndView()
			c.PopID()
		}
	}
	for _, at := range []int{0, 20000} {
		c.InputWidgetScroll(id, 0, at)
		screen(c, ui)
		n := 0
		for cmd := range c.Commands() {
			if cmd.Type == CommandWidgetBegin {
				n++
			}
		}
		if n < 20 || n > 70 { // a screen of 1000 units, and one either side
			t.Fatalf("at %d: %d widgets", at, n)
		}
	}
}

func TestCurves(t *testing.T) {
	for _, k := range []Curve{EaseOut, EaseInOut, Linear, Spring} {
		if k.At(0) != 0 || k.At(1) != 1 || k.At(-1) != 0 || k.At(2) != 1 {
			t.Errorf("curve %d does not go from 0 to 1", k)
		}
		last, top := 0.0, 0.0
		for i := range 101 {
			v := k.At(float64(i) / 100)
			if k != Spring && v < last {
				t.Errorf("curve %d goes back at %d%%", k, i)
			}
			last, top = v, max(top, v)
		}
		if (top > 1.01) != (k == Spring) {
			t.Errorf("curve %d reaches %v", k, top)
		}
	}
	if v := EaseInOut.At(0.5); math.Abs(v-0.5) > 0.01 {
		t.Errorf("EaseInOut is %v half way", v)
	}
}

func TestTween(t *testing.T) {
	clock := time.Unix(0, 0)
	now = func() time.Time { return clock }
	defer func() { now = time.Now }()
	c := layoutCtx()
	target, v := 10.0, 0.0
	frame := func() { screen(c, func() { v = c.Tween("x", target, time.Second) }) }
	frame()
	if v != 10 || c.FrameRequested() {
		t.Fatalf("starts at %v", v)
	}
	target = 20
	frame()
	if v != 10 || !c.FrameRequested() {
		t.Fatalf("jumped to %v", v)
	}
	clock = clock.Add(300 * time.Millisecond)
	frame()
	if v <= 10 || v >= 20 {
		t.Fatalf("on its way at %v", v)
	}
	mid := v
	target = 0 // turns back from where it is
	frame()
	if math.Abs(v-mid) > 0.01 {
		t.Fatalf("jumped from %v to %v when turning back", mid, v)
	}
	clock = clock.Add(2 * time.Second)
	frame()
	if v != 0 || c.FrameRequested() {
		t.Fatalf("ended at %v", v)
	}
	if n := testing.AllocsPerRun(50, frame); n > 0 {
		t.Errorf("%v allocations per frame", n)
	}
}

// TestEvictOldest fills a map past its limit, a frame at a time, and checks
// that it stays bounded and keeps what is in use.
func TestEvictOldest(t *testing.T) {
	m := map[ID]int{}
	var ages []int
	for frame := 1; frame <= 5000; frame++ {
		for k := range 3 { // three new entries a frame, all in use
			if len(m) >= 512 {
				evictOldest(m, frame, func(u int) int { return u }, &ages)
			}
			m[ID(frame*3+k)] = frame
		}
		if len(m) > 512 {
			t.Fatalf("frame %d: %d entries", frame, len(m))
		}
		for k := range 3 {
			if m[ID(frame*3+k)] != frame {
				t.Fatalf("frame %d: an entry in use was forgotten", frame)
			}
		}
	}
	// When all are in use this frame, none goes.
	for id := range m {
		m[id] = 9999
	}
	n := len(m)
	evictOldest(m, 9999, func(u int) int { return u }, &ages)
	if len(m) != n {
		t.Fatalf("entries in use were forgotten: %d of %d left", len(m), n)
	}
}
