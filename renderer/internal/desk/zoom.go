package desk

import (
	"math"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/host"
)

// zoom is a picture to look at closer: with the wheel and Ctrl, a double
// click, two fingers, or + and -. Nothing of that involves the UI. Until it
// is zoomed, drags are left to what the picture is in.
type zoom struct {
	v       *view
	k       float64 // how much larger it is
	x, y    float64 // the picture, scaled, is moved by this
	from    [3]float64
	start   time.Time // of an animation from there
	for_    time.Duration
	moved   bool // it is no tap
	lastX   float64
	lastY   float64
	apart   float64 // how far apart two fingers are, or 0
	tap     *timer  // was it one tap, or the first of two?
	vx, vy  float64
	at      time.Time
	gliding time.Time
}

func (z *zoom) reset() {
	z.k, z.x, z.y = 1, 0, 0
	z.for_, z.gliding = 0, time.Time{}
}

// now returns how the picture is shown at a time.
func (z *zoom) now(t time.Time) (k, x, y float64, moving bool) {
	if p := progress(t, z.start, z.for_); z.for_ > 0 && p < 1 {
		e := microui.EaseOut.At(p)
		return mix(z.from[0], z.k, e), mix(z.from[1], z.x, e), mix(z.from[2], z.y, e), true
	}
	return z.k, z.x, z.y, false
}

// gaps returns what the picture leaves free at each side when not zoomed.
func (z *zoom) gaps(h *Host) (gx, gy, wide float64) {
	pic := h.picture(z.v)
	if pic == nil || pic.w == 0 || pic.h == 0 {
		return 0, 0, 0
	}
	k := min(z.v.w/float64(pic.w), z.v.h/float64(pic.h))
	return (z.v.w - float64(pic.w)*k) / 2, (z.v.h - float64(pic.h)*k) / 2, float64(pic.w)
}

// within keeps the picture in the view, in the middle where there is room to
// spare.
func (z *zoom) within(h *Host) {
	keep := func(at, room, gap float64) float64 {
		size := (room - 2*gap) * z.k
		if size <= room {
			return (room-size)/2 - gap*z.k
		}
		return min(max(at, room-size-gap*z.k), -gap*z.k)
	}
	gx, gy, _ := z.gaps(h)
	z.x, z.y = keep(z.x, z.v.w, gx), keep(z.y, z.v.h, gy)
}

// to zooms, keeping what is at a point of the window there.
func (z *zoom) to(h *Host, k, wx, wy float64, d time.Duration) {
	now := h.now()
	z.from[0], z.from[1], z.from[2], _ = z.now(now)
	z.start, z.for_ = now, d
	if h.look.Calm {
		z.for_ = 0
	}
	x, y := h.into(z.v, wx, wy)
	_, _, wide := z.gaps(h)
	// Far enough for each of its pixels to be seen.
	most := max(4, 2*wide/max(z.v.w*h.scale, 1))
	k = min(max(k, 1), most)
	z.x, z.y = x-(x-z.x)*k/z.k, y-(y-z.y)*k/z.k
	z.k = k
	z.within(h)
}

func (z *zoom) middle(h *Host) (x, y float64) {
	r := h.bounds(z.v)
	return r.X + r.W/2, r.Y + r.H/2
}

func (z *zoom) press(h *Host, x, y float64) {
	z.moved, z.gliding, z.vx, z.vy = false, time.Time{}, 0, 0
	z.lastX, z.lastY, z.apart, z.at = x, y, 0, h.now()
}

// where returns the middle of the fingers on the picture, and how far apart
// two of them are.
func (z *zoom) where(h *Host) (x, y, apart float64) {
	p := &h.pointers
	if !p.down.touch {
		return p.x, p.y, 0
	}
	var all []*finger
	for _, f := range p.touches {
		all = append(all, f)
		x, y = x+f.x, y+f.y
	}
	if len(all) == 0 {
		return p.x, p.y, 0
	}
	if len(all) > 1 {
		apart = math.Hypot(all[0].x-all[1].x, all[0].y-all[1].y)
	}
	return x / float64(len(all)), y / float64(len(all)), apart
}

// fingers starts anew when there are more or fewer fingers.
func (z *zoom) fingers(h *Host) {
	z.moved = true
	if len(h.pointers.touches) < 2 && z.k > 1 && z.k < 1.1 {
		x, y := z.middle(h)
		z.to(h, 1, x, y, 150*time.Millisecond)
	}
	z.lastX, z.lastY, z.apart = z.where(h)
	z.vx, z.vy = 0, 0
}

