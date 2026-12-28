package desk

import (
	"strconv"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/host"
)

// popup is what the window itself shows over the UI: a calendar, or a menu.
type popup interface {
	owner() *view
	paint(p *painter)
	// down handles a press, and reports whether it was inside.
	down(x, y float64) bool
	up(x, y float64)
	move(x, y float64)
	wheel(dy float64)
	key(k Key)
	cursor() Cursor
}

func (h *Host) closePopup() {
	if h.popup != nil {
		h.popup = nil
		h.refresh()
	}
}

// colors are those of popups.
type colors struct{ paper, ink, edge, hover microui.Color }

func (h *Host) colors() colors {
	if h.contrast() == microui.Hex(0xffffff) {
		return colors{microui.Hex(0x2a2d36), microui.Hex(0xf2f4f8), microui.Color{R: 255, G: 255, B: 255, A: 30}, microui.Color{R: 255, G: 255, B: 255, A: 28}}
	}
	return colors{microui.Hex(0xffffff), microui.Hex(0x14161d), microui.Color{A: 40}, microui.Color{A: 20}}
}

// uiFont returns the font for popups.
func (h *Host) uiFont() (int32, *font) {
	h.style(&view{kind: kindButton, state: statePlatform}) // defines it
	return systemFont, h.fonts[systemFont]
}

// keepIn moves r to be on the window.
func (h *Host) keepIn(r Rect) Rect {
	const gap = 6
	r.X = max(min(r.X, h.w-r.W-gap), gap)
	r.Y = max(min(r.Y, h.h-r.H-gap), gap)
	return r
}

// ---- menus ------------------------------------------------------------------------------

type item struct {
	label string
	on    bool
	do    func()
}

type menu struct {
	h     *Host
	of    *view
	r     Rect
	items []item
	at    int // the one under the mouse, or -1
	armed bool
}

const itemHeight = 28

// openMenu shows a menu at a point of the window.
func (h *Host) openMenu(of *view, x, y float64, items []item) {
	id, _ := h.uiFont()
	w := 120.0
	for _, i := range items {
		w = max(w, h.p.TextWidth(id, i.label)+40)
	}
	r := h.keepIn(Rect{x, y, w, float64(len(items))*itemHeight + 8})
	h.popup = &menu{h: h, of: of, r: r, items: items, at: -1}
}

func (m *menu) owner() *view     { return m.of }
func (m *menu) cursor() Cursor   { return Arrow }
func (m *menu) wheel(dy float64) {}

func (m *menu) find(x, y float64) int {
	if i := int((y - m.r.Y - 4) / itemHeight); m.r.contains(x, y) && y >= m.r.Y+4 && i < len(m.items) && m.items[i].on {
		return i
	}
	return -1
}

func (m *menu) move(x, y float64) { m.at = m.find(x, y) }

func (m *menu) down(x, y float64) bool {
	m.at, m.armed = m.find(x, y), true
	return m.r.contains(x, y)
}

func (m *menu) up(x, y float64) {
	if m.armed {
		m.at = m.find(x, y)
		m.choose()
	}
}

func (m *menu) choose() {
	if m.at >= 0 {
		m.h.closePopup()
		m.items[m.at].do()
	}
}

func (m *menu) key(k Key) {
	by := 0
	switch k {
	case KeyUp:
		by = -1
	case KeyDown:
		by = 1
	case KeyEnter, KeySpace:
		m.choose()
	}
	if by == 0 {
		return
	}
	n := len(m.items)
	at := m.at
	if at < 0 && by < 0 {
		at = 0
	}
	for range n {
		if at = (at + by + n) % n; m.items[at].on {
			m.at = at
			return
		}
	}
}

func (p *painter) card(r Rect) colors {
	c := p.h.colors()
	p.cast(r, 8, 20)
	p.fill(r, 8, c.paper)
	p.line(r, 8, 1, c.edge)
	return c
}

