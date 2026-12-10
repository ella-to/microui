package microui

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

// TextField configures an editable text field. The zero value is a plain
// single-line textbox.
//
//	ctx.TextField(&app.email, microui.TextField{
//	    Hint:     "you@example.com",
//	    Keyboard: microui.KeyboardEmail,
//	    Autofill: microui.AutofillEmail,
//	})
//
// Keyboard, Return, Caps, Autofill and NoCorrect advise platforms with those
// notions (phones, browsers); others ignore them.
type TextField struct {
	// Hint shows, dimmed, while the field is empty.
	Hint string
	// Multiline makes a text area: the text wraps, Return starts a new line,
	// and Ctrl-Return submits where a renderer reports it.
	Multiline bool
	// MaxLen limits the value to so many runes; 0 is no limit.
	MaxLen int
	// ReadOnly lets the text be selected and copied but not changed.
	ReadOnly bool
	// SelectOnFocus selects the whole value when the field gains focus.
	SelectOnFocus bool

	Keyboard  Keyboard
	Return    ReturnKey
	Caps      Caps
	Autofill  Autofill
	NoCorrect bool // no autocorrection or spell checking

	// Opt is OptPassword, an alignment, OptNoInteract, OptNoFrame...
	Opt Option
}

// Keyboard is the on-screen keyboard that suits a field's content.
type Keyboard uint8

const (
	KeyboardText Keyboard = iota
	KeyboardEmail
	KeyboardURL
	KeyboardNumber  // digits
	KeyboardDecimal // digits and a decimal separator
	KeyboardPhone
	KeyboardSearch
)

// ReturnKey labels an on-screen keyboard's return key.
type ReturnKey uint8

const (
	ReturnDefault ReturnKey = iota
	ReturnDone
	ReturnGo
	ReturnNext
	ReturnSearch
	ReturnSend
)

// Caps is what an on-screen keyboard capitalizes.
type Caps uint8

const (
	CapsSentences Caps = iota
	CapsNone
	CapsWords
	CapsAll
)

// Autofill is what a field holds, for a password manager or address book to
// fill in.
type Autofill uint8

const (
	AutofillNone Autofill = iota
	AutofillUsername
	AutofillPassword
	AutofillNewPassword
	AutofillOneTimeCode
	AutofillEmail
	AutofillName
	AutofillPhone
	AutofillAddress
)

// fit cuts s to what the field's MaxLen leaves room for beside used runes.
func (f *TextField) fit(s string, used int) string {
	if f.MaxLen <= 0 {
		return s
	}
	return s[:runeOffset(s, f.MaxLen-used)]
}

// singleLine returns s with its line breaks turned into spaces.
func singleLine(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	return lineBreaks.Replace(s)
}

var lineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

// Copy puts text on the system clipboard, on renderers that have one.
func (c *Context) Copy(text string) {
	if c.SetClipboard != nil {
		c.SetClipboard(text)
	}
}

// TextSelected reports whether the focused text field has text selected that
// KeyCopy would copy. It does not know about native fields, which handle
// copying themselves.
func (c *Context) TextSelected() bool {
	return c.focus != 0 && c.focus == c.textEdit.id && c.textEdit.hasSel()
}

// hintColor is the color of a field's hint.
func (c *Context) hintColor() Color {
	return c.Style.Colors[ColorText].Lerp(c.Style.Colors[ColorBase], 0.5)
}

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
	// Stray bytes of invalid UTF-8 can join into a rune, leaving fewer than
	// the parts had.
	e.cursor = min(lo+utf8.RuneCountInString(ins), utf8.RuneCountInString(out))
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

// beginEdit returns the editing state for the focused field id, starting it
// if the field just gained focus.
func (c *Context) beginEdit(id ID, s string, f *TextField) (ed *textEdit, gained bool) {
	ed = &c.textEdit
	n := utf8.RuneCountInString(s)
	if ed.id != id {
		gained = true
		*ed = textEdit{id: id, cursor: n, anchor: n} // caret at the end, nothing selected
		if f.SelectOnFocus {
			ed.anchor = 0
		}
	}
	ed.clampTo(n)
	return ed, gained
}

// clickText handles a press at rune index i of disp: it places the caret and
// starts a drag, or selects the word there on a double click.
func (c *Context) clickText(disp string, i int) {
	ed := &c.textEdit
	t := now()
	dx := c.mousePos.X - ed.lastClickX
	if dx < 0 {
		dx = -dx
	}
	if t.Sub(ed.lastClick) < doubleClickWindow && dx <= doubleClickSlop {
		ed.anchor, ed.cursor = wordBoundsAt(disp, i)
	} else {
		ed.cursor, ed.anchor = i, i
		ed.drag = true
	}
	ed.lastClick, ed.lastClickX = t, c.mousePos.X
}

