package microui

import (
	"iter"
	"time"
	"unsafe"
)

// This file holds controls made of views: they look and behave the same on
// every platform, and are animated by those that can.

// quick is how long small controls take to change.
const quick = 180 * time.Millisecond

// part draws a piece of a control: a view at r, with nothing in it.
func (c *Context) part(id ID, name string, r Rect, v View) {
	v.Padding = -1
	c.beginView(hashString(id, name), r, &v)
	c.placeView(r)
}

// Switch draws a switch with a label, bound to on. The result is Changed when
// the user flips it. on must persist across frames: its address is the
// control's identity.
func (c *Context) Switch(label string, on *bool) Result {
	id, r := c.idFromPtr(unsafe.Pointer(on)), c.LayoutNext()
	st := c.Style
	res, skipped := c.toggle(id, r, label, RoleSwitch, on)
	if skipped {
		c.lastID = id
		return res
	}

	h := max(r.H*6/10, 1)
	w := max(h*9/5, 4)
	track := Rect{X: r.X + r.W - w, Y: r.Y + (r.H-h)/2, W: w, H: h}
	inset := h / 9
	knob := Rect{X: track.X + inset, Y: track.Y + inset, H: h - inset*2}
	knob.W = max(knob.H, 2)
	fill := st.Colors[ColorBaseFocus]
	if *on {
		fill = st.Colors[ColorButtonHover]
		knob.X = track.X + track.W - inset - knob.W
	}
	motion := Motion{Change: true, Duration: quick}
	c.part(id, "!track", track, View{Fill: fill, Radius: h, Motion: motion})
	c.part(id, "!knob", knob, View{Fill: Hex(0xffffff), Shadow: 3, Radius: h, Motion: motion})
	label = c.ellipsis(label, max(track.X-r.X-st.Padding, 0))
	c.drawInk(label, Rect{X: r.X, Y: r.Y, W: r.W - w, H: r.H})
	c.placeView(r)
	c.lastID = id
	return res
}

// toggle begins a control of any kind that is on or off, and handles its
// being pressed. If it is out of sight it is not begun, and it reports that
// it was skipped.
func (c *Context) toggle(id ID, r Rect, label string, role Role, on *bool) (res Result, skipped bool) {
	v := View{Pressable: true, Padding: -1, Role: role, Selected: *on, Label: label}
	in, skipped := c.skipView(id, r, &v)
	if !skipped {
		in = c.beginView(id, r, &v)
	}
	if in.Submitted() {
		*on = !*on
		res = ResChange
		c.RequestFrame()
	}
	return res, skipped
}

// drawInk draws text at the left of r, with no padding.
func (c *Context) drawInk(s string, r Rect) {
	th := c.TextHeight(c.Style.Font)
	c.DrawText(c.Style.Font, s, Vec2{X: r.X, Y: r.Y + (r.H-th)/2}, c.Style.Colors[ColorText])
}

// viewCheckbox is a Checkbox made of views.
func (c *Context) viewCheckbox(id ID, r Rect, label string, on *bool) Result {
	st := c.Style
	res, skipped := c.toggle(id, r, label, RoleCheckbox, on)
	if skipped {
		c.lastID = id
		return res
	}
	size := max(st.IconSize, 1)
	box := Rect{X: r.X, Y: r.Y + (r.H-size)/2, W: size, H: size}
	v := View{Radius: size / 4, Motion: Motion{Change: true, Duration: quick}, Fill: st.Colors[ColorBaseFocus]}
	if *on {
		v.Fill = st.Colors[ColorButtonHover]
	}
	c.part(id, "!box", box, v)
	if *on {
		c.DrawIcon(IconCheck, box, Hex(0xffffff))
	}
	c.drawInk(c.ellipsis(label, r.W-size-st.Padding), Rect{X: r.X + size + st.Padding, Y: r.Y, W: r.W - size - st.Padding, H: r.H})
	c.placeView(r)
	c.lastID = id
	return res
}

