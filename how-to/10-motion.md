# 10. Make it move

<img src="assets/10-confetti.gif" width="360" alt="Finishing the last habit sets off confetti">

There are two ways to move things. One you *describe*, one you *drive*.

## Describe it: `Motion`

```go
// banner comes with a bounce, and goes quietly.
func banner(ctx *microui.Context) {
	ctx.LayoutRow([]int{-1}, unit(ctx))
	ctx.BeginView("banner", microui.View{
		Fill:    ctx.Style.Colors[microui.ColorButton],
		Radius:  ctx.Style.Radius,
		Padding: -1,
		Motion: microui.Motion{
			Enter: microui.Fade | microui.Zoom | microui.EdgeTop | microui.Near,
			Exit:  microui.Fade,
			Curve: microui.Spring,
		},
	})
	ctx.LayoutRow([]int{-1}, -1)
	ctx.LabelEx("All done. What a day!", microui.OptAlignCenter)
	ctx.EndView()
}
```

There's nothing to start. Begin drawing it, and it bounces in. Stop, and it fades
out. This runs on the platform itself, so it stays smooth while your code sleeps.

`Change: true` animates everything else: size, color, position, turn, scale. The
round button is 0.88 large, and 1 when it's done:

```go
Scale:     0.88,
Motion:    microui.Motion{Change: true, Curve: microui.Spring, Duration: 450 * time.Millisecond},
```

Only the end is given. The *pop* comes from the curve.

![EaseOut, EaseInOut, Linear and Spring](assets/10-curves.png)

| Curve | For |
|---|---|
| `EaseOut` | answers to a touch. The default |
| `EaseInOut` | things that move by themselves |
| `Spring` | joy, in small amounts |
| `Linear` | almost nothing |

## Drive it: `Tween`

A number that follows another:

```go
shown := ctx.Tween(label, float64(n), 400*time.Millisecond)
number(ctx, int(shown+0.5), c)
```

Go from 11 to 12, and it counts. Use it for whatever you draw yourself.

## Confetti: one number, sixty pieces

```go
along := ctx.Tween("party", float64(a.parties), 1800*time.Millisecond)
t := 1 - (float64(a.parties) - along)
if t >= 1 || t <= 0 {
	return
}
```

`a.parties` goes from 0 to 1, and the tween takes 1.8 seconds to follow. Where a
piece is follows from how far along we are:

```go
angle := n * 2.4 // the golden angle: spreads them, but not in rows
speed := reach * (0.15 + 0.06*float64(i*7%10))
x := math.Cos(angle) * speed * t
y := math.Sin(angle)*speed*t + reach*0.7*t*t // gravity
```

No list of particles, nothing to update, nothing to clean up.

> [!WARNING]
> **A tween starts where it's told to go.** The first time it's drawn there's nothing
> to come *from*, so it doesn't move. To have a bar grow as it appears, give it 0 in
> the first frame.

> [!WARNING]
> **Something you place by hand still takes up room.** After `LayoutSetNext` and a
> view, the next row begins *below* that view. The confetti would push the tab bar
> off the screen. So draw such things last.

> [!TIP]
> Some people get dizzy, and ask their device for less motion. microui then gives
> them less of `Motion`. You don't have to do anything.

## Try it

1. Replace `Spring` with `Linear` everywhere. Feel the difference.
2. Make the confetti rain from the top.
3. Have the flame grow with the streak.

---

[← 9. Themes](09-themes.md) · [Contents](README.md) · [11. Draw your own →](11-custom-views.md)
