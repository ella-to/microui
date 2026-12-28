package desk

import (
	"math"
	"slices"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/host"
)

// painter turns views into a gpu.Frame. Positions given to its methods are in
// layout units, relative to the view being drawn.
type painter struct {
	h      *Host
	f      *gpu.Frame
	now    time.Time
	scale  float64
	dx, dy float64 // where the view is on the target, in units
	to     *target
	clip   [4]float64 // on the target, in pixels
}

// target is a gpu.Pass in the making.
type target struct {
	w, h       int
	offX, offY int // where it is on the one it is a layer of, in pixels
	clear      [4]float32
	draws      []gpu.Draw
}

// paint draws the window, if it does not look as it did.
func (h *Host) paint(now time.Time) {
	if h.ended {
		return
	}
	h.painted++
	h.animating = false
	f := &h.frames[1-h.shown]
	f.Reset()
	bg := h.bg
	bg.A = 255
	p := &painter{h: h, f: f, now: now, scale: h.scale, clip: [4]float64{0, 0, float64(h.pw), float64(h.ph)}}
	p.to = &target{w: h.pw, h: h.ph, clear: premultiply(bg, 1)}
	p.kids(h.root)
	if g := h.lifted; g != nil {
		p.lifted(g)
	}
	if h.popup != nil {
		h.popup.paint(p)
	}
	f.Passes = append(f.Passes, gpu.Pass{W: p.to.w, H: p.to.h, Clear: p.to.clear, Draws: p.to.draws})
	if h.stale || !f.Equal(&h.frames[h.shown]) {
		h.stale = false
		h.shown = 1 - h.shown
		h.p.Present(f)
	}
	h.forget()
	h.settled()
}

func premultiply(c microui.Color, alpha float64) [4]float32 {
	a := float64(c.A) / 255 * alpha
	return [4]float32{float32(float64(c.R) / 255 * a), float32(float64(c.G) / 255 * a), float32(float64(c.B) / 255 * a), float32(a)}
}

// ---- drawing ------------------------------------------------------------------------

// px returns the pixel on the target nearest to x or y.
func (p *painter) px(x float64) float64 {
	return math.Round((x+p.dx)*p.scale) - float64(p.to.offX)
}
func (p *painter) py(y float64) float64 {
	return math.Round((y+p.dy)*p.scale) - float64(p.to.offY)
}

// quad adds a quad covering r to the target.
func (p *painter) quad(kind int, r Rect, c [4]float32) *gpu.Quad {
	x, y := p.px(r.X), p.py(r.Y)
	w, h := p.px(r.X+r.W)-x, p.py(r.Y+r.H)-y
	return p.pixels(kind, x, y, w, h, c, nil, 0)
}

// pixels adds a quad at a place given in pixels. It may be changed until the
// next one.
func (p *painter) pixels(kind int, x, y, w, h float64, c [4]float32, tex *gpu.Texture, layer int) *gpu.Quad {
	p.f.Quads = append(p.f.Quads, gpu.Quad{
		X: float32(x), Y: float32(y), UX: float32(w), VY: float32(h), W: float32(w), H: float32(h),
		Clip:  [4]float32{float32(p.clip[0]), float32(p.clip[1]), float32(p.clip[2]), float32(p.clip[3])},
		Color: c, UV: [4]float32{0, 0, 1, 1}, Kind: float32(kind),
	})
	at := len(p.f.Quads) - 1
	d := p.to.draws
	if n := len(d) - 1; n >= 0 && d[n].First+d[n].Count == at && (kind != gpu.Image || d[n].Tex == tex && d[n].Layer == layer) {
		d[n].Count++
	} else {
		p.to.draws = append(d, gpu.Draw{Tex: tex, Layer: layer, First: at, Count: 1})
	}
	return &p.f.Quads[at]
}

// hidden reports whether nothing of r is to be seen.
func (p *painter) hidden(r Rect) bool {
	x0, y0, x1, y1 := p.px(r.X), p.py(r.Y), p.px(r.X+r.W), p.py(r.Y+r.H)
	return x1 <= p.clip[0] || x0 >= p.clip[2] || y1 <= p.clip[1] || y0 >= p.clip[3]
}

