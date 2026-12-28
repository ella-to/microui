# 6. Make it look good

**The situation:** Maya likes the app, but it looks plain. Apps on her phone have cards, colors and round
buttons. Let's do that too.

From now on, use the browser or a window, so you can see the colors:

```sh
go run ./cmd/microui run web ./how-to/code/ch06/step1
```

## Step 1: a box around each habit

The new thing in this chapter is the **view**. A view is a box. You choose how it looks, and you put
other things inside it.

<img src="assets/06-step1.png" width="330" alt="Each habit is in a dark box with round corners">

```go
func card(ctx *microui.Context, h *habit) {
	u := unit(ctx)
	ctx.LayoutRow([]int{-1}, 1)
	ctx.BeginView(h.name, microui.View{
		Fill:   microui.Hex(0x232838),
		Radius: 16,
	})
	ctx.LayoutRow([]int{u, microui.Fr(1)}, u)
	ctx.Icon(h.icon)
	ctx.Label(h.name)
	ctx.EndView()
}
```

- `BeginView` starts the box and `EndView` ends it. What's in between is inside the box.
- `Fill` is the color of the box. `Radius` makes the corners round.
- `h.name` is the name of this view, so microui can tell the boxes apart. It works like `PushID`.
- The row before it has a height of 1. That's fine, because a view grows until everything fits.

We also moved the code into its own function, `card`. In `ui` there's only this left:

```go
for _, h := range a.habits {
	card(ctx, h)
}
```

That's how you make your own component in microui: you write a function.

## Step 2: a color for each habit

<img src="assets/06-step2.png" width="330" alt="Each icon is on a small colored square">

The icon gets a small colored box. A box can be inside another box:

```go
// chip shows an icon on a colored square.
func chip(ctx *microui.Context, i microui.Icon, c microui.Color) {
	ctx.BeginView("chip", microui.View{
		Fill:    c.WithAlpha(60),
		Radius:  12,
		Padding: -1,
	})
	ctx.LayoutRow([]int{-1}, -1)
	ctx.Icon(i)
	ctx.EndView()
}
```

`c.WithAlpha(60)` is the same color, but mostly see-through. That gives a soft color that looks good on a
dark and on a light background.

`Padding: -1` means "no space between the edge and the content". Watch out: `Padding: 0` doesn't mean
that. 0 means "I didn't choose, use the normal padding".

## Step 3: a round button

Two buttons for each habit is a lot. We replace them with one round button: press it to count one more.
When you've reached your goal, it shows a check mark.

![The old look and the new look](assets/06-views.png)

There's no round button in microui, but you can make one from a view:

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

- `Radius` is half the height, so the box becomes a circle.
- `Pressable: true` makes it work like a button. Then you can ask `.Submitted()`, as always.
- `Role`, `Label` and `Selected` are for blind people. Their phone reads the screen aloud, and with these
  it can say "Read, checkbox, on". Without them it says nothing useful.

`Border` is the color of the line around it. When the habit is done, we also set `Fill`, so the circle is full
of color, and show a check mark.

We use it like a normal button:

```go
if check(ctx, h).Submitted() {
	h.tap()
}
```

`h.tap()` adds one. If you press it again when the habit is done, it goes back to 0.

## Step 4: a big title

For the title we need a bigger font. The style has the current font, so we change it, show the text, and
**change it back**:

```go aside
old := ctx.Style.Font
ctx.Style.Font = renderer.Font{Size: 28, Weight: 700}
ctx.Label(text)
ctx.Style.Font = old
```

The app is getting longer, so it's now in a few files:

| File | What's in it |
|---|---|
| [`main.go`](code/ch06/main.go) | starts the app |
| [`habit.go`](code/ch06/habit.go) | what a habit is |
| [`today.go`](code/ch06/today.go) | the list with the cards |
| [`form.go`](code/ch06/form.go) | the form for a new habit |
| [`parts.go`](code/ch06/parts.go) | small pieces: title, chip, two lines of text |

## If something goes wrong

**All text after your title is big too.** You forgot to change the font back.

**The icon is very small.** You wrote `Padding: 0`, or nothing. Use `-1`.

## Try it

Add `Shadow: 12` to the card. Then make finished habits a bit see-through with `Fade: 0.4`.

**Next:** Maya added a habit by mistake, and she can't get rid of it.

---

[← 5. Add your own habits](05-add-a-habit.md) · [Contents](README.md) · [7. Delete and sort →](07-delete-and-sort.md)
