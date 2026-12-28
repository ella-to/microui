# 4. Layout

Here's the screen we're after, with an outline drawn around each place that something
goes into.

<img src="assets/04-layout.png" width="380" alt="Daybook with each cell of its layout outlined and named">

You might expect coordinates. There are none in this chapter. microui is told about
*rows*. A row is a list of widths, and whatever you draw next goes into the first of
them, then the second, and so on. After the last, another row like it begins. A habit's
row has four places in it:

```go
ctx.LayoutRow([]int{u, microui.Fr(1), u, u}, 0)
```

`Fr(1)` is a share of whatever the others leave over. With one of them in a row it
takes all of that, and with two it's divided. The bar at the bottom uses `Fr(1)` and
`Fr(2)`, and the second is twice as wide. A negative number counts from the far edge,
so `-1` goes all the way. The number after the list is the row's height, and `0` in
either place means the usual.

The name and the count are one above the other, within a single cell. For that you open
a column in it, which has rows of its own:

```go
ctx.LayoutBeginColumn()
ctx.LayoutRow([]int{-1}, line)
ctx.Label(h.name)
ctx.Label(fmt.Sprintf("%d of %d", h.done, h.goal))
ctx.LayoutEndColumn()
```

Rows and columns inside each other are the whole system. Everything in this book is
arranged with them.

## Where 48 comes from

What's `u`? The icon and the buttons are squares, and a finger needs about 48 points to
hit one reliably. The obvious thing to write, then, is 48, and in a window the result looks
just like the picture above. Here's what a terminal makes of it.

![With 48, the terminal is empty. With unit, it shows the list](assets/04-fixed.png)

The program on the left isn't broken. It's doing as it was told. A terminal
measures in characters, so each row was 48 lines high, and the first habit began
somewhere below the end of the screen.

But 48 was never what we meant. We meant *as tall as a button*, and the style knows how tall
that is on whatever we're drawing to:

```go
// unit is how tall a button is: 48 in a window, 3 in a terminal.
func unit(ctx *microui.Context) int {
	return ctx.Style.Size.Y + 2*ctx.Style.Padding
}
```

That comes to 48 in a window and 3 in a terminal, and both are right. Whenever you're
about to type a size, it's worth asking what it's the size *of*. A line of text?
`TextHeight`. The gap between things? `ctx.Style.Spacing`. Written that way, a layout
survives being moved to a place you haven't thought of.

## A bar that stays put

The total at the bottom should be visible however long the list gets. So the list goes
into a panel, which scrolls by itself, and the panel stops short of the bottom by
exactly the height of the bar:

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

`-1` would reach the bottom, and we take off the footer's height. We also take off
`Spacing`, since there's a gap between any two rows. Leave that out and the bar still
appears, but hangs over the edge by eight points: enough to look wrong, and not enough to
see why. If you're ever unsure where a cell has ended up, spend it on
`ctx.DrawBox(ctx.LayoutNext(), microui.Hex(0xff00ff))` and look.

For an exercise, add twenty habits to `newApp` and check that the bar stays. Then move
the buttons to the left of the name, and count the lines you had to touch.

You'll have noticed how those twenty habits got there: by editing the program. Nobody
else is going to do that. Daybook has to learn to ask.

---

[← 3. Which button is which](03-identity.md) · [Contents](README.md) · [5. Taking input →](05-input.md)
