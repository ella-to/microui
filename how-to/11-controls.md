# 11. Controls of your own

Two things would make a habit's page worth opening: a way to set today's count without pressing
a button eight times, and a picture of how it's been going.

<img src="assets/11-custom.gif" width="330" alt="Dragging along the boxes to set the count, then a chart of the last week">

## Something to look at

A chart is the easier place to start, because it only has to be seen. It takes a cell from the
layout, as any control does, and then draws in it:

```go
// chart draws a bar for each value, with a letter below. The last is today's.
func chart(ctx *microui.Context, values []int, most int, letters string, c microui.Color) {
	line := ctx.TextHeight(ctx.Style.Font)
	ctx.LayoutRow([]int{-1}, 6*line)
	r := ctx.LayoutNext()

	gap := ctx.Style.Spacing
	w := (r.W+gap)/len(values) - gap
	for i, v := range values {
		share := float64(v) / float64(max(most, 1))
		share = ctx.Tween("bar"+strconv.Itoa(i), share, 400*time.Millisecond)
		h := max(int(float64(r.H-line)*share), 1)
		bar := microui.Rect{X: r.X + i*(w+gap), Y: r.Y + r.H - line - h, W: w, H: h}

		fill := c.WithAlpha(110)
		if i == len(values)-1 {
			fill = c
		}
		ctx.DrawRect(bar, fill)
		label := microui.Rect{X: bar.X, Y: r.Y + r.H - line, W: w, H: line}
		ctx.DrawControlText(letters[i:i+1], label, microui.ColorText, microui.OptAlignCenter)
	}
}
```

Most of this is arithmetic about where a bar begins. The tools are few: `DrawRect`, `DrawBox`,
`DrawText`, `DrawIcon`, and a `Tween` so that the bars move when a day is completed. Since each
takes a place in the same coordinates as the cell you were given, a drawing goes wherever its
cell does, and scrolls with it.

## Something to touch

The row of boxes is a control. You press the fifth and the count is five, or run a finger along
them. All of microui's own controls, from the button to the text field, go through the same
steps, and they're numbered here:

```go
// dots is a control: a row of goal boxes, of which *n are full. Press one, or
// drag along them.
func dots(ctx *microui.Context, name string, n *int, goal int, c microui.Color) microui.Result {
	id := ctx.GetID(name)       // 1. who am I?
	r := ctx.LayoutNext()       // 2. where am I?
	ctx.UpdateControl(id, r, 0) // 3. is the mouse on me?

	gap := max(ctx.Style.Spacing/2, 1)
	w := (r.W+gap)/goal - gap

	var res microui.Result // 4. what did it do?
	if ctx.Focus() == id && ctx.MouseDown()&microui.MouseLeft != 0 {
		// A third into a box counts as on it, so that none can be had too.
		at := (ctx.MousePos().X - r.X + (w+gap)*2/3) / (w + gap)
		if at = min(max(at, 0), goal); at != *n {
			*n = at
			res |= microui.ResChange
		}
	}

	for i := range goal { // 5. draw me
		box := microui.Rect{X: r.X + i*(w+gap), Y: r.Y, W: w, H: r.H}
		fill := ctx.Style.Colors[microui.ColorBase]
		if i < *n {
			fill = c
		}
		if ctx.Hover() == id {
			fill = fill.Lerp(microui.Hex(0xffffff), 0.1)
		}
		ctx.DrawRect(box, fill)
	}
	return res
}
```

A name, a place, and then `UpdateControl`, which is where a rectangle becomes something the
mouse can be on. The interesting line is the condition after it. You might expect it to ask if
the mouse is over the control, and it asks for the *focus* instead.

Try to picture dragging along the boxes with a finger. Nobody follows the row exactly. You
drift below it, or past the end. If the control only listened while the mouse was on it, the
count would stick whenever you strayed, and you'd feel it as a sort of unwillingness without
knowing why. Focus is given to a control when it's pressed, and it stays until the press is
over, wherever the finger goes.

The arithmetic in the middle has a decision in it too. With eight boxes there are nine possible
answers, because none is one of them. If each box stood for its own number, you could never get
back to zero. So a box counts from a third of the way in, and its first third belongs to the
number before. You won't find that sort of thing in a specification. You find it by dragging
the control back and forth until something annoys you.

From the outside there's nothing left to see of all this:

```go
if dots(ctx, "today", &n, h.goal, h.color).Changed() {
	a.change(func() { h.log[a.today] = n })
}
```

## Looking back

<img src="assets/11-custom.png" width="330" alt="A habit's page, with a square for each day of the last months">

The squares are drawn by [`heat`](code/ch11/custom.go), and by now you could write it: a loop
over days, a rectangle for each, darker or lighter according to how much was done. It asks how
wide its cell is and fits in as many weeks as there's room for, so on a larger screen you see
further into the past. It can be pressed, too, for the evening when you forgot to write
something down.

The drop, the book and the flame are new as well. An icon is a path in a box of 24 by 24, in the
notation that SVG uses, so most of the icon sets on the web can be a source:

```go
iconDrop = microui.NewIcon("Water", "M12 3 C12 3 5 10.5 5 15 C5 19 8 21.5 12 21.5 C16 21.5 19 19 19 15 C19 10.5 12 3 12 3 Z", false)
```

It's made outside of any function, and has to be. `NewIcon` adds an icon each time it's called,
and inside `ui` it would be called for as long as the app is open.

Before building a control from rectangles, though, look again at the pressable view from chapter
6. It has rounded corners, scrolls politely, and is understood by screen readers, none of which
our boxes can claim. Draw your own when what you need is really a drawing.

For the exercise, let the squares say which day they are. `ctx.MouseOver(box)` tells you if the
mouse is on one. The question it'll leave you with is what to do for people with fingers.

That year of squares would look splendid on a large screen. We haven't tried one yet.

---

[← 10. Motion](10-motion.md) · [Contents](README.md) · [12. Screen sizes →](12-screen-sizes.md)
