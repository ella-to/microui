package microui

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// oldText is Text as it was before rows were cached, to compare with.
func oldText(c *Context, text string) {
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
	line := func(line string) {
		r := c.LayoutNext()
		if len(line) == 0 {
			return
		}
		start, end, w, p := 0, 0, 0, 0
		for {
			q := p
			for q < len(line) && line[q] != ' ' {
				q++
			}
			ww := c.TextWidth(font, line[p:q])
			if end > start && w+ww > r.W {
				if r.Y <= cr.Y+cr.H && r.Y+th >= cr.Y && r.X <= cr.X+cr.W {
					c.drawTextClipped(font, line[start:end], Vec2{X: r.X, Y: r.Y}, w-spaceW, th, color, cr)
				}
				r = c.LayoutNext()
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
		if end > start && r.Y <= cr.Y+cr.H && r.Y+th >= cr.Y && r.X <= cr.X+cr.W {
			c.drawTextClipped(font, line[start:end], Vec2{X: r.X, Y: r.Y}, w, th, color, cr)
		}
	}
	for {
		nl := strings.IndexByte(text, '\n')
		if nl < 0 {
			line(text)
			break
		}
		line(text[:nl])
		text = text[nl+1:]
	}
	c.getLayout().nextRow += spacing - c.Style.Spacing
	c.Style.Spacing = spacing
	c.LayoutEndColumn()
}

// TestTextAsBefore draws random paragraphs both ways, scrolled to random
// places, and expects the same commands and layout.
func TestTextAsBefore(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	pieces := []string{"a", "word", "longerword", "averyveryverylongwordindeed", " ", "  ", "\n", "\n\n", "é", "سلام", "👋🏽"}
	frame := func(c *Context, scroll int, ui func()) ([]Command, Rect, Vec2) {
		var last Rect
		var next Vec2
		c.Begin()
		if c.BeginScreen("s").Active() {
			c.GetCurrentContainer().Scroll.Y = scroll
			c.LayoutRow([]int{-1}, 0)
			c.Label("before")
			ui()
			last = c.LastRect
			c.Label("after")
			next = Vec2{c.LastRect.X, c.LastRect.Y}
			c.EndScreen()
		}
		c.End()
		return slices.Collect(c.Commands()), last, next
	}
	for i := range 400 {
		var sb strings.Builder
		for range rnd.IntN(60) {
			sb.WriteString(pieces[rnd.IntN(len(pieces))])
			if rnd.IntN(2) == 0 {
				sb.WriteByte(' ')
			}
		}
		text := sb.String()
		width := 20 + rnd.IntN(300)
		scroll := rnd.IntN(400)
		spacing := rnd.IntN(3) - 1
		mk := func() *Context {
			c := layoutCtx()
			c.InputViewport(width, 120, Insets{})
			c.Style.LineSpacing = spacing
			return c
		}
		a, b := mk(), mk()
		for range 2 { // the second time from the cache
			want, wl, wn := frame(a, scroll, func() { oldText(a, text) })
			got, gl, gn := frame(b, scroll, func() { b.Text(text) })
			if !slices.Equal(want, got) || wl != gl || wn != gn {
				t.Fatalf("case %d: %q at width %d, scrolled %d:\nwant %v %v %v\ngot  %v %v %v", i, text, width, scroll, want, wl, wn, got, gl, gn)
			}
		}
	}
}
