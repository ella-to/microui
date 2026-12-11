package microui

import "time"

// View is a box to put controls in: a card, a row, a chip, a screen. It
// groups what is inside it, can be given an appearance, pressed, swiped and
// animated, and grows to fit its content.
//
//	ctx.LayoutRow([]int{-1}, 1)
//	ctx.BeginView("card", microui.View{
//	    Fill:   microui.Hex(0x1b1e27),
//	    Radius: 16,
//	    Motion: microui.Motion{Enter: microui.Fade | microui.EdgeBottom | microui.Near},
//	})
//	ctx.Text("Hello")
//	ctx.EndView()
//
// On renderers with native widgets everything here works, and animations run
// on the platform without costing frames. Renderers that only draw show the
// fill and border, and make Pressable views clickable.
type View struct {
	Fill   Color
	Border Color // one unit wide
	Radius int
	Shadow int  // how far it casts one: 0 for none, 8 for a card, 24 for a dialog
	Clip   bool // hide what sticks out of it, e.g. images from its corners

	// Padding is the space around the content; 0 is Style.Padding, and a
	// negative value is none.
	Padding int

	// Fade is its transparency, from 0 (opaque) to 1 (invisible). Scale is its
	// size (0 is 1, full size), Turn its clockwise rotation in degrees, and
	// Offset how far it is moved. None affects the layout.
	Fade, Scale, Turn float32
	Offset            Vec2

	// Motion animates it.
	Motion Motion

	// Pressable makes it a button: BeginView's result is Submitted when it
	// is pressed. LongPress makes the result LongPressed when it is held.
	Pressable, LongPress bool
	// Swipe is the directions it can be dragged in. It follows the finger,
	// and goes back when let go of, unless that was far or fast enough: then
	// BeginView's result is Swiped, and it stays put if it is drawn no more.
	Swipe Swipe
	// Reveal is how far it stays aside when swiped right and left a little,
	// rather than all the way, to reveal what is behind it: see BeginSwipeRow.
	Reveal [2]int
	// Drag lets it be dragged about: see DragOver and DropOn, and Reorder.
	// DragData is what it stands for, and DragHandle how much of its right
	// side picks it up at once.
	Drag       DragMode
	DragData   any
	DragHandle int
	// Inert ignores the user, along with everything inside.
	Inert bool

	// Label is what screen readers call it, Role what they say it is and
	// Selected whether it is on (a checkbox, a tab).
	Label    string
	Role     Role
	Selected bool
}

// Motion is how a view animates.
type Motion struct {
	// Enter is how it appears, and Exit how it disappears, once it is drawn
	// no more. What is inside an exiting view goes with it.
	Enter, Exit Effect
	// Change animates changes to its position, size, Fill, Fade, Scale, Turn
	// and Offset, rather than making them at once.
	Change bool
	// Duration is how long that takes; 0 is DefaultDuration.
	Duration time.Duration
	Curve    Curve
}

// DefaultDuration is how long a Motion takes that does not say.
const DefaultDuration = 250 * time.Millisecond

// Effect is a combination of ways to appear, or in reverse to disappear.
type Effect uint8

const (
	Fade       Effect = 1 << iota // from transparent
	Zoom                          // from slightly smaller
	EdgeLeft                      // from its whole width to the left
	EdgeRight                     // likewise to the right
	EdgeTop                       // from its whole height above
	EdgeBottom                    // likewise below
	Near                          // makes the Edge effects a short distance
)

// Curve is how an animation's speed varies.
type Curve uint8

const (
	EaseOut   Curve = iota // fast, then slow: for what responds to the user
	EaseInOut              // slow, fast, slow: for what moves by itself
	Linear
	Spring // overshoots a little
)

// bezier returns the control points of the curve's cubic Bézier.
func (k Curve) bezier() (x1, y1, x2, y2 float64) {
	switch k {
	case EaseInOut:
		return 0.45, 0, 0.55, 1
	case Linear:
		return 0, 0, 1, 1
	case Spring:
		return 0.34, 1.4, 0.64, 1
	}
	return 0.2, 0.8, 0.2, 1
}

// At returns how far along an animation is, when t of its time (from 0 to 1)
// has passed.
func (k Curve) At(t float64) float64 {
	switch {
	case t <= 0:
		return 0
	case t >= 1:
		return 1
	case k == Linear:
		return t
	}
	x1, y1, x2, y2 := k.bezier()
	axis := func(a, b, s float64) float64 {
		u := 1 - s
		return 3*u*u*s*a + 3*u*s*s*b + s*s*s
	}
	// Find the parameter at which x is t. x only increases, so bisect.
	lo, hi := 0.0, 1.0
	for range 24 {
		if mid := (lo + hi) / 2; axis(x1, x2, mid) < t {
			lo = mid
		} else {
			hi = mid
		}
	}
	return axis(y1, y2, lo)
}

