# 6. Views

![The list of the last chapter, and the same list made of views](assets/06-views.png)

Between these two pictures the data hasn't changed, and the layout has barely been
touched. What the right one has is *views*.

So far, controls have gone straight onto the screen. A view is a box that you put them
into, and that box has an appearance: a color, a radius for its corners, a border, a
shadow. A habit's card is one of these with a row inside.

```go
// card is a habit. Press the circle to count one more.
func card(ctx *microui.Context, h *habit) {
	u := unit(ctx)
	ctx.LayoutRow([]int{-1}, 1)
	ctx.BeginView(h.id, microui.View{
		Fill:   ctx.Style.Colors[microui.ColorBase],
		Radius: 16,
	})
	ctx.LayoutRow([]int{u, microui.Fr(1), u}, u)
	chip(ctx, h.icon, h.color)
	twoLines(ctx, h.name, fmt.Sprintf("%d of %d", h.done, h.goal))
	if check(ctx, h).Submitted() {
		h.tap()
	}
	ctx.EndView()
}
```

The row that holds the view claims to be 1 tall, which looks like a mistake. It's a
request: a view grows to fit what's in it, and starting from 1 means that nothing but the
content decides.

## One color, used twice

Look at the small squares with the icons. Each is a single color in two strengths, the
icon at full and the square behind it at about a quarter:

```go
// chip is a colored square with an icon.
func chip(ctx *microui.Context, i microui.Icon, c microui.Color) {
	u := unit(ctx)
	middle(ctx, u, u)
	ctx.BeginView("chip", microui.View{Fill: c.WithAlpha(60), Radius: 12, Padding: -1})
	ctx.LayoutRow([]int{-1}, -1)
	icon(ctx, i, c)
	ctx.EndView()
}
```

The faint version isn't a color you'd have to pick. It's the first one with most of it
taken away, so whatever is behind shows through, and it'll look right on a light
background as well as a dark one without our knowing which. We'll be glad of that in
chapter 9.

You may have expected 0 where it says `Padding: -1`. In microui, 0 means that you've
expressed no opinion and get the usual, and that goes for nearly every field you can
leave out. To say *none*, you have to say it: `-1`. Without it the icon is squeezed into
the middle of a square that's mostly margin.

## A button of your own

The circle on the right counts one more when it's pressed, and shows a check mark when the
day's goal is reached. It isn't a `Button`. It's a view that has been told it can be
pressed:

```go
v := microui.View{
	Radius:    u / 2,
	Border:    h.color,
	Padding:   -1,
	Pressable: true,
	Role:      microui.RoleCheckbox,
	Label:     h.name,
	Selected:  h.complete(),
}
```

`Pressable` would be enough to make it work. The three lines after it are for people who
can't see the circle. A screen reader finds a shape with a plus sign and has nothing to say
about it, unless it's told that this is a checkbox, that it's called *Read*, and that it's
on. The controls that come with microui do this by themselves. Once you build one of your own it
becomes your job. It's three lines, and if they're missing, the people who need them will be the
only ones to notice.

## Where the components are

Many toolkits have a notion of a component, with a way to declare one, hand it properties
and tell it when to update. Here, `card` is a function, and so are `chip` and `check`.
You call them:

```go aside
for _, h := range a.habits {
	card(ctx, h)
}
```

They need nothing else, because there's nothing to keep up to date. `check` hands on the
`Result` it got from its view, so the code that uses it reads as if it came with microui:
`if check(ctx, h).Submitted()`.

There's one thing to watch when you write such functions. The style, `ctx.Style`, belongs to
the whole screen. The large title is made by a helper that changes the font, and it has to
change it back:

```go aside
old := ctx.Style.Font
ctx.Style.Font = renderer.Font{Size: 28, Weight: 700}
ctx.Label(text)
ctx.Style.Font = old
```

Leave out the last line and nothing is wrong with the title. It's everything *after* the
title that's now 28 points and bold, which is a strange thing to debug from the far end.

To get a feeling for views, give the cards a `Shadow`, then make the finished ones fade
with `Fade: 0.4`, and see which of the two you'd keep.

It looks like an app now, and that raises expectations. People will press the cards. They
will try to push them aside to get rid of them, and drag them into another order, because
everything else on their phone lets them. At the moment nothing happens when they do.

---

[← 5. Taking input](05-input.md) · [Contents](README.md) · [7. Lists →](07-lists.md)
