package microui

import (
	"testing"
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
