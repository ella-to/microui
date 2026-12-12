package microui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

// number formatting defaults, matching microui's MU_REAL_FMT / MU_SLIDER_FMT.
const (
	realFmt   = "%.3g"
	sliderFmt = "%.2f"
	intFmt    = "%d"
)

// ---- control helpers --------------------------------------------------------

// inHoverRoot reports whether the current control belongs to the hovered root
// container (so controls behind a window are not interactive).
func (c *Context) inHoverRoot() bool {
	for i := len(c.containerStack) - 1; i >= 0; i-- {
		if c.containerStack[i] == c.hoverRoot {
			return true
		}
		// only root containers have their head set; stop searching once we've
		// reached the current root container.
		if c.containerStack[i].head >= 0 {
			break
		}
	}
	return false
}

// DrawControlFrame draws a control's background frame, shifting the color id for
// hover/focus state unless OptNoFrame is set. colorid must be one of the base
// slots that has Hover/Focus variants after it (ColorButton, ColorBase).
func (c *Context) DrawControlFrame(id ID, rect Rect, colorid ColorID, opt Option) {
	if opt.has(OptNoFrame) {
		return
	}
	switch {
	case c.focus == id:
		colorid += 2
	case c.hover == id:
		colorid++
	}
	c.DrawFrame(c, rect, colorid)
}

// DrawControlText draws str inside rect, aligned per opt (left by default,
// OptAlignCenter or OptAlignRight otherwise), clipped to rect.
func (c *Context) DrawControlText(str string, rect Rect, colorid ColorID, opt Option) {
	c.drawControlText(str, rect, c.Style.Colors[colorid], opt)
}

func (c *Context) drawControlText(str string, rect Rect, color Color, opt Option) {
	cr := rect.Intersect(c.GetClipRect())
	if cr.Empty() {
		return
	}
	font := c.Style.Font
	tw := c.TextWidth(font, str)
	th := c.TextHeight(font)
	pos := Vec2{Y: rect.Y + (rect.H-th)/2}
	switch {
	case opt.has(OptAlignCenter):
		pos.X = rect.X + (rect.W-tw)/2
	case opt.has(OptAlignRight):
		pos.X = rect.X + rect.W - tw - c.Style.Padding
	default:
		pos.X = rect.X + c.Style.Padding
	}
	c.drawTextClipped(font, str, pos, tw, th, color, cr)
}

// MouseOver reports whether the mouse is over rect, within the clip rectangle,
// and inside the hovered root container.
func (c *Context) MouseOver(rect Rect) bool {
	return c.hoverRoot != nil &&
		rect.Contains(c.mousePos) &&
		c.GetClipRect().Contains(c.mousePos) &&
		(c.Widgets == 0 || c.widgetView.Contains(c.mousePos)) &&
		c.inHoverRoot()
}

// UpdateControl updates hover/focus state for the control identified by id
// occupying rect. Call it once per frame for every custom control, before
// reading Hover/Focus for that control.
func (c *Context) UpdateControl(id ID, rect Rect, opt Option) {
	if c.focus == id {
		c.updatedFocus = true
	}
	if opt.has(OptNoInteract) {
		return
	}
	mouseover := c.MouseOver(rect)
	if mouseover && c.mouseDown == 0 {
		c.hover = id
	}

	if c.focus == id {
		if c.mousePressed != 0 && !mouseover {
			c.SetFocus(0)
		}
		if c.mouseDown == 0 && !opt.has(OptHoldFocus) {
			c.SetFocus(0)
		}
	}

	if c.hover == id {
		if c.mousePressed != 0 {
			c.SetFocus(id)
		} else if !mouseover {
			c.hover = 0
		}
	}
}

// clicked reports whether id was clicked with the left button this frame.
func (c *Context) clicked(id ID) bool {
	return c.mousePressed == MouseLeft && c.focus == id
}

// ---- controls ---------------------------------------------------------------

