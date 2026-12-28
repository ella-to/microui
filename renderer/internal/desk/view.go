package desk

import (
	"math"
	"slices"
	"time"

	"ella.to/microui"
)

// view is one thing on the window. What it is follows from its kind; only
// some of the fields matter to each. See kindProps of package scene.
type view struct {
	kind   int
	slot   int32 // or -1 once package scene has let go of it
	parent *view
	kids   []*view // the last is in front

	x, y, w, h         float64 // in its parent
	clip               [4]float64
	text               string
	font               int32
	ink                microui.Color
	fill               [4]microui.Color // at rest, under the mouse, pressed; border
	radius             float64
	state              uint32
	icon               int32
	contentW, contentH float64
	scrollX, scrollY   float64
	pad                float64
	hint               string
	traits             uint32
	accent             [2]microui.Color // and selection
	shadow             float64
	pose               pose
	motion             motion
	image              int32
	url                string
	fit                microui.Fit
	value              float64

	revealRight, revealLeft, handle float64

	field *field
	zoom  *zoom

	// How it moves.
	fresh   bool   // it is just being made
	tween   *tween // to where it belongs
	play    *play  // as it appears or goes
	leaving time.Time
	held    bool       // the user is swiping or dragging it
	aside   [2]float64 // how far
	settle  *settle    // back from there
	tint    fade       // of the background of buttons and fields
	bar     fade       // of scrollbars
	stirred time.Time  // when it was last scrolled
}

type pose struct{ alpha, scale, turn, x, y float64 }

type motion struct {
	enter, exit microui.Effect
	curve       microui.Curve
	change      bool
	for_        time.Duration
}

// place is what of a view is animated as it changes.
type place struct {
	x, y, w, h float64
	pose       pose
	fill       microui.Color
}

func mix(a, b, t float64) float64 { return a + (b-a)*t }

// lerp returns what is between a and b. t may go beyond 1, for springs.
func (a place) lerp(b place, t float64) place {
	return place{
		mix(a.x, b.x, t), mix(a.y, b.y, t), max(mix(a.w, b.w, t), 0), max(mix(a.h, b.h, t), 0),
		pose{min(max(mix(a.pose.alpha, b.pose.alpha, t), 0), 1), mix(a.pose.scale, b.pose.scale, t),
			mix(a.pose.turn, b.pose.turn, t), mix(a.pose.x, b.pose.x, t), mix(a.pose.y, b.pose.y, t)},
		blendColor(a.fill, b.fill, t),
	}
}

// blendColor mixes colors as they are seen: something transparent does not
// go dark on its way to being white.
func blendColor(a, b microui.Color, t float64) microui.Color {
	if a.A == 0 {
		a.R, a.G, a.B = b.R, b.G, b.B
	}
	if b.A == 0 {
		b.R, b.G, b.B = a.R, a.G, a.B
	}
	return a.Lerp(b, t)
}

// tween is a view on its way from one place to where it belongs.
type tween struct {
	from  place
	start time.Time
	for_  time.Duration
	curve microui.Curve
}

// play is a view appearing or, if out, going.
type play struct {
	effect microui.Effect
	curve  microui.Curve
	start  time.Time
	for_   time.Duration
	out    bool
}

// settle is a view going back from where the user took it.
type settle struct {
	x, y, scale float64 // relative to where it belongs
	start       time.Time
}

const settleTime = 220 * time.Millisecond

// progress returns how much of d has passed since start, from 0 to 1.
func progress(now, start time.Time, d time.Duration) float64 {
	if d <= 0 {
		return 1
	}
	return min(max(float64(now.Sub(start))/float64(d), 0), 1)
}

// target returns where v belongs.
func (v *view) target() place { return place{v.x, v.y, v.w, v.h, v.pose, v.fill[0]} }

// current returns where v is on its way there.
func (v *view) current(now time.Time) place {
	to := v.target()
	if v.tween == nil {
		return to
	}
	t := progress(now, v.tween.start, v.tween.for_)
	if t >= 1 {
		v.tween = nil
		return to
	}
	return v.tween.from.lerp(to, v.tween.curve.At(t))
}

