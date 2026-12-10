package microui

import (
	"testing"
	"time"
)

// layoutCtx is a context whose style makes sums easy: no padding, spacing 10.
func layoutCtx() *Context {
	c := New()
	c.TextWidth = func(_ Font, s string) int { return 10 * len(s) }
	c.TextHeight = func(Font) int { return 10 }
	c.Style.Padding = 0
	c.Style.Spacing = 10
	c.Style.Size = Vec2{X: 50, Y: 20}
	c.InputViewport(330, 1000, Insets{})
	return c
}

// screen runs one frame of ui in a full-viewport root.
func screen(c *Context, ui func()) {
	c.Begin()
	if c.BeginScreen("test").Active() {
		ui()
		c.EndScreen()
	}
	c.End()
}

func next(c *Context, n int) []Rect {
	var r []Rect
	for range n {
		r = append(r, c.LayoutNext())
	}
	return r
}

func TestFr(t *testing.T) {
	type span struct{ x, w int }
	tests := []struct {
		name   string
		widths []int
		want   []span
	}{
		{"whole", []int{Fr(1)}, []span{{0, 330}}},
		{"halves", []int{Fr(1), Fr(1)}, []span{{0, 160}, {170, 160}}},
		{"thirds that do not divide", []int{Fr(1), Fr(1), Fr(1)}, []span{{0, 103}, {113, 103}, {226, 104}}},
		{"weights", []int{Fr(1), Fr(3)}, []span{{0, 80}, {90, 240}}},
		{"with fixed", []int{100, Fr(1)}, []span{{0, 100}, {110, 220}}},
		{"between fixed", []int{40, Fr(1), 40}, []span{{0, 40}, {50, 230}, {290, 40}}},
		{"with default", []int{0, Fr(1)}, []span{{0, 50}, {60, 270}}},
		{"no room", []int{400, Fr(1)}, []span{{0, 400}, {410, 1}}},
		{"bad share", []int{Fr(0), Fr(-5)}, []span{{0, 160}, {170, 160}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := layoutCtx()
			screen(c, func() {
				c.LayoutRow(tt.widths, 20)
				for line := range 2 { // the row repeats with the same widths
					for i, r := range next(c, len(tt.want)) {
						want := Rect{X: tt.want[i].x, Y: line * 30, W: tt.want[i].w, H: 20}
						if r != want {
							t.Errorf("line %d cell %d is %v, want %v", line, i, r, want)
						}
					}
				}
			})
		})
	}
}

func TestFrFillsExactlyAtEveryWidth(t *testing.T) {
	for w := 60; w < 500; w++ {
		c := layoutCtx()
		c.InputViewport(w, 100, Insets{})
		screen(c, func() {
			c.LayoutRow([]int{Fr(2), 5, Fr(3), Fr(1)}, 0)
			r := next(c, 4)
			if end := r[3].X + r[3].W; end != w {
				t.Fatalf("at width %d the row ends at %d", w, end)
			}
		})
	}
}

func TestFrInColumnsAndIndents(t *testing.T) {
	c := layoutCtx()
	c.Style.Indent = 30
	screen(c, func() {
		c.LayoutRow([]int{100, -1}, 0)
		c.LayoutNext()
		c.LayoutBeginColumn()
		c.LayoutRow([]int{Fr(1), Fr(1)}, 0)
		r := next(c, 2)
		c.LayoutEndColumn()
		if r[0] != (Rect{X: 110, W: 105, H: 20}) || r[1] != (Rect{X: 225, W: 105, H: 20}) {
			t.Errorf("column cells %v", r)
		}
		if c.BeginTreenodeEx("node", OptExpanded).Active() {
			c.LayoutRow([]int{Fr(1), Fr(1)}, 0)
			r := next(c, 2)
			if r[0].X != 30 || r[0].W != 145 || r[1].X+r[1].W != 330 {
				t.Errorf("indented cells %v", r)
			}
			c.EndTreenode()
		}
	})
}