// Text draws word-wrapped text within the current layout column. Explicit
// newlines start a new line.
func (c *Context) Text(text string) {
	font := c.Style.Font
	color := c.Style.Colors[ColorText]
	th := c.TextHeight(font)
	spaceW := c.TextWidth(font, " ")
	cr := c.GetClipRect()
	c.LayoutBeginColumn()
	c.layoutRowSingle(-1, th)
	spacing := c.Style.Spacing
	if ls := c.Style.LineSpacing; ls != 0 {
		c.Style.Spacing = max(ls, 0)
	}
	// Every row takes its place in the layout, but only those in sight are
	// drawn, and where the rows break is worked out once for a given text.
	r := c.LayoutNext()
	for i, row := range c.wrapRows(font, text, r.W, spaceW) {
		if i > 0 {
			r = c.LayoutNext()
		}
		if row.end > row.start && r.Y <= cr.Y+cr.H && r.Y+th >= cr.Y && r.X <= cr.X+cr.W {
			c.drawTextClipped(font, text[row.start:row.end], Vec2{X: r.X, Y: r.Y}, int(row.w), th, color, cr)
		}
	}
	// what follows the paragraph is a full Spacing away again
	c.getLayout().nextRow += spacing - c.Style.Spacing
	c.Style.Spacing = spacing
	c.LayoutEndColumn()
}

// wrapRow is a row of wrapped text: text[start:end], w wide. A row with
// nothing on it, for an empty line, has start == end.
type wrapRow struct{ start, end, w int32 }

// wrapKey is what where text breaks depends on.
type wrapKey struct {
	textKey
	space int
}

// maxWraps is how many texts a generation of the wrap cache holds.
const maxWraps = 512

// wrapRows returns the rows text takes when wrapped to width: a row for each
// line, and more where a line is broken at spaces to fit. A single word wider
// than width gets a row of its own.
func (c *Context) wrapRows(font Font, text string, width, spaceW int) []wrapRow {
	key := wrapKey{textKey{text, width, font, c.textScale}, spaceW}
	if rows, ok := c.wraps[0][key]; ok {
		return rows
	}
	rows, ok := c.wraps[1][key]
	if !ok {
		rows = c.breakRows(font, text, width, spaceW)
	}
	if c.wraps[0] == nil {
		c.wraps = [2]map[wrapKey][]wrapRow{{}, {}}
	}
	if len(c.wraps[0]) >= maxWraps {
		// Two generations: text still in use is copied back as it is asked
		// for, so a full cache never makes a frame wrap everything again.
		c.wraps[0], c.wraps[1] = c.wraps[1], c.wraps[0]
		clear(c.wraps[0])
	}
	c.wraps[0][key] = rows
	return rows
}

// breakRows works out where text breaks, for wrapRows.
func (c *Context) breakRows(font Font, text string, width, spaceW int) []wrapRow {
	var rows []wrapRow
	for off := 0; ; {
		line := text[off:]
		nl := strings.IndexByte(line, '\n')
		if nl >= 0 {
			line = line[:nl]
		}
		rows = append(rows, wrapRow{})
		start, end, w := 0, 0, 0 // current row is line[start:end], w wide
		for p := 0; len(line) > 0; {
			// find the next word line[p:q]
			q := p
			for q < len(line) && line[q] != ' ' {
				q++
			}
			ww := c.TextWidth(font, line[p:q])
			if end > start && w+ww > width {
				// the word does not fit: end the row and start a new one at it
				rows[len(rows)-1] = wrapRow{int32(off + start), int32(off + end), int32(w - spaceW)}
				rows = append(rows, wrapRow{})
				start, w = p, 0
			}
			w += ww
			end = q
			if q >= len(line) {
				break
			}
			w += spaceW
			p = q + 1
		}
		if end > start {
			rows[len(rows)-1] = wrapRow{int32(off + start), int32(off + end), int32(w)}
		}
		if nl < 0 {
			return rows
		}
		off += nl + 1
	}
}

