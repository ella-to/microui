package desk

import (
	"math"
	"slices"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/host"
)

// pointers is what the mouse and fingers are doing.
type pointers struct {
	x, y   float64
	inside bool  // the mouse is over the window
	under  *view // what is under it
	over   *view // and what of that responds

	down    *press          // the button or first finger, while it is down
	touches map[int]*finger // all fingers
	thumb   thumb           // the scrollbar being dragged
	pan     pan             // what a finger scrolls

	clicks         int // in quick succession
	clickX, clickY float64
	clickAt        time.Time
}

type finger struct{ x, y float64 }

func (p *pointers) init() { p.touches = map[int]*finger{} }

// press is a mouse button or finger going down, and what came of it so far.
type press struct {
	id       int
	touch    bool
	x, y     float64
	at       time.Time
	target   *view // what was under it
	acts     *view // and what of that responds
	gestures []*gesture
	swallow  bool // it is no click
}

type thumb struct {
	v      *view
	across bool
	grab   float64
}

type pan struct {
	v      *view
	x, y   float64
	vx, vy float64 // per second
	at     time.Time
}

// pressing reports whether v is being pressed, and shows it.
func (p *pointers) pressing(v *view) bool {
	d := p.down
	if d == nil || d.acts != v || d.swallow || v.state&stateDisabled != 0 {
		return false
	}
	for _, g := range d.gestures {
		if g.swiping {
			return false
		}
	}
	return d.touch || p.over == v
}

// captured reports whether v is being dragged by the mouse, as a slider is.
func (p *pointers) captured(v *view) bool { return p.down != nil && p.down.acts == v }

// within reports whether the mouse is over v.
func (p *pointers) within(v *view) bool { return p.inside && p.under.in(v) }

// Mouse buttons, as numbered by most systems.
const (
	ButtonLeft = iota
	ButtonMiddle
	ButtonRight
	ButtonBack
)

const (
	clickTime  = 500 * time.Millisecond
	clickSlack = 4
	touchSlack = 8
	swipeSlack = 8
	holdTime   = 500 * time.Millisecond
	liftTime   = 350 * time.Millisecond
)

func (h *Host) sendAt(kind host.Kind, slot int32, x, y float64, touch bool) {
	e := host.Event{Kind: kind, Slot: slot, A: float32(x), B: float32(y)}
	if touch {
		e.C = 1
	}
	h.send(e)
}

// PointerDown reports that a button of the mouse, or a finger, went down. id
// tells fingers apart.
func (h *Host) PointerDown(id int, x, y float64, button int, touch bool) {
	defer h.refresh()
	p := &h.pointers
	now := h.now()
	p.x, p.y, p.inside = x, y, !touch
	h.ring = false
	if touch {
		p.touches[id] = &finger{x, y}
	}
	if h.popup != nil {
		if !h.popup.down(x, y) {
			h.closePopup()
		}
		return
	}
	target := h.hit(x, y)
	p.under, p.over = target, target.closest()
	switch button {
	case ButtonLeft:
	case ButtonBack:
		if h.handler != nil {
			h.handler.Back()
		}
		return
	default:
		h.otherButton(x, y, button, target)
		return
	}
	if d := p.down; d != nil {
		// Another finger. It takes two to look closer at a picture.
		if touch && d.acts != nil && d.acts.zoom != nil {
			d.acts.zoom.fingers(h)
			d.swallow = true
		}
		return
	}

	if now.Sub(p.clickAt) < clickTime && math.Hypot(x-p.clickX, y-p.clickY) < clickSlack {
		p.clicks++
	} else {
		p.clicks = 1
	}
	p.clickAt, p.clickX, p.clickY = now, x, y

	if !touch && h.grabThumb(target, x, y) {
		return
	}
	for v := target; v != nil; v = v.parent {
		if h.stopFling(v) && touch {
			target = nil // it only stops
			break
		}
	}
	d := &press{id: id, touch: touch, x: x, y: y, at: now, target: target, acts: target.closest()}
	p.down = d
	if d.acts == nil || d.acts.kind != kindField && d.acts.kind != kindArea && d.acts.kind != kindDate && d.acts.kind != kindSlider {
		for v := target; v != nil; v = v.parent {
			if v.kind == kindView && v.slot >= 0 && (v.state&(statePressable|stateLongPress|stateDrag) != 0 || v.swipes() != 0) {
				d.gestures = append(d.gestures, h.newGesture(v, d))
			}
		}
	}
	if d.acts == nil {
		h.pressFocus(nil)
		h.sendAt(host.Down, 0, x, y, touch)
		return
	}
	v := d.acts
	if v.state&stateDisabled != 0 {
		return
	}
	switch v.kind {
	case kindField, kindArea:
		if !touch {
			gained := h.focus != v
			h.setFocus(v, false)
			if v.slot >= 0 && !(gained && v.traits&traitSelectOnFocus != 0) {
				v.field.press(h, x, y, p.clicks, h.mods&Shift != 0)
			}
		}
	case kindSlider:
		h.pressFocus(v)
		h.slideTo(v, x, y)
	case kindZoom:
		h.pressFocus(v)
		v.zoom.press(h, x, y)
	default:
		h.pressFocus(v)
	}
}

