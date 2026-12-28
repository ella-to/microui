# 4. Make it tidy

**The situation:** the app works, but you don't enjoy looking at it. You want an icon for each
habit, small square buttons, and the total for today at the bottom.

In this chapter you learn how to put things where you want them.

## Step 1: four things in a row

<img src="assets/04-step1.png" width="330" alt="Each habit has an icon, a name and two square buttons">

In microui you don't say "put this at position 200, 50". You describe a **row**: a list of
widths. Then each thing you show goes into the next place in that row.

```go
for _, h := range a.habits {
	ctx.PushID(h.name)
	ctx.LayoutRow([]int{u, microui.Fr(1), u, u}, 0)
	ctx.Icon(h.icon)
	ctx.Label(h.name)
	if ctx.ButtonEx("", microui.IconMinus, 0).Submitted() && h.done > 0 {
		h.done--
	}
	if ctx.ButtonEx("", microui.IconPlus, 0).Submitted() && h.done < h.goal {
		h.done++
	}
	ctx.PopID()
}
```

This row has four places:

| Width | What goes there |
|---|---|
| `u` | the icon |
| `microui.Fr(1)` | the name. `Fr(1)` takes all the space that's left |
| `u` | the minus button |
| `u` | the plus button |

`ctx.ButtonEx` is like `ctx.Button`, but it can also show an icon. We give it no text, only the
icon.

And what's `u`? It's the height of a button, so the buttons are square:

```go
// unit is how tall a button is: 48 in a window, 3 in a terminal.
func unit(ctx *microui.Context) int {
	return ctx.Style.Size.Y + 2*ctx.Style.Padding
}
```

In a window that's 48. You could write `48` in the code, but then look what happens in a
terminal:

![Left: with 48 the terminal is empty. Right: with unit it shows the habits](assets/04-fixed.png)

A terminal doesn't have small dots like a window. It counts in letters and lines. There, 48 means
48 *lines*, which is higher than the whole terminal. So ask the style how big a button is, and it's
right everywhere.

## Step 2: two lines in one place

We also want to show "3 of 8" under the name. That's two things in one place. For this, you open a
**column** inside the row:

```go
ctx.LayoutBeginColumn()
ctx.LayoutRow([]int{-1}, line)
ctx.Label(h.name)
ctx.Label(fmt.Sprintf("%d of %d", h.done, h.goal))
ctx.LayoutEndColumn()
```

<img src="assets/04-step2.png" width="330" alt="Under each name it says how many are done">

Inside the column you make rows again, as usual. `line` is the height of one line of text.

You can put columns in rows and rows in columns as often as you like. That's all there is to layout
in microui.

## Step 3: a bar at the bottom that stays there

At the bottom we want the total for today. It should always be visible, also when there are many
habits and you have to scroll.

So we need two parts: a list that scrolls, and a bar below it.

```go
footer := unit(ctx)
ctx.LayoutRow([]int{-1}, -1-footer-ctx.Style.Spacing) // leave room for the footer
ctx.BeginPanelEx("habits", microui.OptNoFrame)
for _, h := range a.habits {
	a.row(ctx, h)
}
ctx.EndPanel()

a.footer(ctx, footer)
```

`BeginPanelEx` starts an area that can scroll. The only difficult part is its height:
`-1-footer-ctx.Style.Spacing`.

- `-1` means "down to the bottom".
- `-footer` leaves room for the bar.
- `-ctx.Style.Spacing` leaves room for the small gap between them.

The bar has two places. `Fr(2)` is twice as wide as `Fr(1)`:

```go
ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(2)}, height)
ctx.Label(fmt.Sprintf("%d of %d", done, goal))
ctx.Progress(float64(done) / float64(goal))
```

Here's the finished screen, with every place marked:

<img src="assets/04-layout.png" width="360" alt="The finished screen, with a colored box around each part">

And the [finished code of this chapter](code/ch04/main.go).

## All the sizes you can use

| Width or height | Meaning |
|---|---|
| `100` | exactly 100 |
| `microui.Fr(1)` | a share of the space that's left |
| `0` | the normal size |
| `-1` | up to the edge |
| `-50` | up to the edge, but leave about 50 free |

## If something goes wrong

**You don't know where something will go.** Fill the next place with a color and look:

```go aside
ctx.DrawBox(ctx.LayoutNext(), microui.Hex(0xff00ff))
```

**The bar at the bottom is cut off a little.** You forgot `ctx.Style.Spacing`.

## Try it

Move the two buttons to the left of the name. You only have to change the row and the order of the
lines.

**Next:** your friend Maya sees the app and wants to use it. But she wants to track other habits,
and right now you'd have to change the code for that.

---

[← 3. More than one habit](03-more-habits.md) · [Contents](README.md) · [5. Add your own habits →](05-add-a-habit.md)