// fill fills a rounded rectangle.
func (p *painter) fill(r Rect, radius float64, c microui.Color) {
	if c.A == 0 || r.W <= 0 || r.H <= 0 || p.hidden(r) {
		return
	}
	p.quad(gpu.Fill, r, premultiply(c, 1)).Radius = float32(radius * p.scale)
}

// line draws the border of a rounded rectangle, inside of it.
func (p *painter) line(r Rect, radius, width float64, c microui.Color) {
	if c.A == 0 || r.W <= 0 || r.H <= 0 || p.hidden(r) {
		return
	}
	q := p.quad(gpu.Fill, r, premultiply(c, 1))
	q.Radius, q.Border = float32(radius*p.scale), float32(max(width*p.scale, 1))
}

// cast draws the shadow of a rounded rectangle.
func (p *painter) cast(r Rect, radius, size float64) {
	if size <= 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	drop := Rect{r.X, r.Y + size/3, r.W, r.H}
	if p.hidden(Rect{drop.X - size*1.5, drop.Y - size*1.5, drop.W + size*3, drop.H + size*3}) {
		return
	}
	q := p.quad(gpu.Shadow, drop, [4]float32{0, 0, 0, 0.35})
	q.Radius, q.Blur = float32(radius*p.scale), float32(size*p.scale)
	q.UV = [4]float32{0, float32(p.py(r.Y) - p.py(r.Y+size/3)), 0, 0}
}

// text writes s from x, on a line at y.
func (p *painter) text(font int32, s string, x, y float64, ink microui.Color) {
	if s == "" || ink.A == 0 {
		return
	}
	t := p.h.glyphs(font, s, ink, p.scale)
	if t.tex == nil {
		return
	}
	px, py := p.px(x)+float64(t.left), p.py(y)+float64(t.top)
	w, h := float64(t.tex.W), float64(t.tex.H)
	if px+w <= p.clip[0] || px >= p.clip[2] || py+h <= p.clip[1] || py >= p.clip[3] {
		return
	}
	p.pixels(gpu.Image, px, py, w, h, [4]float32{1, 1, 1, 1}, t.tex, 0)
}

// within has what f draws not show outside of r.
func (p *painter) within(r Rect, f func()) {
	was := p.clip
	p.clip = [4]float64{max(was[0], p.px(r.X)), max(was[1], p.py(r.Y)), min(was[2], p.px(r.X+r.W)), min(was[3], p.py(r.Y+r.H))}
	if p.clip[0] < p.clip[2] && p.clip[1] < p.clip[3] {
		f()
	}
	p.clip = was
}

// layer has what f draws, which is all in r, become one picture. That is
// shown with some transparency, transformed by m about where it is, and with
// the corners of r rounded.
func (p *painter) layer(r Rect, alpha float64, m matrix, radius float64, f func()) {
	if alpha <= 0 {
		return
	}
	const most = 8192
	x0, y0 := math.Floor((r.X+p.dx)*p.scale+0.001), math.Floor((r.Y+p.dy)*p.scale+0.001)
	x1, y1 := math.Ceil((r.X+r.W+p.dx)*p.scale-0.001), math.Ceil((r.Y+r.H+p.dy)*p.scale-0.001)
	if radius > 0 { // r is what is seen, so it has to be as sharp as when filled
		x0, y0 = math.Round((r.X+p.dx)*p.scale), math.Round((r.Y+p.dy)*p.scale)
		x1, y1 = math.Round((r.X+r.W+p.dx)*p.scale), math.Round((r.Y+r.H+p.dy)*p.scale)
	}
	still := m == identity
	if still && radius == 0 {
		// Only what is seen of it.
		ox, oy := float64(p.to.offX), float64(p.to.offY)
		x0, y0 = max(x0, p.clip[0]+ox), max(y0, p.clip[1]+oy)
		x1, y1 = min(x1, p.clip[2]+ox), min(y1, p.clip[3]+oy)
	}
	w, h := min(x1-x0, most), min(y1-y0, most)
	if w <= 0 || h <= 0 {
		return
	}
	if still && (x1-float64(p.to.offX) <= p.clip[0] || x0-float64(p.to.offX) >= p.clip[2] ||
		y1-float64(p.to.offY) <= p.clip[1] || y0-float64(p.to.offY) >= p.clip[3]) {
		return
	}
	outer, clip := p.to, p.clip
	p.to = &target{w: int(w), h: int(h), offX: int(x0), offY: int(y0)}
	p.clip = [4]float64{0, 0, w, h}
	f()
	inner := p.to
	p.to, p.clip = outer, clip
	if len(inner.draws) == 0 {
		return
	}
	p.f.Passes = append(p.f.Passes, gpu.Pass{W: inner.w, H: inner.h, Draws: inner.draws})
	a := float32(alpha)
	q := p.pixels(gpu.Image, x0-float64(outer.offX), y0-float64(outer.offY), w, h, [4]float32{a, a, a, a}, nil, len(p.f.Passes))
	q.Radius = float32(radius * p.scale)
	if !still {
		// m is in units, from the view's own top left corner.
		ex, ey := m.e*p.scale, m.f*p.scale
		cx, cy := p.dx*p.scale-float64(outer.offX), p.dy*p.scale-float64(outer.offY)
		at := func(x, y float64) (float64, float64) {
			x, y = x-cx, y-cy
			return m.a*x + m.c*y + ex + cx, m.b*x + m.d*y + ey + cy
		}
		x, y := at(float64(q.X), float64(q.Y))
		ux, uy := m.a*w, m.b*w
		vx, vy := m.c*h, m.d*h
		q.X, q.Y, q.UX, q.UY, q.VX, q.VY = float32(x), float32(y), float32(ux), float32(uy), float32(vx), float32(vy)
	}
}