// pressFocus moves the focus to something other than a field that was
// pressed. If a field has it, it keeps it: the program decides what a press
// elsewhere means.
func (h *Host) pressFocus(v *view) {
	if h.focusedField() == nil {
		h.setFocus(v, false)
	}
}

// otherButton handles the right and middle buttons.
func (h *Host) otherButton(x, y float64, button int, target *view) {
	v := target.closest()
	if button == ButtonRight && v != nil && v.field != nil && v.state&stateDisabled == 0 {
		h.setFocus(v, false)
		if v.slot >= 0 {
			if !v.field.selected(h, x, y) {
				v.field.press(h, x, y, 1, false)
				v.field.selecting = false
			}
			h.fieldMenu(v, x, y)
		}
		return
	}
	if button == ButtonRight {
		// What a finger does by holding still.
		for v := target; v != nil; v = v.parent {
			if v.kind == kindView && v.state&stateLongPress != 0 && v.slot >= 0 {
				h.send(host.Event{Kind: host.Gesture, Slot: v.slot, A: 1})
				return
			}
		}
	}
	h.send(host.Event{Kind: host.Down, A: float32(x), B: float32(y), D: float32(mouseButton(button))})
}

func mouseButton(button int) microui.MouseButton {
	if button == ButtonRight {
		return microui.MouseRight
	}
	return microui.MouseMiddle
}

// PointerMove reports that the mouse, or a finger, moved.
func (h *Host) PointerMove(id int, x, y float64, touch bool) {
	defer h.refresh()
	p := &h.pointers
	if touch {
		f := p.touches[id]
		if f == nil {
			return
		}
		f.x, f.y = x, y
	}
	d := p.down
	if d != nil && d.id != id {
		if d.acts != nil && d.acts.zoom != nil {
			d.acts.zoom.move(h, d)
		}
		return
	}
	p.x, p.y, p.inside = x, y, !touch
	if h.popup != nil {
		h.popup.move(x, y)
		return
	}
	if p.thumb.v != nil {
		h.dragThumb(x, y)
		return
	}
	if d == nil {
		h.sendAt(host.Move, 0, x, y, touch)
		return
	}
	p.under = h.hit(x, y)
	p.over = p.under.closest()
	taken := false
	if v := d.acts; v != nil && v.slot >= 0 && v.state&stateDisabled == 0 {
		switch {
		case v.field != nil && !touch:
			v.field.drag(h, x, y)
		case v.kind == kindSlider:
			h.slideTo(v, x, y)
		case v.zoom != nil:
			taken = v.zoom.move(h, d)
		}
	}
	for _, g := range d.gestures { // the innermost first
		if g.move(h, x, y, taken) {
			taken = true
		}
	}
	if touch && !taken && h.panTo(d, x, y) {
		taken = true
	}
	if !taken {
		h.sendAt(host.Move, 0, x, y, touch)
	}
}

