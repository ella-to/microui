package microui

import (
	"time"
	"unsafe"
)

// This file is the bridge to renderers that own real platform widgets
// (UIButton, android.widget.Button, <button>, native scroll views...).
//
// A renderer announces the kinds it realizes in Context.Widgets. Those
// controls then emit one CommandWidget describing *what* the control is
// instead of the rectangles and text that draw it; everything else keeps
// emitting primitives. With Widgets unset, the default, no widget command is
// ever produced, so renderers that only draw need not know about any of this.
//
// Layout is unaffected: a widget occupies exactly the cell the drawn control
// would, so one UI lays out identically on every renderer.

// WidgetKind identifies a control a renderer can realize natively.
type WidgetKind uint8

const (
	// WidgetGroup is a window: its commands move together and do not clip.
	WidgetGroup WidgetKind = iota
	// WidgetClip is a container body that clips its commands (OptNoScroll).
	WidgetClip
	// WidgetScroll is a container body that clips and scrolls.
	WidgetScroll
	// WidgetButton is a push button.
	WidgetButton
	// WidgetTextbox is a single-line text field.
	WidgetTextbox
	// WidgetTextarea is a multi-line text field.
	WidgetTextarea
	// WidgetView is a View, with what is in it.
	WidgetView
	// WidgetImage is an Image.
	WidgetImage
	// WidgetSlider is a Slider.
	WidgetSlider
	// WidgetDate is a DatePicker; Text is the date, as in 2006-01-02.
	WidgetDate
)

// WidgetSet is a set of widget kinds.
type WidgetSet uint32

// Widgets builds a WidgetSet. WidgetScroll implies WidgetGroup and
// WidgetClip: a renderer that scrolls containers natively receives all three.
func Widgets(kinds ...WidgetKind) WidgetSet {
	var s WidgetSet
	for _, k := range kinds {
		s |= 1 << k
	}
	return s
}

// Has reports whether s contains k.
func (s WidgetSet) Has(k WidgetKind) bool { return s&(1<<k) != 0 }

// Look selects who decides what a native widget looks like.
type Look uint8

const (
	// LookThemed draws widgets from Style (colors, font, Radius), so a UI
	// looks the same on every platform. This is the default.
	LookThemed Look = iota
	// LookPlatform leaves appearance to the platform, so a UI looks at home on
	// each one. Style.Colors and Style.Font do not apply to such widgets.
	LookPlatform
)

// Widget describes one native widget for one frame. It is the payload of the
// CommandWidget* commands; see Context.WidgetOf.
type Widget struct {
	Kind WidgetKind
	ID   ID   // the control's identity: report its events under this ID
	Rect Rect // in the same space as every other command

	// Buttons and text fields
	Text     string
	Font     Font
	Look     Look
	Align    Option // OptAlignCenter, OptAlignRight, or 0 for left
	Loading  bool   // show a spinner and ignore presses
	Disabled bool   // ignore the user and look unavailable
	Ink      Color  // text
	Fill     Color  // background at rest, hovered and pressed (or focused)
	Hover    Color
	Press    Color
	Border   Color
	Radius   int
	Padding  int

	// Text fields
	Field   TextField
	Focused bool  // whether the field should have the keyboard
	Accent  Color // caret
	Select  Color // selection highlight

	// WidgetSlider: where the thumb is, from 0 to 1
	Value float32

	// WidgetImage; Text describes it
	Image *Image
	Fit   Fit
	Zoom  bool // the user can look closer; taps are reported with InputAction

	// WidgetView, complete once CommandWidgetEnd is reached
	View  View
	Shift Vec2 // how far Rect is from where what is in it was laid out

	// WidgetGroup
	Inert bool // ignore the user, along with everything inside

	// WidgetScroll, complete once CommandWidgetEnd is reached
	Content Vec2 // scrollable extent
	Scroll  Vec2 // wanted offset
}

// widgetScope is what entering a container saves for leaving it.
type widgetScope struct {
	mouse, shift Vec2
	view         Rect
}

// WidgetOf returns the widget a CommandWidget* command carries, or nil for any
// other command. It is valid until the next Begin.
func (c *Context) WidgetOf(cmd Command) *Widget {
	switch cmd.Type {
	case CommandWidget, CommandWidgetBegin, CommandWidgetEnd:
		return &c.widgets[cmd.jump]
	}
	return nil
}

// InputAction reports that the native widget id was activated (a button was
// pressed). The control with that ID is Submitted in the next frame.
func (c *Context) InputAction(id ID) { c.actions = append(c.actions, id) }