// moving reports whether v is animated right now.
func (v *view) moving() bool { return v.tween != nil || v.play != nil || v.settle != nil }

// seen returns where v is seen to be: also as it appears, goes, or is held.
func (h *Host) seen(v *view, now time.Time) place {
	p := v.current(now)
	if v.play != nil {
		t := progress(now, v.play.start, v.play.for_)
		if t >= 1 && !v.play.out {
			v.play = nil
		} else {
			far := v.play.curve.At(t)
			if !v.play.out {
				far = 1 - far
			}
			e := v.play.effect
			if h.look.Calm {
				e &= microui.Fade
			}
			if e&microui.Fade != 0 {
				p.pose.alpha *= min(max(1-far, 0), 1)
			}
			if e&microui.Zoom != 0 {
				p.pose.scale *= 1 - 0.08*far
			}
			dx, dy := p.w, p.h
			if e&microui.Near != 0 {
				dx, dy = 24, 24
			}
			if e&microui.EdgeLeft != 0 {
				p.pose.x -= dx * far
			}
			if e&microui.EdgeRight != 0 {
				p.pose.x += dx * far
			}
			if e&microui.EdgeTop != 0 {
				p.pose.y -= dy * far
			}
			if e&microui.EdgeBottom != 0 {
				p.pose.y += dy * far
			}
		}
	}
	if v.held {
		p.pose.x += v.aside[0]
		p.pose.y += v.aside[1]
	}
	if v.settle != nil {
		t := progress(now, v.settle.start, settleTime)
		if t >= 1 {
			v.settle = nil
		} else {
			left := 1 - microui.EaseOut.At(t)
			p.pose.x += v.settle.x * left
			p.pose.y += v.settle.y * left
			p.pose.scale *= 1 + (v.settle.scale-1)*left
		}
	}
	return p
}

// fade is a color on its way to another.
type fade struct {
	from, to microui.Color
	start    time.Time
	for_     time.Duration
	set      bool
}

// at returns the color now, given that it should be to.
func (f *fade) at(now time.Time, to microui.Color, d time.Duration) (c microui.Color, moving bool) {
	if !f.set {
		*f = fade{to: to, set: true}
	}
	c = f.to
	if t := progress(now, f.start, f.for_); t < 1 {
		c, moving = blendColor(f.from, f.to, microui.EaseOut.At(t)), true
	}
	if to != f.to {
		f.from, f.to, f.start, f.for_ = c, to, now, d
		if d <= 0 {
			return to, false
		}
		return c, true
	}
	return c, moving
}

// detach takes v out of its parent.
func (v *view) detach() {
	if i := slices.Index(v.parent.kids, v); i >= 0 {
		v.parent.kids = slices.Delete(v.parent.kids, i, i+1)
	}
}

// ---- geometry -----------------------------------------------------------------------------

// matrix is an affine transform: x' = a*x + c*y + e, y' = b*x + d*y + f.
type matrix struct{ a, b, c, d, e, f float64 }

var identity = matrix{a: 1, d: 1}

func (m matrix) mul(o matrix) matrix { // o first
	return matrix{
		m.a*o.a + m.c*o.b, m.b*o.a + m.d*o.b,
		m.a*o.c + m.c*o.d, m.b*o.c + m.d*o.d,
		m.a*o.e + m.c*o.f + m.e, m.b*o.e + m.d*o.f + m.f,
	}
}

func (m matrix) apply(x, y float64) (float64, float64) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

func (m matrix) inverse() (matrix, bool) {
	det := m.a*m.d - m.b*m.c
	if math.Abs(det) < 1e-9 {
		return identity, false
	}
	return matrix{m.d / det, -m.b / det, -m.c / det, m.a / det,
		(m.c*m.f - m.d*m.e) / det, (m.b*m.e - m.a*m.f) / det}, true
}