// move handles the mouse or fingers moving, and reports whether that is for
// the picture.
func (z *zoom) move(h *Host, d *press) bool {
	x, y, apart := z.where(h)
	if math.Hypot(x-d.x, y-d.y) > 6 {
		z.moved = true
	}
	if z.k <= 1.01 && apart == 0 {
		z.lastX, z.lastY = x, y
		return false
	}
	if !z.moved {
		return true
	}
	dx, dy := x-z.lastX, y-z.lastY
	now := h.now()
	if s := now.Sub(z.at).Seconds(); s > 0 {
		z.vx, z.vy = 0.7*dx/s+0.3*z.vx, 0.7*dy/s+0.3*z.vy
	}
	z.at, z.for_ = now, 0
	z.x, z.y = z.x+dx, z.y+dy
	if apart > 0 && z.apart > 0 {
		z.to(h, z.k*apart/z.apart, x, y, 0)
	} else {
		z.within(h)
	}
	z.lastX, z.lastY, z.apart = x, y, apart
	return true
}

// end handles the press ending, and reports whether it was no tap.
func (z *zoom) end(h *Host, up bool) bool {
	if up && z.moved && z.k > 1.01 && !h.look.Calm && h.now().Sub(z.at) < 60*time.Millisecond {
		z.gliding = h.now() // on it glides, slowing down
	}
	return z.moved
}

// click handles a tap: one is for the UI, two zoom.
func (z *zoom) click(h *Host, x, y float64, touch bool) {
	if z.tap != nil && z.tap.f != nil {
		z.tap.stop()
		z.tap = nil
		k := 2.5
		if z.k > 1.01 {
			k = 1
		}
		z.to(h, k, x, y, 250*time.Millisecond)
		return
	}
	z.tap = h.after(280*time.Millisecond, func() {
		z.tap = nil
		if z.v.slot >= 0 {
			h.sendAt(host.Action, z.v.slot, x, y, touch)
		}
	})
}

func (z *zoom) wheel(h *Host, dx, dy float64) bool {
	z.gliding = time.Time{}
	if h.mods&(Ctrl|Super) != 0 {
		z.to(h, z.k*math.Exp(-min(max(dy, -50), 50)/100), h.pointers.x, h.pointers.y, 0)
		return true
	}
	if z.k <= 1.01 {
		return false
	}
	z.x, z.y, z.for_ = z.x-dx, z.y-dy, 0
	z.within(h)
	return true
}

func (z *zoom) key(h *Host, k Key) bool {
	x, y := z.middle(h)
	const d = 150 * time.Millisecond
	switch {
	case k == KeyEnter || k == KeySpace:
		h.sendAt(host.Action, z.v.slot, x, y, false)
	case k == '+' || k == '=':
		z.to(h, z.k*1.5, x, y, d)
	case k == '-':
		z.to(h, z.k/1.5, x, y, d)
	case k == '0':
		z.to(h, 1, x, y, d)
	case z.k > 1.01 && (k == KeyLeft || k == KeyRight || k == KeyUp || k == KeyDown):
		by := map[Key][2]float64{KeyLeft: {60, 0}, KeyRight: {-60, 0}, KeyUp: {0, 60}, KeyDown: {0, -60}}[k]
		z.from[0], z.from[1], z.from[2], _ = z.now(h.now())
		z.start, z.for_ = h.now(), 100*time.Millisecond
		z.x, z.y = z.x+by[0], z.y+by[1]
		z.within(h)
	default:
		return false
	}
	return true
}

func (p *painter) zoomed(v *view, box Rect) {
	z, h := v.zoom, p.h
	if !z.gliding.IsZero() {
		s := p.now.Sub(z.gliding).Seconds()
		z.gliding = p.now
		z.x, z.y = z.x+z.vx*s, z.y+z.vy*s
		slow := math.Exp(-s / 0.160)
		z.vx, z.vy = z.vx*slow, z.vy*slow
		z.within(h)
		if math.Hypot(z.vx, z.vy) < 20 {
			z.gliding = time.Time{}
		}
		h.animating = true
	}
	k, x, y, moving := z.now(p.now)
	h.animating = h.animating || moving
	if s, ok := h.surface[v.image]; ok && v.url == "" {
		p.within(box, func() { p.models(s, Rect{x, y, box.W * k, box.H * k}, 0) })
	} else if pic := h.picture(v); pic != nil {
		radius := v.radius
		if k > 1 {
			radius = 0
		}
		p.within(box, func() { p.picture(pic, Rect{x, y, box.W * k, box.H * k}, radius, microui.FitContain) })
	}
	if h.rings(v) {
		p.line(box, v.radius, 2, h.contrast())
	}
}