// InputEdit reports that the user edited the native text field id, which now
// holds text. The field's value follows, and its control is Changed, in the
// next frame.
func (c *Context) InputEdit(id ID, text string) {
	c.edits = append(c.edits, widgetEdit{id, text})
}

// InputSlide reports that the user moved the native slider id to value, from
// 0 to 1.
func (c *Context) InputSlide(id ID, value float32) {
	c.slides = append(c.slides, widgetSlide{id, value})
}

type widgetSlide struct {
	id    ID
	value float32
}

// InputFocus reports that the native text field id gained or lost focus.
func (c *Context) InputFocus(id ID, focused bool) {
	if focused {
		c.focus = id
	} else if c.focus == id {
		c.focus = 0
	}
}

// widgetEdit is a native text field's new value.
type widgetEdit struct {
	id   ID
	text string
}

// InputWidgetScroll reports that the native scroll container id moved to
// offset (x, y). Containers that no longer exist are ignored.
func (c *Context) InputWidgetScroll(id ID, x, y int) {
	if cnt := c.containers[id]; cnt != nil {
		cnt.Scroll = Vec2{X: x, Y: y}
		if c.swipe.open {
			c.swipe = swipeState{} // scrolling puts it back
		}
	}
}

// InputScrollbar reports how much room native scrollbars take from the
// containers they appear in: 0, the default, where they float over content.
func (c *Context) InputScrollbar(size int) { c.widgetBar = max(size, 0) }

// pushWidgetLayout lays out a container whose scrolling is native. The
// platform applies the offset and shows the scrollbars; the layout only has
// to leave room for those that take any.
func (c *Context) pushWidgetLayout(cnt *Container, body Rect, opt Option) {
	inner := body
	if bar := c.widgetBar; bar > 0 && !opt.has(OptNoScroll) {
		// Whether there are scrollbars follows from last frame's content.
		// Across, content overflows if it exceeded the width it was given
		// then: that may have been before a vertical bar narrowed this one.
		pad := c.Style.Padding * 2
		across := cnt.inner.X > 0 && cnt.ContentSize.X+pad > cnt.inner.X
		if across {
			inner.H -= bar
		}
		if cnt.ContentSize.Y+pad > inner.H {
			inner.W -= bar
		}
	}
	cnt.Body = body
	cnt.inner = Vec2{X: inner.W, Y: inner.H}
	c.pushLayout(inner.Expand(-c.Style.Padding), Vec2{})
}

// takeAction consumes a pending activation of id.
func (c *Context) takeAction(id ID) bool {
	for i, a := range c.actions {
		if a == id {
			c.actions = append(c.actions[:i], c.actions[i+1:]...)
			return true
		}
	}
	return false
}

// pushWidget appends a widget, and the command carrying it, and returns it
// for the caller to fill in. Widgets are large, so it is filled where it is
// rather than copied there. The pointer is good until the next widget.
func (c *Context) pushWidget(typ CommandType, kind WidgetKind, id ID, r Rect) *Widget {
	c.widgets = append(c.widgets, Widget{})
	i := len(c.widgets) - 1
	c.pushCommand(Command{Type: typ, Rect: r, jump: int32(i)})
	w := &c.widgets[i]
	w.Kind, w.ID, w.Rect = kind, id, r
	return w
}

// nativeScroll reports whether containers are realized by the renderer.
func (c *Context) nativeScroll() bool { return c.Widgets.Has(WidgetScroll) }

// widgetButton emits a native button occupying r.
func (c *Context) widgetButton(id ID, label string, icon Icon, r Rect, opt Option) Result {
	var res Result
	if c.takeAction(id) && !opt.has(OptNoInteract|OptLoading) {
		res = ResSubmit
	}
	if checkClipRect(r, c.GetClipRect()) == clipAll {
		return res
	}
	if icon != 0 && !opt.has(OptLoading) {
		return res | c.iconButton(id, label, icon, r, opt)
	}
	st := c.Style
	w := c.pushWidget(CommandWidget, WidgetButton, id, r)
	w.Text = label
	w.Font = st.Font
	w.Look = st.Look
	w.Align = opt & (OptAlignCenter | OptAlignRight)
	w.Loading = opt.has(OptLoading)
	w.Disabled = opt.has(OptNoInteract)
	w.Ink = st.Colors[ColorText]
	w.Radius = st.Radius
	w.Padding = st.Padding
	if !opt.has(OptNoFrame) {
		w.Fill = st.Colors[ColorButton]
		w.Hover = st.Colors[ColorButtonHover]
		w.Press = st.Colors[ColorButtonFocus]
		w.Border = st.Colors[ColorBorder]
	}
	return res
}

