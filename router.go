package microui

import "time"

// Router is a stack of screens, each named by a path such as "/item/42".
// Pushing a path shows its screen over the current one; going back pops it.
//
//	type app struct {
//	    nav microui.Router
//	}
//
//	func (a *app) ui(ctx *microui.Context) {
//	    ctx.Route(&a.nav, func(path string) {
//	        switch path {
//	        case "/":
//	            a.home(ctx)
//	        case "/settings":
//	            a.settings(ctx)
//	        }
//	    })
//	}
//
// and somewhere in home:
//
//	if ctx.Button("Settings").Submitted() {
//	    a.nav.Push("/settings")
//	}
//
// The zero value is at "/". On renderers with native widgets screens slide in
// and out, and can be swiped back from the left edge; Android's back button
// goes back; and in a browser the address and history follow.
type Router struct {
	stack  []route // beneath which there always is "/", if it is empty
	lastID int

	// what the browser's address is thought to be
	url   string
	depth int
}

// route is a screen on the stack.
type route struct {
	path   string
	id     int
	pushed bool // it slides in when it first appears
}

func (r *Router) init() {
	if len(r.stack) == 0 {
		r.stack = append(r.stack, route{path: "/"})
	}
}

// Path returns the path of the current screen.
func (r *Router) Path() string {
	r.init()
	return r.stack[len(r.stack)-1].path
}

// Depth returns how many screens Pop can go back.
func (r *Router) Depth() int {
	r.init()
	return len(r.stack) - 1
}

// Push goes to path, from where Pop comes back.
func (r *Router) Push(path string) {
	r.init()
	r.lastID++
	r.stack = append(r.stack, route{path: path, id: r.lastID, pushed: true})
}

// Pop goes back a screen, if there is one.
func (r *Router) Pop() {
	r.init()
	if n := len(r.stack); n > 1 {
		r.stack = r.stack[:n-1]
	}
}

// Replace turns the current screen into that of path.
func (r *Router) Replace(path string) {
	r.init()
	r.stack[len(r.stack)-1].path = path
}

// Reset goes to path, leaving nothing to go back to.
func (r *Router) Reset(path string) {
	r.lastID++
	r.stack = append(r.stack[:0], route{path: path, id: r.lastID})
}

// Route draws the current screen of r by calling page with its path. The
// screen fills the surface; page's layout is in the part of it that is safe
// (see SafeArea). While one screen covers another, page is called for both.
func (c *Context) Route(r *Router, page func(path string)) {
	r.init()
	c.syncURL(r)
	if len(r.stack) > 1 {
		c.onBack(backTarget{router: r})
	}
	native := c.Widgets.Has(WidgetView) && c.nativeScroll()
	top := len(r.stack) - 1
	first := max(top-1, 0) // the one being covered, for a swipe back to reveal
	if !native {
		first = top
	}
	for i := range first {
		r.stack[i].pushed = false // it has been: coming back it is just there
	}
	fill := c.Background
	if fill.A == 0 {
		fill = c.Style.Colors[ColorWindowBG]
	}
	swiped := false
	for i := first; i <= top; i++ {
		e := r.stack[i] // page may change the stack
		v := View{Fill: fill, Motion: Motion{Exit: EdgeRight, Change: true, Duration: 320 * time.Millisecond}}
		if i > 0 {
			v.Swipe = SwipeRight | SwipeFromEdge
			v.Shadow = 24
			if e.pushed {
				v.Motion.Enter = EdgeRight
			}
		}
		if i < top {
			v.Inert = true
			v.Offset.X = -c.viewport.W / 4 // half out of sight, so it moves as it is revealed
		}
		c.PushID(e.id)
		// Behind all windows, but in front of the screens before it.
		res := c.beginRootView(c.GetID("!route"), c.viewport, c.SafeArea(), i-maxContainers*2, &v)
		c.covered = i < top
		swiped = swiped || res.Swiped(SwipeRight) && i == top
		page(e.path)
		c.endRootView()
		c.PopID()
	}
	c.covered = false
	if swiped {
		r.Pop()
		c.RequestFrame()
	}
}

// InputURL reports that the address is now path: the user went back or
// forward in a browser, or followed a link.
func (c *Context) InputURL(path string) { c.url, c.urlSet = path, true }

// syncURL makes r and the browser's address agree.
func (c *Context) syncURL(r *Router) {
	if c.urlSet {
		c.urlSet = false
		path := c.url
		if path == "" {
			path = "/"
		}
		n := len(r.stack)
		switch {
		case path == r.stack[n-1].path:
		case n > 1 && path == r.stack[n-2].path:
			r.Pop()
		default:
			r.Push(path)
		}
		r.url, r.depth = r.Path(), r.Depth() // which the browser knows
	}
	if c.SetURL == nil {
		return
	}
	path, depth := r.Path(), r.Depth()
	if r.url == "" {
		r.url, r.depth = path, depth
		return
	}
	if path != r.url || depth != r.depth {
		c.SetURL(path, depth-r.depth)
		r.url, r.depth = path, depth
	}
}