// Swipe is a set of directions to drag a view in.
type Swipe uint8

const (
	SwipeLeft Swipe = 1 << iota
	SwipeRight
	SwipeUp
	SwipeDown
	// SwipeFromEdge only lets a drag start near the edge it leads away from,
	// as for going back a screen.
	SwipeFromEdge
)

// Role is what a view is, to a screen reader.
type Role uint8

const (
	RoleNone Role = iota
	RoleButton
	RoleCheckbox
	RoleSwitch
	RoleTab
	RoleHeading
	RoleImage
	RoleDialog
)

// resSwipe is where Swipe's bits are in a Result.
const resSwipe = 8

// ResLongPress: a view with LongPress was held.
const ResLongPress Result = 1 << (resSwipe - 1)

// LongPressed reports whether a view was held.
func (r Result) LongPressed() bool { return r&ResLongPress != 0 }

// ResDrag: a view is being dragged.
const ResDrag Result = 1 << (resSwipe - 2)

// Dragged reports whether a view is being dragged.
func (r Result) Dragged() bool { return r&ResDrag != 0 }

// Swiped reports whether a view was swiped in any of the given directions.
func (r Result) Swiped(dirs Swipe) bool { return r&(Result(dirs)<<resSwipe) != 0 }

// ResSwipe is the Result of swiping a view in the given directions.
func ResSwipe(dirs Swipe) Result { return Result(dirs) << resSwipe }

// InputGesture reports that the user swiped or held the native view id. res
// is made of ResSwipe and ResLongPress.
func (c *Context) InputGesture(id ID, res Result) {
	c.gestures = append(c.gestures, viewGesture{id, res})
}

type viewGesture struct {
	id  ID
	res Result
}

// viewScope is an open view.
type viewScope struct {
	id      ID
	r       Rect // its cell
	pad     int
	view    View
	command int // index of its first command
	widget  int // index of its widget, if native
}

// viewState is what is retained of a view.
type viewState struct {
	rect Rect // last frame's
	used int  // the last frame it was drawn
}

// BeginView starts a view filling the next layout cell, and growing
// downwards if its content does not fit. name identifies it among its
// siblings. The result tells what the user did to it. Always call EndView.
func (c *Context) BeginView(name string, v View) Result {
	c.PushID(name)
	return c.beginView(c.lastID, c.LayoutNext(), &v)
}

// EndView ends the view begun last.
func (c *Context) EndView() {
	s := c.viewStack[len(c.viewStack)-1]
	r := c.endView()
	// Take up the room in the layout that the view turned out to need.
	l := c.getLayout()
	l.nextRow = max(l.nextRow, r.Y+r.H+c.Style.Spacing-l.body.Y)
	l.max.X = max(l.max.X, r.X+r.W)
	l.max.Y = max(l.max.Y, r.Y+r.H)
	c.LastRect = r
	c.PopID()
	c.lastID = s.id
}

// beginView starts the view id at r, outside the layout.
func (c *Context) beginView(id ID, r Rect, v *View) Result {
	res, fill := c.viewInput(id, v)
	if c.dragView(id, v) {
		res |= ResDrag
	}
	s := viewScope{id: id, r: r, pad: v.Padding, view: *v, command: len(c.commandList), widget: len(c.widgets)}
	if s.pad == 0 {
		s.pad = c.Style.Padding
	}
	s.pad = max(s.pad, 0)
	if c.Widgets.Has(WidgetView) {
		c.pushWidget(CommandWidgetBegin, Widget{Kind: WidgetView, ID: id, Rect: r, View: *v})
	} else {
		c.pushCommand(Command{Type: CommandRect, Color: fill}) // endView knows where
	}
	c.viewStack = append(c.viewStack, s)
	c.pushLayout(Rect{X: r.X + s.pad, Y: r.Y + s.pad, W: max(r.W-s.pad*2, 0), H: max(r.H-s.pad*2, 0)}, Vec2{})
	c.layoutRowSingle(-1, 0)
	return res
}