// PointerUp reports that a button or finger went up.
func (h *Host) PointerUp(id int, x, y float64, button int, touch bool) {
	h.pointerUp(id, x, y, button, touch, true)
}

// PointerCancel reports that whatever the mouse and fingers were doing was
// interrupted.
func (h *Host) PointerCancel() {
	p := &h.pointers
	if p.down != nil {
		h.pointerUp(p.down.id, p.x, p.y, ButtonLeft, p.down.touch, false)
	}
	clear(p.touches)
	p.thumb = thumb{}
}

// PointerLeave reports that the mouse left the window.
func (h *Host) PointerLeave() {
	p := &h.pointers
	p.inside = false
	if p.down == nil {
		p.under, p.over = nil, nil
		h.sendAt(host.Move, 0, -1<<20, -1<<20, false)
	}
	h.refresh()
}

func (h *Host) pointerUp(id int, x, y float64, button int, touch, up bool) {
	defer h.refresh()
	p := &h.pointers
	delete(p.touches, id)
	if button == ButtonBack {
		return
	}
	if button != ButtonLeft {
		h.send(host.Event{Kind: host.Up, A: float32(x), B: float32(y), D: float32(mouseButton(button))})
		return
	}
	if p.thumb.v != nil {
		p.thumb.v.stirred = h.now()
		p.thumb = thumb{}
		return
	}
	d := p.down
	if d == nil {
		if h.popup != nil && up {
			h.popup.up(x, y)
		}
		return
	}
	if d.id != id {
		if d.acts != nil && d.acts.zoom != nil {
			d.acts.zoom.fingers(h)
		}
		return
	}
	p.x, p.y, p.inside = x, y, !touch
	p.under = h.hit(x, y)
	p.over = p.under.closest()
	taken := false
	for _, g := range d.gestures {
		if g.end(h, x, y, up, taken) {
			taken = true
		}
	}
	p.down = nil
	if h.unpan(up) {
		taken, d.swallow = true, true
	}
	if v := d.acts; v != nil && v.slot >= 0 && v.state&stateDisabled == 0 {
		switch {
		case v.field != nil && touch && !d.swallow && up:
			h.setFocus(v, false)
			if v.slot >= 0 {
				v.field.press(h, x, y, p.clicks, false)
			}
		case v.zoom != nil:
			if v.zoom.end(h, up) {
				d.swallow = true
			}
		}
		if v.field != nil {
			v.field.selecting = false
		}
	}
	if !taken {
		h.sendAt(host.Up, 0, x, y, touch)
	}
	if !up || d.swallow || p.over != d.acts || d.target == nil {
		return
	}
	switch v := d.acts; {
	case v == nil || v.zoom != nil:
		if h.focusedField() != nil {
			h.send(host.Event{Kind: host.Dismiss})
		}
		if v != nil {
			v.zoom.click(h, x, y, touch)
		}
	default:
		h.activate(v, x, y, touch)
	}
}

// activate does what pressing v does.
func (h *Host) activate(v *view, x, y float64, touch bool) {
	if v.slot < 0 || v.state&stateDisabled != 0 {
		return
	}
	switch v.kind {
	case kindButton:
		if v.state&stateLoading == 0 {
			h.sendAt(host.Action, v.slot, x, y, touch)
		}
	case kindView:
		if v.state&statePressable != 0 {
			h.sendAt(host.Action, v.slot, x, y, touch)
		}
	case kindZoom:
		h.sendAt(host.Action, v.slot, x, y, touch)
	case kindDate:
		h.openCalendar(v)
	}
}

// slideTo puts the thumb of a slider under the mouse.
func (h *Host) slideTo(v *view, x, y float64) {
	lx, _ := h.into(v, x, y)
	const knob = 18
	h.slide(v, (lx-knob/2)/max(v.w-knob, 1))
}

