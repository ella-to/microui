package microui

import (
	"testing"
	"time"
)

// overlayCtx is viewCtx with a surface 400 by 800, of which the top 50 and
// the bottom 30 are not safe.
func overlayCtx() *Context {
	c := viewCtx()
	c.Style.Padding = 10
	c.Style.Size.X = 100
	c.InputViewport(400, 800, Insets{Top: 50, Bottom: 30})
	return c
}

func roots(c *Context) (got []*Widget) {
	depth := 0
	for cmd := range c.Commands() {
		switch cmd.Type {
		case CommandWidgetBegin:
			if depth == 0 {
				got = append(got, c.WidgetOf(cmd))
			}
			depth++
		case CommandWidgetEnd:
			depth--
		}
	}
	return got
}

// card returns the rectangle of the card of the overlay in front.
func card(c *Context) *Widget {
	var got *Widget
	for cmd := range c.Commands() {
		if w := c.WidgetOf(cmd); w != nil && cmd.Type == CommandWidgetBegin && w.View.Role == RoleDialog {
			got = w
		}
	}
	return got
}

func TestDialog(t *testing.T) {
	c := overlayCtx()
	open := false
	frame := func() {
		screen(c, func() {
			c.Button("behind")
			if c.BeginDialog("d", &open).Active() {
				c.LayoutRow([]int{-1}, 100)
				c.Button("OK")
				c.EndDialog()
			}
		})
	}
	frame()
	if card(c) != nil || c.CanGoBack() {
		t.Fatal("a closed dialog is there")
	}
	open = true
	frame()
	// 360 wide leaves a margin of 20; 100 of content with a padding of 15 is
	// 130 tall; the safe area's middle is at 410.
	w := card(c)
	if w == nil || w.Rect != (Rect{X: 10, Y: 345, W: 380, H: 130}) {
		t.Fatalf("the dialog first shows at %v", w)
	}
	shift := w.Shift
	frame()
	if w := card(c); w.Rect != (Rect{X: 10, Y: 345, W: 380, H: 130}) || w.Shift != (Vec2{}) || shift == (Vec2{}) {
		t.Fatalf("then at %v, having been shifted by %v", w.Rect, shift)
	}
	// What is behind it ignores the user.
	if r := roots(c); len(r) != 2 || !r[0].Inert || r[1].Inert {
		t.Fatalf("roots %+v", r)
	}
	open = false
	frame()
	if r := roots(c); len(r) != 1 || r[0].Inert {
		t.Fatal("closing the dialog did not bring the screen back")
	}
}

func TestDialogCloses(t *testing.T) {
	for name, do := range map[string]func(c *Context, scrim ID){
		"by the scrim":     func(c *Context, scrim ID) { c.InputAction(scrim) },
		"by going back":    func(c *Context, _ ID) { c.InputBack() },
		"by Escape":        func(c *Context, _ ID) { c.InputKeyDown(KeyEscape) },
		"but not by Tab":   func(c *Context, _ ID) { c.InputKeyDown(KeyTab) },
		"and only the top": func(c *Context, _ ID) { c.InputBack() },
	} {
		t.Run(name, func(t *testing.T) {
			c := overlayCtx()
			bottom, top := true, name == "and only the top"
			var scrim ID
			frame := func() {
				screen(c, func() {
					if c.BeginDialog("bottom", &bottom).Active() {
						c.Label("x")
						if c.BeginDialog("top", &top).Active() {
							c.Label("y")
							c.EndDialog()
						}
						c.EndDialog()
					}
				})
				for cmd := range c.Commands() {
					if w := c.WidgetOf(cmd); w != nil && w.View.Label == "Dismiss" {
						scrim = w.ID
					}
				}
			}
			frame()
			do(c, scrim)
			frame()
			want := name == "but not by Tab" || name == "and only the top"
			if bottom != want || top {
				t.Fatalf("bottom is open: %v, top: %v", bottom, top)
			}
		})
	}
}

func TestDrawnDialog(t *testing.T) {
	c := layoutCtx()
	c.InputViewport(330, 1000, Insets{})
	open, presses, behind := true, 0, 0
	var at Rect
	frame := func() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, 1000)
			if c.Button("behind").Submitted() {
				behind++
			}
			if c.BeginDialog("d", &open).Active() {
				c.LayoutRow([]int{-1}, 40)
				if c.Button("OK").Submitted() {
					presses++
				}
				at = c.LastRect
				c.EndDialog()
			}
		})
	}
	click := func(x, y int) {
		c.InputMouseMove(x, y)
		frame()
		frame()
		c.InputMouseDown(x, y, MouseLeft)
		frame()
		c.InputMouseUp(x, y, MouseLeft)
		frame()
	}
	frame()
	frame()
	click(at.Center().X, at.Center().Y)
	if presses != 1 || !open {
		t.Fatalf("%d presses, open %v", presses, open)
	}
	click(5, 5)
	if open || behind != 0 {
		t.Fatalf("clicking outside: open %v, pressed %d behind", open, behind)
	}
	click(5, 5)
	if behind != 1 {
		t.Fatal("what was behind does not work once the dialog is closed")
	}
}

