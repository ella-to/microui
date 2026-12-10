package microui

import "unicode/utf8"

// textLine is a line of a text area: s[start:end] of its value. A soft line
// ends because the text wrapped there rather than at a newline.
type textLine struct {
	start, end int
	soft       bool
}

// wrapText splits s into lines at newlines and so that each fits width, at
// spaces where possible. Spaces at a wrap stay at the end of their line, even
// past the edge. There is always at least one line. The result is valid until
// the next call.
func (c *Context) wrapText(font Font, s string, width int) []textLine {
	lines := c.textLines[:0]
	start, x := 0, 0
	for p := 0; p < len(s); {
		if s[p] == '\n' {
			lines = append(lines, textLine{start: start, end: p})
			p++
			start, x = p, 0
			continue
		}
		// the next word, and the spaces after it
		q := p
		for q < len(s) && s[q] != ' ' && s[q] != '\n' {
			q++
		}
		w := c.TextWidth(font, s[p:q])
		if x > 0 && x+w > width {
			lines = append(lines, textLine{start: start, end: p, soft: true})
			start, x = p, 0
		}
		if w > width {
			// a word wider than the whole line breaks anywhere
			for p < q {
				_, n := utf8.DecodeRuneInString(s[p:])
				rw := c.TextWidth(font, s[p:p+n])
				if x > 0 && x+rw > width {
					lines = append(lines, textLine{start: start, end: p, soft: true})
					start, x = p, 0
				}
				x += rw
				p += n
			}
		} else {
			x += w
			p = q
		}
		for q < len(s) && s[q] == ' ' {
			q++
		}
		if q > p {
			x += c.TextWidth(font, s[p:q])
			p = q
		}
	}
	lines = append(lines, textLine{start: start, end: len(s)})
	c.textLines = lines
	return lines
}

// lineOf returns which of lines byte offset at is on. The boundary of a soft
// wrap belongs to the line after it.
func lineOf(lines []textLine, at int) int {
	for i := len(lines) - 1; i > 0; i-- {
		if lines[i].start <= at {
			return i
		}
	}
	return 0
}

// indexOnLine returns the rune index in s nearest to x on the given line.
func (c *Context) indexOnLine(font Font, s string, l textLine, x int) int {
	text := s[l.start:l.end]
	i := c.textIndexAt(text, font, 0, x)
	if l.soft && i > 0 && i == utf8.RuneCountInString(text) {
		i-- // the very end is the start of the next line
	}
	return utf8.RuneCountInString(s[:l.start]) + i
}

// Textarea draws an editable multi-line text box bound to buf, filling its
// cell: give the row a height. It wraps and scrolls; Return starts a new
// line. The result is Changed when the text was edited. As for Textbox, buf's
// address is the control's identity.
//
//	ctx.LayoutRow([]int{-1}, 120)
//	ctx.Textarea(&app.notes)
func (c *Context) Textarea(buf *string) Result {
	return c.TextField(buf, TextField{Multiline: true})
}

