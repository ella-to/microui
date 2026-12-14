package microui

import "time"

// This file holds what appears over the rest of the UI: dialogs, sheets,
// menus, what fills the screen, and toasts.

// Overlays are above all windows, toasts above all overlays.
const (
	overlayZ = 1 << 20
	toastZ   = 1 << 21
)

// overlay is an open dialog, sheet, menu, or what fills the screen.
type overlay struct {
	kind   overlayKind
	open   *bool
	id     ID   // of its card
	anchor Rect // what a menu belongs to
}

type overlayKind uint8

const (
	overlayDialog overlayKind = iota
	overlaySheet
	overlayMenu
	overlayFull
)

// BeginDialog begins a dialog in the middle of the screen, over everything
// else, while *open is true. If the result is Active, emit controls and then
// call EndDialog. To close it, set *open to false; pressing outside it,
// Escape, or Android's back button does so too.
//
//	if ctx.Button("Delete").Submitted() {
//	    app.deleting = true
//	}
//	if ctx.BeginDialog("delete", &app.deleting).Active() {
//	    ctx.Text("Delete everything?")
//	    ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
//	    if ctx.Button("Cancel").Submitted() {
//	        app.deleting = false
//	    }
//	    if ctx.Button("Delete").Submitted() {
//	        app.deleteAll()
//	        app.deleting = false
//	    }
//	    ctx.EndDialog()
//	}
//
// It is as tall as its content. The controls can be declared anywhere in the
// UI, in or out of a window.
func (c *Context) BeginDialog(name string, open *bool) Result {
	return c.beginOverlay(overlayDialog, name, open, Rect{}, c.Style.Colors[ColorWindowBG])
}

// EndDialog ends a dialog begun with BeginDialog.
func (c *Context) EndDialog() { c.endOverlay() }

// BeginSheet begins a sheet rising from the bottom of the screen. It is like
// BeginDialog, and can also be dragged down to close it.
func (c *Context) BeginSheet(name string, open *bool) Result {
	return c.beginOverlay(overlaySheet, name, open, Rect{}, c.Style.Colors[ColorWindowBG])
}

// EndSheet ends a sheet begun with BeginSheet.
func (c *Context) EndSheet() { c.endOverlay() }

// BeginFullScreen begins something that covers the whole screen, such as a
// picture to look at, on a background of fill. It is like BeginDialog, and can
// also be swiped down to close it.
//
// It really is the whole screen, so keep controls in SafeArea. To have it all
// for one thing, such as an Image that can be zoomed, and the rest over that:
//
//	if ctx.BeginFullScreen("photo", &app.open, microui.Hex(0x000000)).Active() {
//	    ctx.LayoutSetNext(ctx.Viewport(), false)
//	    ctx.Image(app.photo, microui.Picture{Zoom: true})
//	    ...
//	    ctx.EndFullScreen()
//	}
func (c *Context) BeginFullScreen(name string, open *bool, fill Color) Result {
	return c.beginOverlay(overlayFull, name, open, Rect{}, fill)
}

// EndFullScreen ends what was begun with BeginFullScreen.
func (c *Context) EndFullScreen() { c.endOverlay() }

// BeginMenu begins a menu beside anchor, which usually is the LastRect of the
// button that opens it. Fill it with MenuItem, and other controls.
//
//	if ctx.ButtonEx("", microui.IconMore, 0).Submitted() {
//	    app.menu = true
//	}
//	if ctx.BeginMenu("more", &app.menu, ctx.LastRect).Active() {
//	    if ctx.MenuItem("Rename", microui.IconEdit).Submitted() { ... }
//	    if ctx.MenuItem("Delete", microui.IconTrash).Submitted() { ... }
//	    ctx.EndMenu()
//	}
func (c *Context) BeginMenu(name string, open *bool, anchor Rect) Result {
	anchor.X -= c.widgetShift.X
	anchor.Y -= c.widgetShift.Y
	return c.beginOverlay(overlayMenu, name, open, anchor, c.Style.Colors[ColorWindowBG])
}

// EndMenu ends a menu begun with BeginMenu.
func (c *Context) EndMenu() { c.endOverlay() }

// MenuItem is an item of a menu, with an icon if not 0. Pressing it closes
// the menu.
func (c *Context) MenuItem(label string, icon Icon) Result {
	c.layoutRowSingle(-1, 0)
	res := c.ButtonEx(label, icon, OptNoFrame)
	if n := len(c.overlays); res.Submitted() && n > 0 {
		*c.overlays[n-1].open = false
	}
	return res
}