func TestSheet(t *testing.T) {
	c := overlayCtx()
	open := true
	frame := func() {
		screen(c, func() {
			if c.BeginSheet("s", &open).Active() {
				c.LayoutRow([]int{-1}, 200)
				c.Label("x")
				c.EndSheet()
			}
		})
	}
	frame()
	frame()
	// 200 and padding, above the 30 that is not safe.
	w := card(c)
	if w.Rect.Y != 800-220-30 || w.Rect.X != 0 || w.Rect.W != 400 || w.Rect.Y+w.Rect.H < 800 {
		t.Fatalf("the sheet is at %v", w.Rect)
	}
	if w.View.Swipe != SwipeDown {
		t.Fatal("the sheet cannot be dragged down")
	}
	c.InputGesture(w.ID, ResSwipe(SwipeDown))
	frame()
	if open {
		t.Fatal("dragging it down did not close it")
	}
	// With a keyboard up, the content is above that.
	open = true
	c.InputViewport(400, 800, Insets{Top: 50, Bottom: 300})
	frame()
	frame()
	if w := card(c); w.Rect.Y != 800-220-300 {
		t.Fatalf("over a keyboard the sheet is at %v", w.Rect)
	}
}

func TestMenu(t *testing.T) {
	c := overlayCtx()
	open, picked := true, ""
	anchor := Rect{X: 300, Y: 100, W: 48, H: 48}
	var ids []ID
	frame := func() {
		ids = ids[:0]
		screen(c, func() {
			if c.BeginMenu("m", &open, anchor).Active() {
				for _, s := range []string{"Rename", "Delete"} {
					if c.MenuItem(s, 0).Submitted() {
						picked = s
					}
					ids = append(ids, c.LastID())
				}
				c.EndMenu()
			}
		})
	}
	frame()
	frame()
	w := card(c)
	if w.Rect.Y != 153 || w.Rect.X+w.Rect.W != 390 || w.Rect.W != 200 {
		t.Fatalf("the menu is at %v", w.Rect)
	}
	anchor.Y = 700 // no room below
	frame()
	if r := card(c).Rect; r.Y+r.H != 695 {
		t.Fatalf("near the bottom the menu is at %v", r)
	}
	c.InputAction(ids[1])
	frame()
	if picked != "Delete" || open {
		t.Fatalf("picked %q, still open: %v", picked, open)
	}
}

func TestToast(t *testing.T) {
	clock := time.Unix(1000, 0)
	now = func() time.Time { return clock }
	defer func() { now = time.Now }()
	c := overlayCtx()
	frame := func() { screen(c, func() {}) }
	shown := func() string {
		frame()
		if s := texts(c); len(s) == 1 {
			return s[0]
		}
		return ""
	}
	if shown() != "" || c.FrameAfter() != 0 {
		t.Fatal("a toast out of nowhere")
	}
	c.Toast("one")
	c.Toast("two")
	if got := shown(); got != "one" || c.FrameAfter() != toastTime {
		t.Fatalf("shows %q for %v", got, c.FrameAfter())
	}
	if r := roots(c); len(r) != 2 || r[0].Inert {
		t.Fatal("a toast gets in the way")
	}
	clock = clock.Add(time.Second)
	if got := shown(); got != "one" || c.FrameAfter() != toastTime-time.Second {
		t.Fatalf("a second later shows %q for another %v", got, c.FrameAfter())
	}
	clock = clock.Add(toastTime)
	if got := shown(); got != "two" {
		t.Fatalf("then %q", got)
	}
	c.InputAction(roots(c)[1].ID) // pressed
	frame()
	if got := shown(); got != "" {
		t.Fatalf("pressing the toast left %q", got)
	}
}

func TestFullScreen(t *testing.T) {
	for name, close := range map[string]func(c *Context, id ID){
		"by a swipe down":  func(c *Context, id ID) { c.InputGesture(id, ResSwipe(SwipeDown)) },
		"by going back":    func(c *Context, _ ID) { c.InputBack() },
		"by Escape":        func(c *Context, _ ID) { c.InputKeyDown(KeyEscape) },
		"but not sideways": func(c *Context, id ID) { c.InputGesture(id, ResSwipe(SwipeLeft)) },
	} {
		t.Run(name, func(t *testing.T) {
			c := overlayCtx()
			open := true
			var inside Rect
			frame := func() {
				screen(c, func() {
					c.Label("behind")
					if c.BeginFullScreen("photo", &open, Hex(0x000001)).Active() {
						c.LayoutRow([]int{-1}, -1)
						inside = c.LayoutNext()
						c.EndFullScreen()
					}
				})
			}
			find := func() *Widget {
				for cmd := range c.Commands() {
					if w := c.WidgetOf(cmd); w != nil && w.View.Fill == Hex(0x000001) {
						return w
					}
				}
				return nil
			}
			frame()
			w := find()
			if w == nil || w.Rect != c.Viewport() || inside != c.Viewport() || w.View.Padding != -1 {
				t.Fatalf("it shows as %+v, with %v inside", w, inside)
			}
			close(c, w.ID)
			frame()
			frame()
			if want := name == "but not sideways"; open != want || (find() != nil) != want {
				t.Fatalf("open is %v", open)
			}
		})
	}
}
