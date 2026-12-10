package microui

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

// ---- textbox ------------------------------------------------------------------

// now is the textbox's clock, indirect so tests can control double-click
// timing.
var now = time.Now

// Double-click detection: two left presses within doubleClickWindow landing
// at most doubleClickSlop text units apart select the word under the caret.
const (
	doubleClickWindow = 400 * time.Millisecond
	doubleClickSlop   = 5
)

func (e *textEdit) hasSel() bool { return e.cursor != e.anchor }
func (e *textEdit) selMin() int  { return min(e.cursor, e.anchor) }
func (e *textEdit) selMax() int  { return max(e.cursor, e.anchor) }

func (e *textEdit) clampTo(n int) {
	e.cursor = clampI(e.cursor, 0, n)
	e.anchor = clampI(e.anchor, 0, n)
}

// replaceSel replaces the selected rune range of s (or splices at the caret
// when nothing is selected) with ins, leaving the caret after the insertion.
func (e *textEdit) replaceSel(s, ins string) string {
	lo, hi := e.selMin(), e.selMax()
	out := s[:runeOffset(s, lo)] + ins + s[runeOffset(s, hi):]
	e.cursor = lo + utf8.RuneCountInString(ins)
	e.anchor = e.cursor
	return out
}

// runeOffset returns the byte offset of the i-th rune of s (len(s) when i is
// past the end). Slicing a string at it does not allocate.
func runeOffset(s string, i int) int {
	if i <= 0 {
		return 0
	}
	for bi := range s {
		if i == 0 {
			return bi
		}
		i--
	}
	return len(s)
}

// textDisplay returns what a textbox draws: the value itself, or one
// PasswordMask rune per rune when OptPassword is set. Editing indices are
// interchangeable between the two because the mapping is rune-for-rune.
func textDisplay(s string, opt Option) string {
	if !opt.has(OptPassword) {
		return s
	}
	return strings.Repeat(string(PasswordMask), utf8.RuneCountInString(s))
}

// textIndexAt returns the rune index in disp whose caret position is nearest
// to x, given the text's left edge textx.
func (c *Context) textIndexAt(disp string, font Font, textx, x int) int {
	best, bestDist := 0, math.MaxInt
	i := 0
	for bi := range disp {
		d := textx + c.TextWidth(font, disp[:bi]) - x
		abs := d
		if abs < 0 {
			abs = -abs
		}
		if abs < bestDist {
			best, bestDist = i, abs
		}
		if d >= 0 {
			return best
		}
		i++
	}
	d := textx + c.TextWidth(font, disp) - x
	if d < 0 {
		d = -d
	}
	if d < bestDist {
		best = i
	}
	return best
}

// wordBoundsAt returns the rune boundaries of the word containing rune index
// i: a run of non-space runes, or the run of spaces i falls in.
func wordBoundsAt(s string, i int) (lo, hi int) {
	disp := []rune(s)
	if len(disp) == 0 {
		return 0, 0
	}
	i = min(i, len(disp)-1)
	space := unicode.IsSpace(disp[i])
	lo, hi = i, i+1
	for lo > 0 && unicode.IsSpace(disp[lo-1]) == space {
		lo--
	}
	for hi < len(disp) && unicode.IsSpace(disp[hi]) == space {
		hi++
	}
	return lo, hi
}