func (c *Context) beginOverlay(kind overlayKind, name string, open *bool, anchor Rect, fill Color) Result {
	root := hashString(c.idSeed(), name)
	if !*open || c.covered {
		return 0
	}
	c.onBack(backTarget{open: open})
	full, native := c.viewport, c.Widgets.Has(WidgetView)
	c.overlayCount++
	c.beginRootView(root, full, full, overlayZ+c.overlayCount, nil)
	cnt := c.GetCurrentContainer()
	c.modal = cnt

	card := c.GetID("!card")
	last := c.views[card].rect
	// It goes where it would if it were as tall as last frame; endOverlay puts
	// that right if it is not.
	r := c.overlayRect(kind, anchor, max(last.H-c.sheetExtra(kind), 0))
	if kind != overlayFull {
		r.H = 0 // what is in it decides
	}

	// The scrim: dims what is behind, and closes the overlay when pressed.
	dim := Color{A: 140}
	if kind == overlayMenu {
		dim = Color{}
	}
	if kind == overlayFull {
		// Nothing behind it is to be seen.
	} else if native {
		scrim := View{Fill: dim, Padding: -1, Pressable: true, Label: "Dismiss", Motion: Motion{Enter: Fade, Exit: Fade}}
		if c.beginView(c.GetID("!scrim"), full, &scrim).Submitted() {
			*open = false
		}
		c.placeView(full)
	} else {
		c.DrawRect(full, dim)
		if c.mousePressed != 0 && c.hoverRoot == cnt && last.H > 0 && !last.Contains(c.mousePos) {
			*open = false
		}
	}

	st := c.Style
	v := View{Fill: fill, Border: st.Colors[ColorBorder], Radius: st.Radius, Shadow: 24, Role: RoleDialog}
	switch kind {
	case overlayDialog:
		v.Radius += st.Radius / 2
		v.Padding = st.Padding * 3 / 2
		v.Motion = Motion{Enter: Fade | Zoom, Exit: Fade | Zoom, Duration: 200 * time.Millisecond}
	case overlaySheet:
		v.Radius += st.Radius / 2
		v.Swipe = SwipeDown
		v.Motion = Motion{Enter: EdgeBottom, Exit: EdgeBottom, Duration: 300 * time.Millisecond, Change: true}
	case overlayMenu:
		v.Padding = max(st.Padding/3, 1)
		v.Shadow = 16
		v.Motion = Motion{Enter: Fade | Zoom, Exit: Fade, Duration: 150 * time.Millisecond}
	case overlayFull:
		v = View{Fill: fill, Padding: -1, Swipe: SwipeDown, Role: RoleDialog}
		v.Motion = Motion{Enter: Fade | Zoom, Exit: Fade, Duration: 200 * time.Millisecond}
	}
	if c.beginView(card, r, &v).Swiped(SwipeDown) {
		*open = false
	}
	c.overlays = append(c.overlays, overlay{kind, open, card, anchor})

	if kind == overlaySheet && native {
		// The grabber, saying that it can be dragged.
		const w, h = 36, 5
		c.beginView(c.GetID("!grabber"), Rect{X: r.X + (r.W-w)/2, Y: r.Y + 6, W: w, H: h},
			&View{Fill: st.Colors[ColorText].WithAlpha(70), Radius: h, Padding: -1})
		c.endView()
	}
	return ResActive
}

func (c *Context) endOverlay() {
	o := c.overlays[len(c.overlays)-1]
	c.overlays = c.overlays[:len(c.overlays)-1]
	c.placeView(c.overlayRect(o.kind, o.anchor, c.viewHeight()))
	c.endRootView()
}

// sheetExtra returns how much there is of a sheet below its content: what is
// not safe, and enough off the screen for its bottom corners not to show.
func (c *Context) sheetExtra(kind overlayKind) int {
	if kind != overlaySheet {
		return 0
	}
	safe := c.SafeArea()
	extra := c.viewport.H - safe.Y - safe.H
	if c.Widgets.Has(WidgetView) {
		extra += c.Style.Radius * 2
	}
	return extra
}

// overlayRect returns where an overlay's card goes if its content makes it h
// tall.
func (c *Context) overlayRect(kind overlayKind, anchor Rect, h int) Rect {
	safe, st := c.SafeArea(), c.Style
	margin := st.Padding * 2
	center := func(w, most int) (x, width int) {
		width = min(w, most)
		return safe.X + (safe.W-width)/2, width
	}
	switch kind {
	case overlayFull:
		return c.viewport
	case overlaySheet:
		x, w := center(safe.W, st.Size.X*6)
		return Rect{X: x, Y: max(safe.Y+safe.H-h, safe.Y), W: w, H: h + c.sheetExtra(kind)}
	case overlayMenu:
		w := min(max(anchor.W, st.Size.X*2), max(safe.W-margin, 0))
		r := Rect{X: anchor.X, Y: anchor.Y + anchor.H + st.Spacing/2, W: w, H: h}
		if r.Y+h > safe.Y+safe.H && anchor.Y-st.Spacing/2-h >= safe.Y {
			r.Y = anchor.Y - st.Spacing/2 - h
		}
		r.X = max(min(r.X, safe.X+safe.W-margin/2-w), safe.X+margin/2)
		return r
	default:
		x, w := center(safe.W-margin, st.Size.X*4)
		return Rect{X: x, Y: safe.Y + max((safe.H-h)/2, 0), W: w, H: h}
	}
}