// Radio draws one of a group of choices: it is on while *choice is value, and
// pressing it makes it so. The result is Changed then.
//
//	ctx.Radio("Small", &app.size, small)
//	ctx.Radio("Large", &app.size, large)
func (c *Context) Radio[T comparable](label string, choice *T, value T) Result {
	id := hashString(c.idFromPtr(unsafe.Pointer(choice)), label)
	r := c.LayoutNext()
	st := c.Style
	on := *choice == value
	was := on
	_, skipped := c.toggle(id, r, label, RoleCheckbox, &on)
	res := Result(0)
	if on && !was {
		*choice = value
		res = ResChange
	}
	if skipped {
		c.lastID = id
		return res
	}
	on = *choice == value
	if c.Widgets.Has(WidgetView) {
		size := max(st.IconSize, 1)
		ring := Rect{X: r.X, Y: r.Y + (r.H-size)/2, W: size, H: size}
		motion := Motion{Change: true, Duration: quick}
		c.part(id, "!ring", ring, View{Radius: size, Fill: st.Colors[ColorBaseFocus], Motion: motion})
		dot := View{Radius: size, Fill: st.Colors[ColorButtonHover], Motion: motion, Scale: 0.01, Fade: 1}
		if on {
			dot.Scale, dot.Fade = 1, 0
		}
		c.part(id, "!dot", ring.Expand(-size/5), dot)
		c.drawInk(c.ellipsis(label, r.W-size-st.Padding), Rect{X: r.X + size + st.Padding, Y: r.Y, W: r.W, H: r.H})
	} else {
		mark := "( ) "
		if on {
			mark = "(*) "
		}
		w := c.TextWidth(st.Font, mark)
		c.drawInk(mark, r)
		c.drawInk(label, Rect{X: r.X + w, Y: r.Y, W: r.W - w, H: r.H})
	}
	c.placeView(r)
	c.lastID = id
	return res
}

// Segments draws a row of choices, of which *selected is selected. The result
// is Changed when the user selects another. selected must persist across
// frames.
func (c *Context) Segments(selected *int, labels ...string) Result {
	id, r := c.idFromPtr(unsafe.Pointer(selected)), c.LayoutNext()
	if len(labels) == 0 {
		return 0
	}
	st := c.Style
	var res Result
	c.beginView(id, r, &View{Fill: st.Colors[ColorBase], Radius: st.Radius, Padding: -1})
	inset := r.H / 16
	cell := func(i int) Rect {
		x0, x1 := r.W*i/len(labels), r.W*(i+1)/len(labels)
		return Rect{X: r.X + x0, Y: r.Y, W: x1 - x0, H: r.H}.Expand(-inset)
	}
	if i := *selected; i >= 0 && i < len(labels) {
		c.part(id, "!pill", cell(i), View{
			Fill: st.Colors[ColorButton], Radius: max(st.Radius-inset, 0),
			Motion: Motion{Change: true, Duration: quick},
		})
	}
	for i, label := range labels {
		v := View{Pressable: true, Padding: -1, Role: RoleTab, Selected: i == *selected, Label: label}
		at := cell(i)
		if c.beginView(hashUint64(id, uint64(i)), at, &v).Submitted() && i != *selected {
			*selected = i
			res = ResChange
			c.RequestFrame()
		}
		c.DrawControlText(c.ellipsis(label, at.W), at, ColorText, OptAlignCenter)
		c.placeView(at)
	}
	c.placeView(r)
	c.lastID = id
	return res
}

// Progress draws a bar of which value, from 0 to 1, is done.
func (c *Context) Progress(value float64) {
	r := c.LayoutNext()
	st := c.Style
	value = min(max(value, 0), 1)
	h := max(min(r.H/6, 8), 1)
	bar := Rect{X: r.X, Y: r.Y + (r.H-h)/2, W: r.W, H: h}
	done := bar
	done.W = int(float64(bar.W)*value + 0.5)
	// Where it is among its siblings is all that tells it apart.
	id := hashUint64(c.idSeed(), uint64(r.Y-c.getLayout().body.Y)<<32|uint64(uint32(r.X)))
	c.part(id, "!bar", bar, View{Fill: st.Colors[ColorBaseFocus], Radius: h, Role: RoleImage, Label: formatNumber(c, id, int(value*100+0.5), "%d%%")})
	c.part(id, "!done", done, View{Fill: st.Colors[ColorButtonHover], Radius: h, Motion: Motion{Change: true}})
}

// Spinner draws something turning, for work that takes who knows how long.
func (c *Context) Spinner() {
	c.ButtonEx("", 0, OptLoading|OptNoFrame|OptAlignCenter)
}

// Divider draws a line across the layout.
func (c *Context) Divider() {
	c.layoutRowSingle(-1, 1)
	c.DrawRect(c.LayoutNext(), c.Style.Colors[ColorText].WithAlpha(30))
	c.layoutRowSingle(-1, 0)
}