// ---- views ------------------------------------------------------------------------------

// kids draws what is in v.
func (p *painter) kids(v *view) {
	if len(v.kids) == 0 {
		return
	}
	v.kids = slices.DeleteFunc(v.kids, func(k *view) bool {
		return !k.leaving.IsZero() && !p.now.Before(k.leaving)
	})
	for _, k := range v.kids {
		if !k.leaving.IsZero() {
			p.h.animating = true
		}
		if g := p.h.lifted; g != nil && g.v == k {
			continue // drawn over everything else
		}
		p.view(k, p.h.seen(k, p.now))
	}
}

// lifted draws the view being dragged, where the mouse is.
func (p *painter) lifted(g *gesture) {
	v := g.v
	if v.slot < 0 {
		return
	}
	at := v.current(p.now)
	x, y := g.dragged()
	at.x, at.y = x, y
	at.pose.x, at.pose.y = 0, 0
	at.pose.scale *= 1.03
	shadow := v.shadow
	v.shadow = 24
	p.view(v, at)
	v.shadow = shadow
}

// extent returns the space v and all in it take up, relative to v.
func (h *Host) extent(v *view, at place, now time.Time) Rect {
	r := Rect{0, 0, at.w, at.h}
	if v.shadow > 0 {
		r = Rect{-v.shadow * 1.5, -v.shadow * 1.2, at.w + v.shadow*3, at.h + v.shadow*3.1}
	}
	if v.clips() {
		return r
	}
	for _, k := range v.kids {
		s := h.seen(k, now)
		b := s.matrix().box(h.extent(k, s, now))
		x1, y1 := max(r.X+r.W, b.X+b.W), max(r.Y+r.H, b.Y+b.H)
		r.X, r.Y = min(r.X, b.X), min(r.Y, b.Y)
		r.W, r.H = x1-r.X, y1-r.Y
	}
	return r
}

// view draws v, seen to be at a place in its parent.
func (p *painter) view(v *view, at place) {
	if v.moving() {
		p.h.animating = true
	}
	alpha := at.pose.alpha
	if v.kind == kindView && p.h.pointers.pressing(v) {
		alpha *= 0.7
	}
	switch v.kind {
	case kindButton, kindField, kindArea, kindDate, kindSlider:
		if v.state&stateDisabled != 0 {
			alpha *= 0.45
		}
	}
	dx, dy := p.dx, p.dy
	p.dx, p.dy = dx+at.x+at.pose.x, dy+at.y+at.pose.y
	defer func() { p.dx, p.dy = dx, dy }()
	if len(v.kids) == 0 || v.clips() {
		if s := v.shadow * 1.5; at.pose.scale == 1 && at.pose.turn == 0 && p.hidden(Rect{-s, -s, at.w + 2*s, at.h + 2*s}) {
			return
		}
	}
	if at.pose.scale == 1 && at.pose.turn == 0 {
		if alpha == 1 {
			p.inside(v, at)
		} else {
			p.layer(p.h.extent(v, at, p.now), alpha, identity, 0, func() { p.inside(v, at) })
		}
		return
	}
	turned := place{w: at.w, h: at.h, pose: pose{scale: at.pose.scale, turn: at.pose.turn}}
	p.layer(p.h.extent(v, at, p.now), alpha, turned.matrix(), 0, func() { p.inside(v, at) })
}