// editText applies this frame's keys and typing to s, the focused field's
// value, and reports whether that changed it. Home and End go to rune indices
// home and end.
func (c *Context) editText(s string, f *TextField, home, end int) (string, bool) {
	if c.keyPressed == 0 && c.inputText == "" {
		return s, false
	}
	ed := &c.textEdit
	n := utf8.RuneCountInString(s)
	changed := false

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
	case k&KeyHome != 0 && ctrl:
		moveTo(0)
	case k&KeyEnd != 0 && ctrl:
		moveTo(n)
	case k&KeyHome != 0:
		moveTo(home)
	case k&KeyEnd != 0:
		moveTo(end)
	}
	if k&KeySelectAll != 0 {
		ed.anchor, ed.cursor = 0, n
	}

	// replace swaps the selection for ins.
	replace := func(ins string) {
		s = ed.replaceSel(s, ins)
		n = utf8.RuneCountInString(s)
		changed = true
	}
	if k&(KeyCopy|KeyCut) != 0 && ed.hasSel() && !f.Opt.has(OptPassword) {
		c.Copy(s[runeOffset(s, ed.selMin()):runeOffset(s, ed.selMax())])
		if k&KeyCut != 0 && !f.ReadOnly {
			replace("")
		}
	}
	if f.ReadOnly {
		return s, false
	}
	if ins := c.inputText; ins != "" {
		if !f.Multiline {
			ins = singleLine(ins)
		}
		if ins = f.fit(ins, n-(ed.selMax()-ed.selMin())); ins != "" {
			replace(ins)
		}
	}
	// backspace / delete remove the selection if any, one rune otherwise
	if k&KeyBackspace != 0 {
		if !ed.hasSel() && ed.cursor > 0 {
			ed.anchor = ed.cursor - 1
		}
		if ed.hasSel() {
			replace("")
		}
	}
	if k&KeyDelete != 0 {
		if !ed.hasSel() && ed.cursor < n {
			ed.anchor = ed.cursor + 1
		}
		if ed.hasSel() {
			replace("")
		}
	}
	return s, changed
}

// Textbox draws an editable single-line text box bound to buf. The result is
// Changed when the text was edited and Submitted when Enter was pressed. buf
// must persist across frames: its address is the control's identity.
func (c *Context) Textbox(buf *string) Result {
	return c.TextField(buf, TextField{})
}

// TextboxPassword draws a textbox that shows PasswordMask in place of each
// rune while editing buf normally.
func (c *Context) TextboxPassword(buf *string) Result {
	return c.TextField(buf, TextField{Opt: OptPassword})
}

// TextboxEx draws an editable text box with options.
func (c *Context) TextboxEx(buf *string, opt Option) Result {
	return c.TextField(buf, TextField{Opt: opt})
}

// TextField draws an editable text field configured by f. Results and
// identity are as for Textbox.
func (c *Context) TextField(buf *string, f TextField) Result {
	id := c.idFromPtr(unsafe.Pointer(buf))
	r := c.LayoutNext()
	return c.textField(buf, id, r, &f)
}

// TextboxRaw is the low-level text box: it edits buf for the control id at
// rect r. Unlike microui there is no fixed buffer size; the string grows as
// typed.
//
// While focused it supports full caret editing: arrows (with Shift extending
// the selection and Ctrl jumping to the ends), Home/End, Delete/Backspace,
// KeySelectAll, KeyCopy and KeyCut, click to place the caret, drag to select,
// and double-click to select a word. Long values scroll horizontally to keep
// the caret visible. Backends that only report the classic key bits keep the
// old append/erase behavior, since the caret then simply stays at the end.
func (c *Context) TextboxRaw(buf *string, id ID, r Rect, opt Option) Result {
	return c.textField(buf, id, r, &TextField{Opt: opt})
}

// textField edits buf with whatever kind of field suits it.
func (c *Context) textField(buf *string, id ID, r Rect, f *TextField) Result {
	kind := WidgetTextbox
	if f.Multiline {
		kind = WidgetTextarea
	}
	if c.Widgets.Has(kind) {
		return c.widgetField(kind, buf, id, r, f)
	}
	if f.Multiline {
		return c.drawTextarea(buf, id, r, f)
	}
	return c.drawTextbox(buf, id, r, f)
}

// drawTextbox is a single-line field made of drawing commands.
func (c *Context) drawTextbox(buf *string, id ID, r Rect, f *TextField) Result {
	var res Result
	opt := f.Opt
	c.UpdateControl(id, r, opt|OptHoldFocus)

	font := c.Style.Font
	ed := &c.textEdit

	var cachedDisp string
	hasCachedDisp := false

	if c.focus == id {
		s := *buf
		_, gained := c.beginEdit(id, s, f)

		// mouse: click to place the caret, drag to select, double-click for
		// the word under the caret
		wantClick := c.mousePressed&MouseLeft != 0 && c.hover == id && !(gained && f.SelectOnFocus)
		if wantClick || ed.drag {
			cachedDisp = textDisplay(s, opt)
			hasCachedDisp = true
			textx := r.X + c.Style.Padding - ed.scroll
			if wantClick {
				c.clickText(cachedDisp, c.textIndexAt(cachedDisp, font, textx, c.mousePos.X))
			}
			if ed.drag {
				if c.mouseDown&MouseLeft != 0 {
					ed.cursor = c.textIndexAt(cachedDisp, font, textx, c.mousePos.X)
				} else {
					ed.drag = false
				}
			}
		}

		s, changed := c.editText(s, f, 0, utf8.RuneCountInString(s))
		if changed {
			*buf = s
			res |= ResChange
		}
		// handle return
		if c.keyPressed&KeyReturn != 0 {
			c.SetFocus(0)
			res |= ResSubmit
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
	hint := display == "" && f.Hint != ""
	if c.focus != id {
		if hint {
			c.drawControlText(f.Hint, r, c.hintColor(), opt)
		} else {
			c.DrawControlText(display, r, ColorText, opt)
		}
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
		if hint {
			c.drawTextClipped(font, f.Hint, Vec2{X: textx, Y: texty}, c.TextWidth(font, f.Hint), texth, c.hintColor(), cr)
		}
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
