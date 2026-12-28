# 11. Draw your own controls

**The situation:** Maya wants to see her last months on one screen, a small square for each day. microui has no control for
that, so you'll draw it yourself.

We start with a simple drawing, then make one that you can press.

<img src="assets/11-custom.gif" width="330" alt="Setting the count by dragging, then a chart of the week">

## Step 1: a chart

We want a bar for each of the last seven days. The idea is always the same: ask the layout for a place, then draw rectangles
in it.

```go
// chart draws a bar for each value, with a letter below it. The last one is today.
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

What happens here:

1. `ctx.LayoutNext()` gives us a place, `r`. It has `X`, `Y`, `W` and `H`: position, width and height.
2. We calculate how wide a bar can be, `w`.
3. For each day we calculate how high its bar is, and draw it with `ctx.DrawRect`.
4. `ctx.Tween` lets the bars grow slowly when the number changes, as in chapter 10.

You can also draw text with `ctx.DrawText`, icons with `ctx.DrawIcon` and lines around something with `ctx.DrawBox`.

## Step 2: something you can press

To drink 8 glasses, Maya has to press the button 8 times. It would be nicer to have 8 boxes and press the fifth one, or slide a
finger over them. That's a new control.

Every control does the same five things:

```go
// dots is a control: a row of boxes, and *n of them are full. Press one, or
// drag over them.
func dots(ctx *microui.Context, name string, n *int, goal int, c microui.Color) microui.Result {
	id := ctx.GetID(name)       // 1. its ID
	r := ctx.LayoutNext()       // 2. its place
	ctx.UpdateControl(id, r, 0) // 3. is the mouse on it?

	gap := max(ctx.Style.Spacing/2, 1)
	w := (r.W+gap)/goal - gap

	var res microui.Result // 4. react
	if ctx.Focus() == id && ctx.MouseDown()&microui.MouseLeft != 0 {
		// The first third of the first box means 0.
		at := (ctx.MousePos().X - r.X + (w+gap)*2/3) / (w + gap)
		if at = min(max(at, 0), goal); at != *n {
			*n = at
			res |= microui.ResChange
		}
	}

	for i := range goal { // 5. draw it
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

1. **An ID,** so microui can tell it apart from others.
2. **A place** from the layout.
3. **`UpdateControl`** checks if the mouse or finger is on it.
4. **React.** `ctx.Focus() == id` is true while somebody holds this control. We look where the mouse is, calculate which box that
   is, and change the number.
5. **Draw it.**

Then you use it like any other control:

```go
if dots(ctx, "today", &n, h.goal, h.color).Changed() {
	a.change(func() { h.log[a.today] = n })
}
```

## Step 3: the months

<img src="assets/11-custom.png" width="330" alt="A square for each day. The more was done, the stronger the color">

This is the same again: a place, and a rectangle for each day. The more was done on a day, the stronger the color:

```go
if share := min(float64(h.log[d])/float64(h.goal), 1); share > 0 {
	fill = none.Lerp(h.color, 0.25+0.75*share)
}
```

It shows as many weeks as there's room for. You can also press a day, for example when you forgot to enter something yesterday.
Read it in [`custom.go`](code/ch11/custom.go). It's about 30 lines.

## Step 4: your own icons

A water drop looks better than a heart for "Drink water". You can make icons too:

```go
iconDrop = microui.NewIcon("Water", "M12 3 C12 3 5 10.5 5 15 C5 19 8 21.5 12 21.5 C16 21.5 19 19 19 15 C19 10.5 12 3 12 3 Z", false)
```

The text is a path, as in SVG files. If you find an icon you like that's 24 by 24 big, you can copy its path from there.

Here's the [finished code of this chapter](code/ch11).

## If something goes wrong

**The app gets slower and slower.** Maybe you call `NewIcon` inside `ui`. Then it makes a new icon each time. Do it once, outside
of all functions.

**The drawing covers much more than its place.** Maybe you used `ctx.GetClipRect()`. That isn't your place. Use the rectangle from
`ctx.LayoutNext()`.

## Do you really need to draw it yourself?

If you only want a button that looks different, use a view with `Pressable: true`, as in chapter 6. That's less work, and blind people
can use it too.

## Try it

When the mouse is over a square, show which day it is. `ctx.MouseOver(box)` tells you if it's there.

**Next:** Maya opens the app on her laptop.

---

[← 10. Animation](10-animation.md) · [Contents](README.md) · [12. Big screens →](12-big-screens.md)