// matrix returns how a point in something at p is where it is in its parent.
func (p *place) matrix() matrix {
	s := p.pose
	m := matrix{a: 1, d: 1, e: p.x + s.x, f: p.y + s.y}
	if s.scale == 1 && s.turn == 0 {
		return m
	}
	sin, cos := math.Sincos(s.turn * math.Pi / 180)
	cx, cy := p.w/2, p.h/2
	about := matrix{cos * s.scale, sin * s.scale, -sin * s.scale, cos * s.scale, 0, 0}
	about.e, about.f = cx-about.a*cx-about.c*cy, cy-about.b*cx-about.d*cy
	return m.mul(about)
}

// place returns the transform from v to the window.
func (h *Host) placeOf(v *view) matrix {
	m := identity
	now := h.now()
	for ; v != nil && v != h.root; v = v.parent {
		p := h.seen(v, now)
		own := p.matrix()
		if v.parent.kind == kindScroll {
			own.e -= v.parent.scrollX
			own.f -= v.parent.scrollY
		}
		m = own.mul(m)
	}
	return m
}

// into returns where a point of the window is in v.
func (h *Host) into(v *view, x, y float64) (float64, float64) {
	m, _ := h.placeOf(v).inverse()
	return m.apply(x, y)
}

// bounds returns the part of the window v takes up.
func (h *Host) bounds(v *view) Rect {
	m := h.placeOf(v)
	return m.box(Rect{0, 0, v.w, v.h})
}

func (m matrix) box(r Rect) Rect {
	x0, y0 := math.Inf(1), math.Inf(1)
	x1, y1 := -x0, -y0
	for _, c := range [4][2]float64{{r.X, r.Y}, {r.X + r.W, r.Y}, {r.X, r.Y + r.H}, {r.X + r.W, r.Y + r.H}} {
		x, y := m.apply(c[0], c[1])
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	return Rect{x0, y0, x1 - x0, y1 - y0}
}

// clips reports whether nothing of what is in v shows outside of it.
func (v *view) clips() bool {
	return v.kind == kindClip || v.kind == kindScroll || v.kind == kindView && v.state&stateClip != 0
}

// hit returns what is in front at a point of the window, or nil.
func (h *Host) hit(x, y float64) *view {
	now := h.now()
	for i := len(h.root.kids) - 1; i >= 0; i-- {
		if v := h.hitIn(h.root.kids[i], x, y, now); v != nil {
			return v
		}
	}
	return nil
}

func (h *Host) hitIn(v *view, x, y float64, now time.Time) *view {
	if v.slot < 0 || v.state&stateInert != 0 && (v.kind == kindView || v.kind == kindGroup) {
		return nil
	}
	p := h.seen(v, now)
	m, ok := p.matrix().inverse()
	if !ok {
		return nil
	}
	x, y = m.apply(x, y)
	in := x >= 0 && y >= 0 && x < p.w && y < p.h
	if !in && v.clips() {
		return nil
	}
	kx, ky := x, y
	if v.kind == kindScroll {
		kx, ky = x+v.scrollX, y+v.scrollY
	}
	for i := len(v.kids) - 1; i >= 0; i-- {
		if k := h.hitIn(v.kids[i], kx, ky, now); k != nil {
			return k
		}
	}
	if in && v.kind != kindIcon && v.kind != kindImage {
		return v
	}
	return nil
}

// responds reports whether v does something when pressed.
func (v *view) responds() bool {
	switch v.kind {
	case kindButton, kindField, kindArea, kindSlider, kindDate, kindZoom:
		return true
	case kindView:
		return v.state&statePressable != 0
	}
	return false
}

// closest returns v or what it is in that responds, or nil.
func (v *view) closest() *view {
	for ; v != nil; v = v.parent {
		if v.responds() {
			return v
		}
	}
	return nil
}

// in reports whether v is o or inside of it.
func (v *view) in(o *view) bool {
	for ; v != nil; v = v.parent {
		if v == o {
			return true
		}
	}
	return false
}

// swipes returns the directions v can be swiped in.
func (v *view) swipes() microui.Swipe {
	if v.kind != kindView {
		return 0
	}
	return microui.Swipe(v.state >> swipeShift)
}

// limit returns how far v can be scrolled.
func (v *view) limit() (x, y float64) {
	return max(v.contentW-v.w, 0), max(v.contentH-v.h, 0)
}
