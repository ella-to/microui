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