// Label draws a single-line, left-aligned text label in the next layout cell.
func (c *Context) Label(text string) {
	c.LabelEx(text, 0)
}

// LabelEx draws a single-line label aligned per opt (OptAlignCenter,
// OptAlignRight, or left by default). Renderers with native widgets end one
// that does not fit with "…".
func (c *Context) LabelEx(text string, opt Option) {
	r := c.LayoutNext()
	if c.Widgets != 0 && checkClipRect(r, c.GetClipRect()) != clipAll {
		text = c.ellipsis(text, r.W)
	}
	c.DrawControlText(text, r, ColorText, opt)
}

// Button draws a clickable, center-aligned button. The result is Submitted
// on the frame it is clicked. The label doubles as the button's identity:
// scope repeated labels with PushID.
func (c *Context) Button(label string) Result {
	return c.ButtonEx(label, 0, OptAlignCenter)
}

// ButtonEx draws a button with an optional icon and options.
func (c *Context) ButtonEx(label string, icon Icon, opt Option) Result {
	var res Result
	var id ID
	if label != "" {
		id = c.getIDString(label)
	} else {
		id = c.idFromIcon(icon)
	}
	r := c.LayoutNext()
	if c.Widgets.Has(WidgetButton) {
		return c.widgetButton(id, label, icon, r, opt)
	}
	if opt.has(OptLoading) {
		c.drawLoadingButton(id, label, r, opt)
		return 0
	}
	c.UpdateControl(id, r, opt)
	if c.clicked(id) {
		res |= ResSubmit
	}
	c.DrawControlFrame(id, r, ColorButton, opt)
	switch {
	case icon == 0:
		c.DrawControlText(label, r, ColorText, opt)
	case label != "":
		c.PushClipRect(r)
		c.drawIconLabel(label, icon, r, opt)
		c.PopClipRect()
	default:
		c.DrawIcon(icon, r, c.Style.Colors[ColorText])
	}
	return res
}

// ButtonLoading draws a button that, while loading is true, shows a spinner and
// ignores presses:
//
//	if ctx.ButtonLoading("Save", app.saving).Submitted() {
//	    app.startSaving()
//	}
func (c *Context) ButtonLoading(label string, loading bool) Result {
	opt := OptAlignCenter
	if loading {
		opt |= OptLoading
	}
	return c.ButtonEx(label, 0, opt)
}

// spinnerPeriod is how long each of SpinnerFrames shows.
const spinnerPeriod = 100 * time.Millisecond

// drawLoadingButton draws a button in its loading state: never hovered or
// focused, with a spinner ahead of the label.
func (c *Context) drawLoadingButton(id ID, label string, r Rect, opt Option) {
	if c.focus == id {
		c.SetFocus(0)
	}
	if !opt.has(OptNoFrame) {
		c.DrawFrame(c, r, ColorButton)
	}
	c.RequestFrame()
	if len(SpinnerFrames) == 0 {
		c.DrawControlText(label, r, ColorText, opt)
		return
	}
	// The spinner and label are separate commands, so nothing is concatenated
	// (or allocated) per frame, and the widest glyph sets the spacing so the
	// label holds still.
	font := c.Style.Font
	glyph := SpinnerFrames[int(now().UnixMilli()/spinnerPeriod.Milliseconds())%len(SpinnerFrames)]
	gw := 0
	for _, f := range SpinnerFrames {
		gw = max(gw, c.TextWidth(font, f))
	}
	tw := 0
	if label != "" {
		gw += c.TextWidth(font, " ")
		tw = c.TextWidth(font, label)
	}
	pad := c.Style.Padding
	x := r.X + pad
	switch {
	case opt.has(OptAlignCenter):
		x = max(x, r.X+(r.W-gw-tw)/2)
	case opt.has(OptAlignRight):
		x = max(x, r.X+r.W-pad-gw-tw)
	}
	y := r.Y + (r.H-c.TextHeight(font))/2
	color := c.Style.Colors[ColorText]
	c.PushClipRect(r)
	c.DrawText(font, glyph, Vec2{X: x, Y: y}, color)
	if label != "" {
		c.DrawText(font, label, Vec2{X: x + gw, Y: y}, color)
	}
	c.PopClipRect()
}