// inside draws v at the painter's place.
func (p *painter) inside(v *view, at place) {
	box := Rect{0, 0, at.w, at.h}
	switch v.kind {
	case kindGroup:
		p.kids(v)
	case kindClip:
		p.within(box, func() { p.kids(v) })
	case kindScroll:
		p.scroller(v, box)
	case kindView:
		p.cast(box, v.radius, v.shadow)
		p.fill(box, v.radius, at.fill)
		switch {
		case v.state&stateClip == 0:
			p.kids(v)
		case v.radius > 0 && len(v.kids) > 0:
			p.layer(box, 1, identity, v.radius, func() { p.kids(v) })
		default:
			p.within(box, func() { p.kids(v) })
		}
		p.line(box, v.radius, 1, v.fill[3])
		if p.h.rings(v) {
			p.line(box, v.radius, 2, p.h.contrast())
		}
	case kindBox:
		p.fill(box, 0, v.ink)
	case kindText:
		if f := p.h.fonts[v.font]; f != nil {
			p.cut(v, box, func() { p.text(v.font, v.text, 0, f.baseline(at.h), v.ink) })
		}
	case kindIcon:
		p.cut(v, box, func() { p.icon(v.icon, box, v.ink) })
	case kindButton:
		p.button(v, box)
	case kindField, kindArea:
		p.field(v, box)
	case kindDate:
		p.date(v, box)
	case kindSlider:
		p.slider(v, box)
	case kindImage:
		if s, ok := p.h.surface[v.image]; ok && v.url == "" {
			p.models(s, box, v.radius)
		} else if pic := p.h.picture(v); pic != nil {
			p.picture(pic, box, v.radius, v.fit)
		}
	case kindZoom:
		p.zoomed(v, box)
	}
}

// cut draws text or an icon less what is cut off its edges.
func (p *painter) cut(v *view, box Rect, f func()) {
	if v.clip == [4]float64{} {
		f()
		return
	}
	c := v.clip
	p.within(Rect{c[0], c[1], box.W - c[0] - c[2], box.H - c[1] - c[3]}, f)
}

// contrast returns the color of what has to stand out from the background.
func (h *Host) contrast() microui.Color {
	if int(h.bg.R)*3+int(h.bg.G)*6+int(h.bg.B) > 1275 {
		return microui.Hex(0x000000)
	}
	return microui.Hex(0xffffff)
}

// rings reports whether v is to show that it has the focus.
func (h *Host) rings(v *view) bool { return h.focus == v && h.ring && h.active }

const quick = 120 * time.Millisecond

func (p *painter) button(v *view, box Rect) {
	h := p.h
	s := h.style(v)
	over, down := h.pointers.over == v && v.state&stateDisabled == 0, h.pointers.pressing(v)
	fill := s.fill[0]
	took := quick
	switch {
	case down:
		fill, took = s.fill[2], 0
	case over:
		fill = s.fill[1]
	}
	c, moving := v.tint.at(p.now, fill, took)
	h.animating = h.animating || moving
	in := box
	if down && !s.platform {
		in = Rect{box.W * 0.01, box.H * 0.01, box.W * 0.98, box.H * 0.98}
	}
	p.fill(in, s.radius, c)
	p.line(in, s.radius, 1, s.fill[3])

	f := h.fonts[s.font]
	if f == nil {
		return
	}
	size := f.spec.Size * 1.1
	text := clean(v.text)
	width := h.p.TextWidth(s.font, text)
	busy := v.state&stateLoading != 0
	total := width
	if busy {
		total += size
		if text != "" {
			total += 8
		}
	}
	x := v.pad
	switch {
	case v.state&stateCenter != 0:
		x = max((box.W-total)/2, 0)
	case v.state&stateRight != 0:
		x = box.W - v.pad - total
	}
	p.within(box, func() {
		if busy {
			p.spinner(Rect{x, (box.H - size) / 2, size, size}, s.ink)
			x += size + 8
		}
		p.text(s.font, text, x, f.baseline(box.H), s.ink)
	})
	if h.rings(v) {
		p.line(Rect{2, 2, box.W - 4, box.H - 4}, max(s.radius-2, 0), 2, s.ink)
	}
}