func TestScreenStaysBehindWindows(t *testing.T) {
	c := layoutCtx()
	c.InputViewport(400, 300, Insets{Top: 50, Right: 1, Bottom: 20, Left: 2})
	frame := func() {
		c.Begin()
		if c.BeginScreen("s").Active() {
			if got, want := c.GetCurrentContainer().Rect, (Rect{X: 2, Y: 50, W: 397, H: 230}); got != want {
				t.Fatalf("screen is %v, want %v", got, want)
			}
			c.EndScreen()
		}
		if c.BeginWindow("w", Rect{X: 100, Y: 100, W: 100, H: 100}).Active() {
			c.EndWindow()
		}
		c.End()
	}
	frame()
	c.InputMouseMove(10, 60)
	frame()
	c.InputMouseDown(10, 60, MouseLeft) // would raise an ordinary window
	frame()
	frame()
	if s, w := c.GetContainer("s").ZIndex, c.GetContainer("w").ZIndex; s >= w {
		t.Fatalf("screen at z %d is not behind window at %d", s, w)
	}
}

func TestLineSpacing(t *testing.T) {
	for _, tt := range []struct{ spacing, wantLine, wantAfter int }{
		{0, 20, 60}, // like microui
		{2, 12, 44},
		{-1, 10, 40},
	} {
		c := layoutCtx()
		c.Style.LineSpacing = tt.spacing
		screen(c, func() {
			c.LayoutRow([]int{-1}, 10)
			c.Text("a\nb\nc")
			if got := c.LayoutNext().Y; got != tt.wantAfter {
				t.Errorf("LineSpacing %d: next control at %d, want %d", tt.spacing, got, tt.wantAfter)
			}
		})
		var ys []int
		for cmd := range c.Commands() {
			if cmd.Type == CommandText {
				ys = append(ys, cmd.Pos.Y)
			}
		}
		if len(ys) != 3 || ys[1]-ys[0] != tt.wantLine {
			t.Errorf("LineSpacing %d: lines at %v, want %d apart", tt.spacing, ys, tt.wantLine)
		}
		if c.Style.Spacing != 10 {
			t.Error("Text changed Style.Spacing")
		}
	}
}

// ---- loading buttons -----------------------------------------------------------

func texts(c *Context) []string {
	var s []string
	for cmd := range c.Commands() {
		if cmd.Type == CommandText {
			s = append(s, cmd.Str)
		}
	}
	return s
}

func TestButtonLoadingDrawn(t *testing.T) {
	clock := time.UnixMilli(0)
	now = func() time.Time { return clock }
	defer func() { now = time.Now }()

	c := layoutCtx()
	loading, presses := false, 0
	var at Rect
	frame := func() {
		screen(c, func() {
			if c.ButtonLoading("Save", loading).Submitted() {
				presses++
			}
			at = c.LastRect
		})
	}
	click := func() {
		p := at.Center()
		c.InputMouseMove(p.X, p.Y)
		frame()
		frame()
		c.InputMouseDown(p.X, p.Y, MouseLeft)
		frame()
		c.InputMouseUp(p.X, p.Y, MouseLeft)
		frame()
	}
	frame()
	click()
	if presses != 1 {
		t.Fatalf("%d presses, want 1", presses)
	}
	if c.FrameRequested() {
		t.Error("an idle button wants frames")
	}

	loading = true
	click()
	if presses != 1 {
		t.Error("pressed while loading")
	}
	if !c.FrameRequested() {
		t.Error("a spinner does not ask for frames")
	}
	first := texts(c)
	if len(first) != 2 || first[0] != "|" || first[1] != "Save" {
		t.Fatalf("drew %q, want a spinner and the label", first)
	}
	clock = clock.Add(spinnerPeriod)
	frame()
	if got := texts(c); got[0] != "/" {
		t.Errorf("spinner shows %q after one period, want /", got[0])
	}

	loading = false
	click()
	if presses != 2 {
		t.Errorf("%d presses, want it usable again after loading", presses)
	}
}

func TestButtonLoadingDoesNotAllocate(t *testing.T) {
	c := layoutCtx()
	ui := func() { c.ButtonLoading("Save", true) }
	frame := func() { screen(c, ui) }
	frame()
	if n := testing.AllocsPerRun(100, frame); n != 0 {
		t.Errorf("%v allocations per frame", n)
	}
}

// ---- native widgets --------------------------------------------------------------

func nativeCtx() *Context {
	c := layoutCtx()
	c.Widgets = Widgets(WidgetGroup, WidgetClip, WidgetScroll, WidgetButton)
	return c
}

func TestNoWidgetsUnlessAskedFor(t *testing.T) {
	c := layoutCtx()
	screen(c, func() {
		c.Button("b")
		c.BeginPanel("p")
		c.EndPanel()
	})
	for cmd := range c.Commands() {
		if c.WidgetOf(cmd) != nil {
			t.Fatalf("command type %d carries a widget", cmd.Type)
		}
	}
}