// Checkbox draws a labelled checkbox bound to state. The result is Changed on
// the frame its value toggles. state must persist across frames: its address
// is the control's identity.
func (c *Context) Checkbox(label string, state *bool) Result {
	var res Result
	id := c.idFromPtr(unsafe.Pointer(state))
	r := c.LayoutNext()
	if c.Widgets.Has(WidgetView) {
		return c.viewCheckbox(id, r, label, state)
	}
	box := Rect{X: r.X, Y: r.Y, W: r.H, H: r.H}
	c.UpdateControl(id, r, 0)
	if c.clicked(id) {
		res |= ResChange
		*state = !*state
	}
	c.DrawControlFrame(id, box, ColorBase, 0)
	if *state {
		c.DrawIcon(IconCheck, box, c.Style.Colors[ColorText])
	}
	r = Rect{X: r.X + box.W, Y: r.Y, W: r.W - box.W, H: r.H}
	c.DrawControlText(label, r, ColorText, 0)
	return res
}

// ---- numeric controls -------------------------------------------------------

// isInteger reports whether T is an integer type.
func isInteger[T Number]() bool {
	half := 0.5
	return T(half) == 0
}

// isUnsigned reports whether T is an unsigned integer type.
func isUnsigned[T Number]() bool {
	var zero T
	return zero-1 > zero
}

// fromFloat converts v to T, rounding for integer types and clamping at zero
// for unsigned ones.
func fromFloat[T Number](v float64) T {
	if isInteger[T]() {
		v = math.Round(v)
		if isUnsigned[T]() && v < 0 {
			v = 0
		}
	}
	return T(v)
}

// numberTextbox implements shift+click numeric text entry for sliders/numbers.
// It returns true while the value is being edited as text.
func (c *Context) numberTextbox(value *float64, r Rect, id ID) bool {
	if c.mousePressed == MouseLeft && c.keyDown&KeyShift != 0 && c.hover == id {
		c.numberEdit = id
		c.numberEditBuf = fmt.Sprintf(realFmt, *value)
	}
	if c.numberEdit == id {
		res := c.TextboxRaw(&c.numberEditBuf, id, r, 0)
		if !res.Submitted() && c.focus == id {
			return true
		}
		*value = parseFloatPrefix(c.numberEditBuf)
		c.numberEdit = 0
	}
	return false
}

// formatNumber formats v for SliderEx/NumberEx, using strconv directly for
// the default formats and caching the result per control across frames so
// unchanged numeric controls don't allocate.
func formatNumber[T Number](c *Context, id ID, v T, format string) string {
	var bits uint64
	var kind uint8
	if !isInteger[T]() {
		if unsafe.Sizeof(v) == 4 {
			bits = uint64(math.Float32bits(float32(v)))
			kind = 1
		} else {
			bits = math.Float64bits(float64(v))
			kind = 2
		}
	} else if isUnsigned[T]() {
		bits = uint64(v)
		kind = 3 + uint8(unsafe.Sizeof(v))
	} else {
		bits = uint64(int64(v))
		kind = 12 + uint8(unsafe.Sizeof(v))
	}

	e := &c.numFmtCache[id&(numFmtCacheSize-1)]
	if e.kind == kind && e.id == id && e.bits == bits && e.format == format {
		return e.str
	}

	var s string
	switch {
	case !isInteger[T]() && (format == "" || format == sliderFmt):
		if unsafe.Sizeof(v) == 4 {
			s = strconv.FormatFloat(float64(v), 'f', 2, 32)
		} else {
			s = strconv.FormatFloat(float64(v), 'f', 2, 64)
		}
	case isInteger[T]() && (format == "" || format == intFmt):
		if isUnsigned[T]() {
			s = strconv.FormatUint(uint64(v), 10)
		} else {
			s = strconv.FormatInt(int64(v), 10)
		}
	default:
		s = fmt.Sprintf(format, v)
	}
	*e = numFmtEntry{id: id, kind: kind, bits: bits, format: format, str: s}
	return s
}

