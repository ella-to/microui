package microui

import "time"

// Insets are distances from the four edges of a surface.
type Insets struct {
	Top, Right, Bottom, Left int
}

// InputViewport reports the surface's size and the insets that system chrome
// (a notch, status bar or home indicator) covers. renderer.Run calls it before
// every frame; call it yourself only when driving the loop by hand.
func (c *Context) InputViewport(w, h int, safe Insets) {
	c.viewport = Rect{W: max(w, 0), H: max(h, 0)}
	c.safeArea = safe
}

// Viewport returns the whole surface.
func (c *Context) Viewport() Rect { return c.viewport }

// SafeArea returns the part of the surface not covered by system chrome, or
// by the on-screen keyboard unless KeyboardOver is set.
func (c *Context) SafeArea() Rect {
	v, s := c.viewport, c.safeArea
	if !c.KeyboardOver {
		s.Bottom = max(s.Bottom, c.keyboard)
	}
	return Rect{
		X: v.X + s.Left,
		Y: v.Y + s.Top,
		W: max(v.W-s.Left-s.Right, 0),
		H: max(v.H-s.Top-s.Bottom, 0),
	}
}

// BeginScreen begins a chrome-less scrollable root that always fills the safe
// area, following rotation and resizing. It is the usual root of a phone or
// full-page UI. It stays behind every window. Pair it with EndScreen:
//
//	if ctx.BeginScreen("home").Active() {
//	    ctx.Label("Hello")
//	    ctx.EndScreen()
//	}
func (c *Context) BeginScreen(name string) Result {
	return c.BeginScreenEx(name, 0)
}

// BeginScreenEx begins a screen with options, e.g. OptNoScroll.
func (c *Context) BeginScreenEx(name string, opt Option) Result {
	cnt := c.GetContainer(name)
	cnt.Rect = c.SafeArea()
	cnt.ZIndex = -1 // behind windows; End never raises a negative z-index
	return c.BeginWindowEx(name, cnt.Rect, opt|OptNoTitle|OptNoResize|OptNoFrame)
}

// EndScreen ends the screen started by BeginScreen.
func (c *Context) EndScreen() { c.EndWindow() }

// RequestFrame asks for another frame soon, even if no input arrives. Call it
// while something is animating. Renderers that redraw continuously (the
// terminal) ignore it; those that only redraw on demand honor it.
func (c *Context) RequestFrame() { c.frameWanted = true }

// RequestFrameAfter asks for a frame no later than d from now.
func (c *Context) RequestFrameAfter(d time.Duration) {
	d = max(d, time.Millisecond)
	if c.frameAfter == 0 || d < c.frameAfter {
		c.frameAfter = d
	}
}

// FrameAfter returns the shortest time RequestFrameAfter was given during
// this frame, or 0 if it was not called.
func (c *Context) FrameAfter() time.Duration { return c.frameAfter }

// FrameRequested reports whether RequestFrame was called during this frame.
func (c *Context) FrameRequested() bool { return c.frameWanted }
