package microui

import "unsafe"

// This file is about what is visible: the parts of the surface that the
// on-screen keyboard and rounded corners leave, where things are on it, and
// how the user likes it to look.
//
// As the keyboard comes and goes, or follows a finger that drags it away,
// renderers with native widgets lay the UI out anew in step with it. So
// whatever depends on Keyboard, SafeArea or Visible moves along with the
// keyboard, with nothing to animate.

// InputKeyboard reports how much of the bottom of the surface the on-screen
// keyboard covers.
func (c *Context) InputKeyboard(height int) { c.keyboard = max(height, 0) }

// InputCorners reports the radius of the surface's rounded corners.
func (c *Context) InputCorners(radius int) { c.corners = max(radius, 0) }

// Keyboard returns how much of the bottom of the surface the on-screen
// keyboard covers, or 0 if it is away.
//
// SafeArea excludes that already, so screens shrink to stay clear of it. Set
// KeyboardOver to have the keyboard come up over the UI instead, and decide
// what moves with BeginKeyboardAware or KeyboardOverlap.
func (c *Context) Keyboard() int { return c.keyboard }

// InputAppearance reports whether the user has chosen dark colors, and how
// much larger than usual they want text.
func (c *Context) InputAppearance(dark bool, textScale float64) {
	c.dark, c.textScale = dark, textScale
}

// Dark reports whether the user has chosen dark colors for their device. It
// is up to the UI to oblige; with native widgets, renderer.NativeTheme helps.
func (c *Context) Dark() bool { return c.dark }

// TextScale returns how much larger than usual the user wants text: 1 is as
// usual. Renderers with native widgets scale fonts by it already.
func (c *Context) TextScale() float64 {
	if c.textScale <= 0 {
		return 1
	}
	return c.textScale
}

// InputDismiss reports that the user tapped where there is nothing, which puts
// the on-screen keyboard away unless KeepKeyboard is set.
func (c *Context) InputDismiss() {
	if !c.KeepKeyboard {
		c.focus = 0
	}
}

// Visible returns the part of the surface that the keyboard leaves visible.
func (c *Context) Visible() Rect {
	v := c.viewport
	v.H = max(v.H-c.keyboard, 0)
	return v
}

// Corners returns the radius of the surface's own rounded corners, or 0 if
// they are square or it is not known: for putting things in them.
func (c *Context) Corners() int { return c.corners }

// ScrollToEnd scrolls the container to its end.
func (cnt *Container) ScrollToEnd() { cnt.toEnd = true }

// KeyboardOverlap returns how much of the bottom of r, a rectangle of the
// current layout such as LastRect, the keyboard covers.
func (c *Context) KeyboardOverlap(r Rect) int {
	bottom := r.Y + r.H - c.widgetShift.Y
	return clampI(bottom-(c.viewport.H-c.keyboard), 0, max(r.H, 0))
}

// BeginKeyboardAware begins a view that fills the rest of the layout but for
// what the keyboard covers: what is in it moves up as the keyboard comes, and
// down as it goes. It matters where KeyboardOver is set; elsewhere screens are
// clear of the keyboard anyway. Always call EndKeyboardAware.
func (c *Context) BeginKeyboardAware(name string) {
	c.layoutRowSingle(-1, -1)
	r := c.LayoutNext()
	r.H -= c.KeyboardOverlap(r)
	c.PushID(name)
	c.beginView(c.lastID, r, &View{Padding: -1})
}

// EndKeyboardAware ends a view begun with BeginKeyboardAware.
func (c *Context) EndKeyboardAware() {
	c.endView()
	c.PopID()
}

// ViewRect returns where on the surface the view begun with name, in the
// same scope, was in the last frame it was drawn. It reports false if it
// never was.
func (c *Context) ViewRect(name string) (Rect, bool) {
	v, ok := c.views[hashString(c.idSeed(), name)]
	v.rect.X -= c.widgetShift.X
	v.rect.Y -= c.widgetShift.Y
	return v.rect, ok
}

// MeasureText returns how large s is in the current font, wrapped as Text
// wraps it to fit width: as wide as its longest line, and as tall as them
// all.
func (c *Context) MeasureText(s string, width int) Vec2 {
	font, st := c.Style.Font, c.Style
	gap := st.Spacing
	if st.LineSpacing != 0 {
		gap = max(st.LineSpacing, 0)
	}
	// The same string is usually asked about frame after frame, so it is
	// looked for first by where it is, without reading it. The text and font
	// are checked even so: comparing a string with itself is quick.
	at := sizeAt{unsafe.StringData(s), len(s), width, gap, c.textScale}
	if e, ok := c.sizesAt[at]; ok && e.text == s && e.font == font {
		return e.size
	}
	key := sizeKey{textKey{s, width, font, c.textScale}, gap}
	size, ok := c.sizes[key]
	if !ok {
		size = c.measureText(s, width, gap)
	}
	if c.sizes == nil || len(c.sizes) >= 4096 {
		c.sizes = map[sizeKey]Vec2{}
	}
	if c.sizesAt == nil || len(c.sizesAt) >= 4096 {
		c.sizesAt = map[sizeAt]sizeEntry{}
	}
	c.sizes[key] = size
	c.sizesAt[at] = sizeEntry{s, font, size}
	return size
}

// sizeAt is where a string MeasureText was asked about is, and what else its
// size depends on but the font.
type sizeAt struct {
	text  *byte
	n     int
	width int
	gap   int
	scale float64
}

// sizeEntry is a size MeasureText found. Holding the text keeps its memory
// from being reused for another string.
type sizeEntry struct {
	text string
	font Font
	size Vec2
}

// textKey is what how text is laid out depends on.
type textKey struct {
	text  string
	width int
	font  Font
	scale float64
}

type sizeKey struct {
	textKey
	gap int
}

func (c *Context) measureText(s string, width, gap int) Vec2 {
	font := c.Style.Font
	lines, widest := 0, 0
	space := c.TextWidth(font, " ")
	for start := 0; start <= len(s); {
		end := start
		for end < len(s) && s[end] != '\n' {
			end++
		}
		lines++
		x := 0                             // how wide the line is so far, with a space after each word
		lineStart, lineEnd := start, start // what is on it
		for p := start; p <= end; {
			q := p
			for q < end && s[q] != ' ' {
				q++
			}
			w := c.TextWidth(font, s[p:q])
			if lineEnd > lineStart && x+w > width {
				lines++
				x, lineStart = 0, p
			}
			x += w
			lineEnd = q
			widest = max(widest, x)
			x += space
			p = q + 1
		}
		start = end + 1
	}
	return Vec2{X: widest, Y: lines*c.TextHeight(font) + (lines-1)*gap}
}