// viewInput returns what the user did to a view, and what to fill it with if
// it is drawn.
func (c *Context) viewInput(id ID, v *View) (res Result, fill Color) {
	fill = v.Fill
	if v.Inert {
		return 0, fill
	}
	if c.takeAction(id) && v.Pressable {
		res |= ResSubmit
	}
	for _, g := range c.gestures {
		if g.id == id {
			res |= g.res
		}
	}
	if v.Pressable && !c.Widgets.Has(WidgetView) {
		c.UpdateControl(id, c.views[id].rect, 0)
		if c.clicked(id) {
			res |= ResSubmit
		}
		if c.hover == id {
			base := fill
			if base.A == 0 {
				base = c.Style.Colors[ColorPanelBG]
			}
			fill = base.Lerp(c.Style.Colors[ColorText].WithAlpha(max(base.A, 40)), 0.12)
		}
	}
	return res, fill
}

// endView ends a view and returns where it ended up.
func (c *Context) endView() Rect {
	s := c.viewStack[len(c.viewStack)-1]
	r := s.r
	r.H = c.viewHeight()
	c.placeView(r)
	return r
}

// viewHeight returns how tall the open view has to be so far.
func (c *Context) viewHeight() int {
	s := &c.viewStack[len(c.viewStack)-1]
	return max(s.r.H, c.getLayout().max.Y+s.pad-s.r.Y)
}

// rememberView records where the view id is this frame.
func (c *Context) rememberView(id ID, r Rect) {
	if len(c.views) >= maxContainers && c.views[id].used == 0 {
		evictOldest(c.views, c.frame, func(v viewState) int { return v.used })
	}
	c.views[id] = viewState{r, c.frame}
}

// skipView handles a view of a fixed size at r that is out of sight, with
// native views: placeView would only drop it and what is in it, so there is
// no need to build it. It returns what the user did to it, and whether it
// was skipped. A view that can be dragged is never skipped.
func (c *Context) skipView(id ID, r Rect, v *View) (Result, bool) {
	if !c.Widgets.Has(WidgetView) || v.Drag != DragNone || checkClipRect(r, c.GetClipRect()) != clipAll {
		return 0, false
	}
	res, _ := c.viewInput(id, v)
	c.rememberView(id, r)
	return res, true
}

// placeView ends a view, putting it at r. If that is not where it began, its
// content moves with it.
func (c *Context) placeView(r Rect) {
	s := &c.viewStack[len(c.viewStack)-1]
	c.viewStack = c.viewStack[:len(c.viewStack)-1]
	c.popLayout()

	c.rememberView(s.id, r)

	if c.Widgets.Has(WidgetView) {
		if len(c.commandList) == s.command+1 && checkClipRect(r, c.GetClipRect()) == clipAll {
			// It and all in it are off screen: as if it had not been.
			c.commandList = c.commandList[:s.command]
			c.widgets = c.widgets[:s.widget]
			return
		}
		w := &c.widgets[s.widget]
		w.Rect, w.Shift = r, Vec2{X: r.X - s.r.X, Y: r.Y - s.r.Y}
		c.commandList[s.command].Rect = r
		c.pushCommand(Command{Type: CommandWidgetEnd, Rect: r, jump: int32(s.widget)})
		return
	}
	c.commandList[s.command].Rect = r.Intersect(c.GetClipRect())
	if s.view.Border.A != 0 {
		c.DrawBox(r, s.view.Border)
	}
}

// ---- tweening values ------------------------------------------------------------

// tween is a value on its way to another.
type tween struct {
	from, to float64
	start    time.Time
	used     int // the last frame it was asked for
}

// Tween returns a value that follows target smoothly: when target changes, it
// moves there over d. Use it to animate what is drawn, on any renderer; a
// View's Motion is better where it will do, as it costs no frames.
//
//	w := ctx.Tween("bar", float64(percent), 200*time.Millisecond)
//
// key identifies the value, as a control's label does.
func (c *Context) Tween(key string, target float64, d time.Duration) float64 {
	id := hashString(c.idSeed(), key)
	if c.tweens == nil {
		c.tweens = map[ID]tween{}
	}
	tw, ok := c.tweens[id]
	if !ok {
		if len(c.tweens) >= maxContainers {
			evictOldest(c.tweens, c.frame, func(t tween) int { return t.used })
		}
		tw = tween{from: target, to: target}
	}
	t := now()
	at := func() float64 {
		if d <= 0 || tw.from == tw.to {
			return tw.to
		}
		return tw.from + (tw.to-tw.from)*EaseOut.At(float64(t.Sub(tw.start))/float64(d))
	}
	v := at()
	if target != tw.to {
		tw.from, tw.to, tw.start = v, target, t
		v = at()
	}
	if v != tw.to {
		c.RequestFrame()
	}
	tw.used = c.frame
	c.tweens[id] = tw
	return v
}
