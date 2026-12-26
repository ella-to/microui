package desk

import (
	"math"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/host"
)

// Mods are the modifier keys held down.
type Mods uint8

const (
	Shift Mods = 1 << iota
	Ctrl
	Alt   // Option on a Mac
	Super // Command on a Mac
)

// Key is a key: the character it types, in lower case, or one of these.
type Key rune

const (
	KeyEnter Key = 0x110000 + iota // beyond all characters
	KeyTab
	KeyEscape
	KeyBackspace
	KeyDelete
	KeyLeft
	KeyRight
	KeyUp
	KeyDown
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeyInsert
	KeySpace Key = ' '
)

// uiKeys are the keys a microui.Context knows.
var uiKeys = map[Key]microui.Key{
	KeyEnter: microui.KeyReturn, KeyTab: microui.KeyTab, KeyEscape: microui.KeyEscape, KeyBackspace: microui.KeyBackspace,
	KeyDelete: microui.KeyDelete, KeyLeft: microui.KeyLeft, KeyRight: microui.KeyRight, KeyUp: microui.KeyUp, KeyDown: microui.KeyDown,
	KeyHome: microui.KeyHome, KeyEnd: microui.KeyEnd, KeyPageUp: microui.KeyPageUp, KeyPageDown: microui.KeyPageDown,
}

// primary is the modifier of shortcuts such as copying.
func (h *Host) primary() Mods {
	if h.sys == Mac {
		return Super
	}
	return Ctrl
}

func (h *Host) sendKey(k microui.Key, down bool) {
	e := host.Event{Kind: host.Key, A: float32(k)}
	if down {
		e.B = 1
	}
	h.send(e)
}

// setMods takes note of the modifiers, and tells the UI.
func (h *Host) setMods(m Mods) {
	for _, b := range []struct {
		m Mods
		k microui.Key
	}{{Shift, microui.KeyShift}, {Ctrl | Super, microui.KeyCtrl}, {Alt, microui.KeyAlt}} {
		if on := m&b.m != 0; on != (h.mods&b.m != 0) {
			h.sendKey(b.k, on)
		}
	}
	h.mods = m
}

// SetMods reports which modifiers are held.
func (h *Host) SetMods(m Mods) { h.setMods(m) }

// KeyUp reports that a key went up.
func (h *Host) KeyUp(k Key, m Mods) {
	h.setMods(m)
	if u := uiKeys[k]; u != 0 && h.focusedField() == nil {
		h.sendKey(u, false)
	}
}

// KeyDown reports that a key went down, or repeats, and whether that did
// something. If not, and the key types something, Type is to be called with
// that.
func (h *Host) KeyDown(k Key, m Mods) bool {
	h.setMods(m)
	defer h.refresh()
	if h.popup != nil {
		if k == KeyEscape {
			h.closePopup()
		} else {
			h.popup.key(k)
		}
		return true
	}
	f := h.focusedField()
	if f != nil && f.pre != "" {
		return false // the input method's
	}
	primary := h.primary()
	switch {
	case k == KeyTab && m&^Shift == 0:
		if f == nil && h.focus == nil {
			h.uiKey(k)
		}
		h.tab(m&Shift != 0)
		return true
	case k == KeyEscape:
		if h.handler == nil || !h.handler.Back() {
			if f != nil {
				h.setFocus(nil, true)
			} else {
				h.uiKey(k)
			}
		}
		return true
	case h.sys == Mac && k == '[' && m == Super, h.sys != Mac && k == KeyLeft && m == Alt:
		return h.handler != nil && h.handler.Back()
	}
	if f != nil {
		return f.key(h, k, m)
	}

	// To the UI, for controls and shortcuts of its own.
	h.uiKey(k)
	switch {
	case k == 'c' && m == primary:
		h.uiPress(microui.KeyCopy)
	case k == 'x' && m == primary:
		h.uiPress(microui.KeyCut)
	case k == 'a' && m == primary:
		h.uiPress(microui.KeySelectAll)
	}
	if m&primary != 0 && m&Alt == 0 || h.sys != Mac && m&^Shift == Alt { // not AltGr, which is both
		// The letter of a shortcut is not typed, but the UI can see it.
		if k > ' ' && k < 0x110000 {
			h.send(host.Event{Kind: host.Type, Text: string(rune(k))})
			return true
		}
	}

	if v := h.focus; v != nil && v.slot >= 0 && h.keyOn(v, k) {
		return true
	}
	return h.scrollKey(k, m)
}

func (h *Host) uiKey(k Key) {
	if u := uiKeys[k]; u != 0 {
		h.sendKey(u, true)
	}
}

func (h *Host) uiPress(k microui.Key) {
	h.sendKey(k, true)
	h.sendKey(k, false)
}

// keyOn has what has the focus, other than a field, handle a key.
func (h *Host) keyOn(v *view, k Key) bool {
	if v.state&stateDisabled != 0 {
		return false
	}
	at := h.bounds(v)
	x, y := at.X+at.W/2, at.Y+at.H/2
	switch v.kind {
	case kindButton, kindView:
		if k == KeyEnter || k == KeySpace {
			h.activate(v, x, y, false)
			return true
		}
	case kindDate:
		if k == KeyEnter || k == KeySpace || k == KeyDown {
			h.openCalendar(v)
			return true
		}
	case kindZoom:
		return v.zoom.key(h, k)
	case kindSlider:
		by := map[Key]float64{KeyLeft: -0.05, KeyDown: -0.05, KeyRight: 0.05, KeyUp: 0.05, KeyPageDown: -0.2, KeyPageUp: 0.2, KeyHome: -1, KeyEnd: 1}[k]
		if by != 0 {
			h.slide(v, v.value+by)
			return true
		}
	}
	return false
}