// ---- what screens are made of -------------------------------------------------------

// NavBar draws a bar at the top of a screen: title, a back button if r (which
// may be nil) can go back, and action buttons at the right. It returns the
// action pressed, or 0.
func (c *Context) NavBar(title string, r *Router, actions ...Icon) (pressed Icon) {
	st := c.Style
	h := st.TitleHeight
	c.layoutRowSingle(-1, h)
	bar := c.LayoutNext()
	c.PushID("!navbar")
	defer c.PopID()

	button := func(x int, icon Icon) bool {
		c.LayoutSetNext(Rect{X: x, Y: bar.Y, W: h, H: h}, false)
		return c.ButtonEx("", icon, OptAlignCenter|OptNoFrame).Submitted()
	}
	left, right := bar.X, bar.X+bar.W
	if r != nil && r.Depth() > 0 {
		if button(left, IconBack) {
			r.Pop()
			c.RequestFrame()
		}
		left += h
	}
	for i := len(actions) - 1; i >= 0; i-- {
		right -= h
		if button(right, actions[i]) {
			pressed = actions[i]
		}
	}
	// In the middle of the bar, unless the buttons are in the way.
	side := max(left-bar.X, bar.X+bar.W-right)
	font := st.Font
	if st.TitleFont != nil {
		st.Font = st.TitleFont
	}
	c.drawControlText(title, Rect{X: bar.X + side, Y: bar.Y, W: max(bar.W-side*2, 0), H: h}, st.Colors[ColorText], OptAlignCenter)
	st.Font = font
	c.LastRect = bar
	return pressed
}

// BeginBody begins the part of a screen that scrolls, filling what is left of
// it but for below: the height of what comes after, such as TabBarHeight.
// Always call EndBody.
func (c *Context) BeginBody(name string, below int) {
	h := -1
	if below > 0 {
		h -= below + c.Style.Spacing
	}
	c.layoutRowSingle(-1, h)
	c.BeginPanelEx(name, OptNoFrame)
	c.layoutRowSingle(-1, 0)
}

// EndBody ends the body begun with BeginBody.
func (c *Context) EndBody() { c.EndPanel() }

// Tab is one of a TabBar's.
type Tab struct {
	Label string
	Icon  Icon
}

// TabBarHeight returns how tall a TabBar is.
func (c *Context) TabBarHeight() int {
	return c.Style.TitleHeight + c.Style.TitleHeight/6
}

// TabBar draws a bar of tabs, usually at the bottom of a screen, of which
// *selected is selected. The result is Changed when the user selects another.
func (c *Context) TabBar(selected *int, tabs ...Tab) Result {
	var res Result
	st := c.Style
	c.layoutRowSingle(-1, c.TabBarHeight())
	bar := c.LayoutNext()
	if len(tabs) == 0 {
		return 0
	}
	c.PushID("!tabs")
	defer c.PopID()
	if line := st.Colors[ColorBorder]; line.A != 0 || c.Widgets != 0 {
		if line.A == 0 {
			line = st.Colors[ColorText].WithAlpha(30)
		}
		c.DrawRect(Rect{X: bar.X, Y: bar.Y, W: bar.W, H: 1}, line)
	}
	for i, tab := range tabs {
		x0, x1 := bar.W*i/len(tabs), bar.W*(i+1)/len(tabs)
		r := Rect{X: bar.X + x0, Y: bar.Y, W: x1 - x0, H: bar.H}
		on := i == *selected
		v := View{Pressable: true, Padding: -1, Role: RoleTab, Selected: on, Label: tab.Label}
		c.PushID(i)
		id := c.GetID("!tab")
		if c.beginView(id, r, &v).Submitted() && !on {
			*selected = i
			res = ResChange
			c.RequestFrame()
		}
		ink := st.Colors[ColorText]
		if on {
			ink = st.Colors[ColorButtonHover]
		} else {
			ink = ink.Lerp(st.Colors[ColorWindowBG], 0.4)
		}
		th := c.TextHeight(st.Font)
		if tab.Icon != 0 && r.H >= th+st.IconSize && st.IconSize > 0 {
			top := r.Y + (r.H-st.IconSize-th)/2
			c.DrawIcon(tab.Icon, Rect{X: r.X + (r.W-st.IconSize)/2, Y: top, W: st.IconSize, H: st.IconSize}, ink)
			c.drawControlText(tab.Label, Rect{X: r.X, Y: top + st.IconSize, W: r.W, H: th}, ink, OptAlignCenter)
		} else {
			c.drawControlText(tab.Label, r, ink, OptAlignCenter)
		}
		c.placeView(r)
		c.PopID()
	}
	c.LastRect = bar
	return res
}