// drawTextarea is a multi-line field made of drawing commands.
func (c *Context) drawTextarea(buf *string, id ID, r Rect, f *TextField) Result {
	var res Result
	c.UpdateControl(id, r, f.Opt|OptHoldFocus)

	font := c.Style.Font
	th := max(c.TextHeight(font), 1)
	in := r.Expand(-c.Style.Padding)
	if in.H < th { // too short to pad
		in.Y, in.H = r.Y, r.H
	}
	width := max(in.W-1, 1) // the caret fits after a full line
	ed := &c.textEdit
	s := *buf
	lines := c.wrapText(font, s, width)

	if c.focus == id {
		_, gained := c.beginEdit(id, s, f)
		before := *ed

		// mouse: click to place the caret, drag to select, double-click for a
		// word, wheel to scroll
		click := c.mousePressed&MouseLeft != 0 && c.hover == id && !(gained && f.SelectOnFocus)
		if click || ed.drag {
			line := clampI((c.mousePos.Y-in.Y+ed.scroll)/th, 0, len(lines)-1)
			if c.mousePos.Y < in.Y-ed.scroll {
				line = 0
			}
			i := c.indexOnLine(font, s, lines[line], c.mousePos.X-in.X)
			if click {
				c.clickText(s, i)
			}
			if ed.drag {
				if c.mouseDown&MouseLeft != 0 {
					ed.cursor = i
				} else {
					ed.drag = false
				}
			}
		}

		// keys
		k := c.keyPressed
		vertical := false
		line := lineOf(lines, runeOffset(s, ed.cursor))
		switch page := max(in.H/th-1, 1); {
		case k&KeyUp != 0:
			vertical = c.moveLines(s, lines, line, -1)
		case k&KeyDown != 0:
			vertical = c.moveLines(s, lines, line, 1)
		case k&KeyPageUp != 0:
			vertical = c.moveLines(s, lines, line, -page)
		case k&KeyPageDown != 0:
			vertical = c.moveLines(s, lines, line, page)
		}
		l := lines[lineOf(lines, runeOffset(s, ed.cursor))]
		home := utf8.RuneCountInString(s[:l.start])
		end := home + utf8.RuneCountInString(s[l.start:l.end])
		if l.soft && end > home {
			end--
		}
		s, changed := c.editText(s, f, home, end)
		if k&KeyReturn != 0 {
			switch {
			case (c.keyDown|k)&KeyCtrl != 0:
				c.SetFocus(0)
				res |= ResSubmit
			case !f.ReadOnly && f.fit("\n", utf8.RuneCountInString(s)-(ed.selMax()-ed.selMin())) != "":
				s = ed.replaceSel(s, "\n")
				changed = true
			}
		}
		if changed {
			*buf = s
			res |= ResChange
			lines = c.wrapText(font, s, width)
		}
		moved := gained || changed || ed.cursor != before.cursor || ed.anchor != before.anchor
		if moved && !vertical {
			ed.goal = 0
		}

		// scroll: follow the caret when it moves, the wheel when it turns
		if moved {
			y := lineOf(lines, runeOffset(s, ed.cursor)) * th
			ed.scroll = clampI(ed.scroll, y+th-in.H, y)
		}
		limit := max(len(lines)*th-in.H, 0)
		if limit > 0 && c.scrollDelta.Y != 0 && c.MouseOver(r) {
			ed.scroll += c.scrollDelta.Y
			c.scrollTarget = nil // rather than what the area is in
		}
		ed.scroll = clampI(ed.scroll, 0, limit)
	} else if ed.id == id {
		ed.id = 0 // lost focus: forget the editing state
	}

	// draw
	focused := c.focus == id
	c.DrawControlFrame(id, r, ColorBase, f.Opt)
	cr := in.Intersect(c.GetClipRect())
	if cr.Empty() {
		return res
	}
	s = *buf
	scroll, caret, lo, hi := 0, -1, 0, 0
	if focused {
		scroll = ed.scroll
		caret = runeOffset(s, ed.cursor)
		lo, hi = runeOffset(s, ed.selMin()), runeOffset(s, ed.selMax())
	}
	if s == "" && f.Hint != "" {
		c.drawTextClipped(font, f.Hint, Vec2{X: in.X, Y: in.Y}, c.TextWidth(font, f.Hint), th, c.hintColor(), cr)
	}
	caretLine := -1
	if caret >= 0 {
		caretLine = lineOf(lines, caret)
	}
	color := c.Style.Colors[ColorText]
	for i := max(cr.Y-in.Y+scroll, 0) / th; i < len(lines); i++ {
		l := lines[i]
		y := in.Y + i*th - scroll
		if y >= cr.Y+cr.H {
			break
		}
		if a, b := max(lo, l.start), min(hi, l.end); lo < hi && lo <= l.end && hi >= l.start && a <= b {
			x0 := c.TextWidth(font, s[l.start:a])
			x1 := c.TextWidth(font, s[l.start:b])
			if hi > l.end && !l.soft {
				x1 += c.TextWidth(font, " ") // show that the newline is selected
			}
			if sel := (Rect{X: in.X + x0, Y: y, W: x1 - x0, H: th}).Intersect(cr); !sel.Empty() {
				c.pushCommand(Command{Type: CommandRect, Rect: sel, Color: c.Style.Colors[ColorSelection]})
			}
		}
		if text := s[l.start:l.end]; text != "" {
			c.drawTextClipped(font, text, Vec2{X: in.X, Y: y}, c.TextWidth(font, text), th, color, cr)
		}
		if i == caretLine {
			x := min(in.X+c.TextWidth(font, s[l.start:caret]), in.X+in.W-1) // trailing spaces may overhang
			if bar := (Rect{X: x, Y: y, W: 1, H: th}).Intersect(cr); !bar.Empty() {
				c.pushCommand(Command{Type: CommandRect, Rect: bar, Color: color})
			}
		}
	}
	return res
}

// moveLines moves the caret by lines from the given one, keeping to the
// column it was in before the first of a series of such moves. It returns
// true.
func (c *Context) moveLines(s string, lines []textLine, line, by int) bool {
	ed := &c.textEdit
	font := c.Style.Font
	if ed.goal == 0 {
		ed.goal = 1 + c.TextWidth(font, s[lines[line].start:runeOffset(s, ed.cursor)])
	}
	switch to := line + by; {
	case line == 0 && by < 0:
		ed.cursor = 0
	case line == len(lines)-1 && by > 0:
		ed.cursor = utf8.RuneCountInString(s)
	default:
		ed.cursor = c.indexOnLine(font, s, lines[clampI(to, 0, len(lines)-1)], ed.goal-1)
	}
	if (c.keyDown|c.keyPressed)&KeyShift == 0 {
		ed.anchor = ed.cursor
	}
	return true
}