// TextboxRaw is the low-level text box: it edits buf for the control id at
// rect r. Unlike microui there is no fixed buffer size; the string grows as
// typed.
//
// While focused it supports full caret editing: arrows (with Shift extending
// the selection and Ctrl jumping to the ends), Home/End, Delete/Backspace,
// KeySelectAll, click to place the caret, drag to select, and double-click to
// select a word. Long values scroll horizontally to keep the caret visible.
// Backends that only report the classic key bits keep the old append/erase
// behavior, since the caret then simply stays at the end.
func (c *Context) TextboxRaw(buf *string, id ID, r Rect, opt Option) Result {
	var res Result
	c.UpdateControl(id, r, opt|OptHoldFocus)

	font := c.Style.Font
	ed := &c.textEdit

	var cachedDisp string
	hasCachedDisp := false

	if c.focus == id {
		s := *buf
		n := utf8.RuneCountInString(s)
		if ed.id != id {
			// gaining focus: caret at the end, nothing selected
			*ed = textEdit{id: id, cursor: n, anchor: n}
		}
		ed.clampTo(n)

		// mouse: click to place the caret, drag to select, double-click for
		// the word under the caret
		wantClick := c.mousePressed&MouseLeft != 0 && c.hover == id
		if wantClick || ed.drag {
			cachedDisp = textDisplay(s, opt)
			hasCachedDisp = true
			textx := r.X + c.Style.Padding - ed.scroll
			if wantClick {
				i := c.textIndexAt(cachedDisp, font, textx, c.mousePos.X)
				t := now()
				dx := c.mousePos.X - ed.lastClickX
				if dx < 0 {
					dx = -dx
				}
				if t.Sub(ed.lastClick) < doubleClickWindow && dx <= doubleClickSlop {
					ed.anchor, ed.cursor = wordBoundsAt(cachedDisp, i)
				} else {
					ed.cursor, ed.anchor = i, i
					ed.drag = true
				}
				ed.lastClick, ed.lastClickX = t, c.mousePos.X
			}
			if ed.drag {
				if c.mouseDown&MouseLeft != 0 {
					ed.cursor = c.textIndexAt(cachedDisp, font, textx, c.mousePos.X)
				} else {
					ed.drag = false
				}
			}
		}

		// keyboard: modifiers may arrive either held (keyDown) or synthesized
		// around a key event (keyPressed), e.g. by the terminal backend
		mods := c.keyDown | c.keyPressed
		shift := mods&KeyShift != 0
		ctrl := mods&KeyCtrl != 0
		k := c.keyPressed

		// moveTo places the caret, extending the selection while Shift is
		// held and collapsing it otherwise.
		moveTo := func(i int) {
			ed.cursor = clampI(i, 0, n)
			if !shift {
				ed.anchor = ed.cursor
			}
		}
		switch {
		case k&KeyLeft != 0:
			switch {
			case ctrl:
				moveTo(0)
			case ed.hasSel() && !shift:
				ed.cursor = ed.selMin()
				ed.anchor = ed.cursor
			default:
				moveTo(ed.cursor - 1)
			}
		case k&KeyRight != 0:
			switch {
			case ctrl:
				moveTo(n)
			case ed.hasSel() && !shift:
				ed.cursor = ed.selMax()
				ed.anchor = ed.cursor
			default:
				moveTo(ed.cursor + 1)
			}
		case k&KeyHome != 0:
			moveTo(0)
		case k&KeyEnd != 0:
			moveTo(n)
		}
		if k&KeySelectAll != 0 {
			ed.anchor, ed.cursor = 0, n
		}

		// handle text input
		if c.inputText != "" {
			s = ed.replaceSel(s, c.inputText)
			n = utf8.RuneCountInString(s)
			res |= ResChange
		}
		// handle backspace / delete (the selection if any, one rune otherwise)
		if k&KeyBackspace != 0 {
			if !ed.hasSel() && ed.cursor > 0 {
				ed.anchor = ed.cursor - 1
			}
			if ed.hasSel() {
				s = ed.replaceSel(s, "")
				n = utf8.RuneCountInString(s)
				res |= ResChange
			}
		}
		if k&KeyDelete != 0 {
			if !ed.hasSel() && ed.cursor < n {
				ed.anchor = ed.cursor + 1
			}
			if ed.hasSel() {
				s = ed.replaceSel(s, "")
				res |= ResChange
			}
		}
		// handle return
		if k&KeyReturn != 0 {
			c.SetFocus(0)
			res |= ResSubmit
		}
		if res.Changed() {
			*buf = s
		}
	} else if ed.id == id {
		ed.id = 0 // lost focus: forget the editing state
	}

	// draw
	c.DrawControlFrame(id, r, ColorBase, opt)
	display := cachedDisp
	if !hasCachedDisp || res.Changed() {
		display = textDisplay(*buf, opt)
	}
	if c.focus != id {
		c.DrawControlText(display, r, ColorText, opt)
		return res
	}

	color := c.Style.Colors[ColorText]
	texth := c.TextHeight(font)
	texty := r.Y + (r.H-texth)/2
	pad := c.Style.Padding

	// scroll to keep the caret inside the visible span
	cw := c.TextWidth(font, display[:runeOffset(display, ed.cursor)])
	inner := max(r.W-pad*2-1, 1)
	if cw-ed.scroll > inner {
		ed.scroll = cw - inner
	}
	if cw-ed.scroll < 0 {
		ed.scroll = cw
	}
	textx := r.X + pad - ed.scroll

	cr := r.Intersect(c.GetClipRect())
	if !cr.Empty() {
		if ed.hasSel() {
			x0 := textx + c.TextWidth(font, display[:runeOffset(display, ed.selMin())])
			x1 := textx + c.TextWidth(font, display[:runeOffset(display, ed.selMax())])
			if sel := (Rect{X: x0, Y: texty, W: x1 - x0, H: texth}).Intersect(cr); !sel.Empty() {
				c.pushCommand(Command{Type: CommandRect, Rect: sel, Color: c.Style.Colors[ColorSelection]})
			}
		}
		dw := cw
		if ed.cursor != utf8.RuneCountInString(display) {
			dw = c.TextWidth(font, display)
		}
		c.drawTextClipped(font, display, Vec2{X: textx, Y: texty}, dw, texth, color, cr)
		if caret := (Rect{X: textx + cw, Y: texty, W: 1, H: texth}).Intersect(cr); !caret.Empty() {
			c.pushCommand(Command{Type: CommandRect, Rect: caret, Color: color})
		}
	}
	return res
}

// Textbox draws an editable single-line text box bound to buf. The result is
// Changed when the text was edited and Submitted when Enter was pressed. buf
// must persist across frames: its address is the control's identity.
func (c *Context) Textbox(buf *string) Result {
	return c.TextboxEx(buf, 0)
}

// TextboxPassword draws a textbox that shows PasswordMask in place of each
// rune while editing buf normally.
func (c *Context) TextboxPassword(buf *string) Result {
	return c.TextboxEx(buf, OptPassword)
}

// TextboxEx draws an editable text box with options.
func (c *Context) TextboxEx(buf *string, opt Option) Result {
	id := c.idFromPtr(unsafe.Pointer(buf))
	r := c.LayoutNext()
	return c.TextboxRaw(buf, id, r, opt)
}
