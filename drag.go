package microui

// This file is about moving things with a finger: dragging views about, to
// rearrange lists or drop them on others, and list rows that reveal actions
// when swiped.

// ---- drag and drop -----------------------------------------------------------------

// DragMode is how a view is picked up, to be dragged.
type DragMode uint8

const (
	DragNone DragMode = iota
	// DragHold picks it up when it is held for a moment, as scrolling needs
	// the other drags. A mouse need not wait.
	DragHold
)

// DragPhase is what is happening to a drag.
type DragPhase uint8

const (
	DragStart DragPhase = iota + 1
	DragMove
	DragEnd    // it was let go of
	DragCancel // it was interrupted
)

// drag is the view being dragged, if any.
type drag struct {
	id      ID
	phase   DragPhase // 0 is none; DragEnd for the one frame it ends in
	start   Vec2      // where it was picked up, on the surface
	pos     Vec2      // and where it is now
	data    any
	settled bool // what was to be done with a drop has been
	seen    bool // the view was drawn this frame
}

// InputDrag reports what is happening to a drag of the native view id, with
// the finger at (x, y) on the surface.
func (c *Context) InputDrag(id ID, phase DragPhase, x, y int) {
	p := Vec2{X: x, Y: y}
	if phase == DragStart || c.drag.id != id {
		if phase != DragStart && phase != DragMove {
			return
		}
		c.drag = drag{id: id, phase: DragStart, start: p, pos: p}
		return
	}
	c.drag.pos = p
	c.drag.phase = phase
}

// Dragging returns the DragData of the view being dragged. It reports false
// if none is.
func (c *Context) Dragging() (data any, ok bool) {
	if p := c.drag.phase; p == 0 || p == DragCancel {
		return nil, false
	}
	return c.drag.data, true
}

// DragPos returns where the drag is, in the current layout.
func (c *Context) DragPos() Vec2 { return c.drag.pos.Add(c.widgetShift) }

// DragOver reports whether a view is being dragged over r, such as a
// LastRect, and would be dropped there.
func (c *Context) DragOver(r Rect) bool {
	_, ok := c.Dragging()
	return ok && r.Contains(c.DragPos())
}

// DropOn reports whether a view was just dropped on r, and returns its
// DragData.
//
//	ctx.BeginView("trash", trash)
//	...
//	ctx.EndView()
//	if data, ok := ctx.DropOn(ctx.LastRect); ok {
//	    app.remove(data.(*item))
//	}
func (c *Context) DropOn(r Rect) (data any, ok bool) {
	if c.drag.phase != DragEnd || c.drag.settled || !r.Contains(c.DragPos()) {
		return nil, false
	}
	c.drag.settled = true
	return c.drag.data, true
}

// dragView lets the view id be dragged, if v says so, and reports whether it
// is.
func (c *Context) dragView(id ID, v *View) bool {
	if v.Drag == DragNone || v.Inert {
		return false
	}
	if !c.Widgets.Has(WidgetView) {
		c.dragDrawn(id)
	}
	if c.drag.id != id || c.drag.phase == 0 {
		return false
	}
	c.drag.data, c.drag.seen = v.DragData, true
	return true
}

// moveDrawn moves the view being dragged along with the mouse, if it is merely
// drawn. It is called by Begin.
func (c *Context) moveDrawn() {
	if c.drag.phase == 0 || c.Widgets.Has(WidgetView) {
		return
	}
	phase := DragMove
	if c.mouseDown&MouseLeft == 0 {
		phase = DragEnd
	}
	c.InputDrag(c.drag.id, phase, c.mousePos.X, c.mousePos.Y)
}

// dragDrawn has the mouse pick up a view that is merely drawn.
func (c *Context) dragDrawn(id ID) {
	over := c.MouseOver(c.views[id].rect)
	switch {
	case c.drag.phase != 0:
	case over && c.mousePressed == MouseLeft:
		c.dragFrom, c.dragCandidate = c.mousePos, id
	case c.dragCandidate == id && c.mouseDown&MouseLeft != 0:
		if c.mousePos != c.dragFrom { // it moved, so this is not a click
			c.dragCandidate = 0
			c.InputDrag(id, DragStart, c.mousePos.X-c.widgetShift.X, c.mousePos.Y-c.widgetShift.Y)
		}
	case c.dragCandidate == id:
		c.dragCandidate = 0
	}
}