func TestWidgetsLayOutLikeDrawnControls(t *testing.T) {
	var got [2][]Rect
	for i, c := range []*Context{layoutCtx(), nativeCtx()} {
		ui := func() {
			c.LayoutRow([]int{Fr(1), 60}, 0)
			c.Button("a")
			got[i] = append(got[i], c.LastRect)
			c.ButtonLoading("b", true)
			got[i] = append(got[i], c.LastRect)
			c.LayoutRow([]int{-1}, 100)
			c.BeginPanel("p")
			c.LayoutRow([]int{Fr(1), Fr(2)}, 0)
			c.Button("c")
			got[i] = append(got[i], c.LastRect)
			c.EndPanel()
			c.Label("after")
			got[i] = append(got[i], c.LastRect)
		}
		screen(c, ui)
		got[i] = nil
		screen(c, ui)
	}
	for i := range got[0] {
		if got[0][i] != got[1][i] {
			t.Errorf("control %d drawn at %v but native at %v", i, got[0][i], got[1][i])
		}
	}
}

func TestWidgetCommandsNest(t *testing.T) {
	c := nativeCtx()
	screen(c, func() {
		c.LayoutRow([]int{-1}, 50)
		c.BeginPanel("p")
		c.LayoutRow([]int{-1}, 200)
		c.Button("tall")
		c.EndPanel()
		c.BeginPanelEx("fixed", OptNoScroll)
		c.EndPanel()
	})
	var got []WidgetKind
	depth := 0
	for cmd := range c.Commands() {
		w := c.WidgetOf(cmd)
		switch cmd.Type {
		case CommandWidgetBegin:
			depth++
			got = append(got, w.Kind)
		case CommandWidgetEnd:
			depth--
		case CommandWidget:
			got = append(got, w.Kind)
			if depth != 3 {
				t.Errorf("button at depth %d, want 3 (window, its body, panel)", depth)
			}
		}
		if cmd.Type == CommandWidgetBegin && w.Kind == WidgetScroll && depth == 3 && w.Content != (Vec2{X: 330, Y: 200}) {
			t.Errorf("panel content %v, want 330x200", w.Content)
		}
	}
	want := []WidgetKind{WidgetGroup, WidgetScroll, WidgetScroll, WidgetButton, WidgetClip}
	if len(got) != len(want) || depth != 0 {
		t.Fatalf("kinds %v (final depth %d), want %v", got, depth, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("kinds %v, want %v", got, want)
		}
	}
}

func TestNativeScrollKeepsFewRows(t *testing.T) {
	c := nativeCtx()
	ui := func() {
		c.LayoutRow([]int{-1}, 100)
		c.BeginPanel("p")
		c.LayoutRow([]int{-1}, 20)
		for i := range 1000 {
			c.PushID(i)
			c.Button("row")
			c.PopID()
		}
		c.EndPanel()
	}
	rows := func() (first, n int, w *Widget) {
		screen(c, ui)
		for cmd := range c.Commands() {
			if x := c.WidgetOf(cmd); cmd.Type == CommandWidgetBegin && x.Kind == WidgetScroll {
				w = x
			} else if cmd.Type == CommandWidget {
				if n == 0 {
					first = x.Rect.Y / 30
				}
				n++
			}
		}
		return first, n, w
	}
	first, n, w := rows()
	if first != 0 || n > 9 {
		t.Fatalf("at the top: %d rows from %d", n, first)
	}
	if want := 1000*30 - 10; w.Content.Y != want {
		t.Fatalf("content is %d tall, want %d", w.Content.Y, want)
	}
	c.InputWidgetScroll(w.ID, 0, 15000)
	first, n, w = rows()
	if first < 494 || first > 498 || n > 13 {
		t.Fatalf("scrolled to row 500: %d rows from %d", n, first)
	}
	if w.Scroll.Y != 15000 {
		t.Fatalf("offset %d, want 15000", w.Scroll.Y)
	}
	// An offset past the end is pulled back.
	c.InputWidgetScroll(w.ID, 0, 1<<20)
	_, _, w = rows()
	if want := 1000*30 - 10 - 100; w.Scroll.Y != want {
		t.Fatalf("offset %d, want %d", w.Scroll.Y, want)
	}
}

