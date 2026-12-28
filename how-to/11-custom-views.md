# 11. Draw your own

<img src="assets/11-custom.gif" width="330" alt="Dragging along the boxes, then a chart of the week">

Nothing here comes with microui: not the chart, not the boxes, not the heat map.
Each is one function.

## To look at

Take a cell, draw in it:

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

`DrawRect`, `DrawText`, `DrawIcon`, `DrawBox`. That's the whole paint box. With a
`Tween` on the height, the bars grow by themselves.

## To touch

A control is always the same five steps:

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

Then it's used like any other:

```go
if dots(ctx, "today", &n, h.goal, h.color).Changed() {
	a.change(func() { h.log[a.today] = n })
}
```

`Focus() == id` stays true while the button is held, even outside the control.
That's what makes dragging feel right.

## Something for the past

`heat` works the same. It fits as many weeks as there's room for, and colors each
day by how much was done:

```go
if share := min(float64(h.log[d])/float64(h.goal), 1); share > 0 {
	fill = none.Lerp(h.color, 0.25+0.75*share)
}
```

<img src="assets/11-custom.png" width="330" alt="A habit, with a square for each day">

## An icon of your own

```go
iconDrop = microui.NewIcon("Water", "M12 3 C12 3 5 10.5 5 15 C5 19 8 21.5 12 21.5 C16 21.5 19 19 19 15 C19 10.5 12 3 12 3 Z", false)
```

A path in a box of 24 by 24, as SVG has them. `M`ove, `L`ine, `C`urve, `Z` to close.

> [!WARNING]
> **Make icons once.** `NewIcon` makes another one each time it's called. Use a
> variable outside of any function, never one inside `ui`.

> [!WARNING]
> **Don't take `GetClipRect` for the box you're in.** It's the part that can be
> *seen*. In a window it happens to be the same. In a terminal it's half the screen,
> and your background goes everywhere. Get your cell from `LayoutNext`.

> [!TIP]
> Rather start from a view? If all it has to do is be pressed, a `Pressable` view
> (chapter 6) is less work, scrolls better, and screen readers know it.

## Try it

1. Show the date of the day under the mouse. (`ctx.MouseOver(box)`)
2. Draw a line across the chart at the average.
3. Build a five-star rating. You have all the pieces.

---

[← 10. Make it move](10-motion.md) · [Contents](README.md) · [12. Every screen size →](12-every-size.md)