func (h *Host) slide(v *view, to float64) {
	if to = min(max(to, 0), 1); to != v.value {
		v.value = to
		h.send(host.Event{Kind: host.Slide, Slot: v.slot, A: float32(to)})
	}
}

// ---- gestures -------------------------------------------------------------------------------

// gesture is what a press may become on a view it is in: a swipe, a drag, a
// long press.
type gesture struct {
	v     *view
	over  bool // it will not become anything any more
	x, y  float64
	at    time.Time
	base  float64 // how far aside the view was
	edges microui.Swipe
	grip  bool
	lift  bool // it is picked up as soon as it moves
	hold  *timer
	press *press
	gone  bool

	swiping bool
	dir     microui.Swipe
	side    float64
	armed   bool

	dragging     bool
	grabX, grabY float64 // where in the view it was picked up
	lastX, lastY float64
}

const horizontal = microui.SwipeLeft | microui.SwipeRight

func (g *gesture) reveals() bool { return g.v.revealRight > 0 || g.v.revealLeft > 0 }

func (h *Host) newGesture(v *view, d *press) *gesture {
	g := &gesture{v: v, x: d.x, y: d.y, at: d.at, base: v.pose.x, press: d, edges: 15}
	lx, ly := h.into(v, d.x, d.y)
	if v.swipes()&microui.SwipeFromEdge != 0 {
		const edge = 28
		g.edges = 0
		switch {
		case lx < edge:
			g.edges |= microui.SwipeRight
		case lx > v.w-edge:
			g.edges |= microui.SwipeLeft
		}
		switch {
		case ly < edge:
			g.edges |= microui.SwipeDown
		case ly > v.h-edge:
			g.edges |= microui.SwipeUp
		}
	}
	switch {
	case v.state&stateDrag != 0:
		g.grip = v.handle > 0 && lx > v.w-v.handle
		g.lift = g.grip || !d.touch
		if !g.lift {
			g.hold = h.after(liftTime, func() { g.pick(h, d.x, d.y) })
		}
	case v.state&stateLongPress != 0:
		g.hold = h.after(holdTime, func() {
			g.over, d.swallow = true, true
			if v.slot >= 0 {
				h.send(host.Event{Kind: host.Gesture, Slot: v.slot, A: 1})
			}
		})
	}
	return g
}

// blocked reports whether something between target and v wants to scroll in
// the direction of a swipe.
func blocked(target, v *view, dir microui.Swipe) bool {
	for e := target; e != nil && e != v; e = e.parent {
		if e.kind != kindScroll {
			continue
		}
		mx, my := e.limit()
		if dir == microui.SwipeDown && e.scrollY > 0 || dir == microui.SwipeUp && e.scrollY < my-1 ||
			dir == microui.SwipeRight && e.scrollX > 0 || dir == microui.SwipeLeft && e.scrollX < mx-1 {
			return true
		}
	}
	return false
}

// offset returns how far a swipe has taken the view.
func (g *gesture) offset(x, y float64) (float64, float64) {
	dx, dy := x-g.x, y-g.y
	if g.reveals() {
		p := g.base + dx
		if g.side < 0 {
			p = min(max(p, -g.v.w), 0)
		} else {
			p = max(min(p, g.v.w), 0)
		}
		return p - g.base, 0
	}
	switch g.dir {
	case microui.SwipeRight:
		return max(dx, 0), 0
	case microui.SwipeLeft:
		return min(dx, 0), 0
	case microui.SwipeDown:
		return 0, max(dy, 0)
	}
	return 0, min(dy, 0)
}