func TestInputAction(t *testing.T) {
	c := nativeCtx()
	var ids [2]ID
	var pressed [2]int
	opt := OptAlignCenter
	frame := func() {
		screen(c, func() {
			for i := range ids {
				c.PushID(i)
				if c.ButtonEx("same label", 0, opt).Submitted() {
					pressed[i]++
				}
				ids[i] = c.LastID()
				c.PopID()
			}
		})
	}
	frame()
	c.InputAction(ids[1])
	frame()
	frame()
	if pressed != [2]int{0, 1} {
		t.Fatalf("presses %v, want only the second button, once", pressed)
	}
	opt |= OptNoInteract
	c.InputAction(ids[0])
	frame()
	opt &^= OptNoInteract
	frame()
	if pressed[0] != 0 {
		t.Fatal("a disabled button was pressed")
	}
}

func TestPopupFromNativeScrollOpensAtPointer(t *testing.T) {
	c := nativeCtx()
	open := false
	var id ID
	var at Rect
	ui := func() {
		if open {
			c.OpenPopup("menu")
			open = false
		}
		if c.BeginPopup("menu").Active() {
			at = c.GetCurrentContainer().Rect
			c.Label("x")
			c.EndPopup()
		}
		id = c.GetCurrentContainer().idForTest(c)
		c.LayoutRow([]int{-1}, 5000)
		c.LayoutNext()
	}
	screen(c, ui)
	c.InputWidgetScroll(id, 0, 1000)
	screen(c, ui)
	c.InputMouseMove(40, 60)
	open = true
	screen(c, ui)
	if at.X != 40 || at.Y != 60 {
		t.Fatalf("popup at %v, want it under the pointer at (40,60)", at)
	}
	if c.MousePos() != (Vec2{X: 40, Y: 60}) {
		t.Fatalf("the frame left the mouse at %v", c.MousePos())
	}
}

// idForTest finds the pool id of a container.
func (cnt *Container) idForTest(c *Context) ID {
	for i := range c.containers {
		if &c.containers[i] == cnt {
			return c.containerPool[i].id
		}
	}
	return 0
}

// TestNativeScrollbarsTakeRoom covers platforms (desktop browsers) whose
// scrollbars narrow the container instead of floating over it.
func TestNativeScrollbarsTakeRoom(t *testing.T) {
	const bar = 15
	for _, tt := range []struct {
		name          string
		width, rows   int // of the content; width 0 fills
		wantW         int // content width
		lastX, lastY  int // furthest offset that can be scrolled to
		startingWidth int
	}{
		{"short", 0, 3, 330, 0, 0, 330},
		{"tall", 0, 50, 330 - bar, 0, 50*30 - 10 - 200, 330},
		{"tall after shrinking", 0, 50, 330 - bar, 0, 50*30 - 10 - 200, 900},
		{"wide", 500, 3, 500, 500 - 330, 0, 330},
		{"wide and tall", 500, 50, 500, 500 - (330 - bar), 50*30 - 10 - (200 - bar), 330},
		// The horizontal bar is what makes the rows not fit.
		{"wide and just too tall", 500, 7, 500, 500 - (330 - bar), bar, 330},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := nativeCtx()
			c.InputScrollbar(bar)
			rows, height := tt.rows, 200
			var w *Widget
			frame := func() {
				screen(c, func() {
					c.LayoutRow([]int{-1}, height)
					c.BeginPanel("p")
					width := -1
					if tt.width > 0 {
						width = tt.width
					}
					h := 20
					if tt.name == "wide and just too tall" {
						h = 0
						c.LayoutRow([]int{width}, 200)
						c.Button("exactly the panel's height")
						rows = 0
					}
					c.LayoutRow([]int{width}, h)
					for i := range rows {
						c.PushID(i)
						c.Button("row")
						c.PopID()
					}
					c.EndPanel()
				})
				for cmd := range c.Commands() {
					if cmd.Type == CommandWidgetBegin && c.WidgetOf(cmd).Kind == WidgetScroll {
						w = c.WidgetOf(cmd)
					}
				}
			}
			c.InputViewport(tt.startingWidth, 1000, Insets{})
			frame()
			frame()
			c.InputViewport(330, 1000, Insets{})
			for range 4 {
				frame()
			}
			if w.Content.X != tt.wantW {
				t.Errorf("content is %d wide, want %d", w.Content.X, tt.wantW)
			}
			c.InputWidgetScroll(w.ID, 1<<20, 1<<20)
			frame()
			if w.Scroll != (Vec2{X: tt.lastX, Y: tt.lastY}) {
				t.Errorf("scrolls as far as %v, want (%d,%d)", w.Scroll, tt.lastX, tt.lastY)
			}
		})
	}
}