// Slider draws a horizontal slider over [lo, hi] bound to value, which may be
// any numeric type: integer sliders snap to whole numbers. The result is
// Changed while the value changes. Shift-click it to type an exact value.
//
//	var volume float64 = 0.5
//	var level int = 3
//	ctx.Slider(&volume, 0, 1)
//	ctx.Slider(&level, 1, 10)
func (c *Context) Slider[T Number](value *T, lo, hi T) Result {
	return c.SliderEx(value, lo, hi, 0, "", OptAlignCenter)
}

// SliderEx draws a slider with a step (0 for continuous; integer types
// default to 1), a fmt value format ("" picks %d or %.2f by type) and
// options.
func (c *Context) SliderEx[T Number](value *T, low, high, step T, format string, opt Option) Result {
	var res Result
	last := *value
	v := float64(last)
	lo, hi, st := float64(low), float64(high), float64(step)
	if st == 0 && isInteger[T]() {
		st = 1
	}
	id := c.idFromPtr(unsafe.Pointer(value))
	base := c.LayoutNext()

	if c.Widgets.Has(WidgetSlider) {
		at := 0.0
		if hi > lo {
			at = (min(max(v, lo), hi) - lo) / (hi - lo)
		}
		moved := c.widgetSlider(id, base, at, opt)
		if moved != at {
			if v = lo + moved*(hi-lo); st != 0 {
				v = math.Round(v/st) * st
			}
			c.RequestFrame() // to put the thumb on the step it was near
		}
		if nv := fromFloat[T](min(max(v, lo), hi)); nv != last {
			*value = nv
			res |= ResChange
		}
		return res
	}

	// handle text input mode
	if c.numberTextbox(&v, base, id) {
		return res
	}

	// handle normal mode
	c.UpdateControl(id, base, opt)

	// handle input
	if c.focus == id && (c.mouseDown|c.mousePressed) == MouseLeft && base.W > 0 {
		v = lo + float64(c.mousePos.X-base.X)*(hi-lo)/float64(base.W)
		if st != 0 {
			v = math.Round(v/st) * st
		}
	}
	// clamp and store value, update res
	nv := fromFloat[T](min(max(v, lo), hi))
	*value = nv
	if last != nv {
		res |= ResChange
	}

	// draw base
	c.DrawControlFrame(id, base, ColorBase, opt)
	// draw thumb
	w := c.Style.ThumbSize
	x := 0
	if hi > lo {
		x = int((float64(nv) - lo) * float64(base.W-w) / (hi - lo))
	}
	thumb := Rect{X: base.X + x, Y: base.Y, W: w, H: base.H}
	c.DrawControlFrame(id, thumb, ColorButton, opt)
	// draw text
	c.DrawControlText(formatNumber(c, id, nv, format), base, ColorText, opt)
	return res
}

// Number draws a draggable numeric field bound to value (any numeric type),
// changing by step per unit of horizontal drag. Shift-click it to type an
// exact value.
func (c *Context) Number[T Number](value *T, step T) Result {
	return c.NumberEx(value, step, "", OptAlignCenter)
}

// NumberEx draws a numeric field with a fmt value format ("" picks %d or %.2f
// by type) and options.
func (c *Context) NumberEx[T Number](value *T, step T, format string, opt Option) Result {
	var res Result
	id := c.idFromPtr(unsafe.Pointer(value))
	base := c.LayoutNext()
	last := *value

	// handle text input mode
	v := float64(last)
	if c.numberTextbox(&v, base, id) {
		return res
	}
	if v != float64(last) {
		*value = fromFloat[T](v)
	}

	// handle normal mode
	c.UpdateControl(id, base, opt)

	// handle input
	if c.focus == id && c.mouseDown == MouseLeft && c.mouseDelta.X != 0 {
		*value = fromFloat[T](float64(*value) + float64(c.mouseDelta.X)*float64(step))
	}
	if *value != last {
		res |= ResChange
	}

	c.DrawControlFrame(id, base, ColorBase, opt)
	c.DrawControlText(formatNumber(c, id, *value, format), base, ColorText, opt)
	return res
}