// beginRootView begins a root container that is a view filling rect, or if v
// is nil a plain group, with its content in inner.
func (c *Context) beginRootView(id ID, rect, inner Rect, z int, v *View) Result {
	cnt := c.getContainer(id, 0)
	cnt.Rect, cnt.Body, cnt.ZIndex, cnt.Open = rect, inner, z, true
	c.idStack = append(c.idStack, id)
	c.beginRootContainer(cnt, id)
	var res Result
	if v != nil {
		res, _ = c.viewInput(id, v)
	}
	if c.Widgets.Has(WidgetView) && c.nativeScroll() && v != nil {
		w := &c.widgets[cnt.group]
		w.Kind, w.Rect, w.View = WidgetView, rect, *v
	} else if v != nil && v.Fill.A != 0 {
		c.DrawRect(rect, v.Fill)
	}
	c.PushClipRect(rect)
	c.pushLayout(inner, Vec2{})
	c.layoutRowSingle(-1, 0)
	return res
}

// endRootView ends a root begun with beginRootView.
func (c *Context) endRootView() {
	c.PopClipRect()
	c.endRootContainer()
}

// disableBehindModal makes everything behind the topmost modal overlay inert.
// rootList must be sorted.
func (c *Context) disableBehindModal() {
	if c.modal == nil || !c.nativeScroll() {
		return
	}
	for _, cnt := range c.rootList {
		if cnt.ZIndex < c.modal.ZIndex {
			c.widgets[cnt.group].Inert = true
		}
	}
}

// ---- going back -------------------------------------------------------------------

// backTarget is something that going back closes.
type backTarget struct {
	open   *bool
	router *Router
}

// onBack registers what going back does this frame, instead of what was
// registered before.
func (c *Context) onBack(t backTarget) { c.backs = append(c.backs, t) }

// InputBack reports that the user wants to go back: with Android's back
// button, say. The topmost overlay closes or the Router goes back a screen.
func (c *Context) InputBack() { c.back = true }

// CanGoBack reports whether going back would do anything, as of the last
// frame.
func (c *Context) CanGoBack() bool { return len(c.backs) > 0 }

// goBack does so, if the user asked to.
func (c *Context) goBack() {
	n := len(c.backs)
	if n > 0 {
		t := c.backs[n-1]
		escape := c.keyPressed&KeyEscape != 0 && t.open != nil
		switch {
		case !c.back && !escape:
		case t.open != nil:
			*t.open = false
			c.RequestFrame()
		default:
			t.router.Pop()
			c.RequestFrame()
		}
	}
	c.back = false
}

// ---- toasts -------------------------------------------------------------------------

type toast struct {
	text  string
	until time.Time // zero until it first shows
}

// toastTime is how long a toast shows.
const toastTime = 2500 * time.Millisecond

// Toast shows a short message over the bottom of the screen for a moment.
// Several show one after another.
func (c *Context) Toast(text string) { c.toasts = append(c.toasts, toast{text: text}) }

// drawToast shows the current toast, if any. It is called by End.
func (c *Context) drawToast() {
	t := now()
	for len(c.toasts) > 0 && !c.toasts[0].until.IsZero() && !t.Before(c.toasts[0].until) {
		c.toasts = append(c.toasts[:0], c.toasts[1:]...)
	}
	if len(c.toasts) == 0 || c.viewport.Empty() {
		return
	}
	cur := &c.toasts[0]
	if cur.until.IsZero() {
		cur.until = t.Add(toastTime)
	}
	c.RequestFrameAfter(cur.until.Sub(t))

	st, safe := c.Style, c.SafeArea()
	font := st.Font
	th, pad := c.TextHeight(font), st.Padding
	w := min(c.TextWidth(font, cur.text)+pad*4, max(safe.W-pad*2, 1))
	h := th + pad*2
	r := Rect{X: safe.X + (safe.W-w)/2, Y: safe.Y + safe.H - h - pad*2, W: w, H: h}
	v := View{
		Fill: st.Colors[ColorText], Radius: h / 2, Shadow: 16, Pressable: true, Label: cur.text,
		Motion: Motion{Enter: Fade | EdgeBottom | Near, Exit: Fade},
	}
	// Each is a view of its own, so that one fades out as the next comes in.
	id := hashUint64(hashString(hashInitial, cur.text), uint64(cur.until.UnixNano()))
	if c.beginRootView(id, r, r, toastZ, &v).Submitted() {
		cur.until = t
		c.RequestFrame()
	}
	c.drawControlText(cur.text, r, st.Colors[ColorWindowBG], OptAlignCenter)
	c.endRootView()
}