// Select draws a field showing options[*selected], which opens a menu of them
// all. The result is Changed when the user selects another. selected must
// persist across frames.
func (c *Context) Select(selected *int, options ...string) Result {
	id, r := c.idFromPtr(unsafe.Pointer(selected)), c.LayoutNext()
	st := c.Style
	text := ""
	if i := *selected; i >= 0 && i < len(options) {
		text = options[i]
	}
	open := c.opens[id]
	if open == nil {
		if c.opens == nil {
			c.opens = map[ID]*bool{}
		}
		open = new(bool)
		c.opens[id] = open
	}
	v := View{Fill: st.Colors[ColorBase], Border: st.Colors[ColorBorder], Radius: st.Radius, Padding: -1, Pressable: true, Label: text, Role: RoleButton}
	if c.beginView(id, r, &v).Submitted() {
		*open = true
		c.RequestFrame()
	}
	arrow := max(min(st.IconSize, r.H), 1)
	c.drawInk(c.ellipsis(text, r.W-arrow-st.Padding*3), Rect{X: r.X + st.Padding, Y: r.Y, W: r.W, H: r.H})
	c.DrawIcon(IconDown, Rect{X: r.X + r.W - st.Padding - arrow, Y: r.Y + (r.H-arrow)/2, W: arrow, H: arrow}, st.Colors[ColorText])
	c.placeView(r)

	var res Result
	c.idStack = append(c.idStack, id)
	if c.BeginMenu("!options", open, r).Active() {
		for i, o := range options {
			icon := Icon(0)
			if i == *selected {
				icon = IconCheck
			}
			c.PushID(i)
			if c.MenuItem(o, icon).Submitted() && i != *selected {
				*selected = i
				res = ResChange
			}
			c.PopID()
		}
		c.EndMenu()
	}
	c.PopID()
	c.lastID = id
	return res
}

// BeginCard begins a view that looks like a card. Always call EndCard.
func (c *Context) BeginCard(name string) {
	c.layoutRowSingle(-1, 1)
	c.BeginView(name, View{Fill: c.Style.Colors[ColorBase], Border: c.Style.Colors[ColorBorder], Radius: c.Style.Radius})
}

// EndCard ends a card begun with BeginCard.
func (c *Context) EndCard() {
	c.EndView()
	c.layoutRowSingle(-1, 0)
}

// ListRow draws a row of a list: an icon if not 0, a title, perhaps a detail
// at the right, and an arrow if it leads somewhere. The result is Submitted
// when it is pressed. title is the row's identity; scope repeated ones with
// PushID.
func (c *Context) ListRow(title, detail string, icon Icon, leads bool) Result {
	id := c.getIDString(title)
	c.layoutRowSingle(-1, 0)
	r := c.LayoutNext()
	st := c.Style
	// Without a label of its own, it is called what is written in it.
	v := View{Fill: st.Colors[ColorBase], Radius: st.Radius, Pressable: true, Padding: -1, Role: RoleButton}
	if res, skipped := c.skipView(id, r, &v); skipped {
		c.lastID = id
		return res
	}
	res := c.beginView(id, r, &v)

	size := max(st.IconSize, 1)
	in := Rect{X: r.X + st.Padding, Y: r.Y, W: max(r.W-st.Padding*2, 0), H: r.H}
	place := func(x int) Rect { return Rect{X: x, Y: r.Y + (r.H-size)/2, W: size, H: size} }
	ink := st.Colors[ColorText]
	if icon != 0 {
		c.DrawIcon(icon, place(in.X), ink)
		in.X += size + st.Padding
		in.W -= size + st.Padding
	}
	faint := ink.Lerp(v.Fill, 0.4)
	if leads {
		c.DrawIcon(IconForward, place(in.X+in.W-size), faint)
		in.W -= size + st.Spacing
	}
	if detail != "" {
		detail = c.ellipsis(detail, in.W/2)
		w, th := c.TextWidth(st.Font, detail), c.TextHeight(st.Font)
		c.DrawText(st.Font, detail, Vec2{X: in.X + in.W - w, Y: r.Y + (r.H-th)/2}, faint)
		in.W -= w + st.Spacing
	}
	c.drawInk(c.ellipsis(title, in.W), in)
	c.placeView(r)
	c.lastID = id
	return res
}