// ---- headers and tree nodes -------------------------------------------------

// header implements both Header (istreenode=false) and BeginTreenode
// (istreenode=true). It returns ResActive when expanded.
func (c *Context) header(label string, istreenode bool, opt Option) Result {
	id := c.getIDString(label)
	_, active := c.treenodes[id]
	c.layoutRowSingle(-1, max(c.Style.HeaderHeight, 0))

	expanded := active
	if opt.has(OptExpanded) {
		expanded = !active
	}
	r := c.LayoutNext()
	// rows after the header keep microui's default control height
	c.getLayout().size.Y = 0
	c.UpdateControl(id, r, 0)

	// handle click
	if c.clicked(id) {
		active = !active
	}

	if active {
		if len(c.treenodes) >= maxTreenodes {
			evictOldest(c.treenodes, c.frame, func(used int) int { return used }, &c.ages)
		}
		c.treenodes[id] = c.frame
	} else {
		delete(c.treenodes, id)
	}

	// draw
	if istreenode {
		if c.hover == id {
			c.DrawFrame(c, r, ColorButtonHover)
		}
	} else {
		c.DrawControlFrame(id, r, ColorButton, 0)
	}
	icon := IconCollapsed
	if expanded {
		icon = IconExpanded
	}
	// The icon sits in a square cell as wide as a default control is tall, so
	// a compact (HeaderHeight) row keeps the same horizontal spacing.
	iconW := max(r.H, c.Style.Size.Y+c.Style.Padding*2)
	c.DrawIcon(icon, Rect{X: r.X, Y: r.Y, W: iconW, H: r.H}, c.Style.Colors[ColorText])
	r.X += iconW - c.Style.Padding
	r.W -= iconW - c.Style.Padding
	c.DrawControlText(label, r, ColorText, 0)

	if expanded {
		return ResActive
	}
	return 0
}

// Header draws a collapsible header. The result is Active while expanded.
func (c *Context) Header(label string) Result {
	return c.HeaderEx(label, 0)
}

// HeaderEx draws a collapsible header with options (e.g. OptExpanded to
// start open).
func (c *Context) HeaderEx(label string, opt Option) Result {
	return c.header(label, false, opt)
}

// BeginTreenode starts a collapsible, indented tree node. When the result is
// Active, emit child controls and call EndTreenode.
func (c *Context) BeginTreenode(label string) Result {
	return c.BeginTreenodeEx(label, 0)
}

// BeginTreenodeEx starts a tree node with options.
func (c *Context) BeginTreenodeEx(label string, opt Option) Result {
	res := c.header(label, true, opt)
	if res.Active() {
		c.getLayout().indent += c.Style.Indent
		c.idStack = append(c.idStack, c.lastID)
	}
	return res
}

// EndTreenode closes a tree node opened with BeginTreenode.
func (c *Context) EndTreenode() {
	c.getLayout().indent -= c.Style.Indent
	c.PopID()
}

// parseFloatPrefix parses the leading floating-point number in s, like C's
// strtod, returning 0 if there is none.
func parseFloatPrefix(s string) float64 {
	s = strings.TrimSpace(s)
	n := len(s)
	digits := func(i int) int {
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		return i
	}
	i := 0
	if i < n && (s[i] == '+' || s[i] == '-') {
		i++
	}
	i = digits(i)
	if i < n && s[i] == '.' {
		i = digits(i + 1)
	}
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < n && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < n && s[j] >= '0' && s[j] <= '9' {
			i = digits(j)
		}
	}
	f, err := strconv.ParseFloat(s[:i], 64)
	if err != nil {
		return 0
	}
	return f
}