// spinner draws something turning.
func (p *painter) spinner(r Rect, ink microui.Color) {
	p.h.animating = true
	turn := 800 * time.Millisecond
	if p.h.look.Calm {
		turn = 3 * time.Second
	}
	t := float64(p.now.UnixNano()%int64(turn)) / float64(turn)
	size := int(math.Ceil(r.W * p.scale))
	m := p.h.mask(maskKey{id: spinnerMask, size: size}, func() []byte { return drawArc(size, 2*p.scale) })
	q := p.pixels(gpu.Image, 0, 0, float64(size), float64(size), premultiply(ink, 1), m, 0)
	sin, cos := math.Sincos(t * 2 * math.Pi)
	half := float64(size) / 2
	cx, cy := p.px(r.X+r.W/2), p.py(r.Y+r.H/2)
	q.X, q.Y = float32(cx-half*cos+half*sin), float32(cy-half*sin-half*cos)
	q.UX, q.UY = float32(float64(size)*cos), float32(float64(size)*sin)
	q.VX, q.VY = float32(-float64(size)*sin), float32(float64(size)*cos)
}

// icon draws an icon in the middle of r.
func (p *painter) icon(id int32, r Rect, ink microui.Color) {
	ic := p.h.icons[id]
	if ic == nil || p.hidden(r) {
		return
	}
	side := min(r.W, r.H)
	size := int(math.Round(side * p.scale))
	if size <= 0 {
		return
	}
	m := p.h.mask(maskKey{id: id, size: size}, func() []byte { return ic.draw(size) })
	x, y := p.px(r.X+(r.W-side)/2), p.py(r.Y+(r.H-side)/2)
	p.pixels(gpu.Image, x, y, float64(size), float64(size), premultiply(ink, 1), m, 0)
}

func (p *painter) slider(v *view, box Rect) {
	s := p.h.style(v)
	const track, knob = 4.0, 18.0
	y := box.H / 2
	x := knob/2 + (box.W-knob)*min(max(v.value, 0), 1)
	accent := v.accent[0]
	if s.platform {
		accent = s.accent
	}
	p.fill(Rect{knob / 2, y - track/2, box.W - knob, track}, track/2, s.fill[2])
	p.fill(Rect{knob / 2, y - track/2, x - knob/2, track}, track/2, accent)
	size := knob
	if p.h.pointers.captured(v) {
		size = knob + 2
	}
	dot := Rect{x - size/2, y - size/2, size, size}
	p.cast(dot, size/2, 4)
	p.fill(dot, size/2, accent)
	if p.h.rings(v) {
		p.line(Rect{dot.X - 3, dot.Y - 3, size + 6, size + 6}, size/2+3, 2, p.h.contrast())
	}
}

// Scrollbars float over the content, and show while the mouse is over it and
// for a moment after it was scrolled.
const (
	barWidth = 6.0
	barInset = 2.0
	barTime  = 800 * time.Millisecond
)

// bars returns where the thumbs of a scroller's bars are, if it has any.
func (v *view) bars(w, h float64) (down, across Rect) {
	mx, my := v.limit()
	size := func(room, content float64) float64 { return max(room*room/content, 28) }
	if my > 0 && h > 40 {
		room := h - 2*barInset
		n := size(room, v.contentH)
		down = Rect{w - barWidth - barInset, barInset + (room-n)*min(max(v.scrollY/my, 0), 1), barWidth, n}
	}
	if mx > 0 && w > 40 {
		room := w - 2*barInset
		n := size(room, v.contentW)
		across = Rect{barInset + (room-n)*min(max(v.scrollX/mx, 0), 1), h - barWidth - barInset, n, barWidth}
	}
	return down, across
}

func (p *painter) scroller(v *view, box Rect) {
	if h := p.h; !v.held && h.pointers.pan.v != v {
		mx, my := v.limit()
		v.scrollX, v.scrollY = min(max(v.scrollX, 0), mx), min(max(v.scrollY, 0), my)
	}
	p.within(box, func() {
		dx, dy := p.dx, p.dy
		p.dx -= v.scrollX
		p.dy -= v.scrollY
		p.kids(v)
		p.dx, p.dy = dx, dy
		p.bar(v, box)
	})
	if p.h.rings(v) {
		p.line(box, 0, 2, p.h.contrast())
	}
}

