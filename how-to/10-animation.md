# 10. Animation

**The situation:** when Maya finishes everything for today, she should feel good about it. We'll add movement: the
button jumps a little, the card fills with color, numbers count up, and at the end there's confetti.

<img src="assets/10-confetti.gif" width="330" alt="Finishing the last habit: a message drops in, and confetti flies">

There are two ways to move things in microui. We'll use both.

## Step 1: something appears

When everything is done, we show a message at the top. It's a view inside an `if`, as always. To make it move, add
a `Motion`:

```go
// banner shows a message. It moves in from above, and fades out.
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
	ctx.LabelEx("All done for today!", microui.OptAlignCenter)
	ctx.EndView()
}
```

- `Enter` says how it appears. Here it fades in, grows, and comes from a little above.
- `Exit` says how it goes away. Here it only fades out.
- `Curve` says how the speed changes. More about that below.

You don't start the animation yourself. When the view is shown for the first time, it plays `Enter`. When you stop
showing it, it plays `Exit`.

## Step 2: something changes

The round button should jump when a habit is finished. We make it a bit smaller than normal, 0.88, and normal size when
it's done:

```go
Scale:     0.88,
Motion:    microui.Motion{Change: true, Curve: microui.Spring, Duration: 450 * time.Millisecond},
```

`Change: true` means: when this view changes, don't jump to the new look, move there. It works for the size, the color,
the position and more.

The little jump comes from `Spring`. These are the four curves you can use:

![EaseOut, EaseInOut, Linear and Spring](assets/10-curves.png)

| Curve | How it moves | Good for |
|---|---|---|
| `EaseOut` | fast, then slow. This is the normal one | almost everything |
| `EaseInOut` | slow, fast, slow | things that move a long way |
| `Linear` | always the same speed | things that turn without end |
| `Spring` | goes a bit too far and comes back | something nice, like finishing a habit |

## Step 3: a number that counts up

`Motion` is for views. For a number, use `ctx.Tween`:

```go
shown := ctx.Tween(label, float64(n), 400*time.Millisecond)
number(ctx, int(shown+0.5), c)
```

You give it the new number. It returns a number that moves there slowly, in 400 milliseconds. So when the streak
changes from 11 to 12, you see it count.

We use the same thing to fill the card with color:

```go
// level fills a row with color from the left. full is how much, from 0 to 1.
func level(ctx *microui.Context, r microui.Rect, full float64, c microui.Color) {
	full = ctx.Tween("level", min(full, 1), 500*time.Millisecond)
	r.X -= ctx.Style.Padding // start at the edge of the row
	r.W = int(float64(r.W+2*ctx.Style.Padding) * full)
	ctx.DrawRect(r, c.WithAlpha(36))
}
```

If 5 of 8 glasses are done, `full` is 0.625, and we draw a rectangle that covers 62.5% of the card.

## Step 4: confetti

Confetti is 60 small colored pieces. You don't need to save where each piece is. One number is enough: how much of the
animation is over, from 0 to 1.

We count how often everything was finished in `a.parties`. When it goes from 0 to 1, `Tween` needs 1.8 seconds to
follow:

```go
along := ctx.Tween("party", float64(a.parties), 1800*time.Millisecond)
t := 1 - (float64(a.parties) - along)
if t >= 1 || t <= 0 {
	return
}
```

`t` is that number. Now we calculate the place of each piece from `t`:

```go
angle := n * 2.4 // gives each piece a different direction
speed := reach * (0.15 + 0.06*float64(i*7%10))
x := math.Cos(angle) * speed * t
y := math.Sin(angle)*speed*t + reach*0.7*t*t // gravity
```

Each piece `n` gets its own direction and speed. The longer it flies, the further away it is. `t*t` pulls it down, like
gravity. You find the whole thing in [`confetti.go`](code/ch10/confetti.go).

Here's the [finished code of this chapter](code/ch10).

## If something goes wrong

**The number doesn't count up the first time.** `Tween` needs an old number to start from. The first time there isn't one,
so it shows the right number at once.

**Other things move to a wrong place.** When you put a view at a place yourself with `LayoutSetNext`, the next row still
starts below it. That's why we show the confetti last, after everything else.

**Some people don't see the animations.** They asked their phone for less movement, because it makes them feel sick. microui
respects that. You don't have to do anything.

## Try it

Make the confetti fall from the top of the screen, like rain.

**Next:** Maya has used the app for three months. She'd like to see all of it at once.

---

[← 9. Dark, light and colors](09-dark-and-light.md) · [Contents](README.md) · [11. Draw your own controls →](11-draw-your-own.md)