// scrollKey scrolls with the keyboard: what has the focus, or else what the
// mouse is over.
func (h *Host) scrollKey(k Key, m Mods) bool {
	v := scrollable(h.focus, true, true)
	if v == nil {
		v = scrollable(h.pointers.under, true, true)
	}
	if v == nil {
		v = h.mainScroller(h.root)
	}
	if v == nil {
		return false
	}
	page := max(v.h*0.9, 1)
	switch k {
	case KeyUp:
		h.ease(v, 0, -48)
	case KeyDown:
		h.ease(v, 0, 48)
	case KeyLeft:
		h.ease(v, -48, 0)
	case KeyRight:
		h.ease(v, 48, 0)
	case KeyPageUp:
		h.ease(v, 0, -page)
	case KeyPageDown:
		h.ease(v, 0, page)
	case KeySpace:
		if m&Shift != 0 {
			page = -page
		}
		h.ease(v, 0, page)
	case KeyHome:
		h.ease(v, 0, -v.contentH)
	case KeyEnd:
		h.ease(v, 0, v.contentH)
	default:
		return false
	}
	return true
}

// mainScroller returns the first thing in front that scrolls.
func (h *Host) mainScroller(v *view) *view {
	for i := len(v.kids) - 1; i >= 0; i-- {
		k := v.kids[i]
		if k.slot < 0 || k.state&stateInert != 0 && (k.kind == kindGroup || k.kind == kindView) {
			continue
		}
		if s := scrollable(k, false, true); s != nil && s == k {
			return s
		}
		if s := h.mainScroller(k); s != nil {
			return s
		}
	}
	return nil
}

// Type reports that text was typed: by a key that did nothing else, or by an
// input method.
func (h *Host) Type(s string) {
	defer h.refresh()
	if h.popup != nil {
		return
	}
	if f := h.focusedField(); f != nil {
		f.pre = ""
		f.insert(h, s, editType)
		return
	}
	h.send(host.Event{Kind: host.Type, Text: s})
}

// Compose reports what an input method is composing, to be shown but not yet
// typed, and how many bytes into it the caret is.
func (h *Host) Compose(s string, caret int) {
	if f := h.focusedField(); f != nil {
		f.compose(h, s, caret)
		h.refresh()
	}
}

// Paste delivers the clipboard's text, after ReadClipboard.
func (h *Host) Paste(s string) {
	v := h.pasteInto
	h.pasteInto = nil
	if v == nil || v.slot < 0 || h.focus != v {
		return
	}
	v.field.insert(h, s, editOther)
	h.refresh()
}

// Command has the focused text field do something the platform calls by name,
// and reports whether there is one.
func (h *Host) Command(c Command, extend bool) bool {
	f := h.focusedField()
	if f == nil {
		return false
	}
	f.do(h, c, extend)
	h.refresh()
	return true
}

// ---- focus --------------------------------------------------------------------------------

// focusedField returns the text field that has the focus, or nil.
func (h *Host) focusedField() *field {
	if h.focus == nil || h.focus.slot < 0 {
		return nil
	}
	return h.focus.field
}

// setFocus gives v the focus, or nothing. ring says that it is to show, as
// when it comes by keyboard.
func (h *Host) setFocus(v *view, ring bool) {
	h.ring = ring
	was := h.focus
	if was == v {
		return
	}
	h.focus = v
	if was != nil && was.field != nil && was.slot >= 0 {
		was.field.blur()
		h.send(host.Event{Kind: host.Focus, Slot: was.slot})
	}
	if v != nil && v.field != nil && v.slot >= 0 {
		v.field.gain(h)
		h.send(host.Event{Kind: host.Focus, Slot: v.slot, A: 1})
	}
	h.refresh()
}

// focusable reports whether the keyboard can get to v.
func (v *view) focusable() bool { return v.responds() && v.state&stateDisabled == 0 && v.slot >= 0 }

// tab moves the focus to the next or previous thing that can have it.
func (h *Host) tab(back bool) {
	var all []*view
	var walk func(v *view)
	walk = func(v *view) {
		if v.slot < 0 || v.state&stateInert != 0 && (v.kind == kindGroup || v.kind == kindView) {
			return
		}
		if v.focusable() {
			all = append(all, v)
		}
		for _, k := range v.kids {
			walk(k)
		}
	}
	walk(h.root)
	if len(all) == 0 {
		return
	}
	at := -1
	for i, v := range all {
		if v == h.focus {
			at = i
		}
	}
	switch {
	case back && at <= 0:
		at = len(all) - 1
	case back:
		at--
	default:
		at = (at + 1) % len(all)
	}
	h.setFocus(all[at], true)
	h.reveal(all[at])
}

// reveal scrolls what v is in so that it can be seen.
func (h *Host) reveal(v *view) {
	r := Rect{0, 0, v.w, v.h}
	for ; v.parent != nil; v = v.parent {
		p := v.parent
		r.X, r.Y = r.X+v.x, r.Y+v.y
		if p.kind != kindScroll {
			continue
		}
		const gap = 12
		x, y := p.scrollX, p.scrollY
		x = min(x, r.X-gap)
		x = max(x, r.X+min(r.W, p.w-2*gap)+gap-p.w)
		y = min(y, r.Y-gap)
		y = max(y, r.Y+min(r.H, p.h-2*gap)+gap-p.h)
		if math.Abs(x-p.scrollX) > 0.5 || math.Abs(y-p.scrollY) > 0.5 {
			h.stopFling(p)
			h.scrollTo(p, x, y)
		}
		r.X, r.Y = r.X-p.scrollX, r.Y-p.scrollY
	}
}