func (m *menu) paint(p *painter) {
	id, f := m.h.uiFont()
	c := p.card(m.r)
	for i, it := range m.items {
		r := Rect{m.r.X + 4, m.r.Y + 4 + float64(i)*itemHeight, m.r.W - 8, itemHeight}
		if i == m.at {
			p.fill(r, 5, c.hover)
		}
		ink := c.ink
		if !it.on {
			ink.A = 100
		}
		p.text(id, it.label, r.X+12, r.Y+f.baseline(r.H), ink)
	}
}

// ---- calendars ---------------------------------------------------------------------------

const isoDate = "2006-01-02"

// calendar is for picking a date.
type calendar struct {
	v     *view
	h     *Host
	r     Rect
	day   time.Time // the one selected
	month time.Time // the first of the one shown
	mx    float64   // where the mouse is
	my    float64
	armed bool
}

const (
	cell   = 34.0
	header = 40.0
	names  = 24.0
	margin = 8.0
)

func (h *Host) openCalendar(v *view) {
	day, err := time.Parse(isoDate, v.text)
	if err != nil {
		day = h.now()
	}
	at := h.bounds(v)
	c := &calendar{v: v, h: h, day: day, mx: -1, my: -1}
	c.show(day)
	r := Rect{at.X, at.Y + at.H + 4, 7*cell + 2*margin, header + names + 6*cell + 2*margin}
	if r.Y+r.H > h.h-6 && at.Y-4-r.H > 0 {
		r.Y = at.Y - 4 - r.H
	}
	c.r = h.keepIn(r)
	h.popup = c
	h.refresh()
}

func (c *calendar) show(day time.Time) {
	c.month = time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func (c *calendar) owner() *view { return c.v }

func (c *calendar) cursor() Cursor {
	if _, ok := c.find(c.mx, c.my); ok || c.turns(c.mx, c.my) != 0 {
		return Hand
	}
	return Arrow
}

// first returns the day in the top left corner, a Sunday.
func (c *calendar) first() time.Time { return c.month.AddDate(0, 0, -int(c.month.Weekday())) }

func (c *calendar) cellAt(i int) Rect {
	return Rect{c.r.X + margin + float64(i%7)*cell, c.r.Y + margin + header + names + float64(i/7)*cell, cell, cell}
}

func (c *calendar) find(x, y float64) (time.Time, bool) {
	for i := range 42 {
		if c.cellAt(i).contains(x, y) {
			return c.first().AddDate(0, 0, i), true
		}
	}
	return time.Time{}, false
}

func (c *calendar) arrows() (back, on Rect) {
	y := c.r.Y + margin + 4
	return Rect{c.r.X + margin, y, 32, 32}, Rect{c.r.X + c.r.W - margin - 32, y, 32, 32}
}

// turns returns by how many months a press there goes on.
func (c *calendar) turns(x, y float64) int {
	back, on := c.arrows()
	switch {
	case back.contains(x, y):
		return -1
	case on.contains(x, y):
		return 1
	}
	return 0
}

func (c *calendar) move(x, y float64) { c.mx, c.my = x, y }

func (c *calendar) down(x, y float64) bool {
	c.mx, c.my, c.armed = x, y, true
	return c.r.contains(x, y)
}

func (c *calendar) up(x, y float64) {
	c.mx, c.my = x, y
	if !c.armed {
		return
	}
	c.armed = false
	if n := c.turns(x, y); n != 0 {
		c.month = c.month.AddDate(0, n, 0)
		c.h.refresh()
	} else if d, ok := c.find(x, y); ok {
		c.pick(d)
	}
}

func (c *calendar) wheel(dy float64) {
	if dy > 0 {
		c.month = c.month.AddDate(0, 1, 0)
	} else if dy < 0 {
		c.month = c.month.AddDate(0, -1, 0)
	}
}

func (c *calendar) key(k Key) {
	switch k {
	case KeyLeft:
		c.day = c.day.AddDate(0, 0, -1)
	case KeyRight:
		c.day = c.day.AddDate(0, 0, 1)
	case KeyUp:
		c.day = c.day.AddDate(0, 0, -7)
	case KeyDown:
		c.day = c.day.AddDate(0, 0, 7)
	case KeyPageUp, KeyPageDown:
		by := 1
		if k == KeyPageUp {
			by = -1
		}
		// The last of a month stays the last of a shorter one.
		first := time.Date(c.day.Year(), c.day.Month()+time.Month(by), 1, 0, 0, 0, 0, time.UTC)
		last := first.AddDate(0, 1, -1).Day()
		c.day = first.AddDate(0, 0, min(c.day.Day(), last)-1)
	case KeyEnter, KeySpace:
		c.pick(c.day)
		return
	default:
		return
	}
	c.show(c.day)
}

func (c *calendar) pick(d time.Time) {
	c.h.closePopup()
	if s := d.Format(isoDate); c.v.slot >= 0 && s != c.v.text {
		c.v.text = s
		c.h.send(host.Event{Kind: host.Edit, Slot: c.v.slot, Text: s})
	}
}

func (c *calendar) paint(p *painter) {
	id, f := c.h.uiFont()
	look := p.card(c.r)
	accent := c.v.accent[0]
	if accent.A == 0 {
		accent = c.h.style(&view{state: statePlatform}).accent
	}
	middle := func(s string, r Rect, ink microui.Color) {
		p.text(id, s, r.X+(r.W-c.h.p.TextWidth(id, s))/2, r.Y+f.baseline(r.H), ink)
	}
	middle(c.month.Format("January 2006"), Rect{c.r.X, c.r.Y + margin, c.r.W, header}, look.ink)
	back, on := c.arrows()
	for i, r := range []Rect{back, on} {
		if r.contains(c.mx, c.my) {
			p.fill(r, 6, look.hover)
		}
		ic := []microui.Icon{microui.IconBack, microui.IconForward}[i]
		p.builtin(ic, Rect{r.X + 6, r.Y + 6, 20, 20}, look.ink)
	}
	faint := look.ink
	faint.A = 120
	for i, s := range []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"} {
		middle(s, Rect{c.r.X + margin + float64(i)*cell, c.r.Y + margin + header, cell, names}, faint)
	}
	today := c.h.now().Format(isoDate)
	for i := range 42 {
		d, r := c.first().AddDate(0, 0, i), c.cellAt(i)
		dot := Rect{r.X + 2, r.Y + 2, r.W - 4, r.H - 4}
		ink := look.ink
		if d.Month() != c.month.Month() {
			ink = faint
		}
		switch s := d.Format(isoDate); {
		case s == c.day.Format(isoDate):
			p.fill(dot, dot.H/2, accent)
			ink = microui.Hex(0xffffff)
		case r.contains(c.mx, c.my):
			p.fill(dot, dot.H/2, look.hover)
		case s == today:
			p.line(dot, dot.H/2, 1, accent)
		}
		middle(strconv.Itoa(d.Day()), r, ink)
	}
}