// endDragFrame ends a frame for the drag.
func (c *Context) endDragFrame() {
	if p := c.drag.phase; p == DragEnd || p == DragCancel || !c.drag.seen {
		c.drag = drag{} // it is over, or what was dragged is gone
	}
	c.drag.seen = false
}

// scrollEdge is how near the edge of a container a drag makes it scroll.
const scrollEdge = 64

// autoScroll scrolls the current container while something is dragged near
// its top or bottom.
func (c *Context) autoScroll() {
	if !c.nativeScroll() {
		return
	}
	cnt := c.GetCurrentContainer()
	body := cnt.Body
	body.X -= c.widgetShift.X - cnt.Scroll.X
	body.Y -= c.widgetShift.Y - cnt.Scroll.Y
	edge := min(scrollEdge, body.H/4)
	if edge <= 0 {
		return
	}
	by := 0
	switch y := c.drag.pos.Y; {
	case y < body.Y+edge && cnt.Scroll.Y > 0:
		by = -1 - (body.Y+edge-y)/5
	case y > body.Y+body.H-edge:
		by = 1 + (y-(body.Y+body.H-edge))/5
	default:
		return
	}
	cnt.Scroll.Y = max(cnt.Scroll.Y+clampI(by, -20, 20), 0)
	c.RequestFrame()
}