// move handles a movement, and reports whether it was meant for this.
func (g *gesture) move(h *Host, x, y float64, taken bool) bool {
	v := g.v
	if g.dragging {
		g.lastX, g.lastY = x, y
		g.report(h, microui.DragMove)
		return true
	}
	if taken {
		g.hold.stop()
		g.over = true
	}
	if g.over || v.slot < 0 && !g.swiping {
		return false
	}
	dx, dy := x-g.x, y-g.y
	if !g.swiping {
		slack := float64(swipeSlack)
		if g.lift {
			slack = clickSlack
		}
		if math.Hypot(dx, dy) < slack {
			return false
		}
		g.hold.stop()
		if g.lift {
			g.pick(h, x, y)
			return true
		}
		dir := microui.SwipeUp
		switch {
		case math.Abs(dx) > math.Abs(dy) && dx > 0:
			dir = microui.SwipeRight
		case math.Abs(dx) > math.Abs(dy):
			dir = microui.SwipeLeft
		case dy > 0:
			dir = microui.SwipeDown
		}
		// One that is aside can also be swiped back.
		var back microui.Swipe
		if g.reveals() && g.base < 0 {
			back = microui.SwipeRight
		} else if g.reveals() && g.base > 0 {
			back = microui.SwipeLeft
		}
		if (v.swipes()&g.edges|back)&dir == 0 || blocked(g.press.target, v, dir) {
			g.over = true
			return false
		}
		g.swiping, g.press.swallow = true, true
		g.dir = dir
		v.held, v.tween, v.settle = true, nil, nil
		v.aside = [2]float64{}
		if g.reveals() {
			switch {
			case g.base != 0:
				g.side = math.Copysign(1, g.base)
			case dir == microui.SwipeRight:
				g.side = 1
			default:
				g.side = -1
			}
			if g.base == 0 {
				p := microui.PullRight
				if g.side < 0 {
					p = microui.PullLeft
				}
				g.pull(h, p)
			}
		}
	}
	ox, oy := g.offset(x, y)
	v.aside = [2]float64{ox, oy}
	if g.reveals() {
		if armed := math.Abs(g.base+ox) > v.w*0.55; armed != g.armed {
			g.armed = armed
			if armed {
				g.pull(h, microui.PullArm)
			} else {
				g.pull(h, microui.PullDisarm)
			}
		}
	}
	return true
}

func (g *gesture) pull(h *Host, p microui.Pull) {
	if g.v.slot >= 0 {
		h.send(host.Event{Kind: host.Pull, Slot: g.v.slot, A: float32(p)})
	}
}

// swiped tells of a swipe that went far enough.
func (g *gesture) swiped(h *Host, dir microui.Swipe) {
	h.send(host.Event{Kind: host.Gesture, Slot: g.v.slot, A: float32(int(dir) << 1)})
}

// end handles the press ending, and reports whether it was meant for this.
func (g *gesture) end(h *Host, x, y float64, up, taken bool) bool {
	g.hold.stop()
	v := g.v
	if g.dragging {
		g.lastX, g.lastY = x, y
		phase := microui.DragCancel
		if up {
			phase = microui.DragEnd
		}
		g.drop(h, phase)
		return true
	}
	if !g.swiping {
		return false
	}
	g.swiping = false
	ox, oy := g.offset(x, y)
	fromX, fromY := v.pose.x+ox, v.pose.y+oy
	far := math.Abs(ox + oy) // one of them is 0
	ms := max(float64(h.now().Sub(g.at))/float64(time.Millisecond), 1)
	size := v.h
	if g.dir&horizontal != 0 {
		size = v.w
	}
	switch {
	case v.slot < 0:
	case g.reveals():
		p, fling := math.Abs(g.base+ox), g.side*ox/ms
		reach, dir := v.revealRight, microui.SwipeRight
		if g.side < 0 {
			reach, dir = v.revealLeft, microui.SwipeLeft
		}
		switch {
		case up && g.armed:
			g.swiped(h, dir)
		case up && (fling > 0.4 || fling > -0.4 && p > reach/2):
			g.pull(h, microui.PullOpen)
		default:
			g.pull(h, microui.PullClose)
		}
	case up && (far > min(size*0.35, 160) || far > 24 && far/ms > 0.5):
		g.swiped(h, g.dir)
	}
	if v.slot >= 0 { // not gone as a result: to where it belongs it goes
		v.held, v.tween = false, nil
		v.settle = &settle{x: fromX - v.pose.x, y: fromY - v.pose.y, scale: 1, start: h.now()}
	}
	return true
}