// builtin draws one of microui's icons, whether or not the UI uses it.
func (p *painter) builtin(i microui.Icon, r Rect, ink microui.Color) {
	if p.h.icons[int32(i)] == nil {
		path, solid := i.Path()
		p.h.DefineIcon(int32(i), path, solid)
	}
	p.icon(int32(i), r, ink)
}

// date draws a field showing a date.
func (p *painter) date(v *view, box Rect) {
	h := p.h
	s := h.style(v)
	fill := s.fill[0]
	open := h.popup != nil && h.popup.owner() == v
	switch {
	case v.state&stateDisabled != 0:
	case open:
		fill = s.fill[2]
	case h.pointers.over == v:
		fill = s.fill[1]
	}
	c, moving := v.tint.at(p.now, fill, quick)
	h.animating = h.animating || moving
	p.fill(box, s.radius, c)
	p.line(box, s.radius, 1, s.fill[3])
	if open || h.rings(v) {
		p.line(box, s.radius, 1.5, s.accent)
	}
	f := h.fonts[s.font]
	if f == nil {
		return
	}
	const icon = 20
	pad := max(v.pad, 6)
	p.within(Rect{0, 0, box.W - pad - icon - 4, box.H}, func() { p.text(s.font, v.text, pad, f.baseline(box.H), s.ink) })
	p.builtin(microui.IconCalendar, Rect{box.W - pad - icon, (box.H - icon) / 2, icon, icon}, s.ink)
}