// widgetField emits a native text field occupying r.
//
// The platform owns the text while it is being edited, along with the caret,
// the selection and everything else about editing. It reports each edit,
// which becomes *buf; when *buf ends up being something else (the program set
// it, or the edit broke a limit), the renderer sees that they differ and
// corrects the platform's.
func (c *Context) widgetField(kind WidgetKind, buf *string, id ID, r Rect, f *TextField) Result {
	var res Result
	inert := f.Opt.has(OptNoInteract)
	for _, e := range c.edits {
		if e.id != id || inert || f.ReadOnly {
			continue
		}
		if text := f.fit(e.text, 0); text != *buf {
			*buf = text
			res |= ResChange
		}
	}
	if c.takeAction(id) && !inert {
		res |= ResSubmit
		if !f.Multiline {
			c.SetFocus(0) // unless the program moves it on; see End
		}
	}
	if c.focus == id {
		if inert {
			c.SetFocus(0)
		}
		c.updatedFocus = true
	} else if checkClipRect(r, c.GetClipRect()) == clipAll {
		return res // but a focused field stays, to go on being typed in
	}
	st := c.Style
	w := c.pushWidget(CommandWidget, kind, id, r)
	w.Text = *buf
	w.Font = st.Font
	w.Look = st.Look
	w.Align = f.Opt & (OptAlignCenter | OptAlignRight)
	w.Disabled = inert
	w.Ink = st.Colors[ColorText]
	w.Radius = st.Radius
	w.Padding = st.Padding
	w.Field = *f
	w.Accent = st.Colors[ColorButtonHover]
	w.Select = st.Colors[ColorSelection]
	if !f.Opt.has(OptNoFrame) {
		w.Fill = st.Colors[ColorBase]
		w.Hover = st.Colors[ColorBaseHover]
		w.Press = st.Colors[ColorBaseFocus]
		w.Border = st.Colors[ColorBorder]
	}
	return res
}

// pushStyled emits a native control, styled as fields are.
func (c *Context) pushStyled(kind WidgetKind, id ID, r Rect, opt Option) *Widget {
	st := c.Style
	w := c.pushWidget(CommandWidget, kind, id, r)
	w.Font, w.Look, w.Disabled = st.Font, st.Look, opt.has(OptNoInteract)
	w.Ink, w.Fill, w.Hover = st.Colors[ColorText], st.Colors[ColorBase], st.Colors[ColorBaseHover]
	w.Press, w.Border, w.Radius, w.Padding = st.Colors[ColorBaseFocus], st.Colors[ColorBorder], st.Radius, st.Padding
	w.Accent, w.Select = st.Colors[ColorButton], st.Colors[ColorSelection]
	return w
}

// widgetSlider emits a native slider, and returns where the user put it: v
// unless it was moved.
func (c *Context) widgetSlider(id ID, r Rect, v float64, opt Option) float64 {
	for _, s := range c.slides {
		if s.id == id && !opt.has(OptNoInteract) {
			v = float64(s.value)
		}
	}
	if checkClipRect(r, c.GetClipRect()) != clipAll {
		c.pushStyled(WidgetSlider, id, r, opt).Value = float32(v)
	}
	return v
}

// DatePicker draws a field showing a date, which opens the platform's way of
// picking another. The result is Changed when the user has. date must persist
// across frames. Renderers without native widgets only show it.
func (c *Context) DatePicker(date *time.Time) Result {
	const layout = "2006-01-02"
	id, r := c.idFromPtr(unsafe.Pointer(date)), c.LayoutNext()
	var res Result
	for _, e := range c.edits {
		if t, err := time.ParseInLocation(layout, e.text, date.Location()); e.id == id && err == nil {
			y, m, d := t.Date()
			h, min, s := date.Clock()
			if t = time.Date(y, m, d, h, min, s, date.Nanosecond(), date.Location()); !t.Equal(*date) {
				*date = t
				res = ResChange
			}
		}
	}
	if !c.Widgets.Has(WidgetDate) {
		c.DrawControlFrame(id, r, ColorBase, 0)
		c.DrawControlText(date.Format(layout), r, ColorText, 0)
		return res
	}
	if checkClipRect(r, c.GetClipRect()) != clipAll {
		// Formatting is not free, and dates seldom change.
		day := int64(date.Year())*512 + int64(date.YearDay())
		text, ok := c.dates[day]
		if !ok {
			if c.dates == nil || len(c.dates) > 256 {
				c.dates = map[int64]string{}
			}
			text = date.Format(layout)
			c.dates[day] = text
		}
		c.pushStyled(WidgetDate, id, r, 0).Text = text
	}
	return res
}