// Reorder draws a list whose rows can be rearranged by dragging: hold one, or
// grab its handle at the right, and move it. Each is height tall (0 is the
// default). row draws item i, in a view of its own that fills its row; key
// returns what identifies it wherever it is.
//
// The result is Changed when the user lets go of a row that has moved. Until
// then *items already is in the order shown.
//
//	if ctx.Reorder(&app.todos, 0, func(t *todo) string { return t.id }, func(i int, t *todo) {
//	    ctx.Label(t.title)
//	}).Changed() {
//	    app.save()
//	}
func (c *Context) Reorder[T any](items *[]T, height int, key func(item *T) string, row func(i int, item *T)) Result {
	st := c.Style
	if height <= 0 {
		height = st.Size.Y + st.Padding*2
	}
	step := height + st.Spacing
	l := c.getLayout()
	top := l.nextRow + l.body.Y
	var res Result

	ids := func(i int) ID { return hashString(hashString(c.idSeed(), "!reorder"), key(&(*items)[i])) }
	// Where the row being dragged is, and where it should be.
	if c.drag.phase != 0 {
		for i := range *items {
			if ids(i) != c.drag.id {
				continue
			}
			c.drag.seen = true
			c.autoScroll()
			s := *items
			to := clampI((c.DragPos().Y-top)/step, 0, len(s)-1)
			moved := s[i]
			if to > i {
				copy(s[i:to], s[i+1:to+1])
			} else {
				copy(s[to+1:i+1], s[to:i])
			}
			s[to] = moved
			if to != i {
				c.dragMoved = true
			}
			if c.drag.phase == DragEnd || c.drag.phase == DragCancel {
				if c.dragMoved {
					res = ResChange
				}
				c.dragMoved = false
				c.drag.settled = true
			}
			break
		}
	}

	handle := max(st.IconSize, 1) + st.Padding*2
	for i := range c.Rows(len(*items), height) {
		if i >= len(*items) {
			break // row took some away
		}
		id := ids(i)
		r := c.LayoutNext()
		v := View{
			Fill: st.Colors[ColorBase], Radius: st.Radius, Padding: -1,
			Drag: DragHold, DragHandle: handle,
			Motion: Motion{Change: true, Exit: Fade, Duration: quick},
		}
		c.idStack = append(c.idStack, id)
		c.beginView(id, r, &v)
		// Its content stops short of the handle.
		inner := Rect{X: r.X + st.Padding, Y: r.Y, W: max(r.W-st.Padding-handle, 0), H: r.H}
		c.pushLayout(inner, Vec2{})
		c.layoutRowSingle(-1, -1)
		row(i, &(*items)[i])
		c.popLayout()
		size := max(st.IconSize, 1)
		grip := Rect{X: r.X + r.W - (handle+size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
		c.DrawIcon(IconGrip, grip, st.Colors[ColorText].Lerp(v.Fill, 0.5))
		c.placeView(r)
		c.PopID()
		c.LastRect = r
	}
	return res
}

// ---- rows that are swiped ---------------------------------------------------------

// SwipeAction is something that swiping a row reveals.
type SwipeAction struct {
	Label string
	Icon  Icon  // or 0
	Fill  Color // zero is the style's button color
}

// swipeState is the row that is swiped aside, if any.
type swipeState struct {
	id    ID // of the part of it that moves
	left  bool
	open  bool // it stays aside, to have its actions pressed
	armed bool // letting go now does its first action
}

// Pull is what is happening to a row being swiped.
type Pull uint8

const (
	PullLeft   Pull = iota + 1 // it is being swiped left
	PullRight                  // or right
	PullArm                    // so far that letting go does the first action
	PullDisarm                 // no longer so far
	PullOpen                   // let go of so that it stays aside
	PullClose                  // or goes back
)

// InputPull reports what is happening to the native view id, which reveals
// what is behind it.
func (c *Context) InputPull(id ID, p Pull) {
	s := &c.swipe
	switch p {
	case PullLeft, PullRight:
		*s = swipeState{id: id, left: p == PullLeft}
		return
	}
	if s.id != id {
		return
	}
	switch p {
	case PullArm:
		s.armed = true
	case PullDisarm:
		s.armed = false
	case PullOpen:
		s.open, s.armed = true, false
	case PullClose:
		*s = swipeState{}
	}
}

// BeginSwipeRow begins a row of a list that reveals trailing actions when
// swiped left, and leading ones when swiped right. Swiping all the way does
// the first of them, which is the one at the edge. Draw the row's content, and
// always call EndSwipeRow. The row fills its cell.
//
// It returns the label of the action the user chose, or "". The result is
// Submitted when the row itself is pressed.
//
//	ctx.LayoutRow([]int{-1}, 64)
//	res, action := ctx.BeginSwipeRow(mail.ID, nil, []microui.SwipeAction{
//	    {Label: "Delete", Icon: microui.IconTrash, Fill: red},
//	    {Label: "Archive", Icon: microui.IconFolder},
//	})
//	ctx.Label(mail.Subject)
//	ctx.EndSwipeRow()
//	switch {
//	case action == "Delete":
//	    app.delete(mail)
//	case res.Submitted():
//	    app.open(mail)
//	}
func (c *Context) BeginSwipeRow(name string, leading, trailing []SwipeAction) (res Result, action string) {
	st := c.Style
	c.PushID(name)
	id := c.lastID
	r := c.LayoutNext()
	native := c.Widgets.Has(WidgetView)

	outer := View{
		Padding: -1, Clip: true, Radius: st.Radius,
		Motion: Motion{Exit: Fade | EdgeLeft, Change: true, Duration: quick},
	}
	c.beginView(id, r, &outer)
	front := hashString(id, "!front")
	mine := c.swipe.id == front
	// How far the actions of each side reach.
	width := st.Size.X * 3 / 4
	reach := func(a []SwipeAction) int { return min(len(a)*width, r.W*3/4) }

	v := View{
		Fill: st.Colors[ColorBase], Pressable: true, Padding: -1,
		Reveal: [2]int{reach(leading), reach(trailing)},
		Motion: Motion{Change: true, Duration: quick},
	}
	if len(trailing) > 0 {
		v.Swipe |= SwipeLeft
	}
	if len(leading) > 0 {
		v.Swipe |= SwipeRight
	}
	content := r
	if !native {
		// There is no swiping here: the actions are just there.
		for _, side := range [][]SwipeAction{trailing, leading} {
			for i := range side {
				w := c.TextWidth(st.Font, side[i].Label) + st.Padding*2
				content.W = max(content.W-w, 0)
				c.LayoutSetNext(Rect{X: content.X + content.W, Y: r.Y, W: w, H: r.H}, false)
				if c.Button(side[i].Label).Submitted() {
					action = side[i].Label
				}
			}
		}
	} else if mine {
		side, w := leading, v.Reveal[0]
		if c.swipe.left {
			side, w = trailing, v.Reveal[1]
		}
		if a := c.drawSwipeActions(id, r, side, w); a != "" {
			action = a
		}
		if c.swipe.open {
			v.Offset.X = w
			if c.swipe.left {
				v.Offset.X = -w
			}
		}
	}

	res = c.beginView(front, content, &v)
	switch {
	case res.Swiped(SwipeLeft) && len(trailing) > 0:
		action = trailing[0].Label
	case res.Swiped(SwipeRight) && len(leading) > 0:
		action = leading[0].Label
	}
	if res.Submitted() && c.swipe.open {
		// With a row aside, a press anywhere just puts it back.
		res &^= ResSubmit
		c.swipe = swipeState{}
		c.RequestFrame()
	}
	if action != "" && native {
		res &^= ResSubmit
		c.swipe = swipeState{}
		c.RequestFrame()
	}
	in := Rect{X: content.X + st.Padding, Y: r.Y, W: max(content.W-st.Padding*2, 0), H: r.H}
	c.pushLayout(in, Vec2{})
	c.layoutRowSingle(-1, -1)
	return res, action
}

// EndSwipeRow ends a row begun with BeginSwipeRow.
func (c *Context) EndSwipeRow() {
	c.popLayout()
	c.endView()
	c.placeView(c.viewStack[len(c.viewStack)-1].r)
	c.PopID()
}

// drawSwipeActions draws the actions behind the row at r, which take up w at
// one side of it, and returns the label of the one pressed.
func (c *Context) drawSwipeActions(id ID, r Rect, side []SwipeAction, w int) (pressed string) {
	st := c.Style
	for i := len(side) - 1; i >= 0; i-- { // so that the first is in front
		a := &side[i]
		x0, x1 := w*i/len(side), w*(i+1)/len(side) // from the edge
		if i == len(side)-1 {
			x1 = r.W // the innermost goes on behind the row, for it is dragged further
		}
		if i == 0 && c.swipe.armed {
			x0, x1 = 0, r.W // it is all there is
		}
		at := Rect{X: r.X + x0, Y: r.Y, W: x1 - x0, H: r.H}
		if c.swipe.left {
			at.X = r.X + r.W - x1
		}
		v := View{Fill: a.Fill, Pressable: true, Padding: -1, Label: a.Label, Role: RoleButton, Motion: Motion{Change: true, Duration: quick}}
		if v.Fill.A == 0 {
			v.Fill = st.Colors[ColorButton]
		}
		if c.beginView(hashUint64(id, uint64(i)+1), at, &v).Submitted() {
			pressed = a.Label
		}
		// Its icon and label are where it is when the row stays aside.
		cell := Rect{X: at.X, Y: at.Y, W: w / len(side), H: at.H}
		if c.swipe.left {
			cell.X = at.X + at.W - cell.W
		}
		white := Hex(0xffffff)
		th := c.TextHeight(st.Font)
		if size := st.IconSize; a.Icon != 0 && size > 0 && r.H >= size+th {
			top := r.Y + (r.H-size-th)/2
			c.DrawIcon(a.Icon, Rect{X: cell.X + (cell.W-size)/2, Y: top, W: size, H: size}, white)
			c.drawControlText(c.ellipsis(a.Label, cell.W), Rect{X: cell.X, Y: top + size, W: cell.W, H: th}, white, OptAlignCenter)
		} else {
			c.drawControlText(c.ellipsis(a.Label, cell.W), cell, white, OptAlignCenter)
		}
		c.placeView(at)
	}
	return pressed
}