func (p *painter) bar(v *view, box Rect) {
	h := p.h
	down, across := v.bars(box.W, box.H)
	if down.W == 0 && across.W == 0 {
		return
	}
	c := microui.Color{R: 0x88, G: 0x88, B: 0x88}
	left := barTime - p.now.Sub(v.stirred)
	if grabbed := h.pointers.thumb.v == v; grabbed || left > 0 || h.pointers.within(v) {
		c.A = 0x88
		if grabbed {
			c.A = 0xcc
		}
		if left > 0 {
			h.wake(p.now.Add(left))
		}
	}
	c, moving := v.bar.at(p.now, c, 200*time.Millisecond)
	h.animating = h.animating || moving
	p.fill(down, barWidth/2, c)
	p.fill(across, barWidth/2, c)
}

// models draws 3D models. They are drawn twice as large as they show, which
// makes their edges smooth.
func (p *painter) models(s host.Surface, r Rect, radius float64) {
	if p.hidden(r) {
		return
	}
	x, y := p.px(r.X), p.py(r.Y)
	w, h := p.px(r.X+r.W)-x, p.py(r.Y+r.H)-y
	if w < 1 || h < 1 {
		return
	}
	k := 2.0
	for max(w, h)*k > 8192 {
		k /= 2
	}
	pass := gpu.Pass{W: int(max(w*k, 1)), H: int(max(h*k, 1)), Clear: s.Background}
	view := gpu.Camera(s.Eye, s.Target, s.FOV, float32(w/h))
	for _, m := range s.Models {
		pass.Models = append(pass.Models, gpu.Model{Mesh: m.Mesh, World: m.World, View: view.Mul(m.World)})
	}
	p.f.Passes = append(p.f.Passes, pass)
	q := p.pixels(gpu.Image, x, y, w, h, [4]float32{1, 1, 1, 1}, nil, len(p.f.Passes))
	q.Radius = float32(radius * p.scale)
}

// ---- pictures of text ------------------------------------------------------------------

type textKey struct {
	font int32
	s    string
	ink  microui.Color
}

// text is a line of text as a picture, for as long as it is on screen.
type text struct {
	tex       *gpu.Texture // or nil, if there is nothing to be seen
	left, top int
	used      int
}

// glyphs returns the picture of s.
func (h *Host) glyphs(font int32, s string, ink microui.Color, scale float64) *text {
	k := textKey{font, s, ink}
	t := h.texts[k]
	if t == nil {
		g := h.p.DrawText(font, s, ink, scale)
		t = &text{left: g.Left, top: g.Top}
		if g.W > 0 && g.H > 0 {
			t.tex = &gpu.Texture{ID: gpu.NewID(), W: g.W, H: g.H, Pix: g.Pix}
		}
		h.texts[k] = t
	}
	t.used = h.painted
	return t
}

// maskKey is what the picture of an icon depends on. It is white, and gets
// its color as it is drawn.
type maskKey struct {
	id   int32
	size int
}

const spinnerMask = -1

type mask struct {
	tex  *gpu.Texture
	used int
}

func (h *Host) mask(k maskKey, draw func() []byte) *gpu.Texture {
	m := h.masks[k]
	if m == nil {
		cover := draw()
		pix := make([]byte, len(cover)*4)
		for i, c := range cover {
			pix[i*4], pix[i*4+1], pix[i*4+2], pix[i*4+3] = c, c, c, c
		}
		m = &mask{tex: &gpu.Texture{ID: gpu.NewID(), W: k.size, H: k.size, Pix: pix}}
		h.masks[k] = m
	}
	m.used = h.painted
	return m.tex
}

// forget lets go of pictures that have not been drawn for a while.
func (h *Host) forget() {
	const keep = 240
	if h.painted%keep != 0 {
		return
	}
	for k, t := range h.texts {
		if h.painted-t.used > keep {
			delete(h.texts, k)
		}
	}
	for k, m := range h.masks {
		if h.painted-m.used > keep {
			delete(h.masks, k)
		}
	}
}