// beginWidgetRoot opens the group holding a window's commands. Windows live in
// surface coordinates even when begun inside a scrolled container.
func (c *Context) beginWidgetRoot(id ID, rect Rect) {
	c.widgetScopes = append(c.widgetScopes, widgetScope{c.mousePos, c.widgetShift, c.widgetView})
	c.mousePos = c.mousePos.Sub(c.widgetShift)
	c.widgetShift = Vec2{}
	c.widgetView = unclippedRect
	c.pushWidget(CommandWidgetBegin, WidgetGroup, id, rect)
}

// beginWidgetBody opens a container's body and pushes its clip rectangle.
//
// Inside a native scroll container everything is in *content* coordinates:
// the layout ignores the scroll offset, because the platform applies it, and
// the mouse is shifted to match. The clip rectangle is the visible part grown
// by a screenful on each side, so far-off content costs no native views while
// a fling still reveals finished content rather than a blank.
func (c *Context) beginWidgetBody(cnt *Container, id ID, opt Option) {
	body := cnt.Body
	c.widgetScopes = append(c.widgetScopes, widgetScope{c.mousePos, c.widgetShift, c.widgetView})
	if opt.has(OptNoScroll) {
		c.pushWidget(CommandWidgetBegin, WidgetClip, id, body)
		cnt.widget = len(c.widgets) - 1
		c.widgetView = c.widgetView.Intersect(body)
		c.PushClipRect(body)
		return
	}
	c.pushWidget(CommandWidgetBegin, WidgetScroll, id, body)
	cnt.widget = len(c.widgets) - 1
	off := cnt.Scroll
	shift := func(r Rect) Rect { r.X += off.X; r.Y += off.Y; return r }
	c.mousePos = c.mousePos.Add(off)
	c.widgetShift = c.widgetShift.Add(off)
	c.widgetView = shift(c.widgetView.Intersect(body))
	clip := shift(body)
	if body.Intersect(c.GetClipRect()).Empty() {
		clip.W, clip.H = 0, 0 // nowhere near the screen
	} else {
		clip = Rect{X: clip.X - clip.W, Y: clip.Y - clip.H, W: clip.W * 3, H: clip.H * 3}
	}
	c.clipStack = append(c.clipStack, clip)
}

// endWidgetBody closes a body opened by beginWidgetBody, recording how large
// its content turned out to be. It must run before the layout is popped.
func (c *Context) endWidgetBody(cnt *Container) {
	w := &c.widgets[cnt.widget]
	if w.Kind == WidgetScroll {
		l, pad := c.getLayout(), c.Style.Padding
		w.Content = Vec2{X: max(l.max.X-l.body.X, 0) + pad*2, Y: max(l.max.Y-l.body.Y, 0) + pad*2}
		c.stickToEnd(cnt, max(w.Content.Y-cnt.inner.Y, 0))
		cnt.Scroll.X = clampI(cnt.Scroll.X, 0, max(w.Content.X-cnt.inner.X, 0))
		cnt.Scroll.Y = clampI(cnt.Scroll.Y, 0, max(w.Content.Y-cnt.inner.Y, 0))
		w.Scroll = cnt.Scroll
	}
	c.endWidgetScope(cnt.widget)
}

// stickToEnd scrolls a container to its end if it is to be there, and keeps
// one with OptStickBottom as far from its end as it was, given how far it can
// now be scrolled.
func (c *Context) stickToEnd(cnt *Container, limit int) {
	if cnt.toEnd {
		cnt.toEnd = false
		cnt.Scroll.Y = limit
		cnt.end, cnt.lastScroll = 0, limit
	}
	if !cnt.sticky {
		return
	}
	if cnt.started {
		// Scrolled by the user since: so that is where it should stay.
		if moved := cnt.Scroll.Y - cnt.lastScroll; moved != 0 {
			cnt.end = max(cnt.end-moved, 0)
		}
	}
	cnt.started = true
	cnt.Scroll.Y = max(limit-cnt.end, 0)
	cnt.lastScroll = cnt.Scroll.Y
}

// endWidgetScope emits the end command for widget i and restores the state its
// begin saved.
func (c *Context) endWidgetScope(i int) {
	c.pushCommand(Command{Type: CommandWidgetEnd, Rect: c.widgets[i].Rect, jump: int32(i)})
	s := c.widgetScopes[len(c.widgetScopes)-1]
	c.widgetScopes = c.widgetScopes[:len(c.widgetScopes)-1]
	c.mousePos, c.widgetShift, c.widgetView = s.mouse, s.shift, s.view
}
