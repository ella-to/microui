# 12. Big screens

**The situation:** Maya opens the app on her laptop. It works, but it looks like this:

![The app in a wide window: everything is stretched](assets/12-stretched.png)

The names are on the left, and the buttons are far away on the right. It's hard to see which button belongs to
which habit, and most of the window is empty.

A big screen has room for more. So instead of making everything wider, we show more things next to each other: the
tabs, the list, and the habit she picked.

![A window that gets wider and narrower: one column becomes three](assets/12-resize.gif)

(The gem in the picture comes in chapter 15.)

## Step 1: is there enough room?

We need one function that tells us if there's room for three columns:

```go
// wide reports whether there is room for three columns: the tabs and 72 letters.
func wide(ctx *microui.Context) bool {
	return ctx.SafeArea().W >= 5*unit(ctx)+72*ctx.TextWidth(ctx.Style.Font, "n")
}
```

`ctx.SafeArea()` is the part of the screen that you can use. We compare its width with the size of the tabs plus 72 letters. That's
about 940 wide in a window, or 87 letters in a terminal.

Why letters? Because the columns have text in them. Our first version compared with the size of 15 buttons. In a
narrow terminal, all the buttons were there, but there was no room left for the names of the habits.

Also, we don't ask "is this a phone?" A phone can be turned on its side. A window can be made small. The only thing
that matters is how much room there is right now.

## Step 2: three columns

`ui` runs again when the window changes its size. So this is only an `if`:

```go
if wide(ctx) {
	a.columns(ctx)
} else {
	ctx.Route(&a.nav, func(path string) {
		if strings.HasPrefix(path, "/habit/") {
			a.detail(ctx, a.at(path), &a.nav)
			return
		}
		a.home(ctx)
	})
}
```

The wide version is one row with three places:

```go
ctx.LayoutRow([]int{5 * u, microui.Fr(1), microui.Fr(1)}, -1)
```

The tabs go in the first one, the list in the second, the habit in the third. We don't have to write the list and the
habit again. They're the same functions as on the phone. That works because they always use the width they're given.

## Step 3: which habit is open?

On a phone, pressing a habit opens a new screen. On a laptop, the habit appears on the right. How do we know which one
to show there?

You could add a field `selected` to the app. But then you have two things to keep in order: the path for the phone, and
`selected` for the laptop. We only use the path, for both:

```go
// open shows h: on its own screen on a phone, next to the list on a wide screen.
func (a *app) open(ctx *microui.Context, h *habit) {
	path := "/habit/" + h.id
	if wide(ctx) && a.nav.Depth() > 0 {
		a.nav.Replace(path) // replace, so that Back doesn't go through all of them
	} else {
		a.nav.Push(path)
	}
}
```

So when Maya opens "Read" and makes the window small, she's on the screen of "Read". When she makes it wide again, "Read"
is on the right.

## Step 4: larger text

Many people make the text on their phone larger. Our app should work for them too.

![The same screen with normal and with larger text](assets/12-text.png)

We don't have to add any code for this, because we never used fixed heights. We always used `unit` or the height of a
line, and they grow with the text.

Here's the [finished code of this chapter](code/ch12).

## Good to know: the edges of a phone

Phones have round corners, a camera at the top and a bar at the bottom. `ctx.SafeArea()` leaves those
out. `ctx.Viewport()` is the whole screen. Screens, `NavBar` and `TabBar` use it already, so you only need it when you place something
yourself.

## Try it

A tablet has room for two columns, but not for three. Add a version for that.

**Next:** you'd like to use the app at work. You have a terminal open all day.

---

[← 11. Draw your own controls](11-draw-your-own.md) · [Contents](README.md) · [13. Terminal, window, web and phone →](13-other-platforms.md)
