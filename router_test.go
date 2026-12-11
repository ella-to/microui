package microui

import (
	"fmt"
	"slices"
	"testing"
)

func TestRouterStack(t *testing.T) {
	var r Router
	at := func(path string, depth int) {
		t.Helper()
		if r.Path() != path || r.Depth() != depth {
			t.Fatalf("at %q, %d deep; want %q, %d", r.Path(), r.Depth(), path, depth)
		}
	}
	at("/", 0)
	r.Pop() // nowhere to go
	at("/", 0)
	r.Push("/a")
	r.Push("/b")
	at("/b", 2)
	r.Replace("/c")
	at("/c", 2)
	r.Pop()
	at("/a", 1)
	r.Reset("/login")
	at("/login", 0)
}

// routed runs a frame of a router's pages, returning the paths drawn.
func routed(c *Context, r *Router, page func(path string)) (drawn []string) {
	c.Begin()
	c.Route(r, func(path string) {
		drawn = append(drawn, path)
		if page != nil {
			page(path)
		}
	})
	c.End()
	return drawn
}

func TestRouteNative(t *testing.T) {
	c := overlayCtx()
	var r Router
	if got := routed(c, &r, nil); !slices.Equal(got, []string{"/"}) || c.CanGoBack() {
		t.Fatalf("drew %v", got)
	}
	root := roots(c)
	if len(root) != 1 || root[0].Kind != WidgetView || root[0].Rect != (Rect{W: 400, H: 800}) || root[0].View.Swipe != 0 {
		t.Fatalf("home is %+v", root[0])
	}
	home := root[0].ID
	r.Push("/a")
	routed(c, &r, nil)
	root = roots(c)
	if len(root) != 2 || root[0].ID != home {
		t.Fatalf("pushing gave %d screens; home is kept: %v", len(root), root[0].ID == home)
	}
	if !root[0].View.Inert || root[0].View.Offset.X >= 0 || root[1].View.Inert || root[1].View.Motion.Enter != EdgeRight {
		t.Fatalf("home is %+v\nand /a %+v", root[0].View, root[1].View)
	}
	first := root[1].ID
	r.Push("/a") // the same path again is another screen
	if got := routed(c, &r, nil); !slices.Equal(got, []string{"/a", "/a"}) || roots(c)[1].ID == first {
		t.Fatalf("two deep drew %v", got)
	}
	// Going back reveals home as it was, with no animation of its own.
	r.Pop()
	routed(c, &r, nil)
	r.Pop()
	routed(c, &r, nil)
	if root = roots(c); len(root) != 1 || root[0].ID != home || root[0].View.Motion.Enter != 0 || root[0].View.Offset.X != 0 {
		t.Fatalf("home, again, is %+v", root[0])
	}
}

func TestRouteGoesBack(t *testing.T) {
	for name, back := range map[string]func(c *Context){
		"by a swipe":  func(c *Context) { c.InputGesture(roots(c)[1].ID, ResSwipe(SwipeRight)) },
		"by a button": func(c *Context) { c.InputBack() },
	} {
		c := overlayCtx()
		var r Router
		r.Push("/a")
		routed(c, &r, nil)
		if !c.CanGoBack() {
			t.Errorf("%s: cannot go back", name)
		}
		back(c)
		routed(c, &r, nil)
		if r.Path() != "/" || !c.FrameRequested() {
			t.Errorf("%s: at %q; another frame wanted: %v", name, r.Path(), c.FrameRequested())
		}
	}
	// A dialog closes first.
	c := overlayCtx()
	r, open := Router{}, true
	r.Push("/a")
	page := func(string) {
		if c.BeginDialog("d", &open).Active() {
			c.EndDialog()
		}
	}
	// (The page under it, drawn too, has the same dialog: one shows.)
	routed(c, &r, page)
	if n := len(roots(c)); n != 3 {
		t.Errorf("two screens and a dialog make %d roots", n)
	}
	c.InputBack()
	routed(c, &r, page)
	if r.Path() != "/a" || open {
		t.Errorf("going back with a dialog open: at %q, open %v", r.Path(), open)
	}
}

func TestRouteDrawn(t *testing.T) {
	c := layoutCtx()
	var r Router
	r.Push("/a")
	if got := routed(c, &r, func(string) { c.Label("x") }); !slices.Equal(got, []string{"/a"}) {
		t.Fatalf("drew %v", got)
	}
}

func TestRouteURL(t *testing.T) {
	c := overlayCtx()
	var set []string
	c.SetURL = func(path string, delta int) { set = append(set, fmt.Sprint(path, " ", delta)) }
	var r Router
	frame := func() []string {
		set = nil
		routed(c, &r, nil)
		return set
	}
	expect := func(want ...string) {
		t.Helper()
		if got := frame(); !slices.Equal(got, want) {
			t.Fatalf("set %q, want %q", got, want)
		}
	}
	expect()
	r.Push("/a")
	expect("/a 1")
	expect()
	r.Push("/b")
	r.Push("/c")
	expect("/c 2")
	r.Replace("/d")
	expect("/d 0")
	r.Pop()
	expect("/b -1")

	// What the browser did it is not told again.
	c.InputURL("/b") // it is there now
	expect()
	c.InputURL("/a") // its back button
	expect()
	if r.Path() != "/a" || r.Depth() != 1 {
		t.Fatalf("the browser's back button led to %q", r.Path())
	}
	c.InputURL("/z") // a link
	expect()
	if r.Path() != "/z" || r.Depth() != 2 {
		t.Fatalf("a link led to %q, %d deep", r.Path(), r.Depth())
	}
}

func TestScreenParts(t *testing.T) {
	c := overlayCtx()
	c.Style.TitleHeight = 48
	c.Style.IconSize = 20
	var r Router
	r.Push("/a")
	tab, pressed := 0, Icon(0)
	var changed Result
	var body Rect
	frame := func() {
		routed(c, &r, func(path string) {
			if path != "/a" {
				return
			}
			pressed = c.NavBar("Title", &r, IconSearch, IconMore)
			c.BeginBody("body", c.TabBarHeight())
			body = c.GetCurrentContainer().Body
			c.EndBody()
			changed = c.TabBar(&tab, Tab{"One", IconHome}, Tab{"Two", IconUser})
		})
	}
	frame()
	bar := c.LastRect
	if body.Y != 50+48+10 || body.W != 400 || body.Y+body.H+10 != bar.Y || bar.Y+bar.H != 770 {
		t.Fatalf("body %v, tab bar %v; they should fill 50 to 770 exactly", body, bar)
	}
	labelled := func(label string) ID {
		for cmd := range c.Commands() {
			if w := c.WidgetOf(cmd); w != nil && w.View.Label == label {
				return w.ID
			}
		}
		t.Fatalf("nothing is called %q", label)
		return 0
	}
	c.InputAction(labelled("More"))
	frame()
	if pressed != IconMore {
		t.Fatalf("pressed %q", pressed.Name())
	}
	c.InputAction(labelled("Two"))
	frame()
	if tab != 1 || !changed.Changed() {
		t.Fatalf("on tab %d, changed: %v", tab, changed)
	}
	c.InputAction(labelled("Back"))
	frame()
	if r.Depth() != 0 {
		t.Fatal("the back button did nothing")
	}
}