// ---- dragging things about

// pick picks the view up.
func (g *gesture) pick(h *Host, x, y float64) {
	v := g.v
	if v.slot < 0 || g.over || h.pointers.down != g.press {
		return
	}
	v.tween, v.settle = nil, nil
	at := h.placeOf(v)
	g.grabX, g.grabY = g.x-at.e+v.pose.x, g.y-at.f+v.pose.y
	g.lastX, g.lastY = x, y
	g.dragging, g.press.swallow = true, true
	v.held, v.aside = true, [2]float64{}
	h.lifted = g
	g.report(h, microui.DragStart)
}

func (g *gesture) report(h *Host, phase microui.DragPhase) {
	if g.v.slot >= 0 {
		h.send(host.Event{Kind: host.Drag, Slot: g.v.slot, A: float32(g.lastX), B: float32(g.lastY), C: float32(phase)})
	}
}

// dragged returns where the view is on the window.
func (g *gesture) dragged() (x, y float64) { return g.lastX - g.grabX, g.lastY - g.grabY }

func (g *gesture) drop(h *Host, phase microui.DragPhase) {
	g.dragging = false
	h.lifted = nil
	g.report(h, phase)
	v := g.v
	v.held = false
	if v.slot < 0 {
		return
	}
	// From here to where it now belongs, which may be elsewhere.
	v.tween = nil
	at := h.placeOf(v)
	x, y := g.dragged()
	v.settle = &settle{x: x - at.e + v.pose.x, y: y - at.f + v.pose.y, scale: 1.03, start: h.now()}
}

// ---- scrolling ------------------------------------------------------------------------------

// scrollBy scrolls v, if it can be, and reports whether it moved.
func (h *Host) scrollBy(v *view, dx, dy float64) bool {
	return h.scrollTo(v, v.scrollX+dx, v.scrollY+dy)
}

func (h *Host) scrollTo(v *view, x, y float64) bool {
	mx, my := v.limit()
	x, y = min(max(x, 0), mx), min(max(y, 0), my)
	if x == v.scrollX && y == v.scrollY {
		return false
	}
	was := [2]float64{math.Round(v.scrollX), math.Round(v.scrollY)}
	v.scrollX, v.scrollY = x, y
	v.stirred = h.now()
	if at := [2]float64{math.Round(x), math.Round(y)}; at != was && v.slot >= 0 {
		h.send(host.Event{Kind: host.Scroll, Slot: v.slot, A: float32(at[0]), B: float32(at[1])})
	}
	h.refresh()
	return true
}

// fling is a view that goes on scrolling by itself.
type fling struct {
	v      *view
	vx, vy float64 // per second, slowing down; or
	to     bool    // toward here
	x, y   float64
	at     time.Time
}

// stopFling stops v from scrolling by itself, and reports whether it did.
func (h *Host) stopFling(v *view) bool {
	n := len(h.flings)
	h.flings = slices.DeleteFunc(h.flings, func(f *fling) bool { return f.v == v })
	return len(h.flings) < n
}

// ease scrolls v smoothly to a place that is so far on from where it is
// going already.
func (h *Host) ease(v *view, dx, dy float64) {
	mx, my := v.limit()
	var f *fling
	for _, o := range h.flings {
		if o.v == v && o.to {
			f = o
		}
	}
	if f == nil {
		h.stopFling(v)
		f = &fling{v: v, to: true, x: v.scrollX, y: v.scrollY, at: h.now()}
		h.flings = append(h.flings, f)
	}
	f.x, f.y = min(max(f.x+dx, 0), mx), min(max(f.y+dy, 0), my)
	if h.look.Calm {
		h.scrollTo(v, f.x, f.y)
		h.stopFling(v)
	}
	h.refresh()
}

