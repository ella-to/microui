# 10. Motion

<img src="assets/10-confetti.gif" width="360" alt="Finishing the last habit fills its circle, brings in a banner and sets off confetti">

Animation normally means keeping track of things. Something started moving at a certain time,
it's now a third of the way there, and it mustn't be forgotten when it arrives. That sits
badly with a function that keeps nothing between one frame and the next. microui has two ways
around it, and most of the skill is in knowing which one you want.

## Describing it

The banner that appears when everything is done is an ordinary view inside an ordinary `if`.
What's new is the last field.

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
	ctx.LabelEx("Everything is done for today", microui.OptAlignCenter)
	ctx.EndView()
}
```

It says how the banner enters and how it leaves, and that's as much as we have to do. In the
first frame in which it's drawn, it bounces in. In the first in which it isn't, it fades. The
renderer does this by itself, on a phone with the phone's own animation system, and it stays
smooth even if our program is busy with something else.

`Change: true` covers everything between arriving and leaving. When a view is suddenly
somewhere else, or has another size or color, it travels there. The circle uses this for its
small pop. It's drawn at 0.88 of its size, and at full size once the habit is complete, and
nobody wrote anything about growing. The overshoot comes from the curve:

![How far along each curve is as time passes](assets/10-curves.png)

`EaseOut` starts fast and settles, so it feels like an answer to your finger, and it's what
you get if you don't ask. `Spring` goes too far and comes back. It's charming once. On
everything, it's like talking to somebody who laughs at all their own jokes.

## Driving it

Some things aren't views. The number of days in a row should count up when it changes, and a
number has no position to travel from. For these there's `Tween`, a value that runs after
another value:

```go
shown := ctx.Tween(label, float64(n), 400*time.Millisecond)
number(ctx, int(shown+0.5), c)
```

Give it 11 in one frame and 12 in the next, and for 400 milliseconds it returns something in
between. The very first time it returns exactly what it was given, as it has nothing to come
from.

## The card that pushed its own contents out

Each card fills with its color as the day's count goes up. A colored view behind the content
seems ideal: put it there by hand with `LayoutSetNext`, give it a `Motion`, and let it travel.
This is how it was first written, and this is how it looked.

![On the left, the text has been pushed down and cut off](assets/10-push.png)

`LayoutSetNext` decides where the next thing goes. It doesn't take that thing out of the
layout, and after a view the next row begins *below* the view. Our background was nearly as
tall as the card, so the content started near its lower edge.

The background needs no corners and can't be pressed. It isn't a view at all, just a rectangle,
and rectangles that are simply drawn take up no room:

```go
// level fills a row from the left, as far as full says.
func level(ctx *microui.Context, r microui.Rect, full float64, c microui.Color) {
	full = ctx.Tween("level", min(full, 1), 500*time.Millisecond)
	r.X -= ctx.Style.Padding // to the edge of the row
	r.W = int(float64(r.W+2*ctx.Style.Padding) * full)
	ctx.DrawRect(r, c.WithAlpha(36))
}
```

Then the card's cell is used a second time, for what goes on top of it.

## Confetti

There are sixty pieces, and a list of sixty particles with positions and speeds would be the
usual way to go about it. We'll use one number. `a.parties` counts how often everything was
finished, and a tween follows it:

```go
along := ctx.Tween("party", float64(a.parties), 1800*time.Millisecond)
t := 1 - (float64(a.parties) - along)
if t >= 1 || t <= 0 {
	return
}
```

So `t` runs from 0 to 1 while the confetti is in the air. Where piece 17 is at that moment can
be worked out from 17 and `t`, and nothing has to be remembered about it. All we need is a
direction and a speed for each piece that look random and are the same in every frame.

For directions there's a lovely trick. Turn by the *golden angle* from each piece to the next,
about 0.382 of a full circle, and they never line up, however many there are. Sunflowers do it
with their seeds. The speeds came from the same family: steps of 0.618, the golden ratio, which
is known for spreading things evenly.

![With 0.618 the pieces form a spiral. With another sequence they scatter](assets/10-spiral.png)

Two excellent sources of disorder, and together they draw a perfect spiral. The reason is
simple once you've seen it. 0.382 and 0.618 add up to 1. As the direction moves on by one of
them, the speed moves by the other, which is the same step backwards. Each piece's speed was
completely decided by its direction. Either sequence would do on its own. What confetti needs
isn't randomness, but two things that have nothing to do with each other:

```go
angle := n * 2.4 // the golden angle: spreads them, but not in rows
speed := reach * (0.15 + 0.06*float64(i*7%10))
x := math.Cos(angle) * speed * t
y := math.Sin(angle)*speed*t + reach*0.7*t*t // gravity
```

Speeds now go through ten values in an order of their own, and the spiral is gone.

The confetti is drawn at the very end, after the tab bar, for the reason we've just learned on
the card: each piece is a view, and anything after it would be laid out below. As for the
exercise, make it rain from the top of the screen. You only need to change where a piece begins
and what `t` does to it.

Everything on the screen so far has come out of the box, rearranged. The next thing Daybook
wants to show is a year of your life in small squares, and there's no box with that in it.

---

[← 9. Themes](09-themes.md) · [Contents](README.md) · [11. Controls of your own →](11-controls.md)