// Rows iterates over the rows of a long list, each height tall (0 is the
// default), skipping those out of sight at no cost: a million rows are as fast
// as ten. Each starts as one full-width cell.
//
//	for i := range ctx.Rows(len(app.items), 0) {
//	    ctx.PushID(i)
//	    if ctx.ListRow(app.items[i].Name, "", 0, true).Submitted() { ... }
//	    ctx.PopID()
//	}
func (c *Context) Rows(n, height int) iter.Seq[int] {
	return func(yield func(int) bool) {
		if n <= 0 {
			return
		}
		st := c.Style
		if height <= 0 {
			height = st.Size.Y + st.Padding*2
		}
		step := height + st.Spacing
		l := c.getLayout()
		top := l.nextRow + l.body.Y // of the first row, where it is drawn
		cr := c.GetClipRect()
		from := clampI((cr.Y-top)/step-1, 0, n)
		to := clampI((cr.Y+cr.H-top)/step+2, from, n)
		start := l.nextRow
		for i := from; i < to; i++ {
			c.getLayout().nextRow = start + i*step
			c.layoutRowSingle(-1, height)
			if !yield(i) {
				break
			}
		}
		// Take up the room of them all.
		l = c.getLayout()
		l.nextRow = start + n*step
		l.max.Y = max(l.max.Y, top+n*step-st.Spacing)
		l.max.X = max(l.max.X, l.body.X+l.body.W)
		c.layoutRowSingle(-1, 0)
	}
}

// BeginRefresh is BeginBody for content that can be pulled down to refresh it.
// The result is Submitted when the user does so; pass busy as true until that
// is done. Always call EndRefresh.
func (c *Context) BeginRefresh(name string, below int, busy bool) Result {
	st := c.Style
	h := -1
	if below > 0 {
		h -= below + st.Spacing
	}
	c.layoutRowSingle(-1, h)
	r := c.LayoutNext()
	c.PushID(name)
	gap := st.Size.Y + st.Padding*2
	v := View{Padding: -1, Swipe: SwipeDown, Motion: Motion{Change: true}}
	if busy {
		v.Swipe = 0
		v.Offset.Y = gap
		c.LayoutSetNext(Rect{X: r.X, Y: r.Y, W: r.W, H: gap}, false)
		c.Spinner()
	}
	var res Result
	if c.beginView(c.GetID("!refresh"), r, &v).Swiped(SwipeDown) && !busy {
		res = ResSubmit
		c.RequestFrame()
	}
	c.layoutRowSingle(-1, -1)
	c.BeginPanelEx("!body", OptNoFrame)
	c.layoutRowSingle(-1, 0)
	return res
}

// EndRefresh ends what BeginRefresh began.
func (c *Context) EndRefresh() {
	c.EndPanel()
	c.endView()
	c.PopID()
}

// ---- text that does not fit ----------------------------------------------------------

// ellipsis returns s, or as much of it as fits width followed by "…".
func (c *Context) ellipsis(s string, width int) string {
	font := c.Style.Font
	if s == "" || c.TextWidth(font, s) <= width {
		return s
	}
	key := textKey{s, width, font, c.textScale}
	if cut, ok := c.cuts[key]; ok {
		return cut
	}
	// The longest prefix that fits, by bisection.
	lo, hi := 0, len([]rune(s))
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if c.TextWidth(font, s[:runeOffset(s, mid)]+"…") <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	cut := "…"
	if lo > 0 {
		cut = s[:runeOffset(s, lo)] + "…"
	}
	if c.cuts == nil || len(c.cuts) > 1024 {
		c.cuts = map[textKey]string{}
	}
	c.cuts[key] = cut
	return cut
}

// ---- layout --------------------------------------------------------------------------

// LayoutGrid begins rows of as many equal cells as fit, each at least width
// wide and height tall, so that there are more columns on wider screens. It
// returns how many.
func (c *Context) LayoutGrid(width, height int) int {
	l := c.getLayout()
	gap := c.Style.Spacing
	n := clampI((l.body.W-l.indent+gap)/max(width+gap, 1), 1, maxWidths)
	var cols [maxWidths]int
	for i := range n {
		cols[i] = Fr(1)
	}
	c.LayoutRow(cols[:n], height)
	return n
}

// LayoutCenter makes the next cell width wide, in the middle of the layout,
// and height tall.
func (c *Context) LayoutCenter(width, height int) {
	c.layoutRowSingle(-1, height)
	r := c.LayoutNext()
	width = min(width, r.W)
	c.LayoutSetNext(Rect{X: r.X + (r.W-width)/2, Y: r.Y, W: width, H: r.H}, false)
}
