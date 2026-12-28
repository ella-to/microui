# 6. Make it look good

![The same list, first as plain rows and then as cards](assets/06-views.png)

Same data, same layout. The difference is one thing: the **view**.

A view is a box you can style. It has a color, round corners, a shadow, a border.
It can be pressed, swiped, turned and animated. And it grows to fit what's in it.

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

`LayoutRow([]int{-1}, 1)` says "1 tall", but the view stretches as far as it needs.

## A chip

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

One color does it all: the icon in full, and the same color at `WithAlpha(60)`
behind it. It looks designed, and it works on light *and* dark.

## A button that isn't a `Button`

The round one on the right is a view with `Pressable` on:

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

`Role` and `Label` are for people who can't see it. A screen reader says *"Read,
checkbox, on"* rather than nothing at all.

## Components are functions

`card`, `chip`, `check`, `heading`. No classes, no registration. A function that
takes `ctx` *is* a component:

```go aside
for _, h := range a.habits {
	card(ctx, h)
}
```

If it can be pressed, return a `microui.Result`, as microui's own controls do.
Then `if check(ctx, h).Submitted()` reads like everything else.

> [!WARNING]
> **`Padding: 0` means "the usual", not "none".** For none, say `-1`. That's how
> the icon gets to use the whole circle.

> [!WARNING]
> **Put the style back.** `ctx.Style` lasts until you change it again. A helper that
> makes text large must also make it small again, as `heading` does:
>
> ```go
> old := ctx.Style.Font
> ctx.Style.Font = renderer.Font{Size: 28, Weight: 700}
> ctx.Label(text)
> ctx.Style.Font = old
> ```

## Try it

1. Give the cards a `Shadow` of 12, then 24.
2. Make a finished card fade a little (`Fade: 0.4`).
3. Turn the chips into circles. One number changes.

---

[← 5. Ask for something](05-forms.md) · [Contents](README.md) · [7. Lists that feel right →](07-lists.md)
