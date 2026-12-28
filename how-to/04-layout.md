# 4. Put things in their place

<img src="assets/04-layout.png" width="380" alt="The app with each layout cell outlined and named">

You never say *where*. You describe a **row**, and things go into its cells, left
to right. When it's full, another one like it begins.

```go
ctx.LayoutRow([]int{u, microui.Fr(1), u, u}, 0)
```

That's the whole habit row above: icon, words, minus, plus.

| Width | Means |
|---|---|
| `100` | exactly 100 |
| `microui.Fr(1)` | a share of what's left. `Fr(2)` gets twice as much |
| `0` | the usual size |
| `-1` | up to the right edge |
| `-50` | up to 49 short of it |

The last number is the height, and works the same: `0` is usual, `-1` is all the
way down.

## A stack inside a cell

Two lines of text in one cell? Open a column in it:

```go
ctx.LayoutBeginColumn()
ctx.LayoutRow([]int{-1}, line)
ctx.Label(h.name)
ctx.Label(fmt.Sprintf("%d of %d", h.done, h.goal))
ctx.LayoutEndColumn()
```

## Something that stays, something that scrolls

The bar at the bottom never moves. Leave room for it, and let the rest scroll:

```go
footer := unit(ctx)
ctx.LayoutRow([]int{-1}, -1-footer-ctx.Style.Spacing) // all but the footer
ctx.BeginPanelEx("habits", microui.OptNoFrame)
for _, h := range a.habits {
	a.row(ctx, h)
}
ctx.EndPanel()

a.footer(ctx, footer)
```

## Don't write 48

```go
// unit is how tall a button is: 48 in a window, 3 in a terminal.
func unit(ctx *microui.Context) int {
	return ctx.Style.Size.Y + 2*ctx.Style.Padding
}
```

Sizes in a window are in points: a finger needs about 48. In a terminal, a unit
is a whole *character*, and 48 of those is taller than the screen. Ask the style, and it's right in
both.

> [!WARNING]
> **`-1-footer` isn't enough.** There's a gap between rows as well. Forget
> `ctx.Style.Spacing` and the footer hangs over the edge by a few points: just
> enough to annoy you.

> [!TIP]
> **Lost? Paint the cell.** This shows you where you are:
>
> ```go
> ctx.DrawBox(ctx.LayoutNext(), microui.Hex(0xff00ff))
> ```

## Try it

1. Swap the icon and the buttons. How many lines change?
2. Make the progress bar exactly half as wide as the screen.
3. Add twenty habits. Does the footer stay?

---

[← 3. Remember things, name things](03-state-and-names.md) · [Contents](README.md) · [5. Ask for something →](05-forms.md)