// glide moves on what scrolls by itself.
func (h *Host) glide(now time.Time) {
	for _, f := range slices.Clone(h.flings) {
		s := min(now.Sub(f.at).Seconds(), 0.1)
		f.at = now
		done := false
		if f.to {
			k := 1 - math.Exp(-s/0.045)
			x, y := mix(f.v.scrollX, f.x, k), mix(f.v.scrollY, f.y, k)
			if math.Abs(x-f.x) < 0.5 && math.Abs(y-f.y) < 0.5 {
				x, y, done = f.x, f.y, true
			}
			h.scrollTo(f.v, x, y)
		} else {
			moved := h.scrollBy(f.v, f.vx*s, f.vy*s)
			slow := math.Exp(-s / 0.325)
			f.vx, f.vy = f.vx*slow, f.vy*slow
			done = s > 0 && !moved || math.Hypot(f.vx, f.vy) < 15
		}
		if done || f.v.slot < 0 {
			h.stopFling(f.v)
		}
	}
	if len(h.flings) > 0 {
		h.refresh()
	}
}

// scrollable returns the innermost thing v is in that scrolls in the given
// directions.
func scrollable(v *view, across, down bool) *view {
	for ; v != nil; v = v.parent {
		if v.kind == kindScroll {
			if mx, my := v.limit(); across && mx > 0 || down && my > 0 {
				return v
			}
		}
	}
	return nil
}

// Wheel reports that the mouse's wheel turned: down and to the right is
// positive. precise says that it comes from something that moves smoothly
// already, such as a touchpad.
func (h *Host) Wheel(dx, dy float64, precise bool) {
	defer h.refresh()
	p := &h.pointers
	if h.popup != nil {
		h.popup.wheel(dy)
		return
	}
	if h.mods&Shift != 0 && dx == 0 {
		dx, dy = dy, 0
	}
	target := h.hit(p.x, p.y)
	if v := target.closest(); v != nil && v.zoom != nil && v.zoom.wheel(h, dx, dy) {
		return
	}
	for v := target; v != nil; v = v.parent {
		if v.kind == kindArea && v.field.wheel(h, dy) {
			return
		}
	}
	v := scrollable(target, dx != 0, dy != 0)
	switch {
	case v == nil:
	case precise:
		h.stopFling(v)
		h.scrollBy(v, dx, dy)
	default:
		h.ease(v, dx, dy)
	}
}

// Fling reports that fingers left a touchpad that fast, in units per second,
// on systems that leave it to the program to scroll on.
func (h *Host) Fling(vx, vy float64) {
	v := scrollable(h.hit(h.pointers.x, h.pointers.y), math.Abs(vx) > math.Abs(vy), math.Abs(vy) >= math.Abs(vx))
	if v == nil || h.popup != nil || h.look.Calm {
		return
	}
	h.stopFling(v)
	h.flings = append(h.flings, &fling{v: v, vx: vx, vy: vy, at: h.now()})
	h.refresh()
}

// Magnify reports that two fingers on a touchpad moved apart, making what
// the mouse is over so many times larger.
func (h *Host) Magnify(by float64) {
	if v := h.hit(h.pointers.x, h.pointers.y).closest(); v != nil && v.zoom != nil {
		v.zoom.to(h, v.zoom.k*by, h.pointers.x, h.pointers.y, 0)
		h.refresh()
	}
}

// panTo scrolls what is under the finger along with it, and reports whether
// there is something.
func (h *Host) panTo(d *press, x, y float64) bool {
	p := &h.pointers.pan
	now := h.now()
	if p.v == nil {
		dx, dy := x-d.x, y-d.y
		if math.Hypot(dx, dy) < touchSlack || d.acts != nil && d.acts.kind == kindSlider {
			return false
		}
		across := math.Abs(dx) > math.Abs(dy)
		v := scrollable(d.target, across, !across)
		if v == nil {
			return false
		}
		*p = pan{v: v, x: x, y: y, at: now}
		d.swallow = true
		for _, g := range d.gestures {
			g.hold.stop()
			g.over = true
		}
		return true
	}
	dx, dy := x-p.x, y-p.y
	if s := now.Sub(p.at).Seconds(); s > 0 {
		p.vx, p.vy = 0.7*-dx/s+0.3*p.vx, 0.7*-dy/s+0.3*p.vy
	}
	p.x, p.y, p.at = x, y, now
	h.scrollBy(p.v, -dx, -dy)
	return true
}

// unpan ends scrolling with a finger, from where it goes on by itself.
func (h *Host) unpan(up bool) bool {
	p := h.pointers.pan
	h.pointers.pan = pan{}
	if p.v == nil {
		return false
	}
	now := h.now()
	if up && now.Sub(p.at) < 60*time.Millisecond && math.Hypot(p.vx, p.vy) > 50 && !h.look.Calm {
		h.stopFling(p.v)
		h.flings = append(h.flings, &fling{v: p.v, vx: p.vx, vy: p.vy, at: now})
	}
	return true
}

// grabThumb takes hold of the thumb of a scrollbar, if there is one there.
func (h *Host) grabThumb(target *view, x, y float64) bool {
	for v := target; v != nil; v = v.parent {
		if v.kind != kindScroll {
			continue
		}
		lx, ly := h.into(v, x, y)
		down, across := v.bars(v.w, v.h)
		wide := func(r Rect) Rect { return Rect{r.X - 3, r.Y - 3, r.W + 6, r.H + 6} }
		switch {
		case down.W > 0 && wide(down).contains(lx, ly):
			h.pointers.thumb = thumb{v: v, grab: ly - down.Y}
		case across.W > 0 && wide(across).contains(lx, ly):
			h.pointers.thumb = thumb{v: v, across: true, grab: lx - across.X}
		default:
			continue
		}
		h.stopFling(v)
		return true
	}
	return false
}

func (h *Host) dragThumb(x, y float64) {
	t := h.pointers.thumb
	v := t.v
	lx, ly := h.into(v, x, y)
	down, across := v.bars(v.w, v.h)
	mx, my := v.limit()
	if t.across {
		h.scrollTo(v, (lx-t.grab-barInset)/max(v.w-2*barInset-across.W, 1)*mx, v.scrollY)
	} else {
		h.scrollTo(v, v.scrollX, (ly-t.grab-barInset)/max(v.h-2*barInset-down.H, 1)*my)
	}
}

// ---- after drawing ----------------------------------------------------------------------------

// settled brings what follows from what is on the window up to date.
func (h *Host) settled() {
	p := &h.pointers
	if p.down == nil && p.thumb.v == nil {
		var under *view
		if p.inside && h.popup == nil {
			under = h.hit(p.x, p.y)
		}
		over := under.closest()
		if over != p.over || under != p.under {
			h.refresh() // it shows
		}
		p.under, p.over = under, over
	}
	c := Arrow
	v := p.over
	if p.down != nil {
		v = p.down.acts
	}
	switch {
	case h.popup != nil:
		c = h.popup.cursor()
	case h.lifted != nil:
		c = Grabbing
	case v == nil || v.state&stateDisabled != 0 || p.thumb.v != nil:
	case v.kind == kindField || v.kind == kindArea:
		c = IBeam
	case v.zoom != nil && v.zoom.k > 1.01:
		c = Grab
		if p.down != nil {
			c = Grabbing
		}
	default:
		c = Hand
	}
	if c != h.cursor {
		h.cursor = c
		h.p.SetCursor(c)
	}

	f := h.focusedField()
	on := f != nil && h.active && h.popup == nil && f.v.traits&traitReadOnly == 0
	var at Rect
	if on {
		at = f.caretRect(h)
	}
	if on != h.typing || at != h.caretAt {
		h.typing, h.caretAt = on, at
		h.p.SetTextInput(on, at)
	}
}
