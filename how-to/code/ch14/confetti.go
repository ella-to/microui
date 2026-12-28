package main

import (
	"math"
	"time"

	"ella.to/microui"
)

// confetti flies whenever a.parties goes up. One number drives it all: how
// far along the party is, from 0 to 1.
func (a *app) confetti(ctx *microui.Context) {
	along := ctx.Tween("party", float64(a.parties), 1800*time.Millisecond)
	t := 1 - (float64(a.parties) - along)
	if t >= 1 || t <= 0 {
		return
	}

	area := ctx.Viewport()
	from := microui.Vec2{X: area.W / 2, Y: area.H / 3}
	reach := float64(min(area.W, area.H))
	for i := range 60 {
		n := float64(i)
		angle := n * 2.4 // the golden angle: spreads them, but not in rows
		speed := reach * (0.15 + 0.06*float64(i*7%10))
		x := math.Cos(angle) * speed * t
		y := math.Sin(angle)*speed*t + reach*0.7*t*t // gravity

		ctx.PushID(i)
		ctx.LayoutSetNext(microui.Rect{
			X: from.X + int(x), Y: from.Y + int(y), W: 6 + i%5, H: 10,
		}, false)
		ctx.BeginView("piece", microui.View{
			Fill:  colors[i%len(colors)],
			Turn:  float32(360 * t * (1 + n/20)),
			Fade:  float32(t * t * t),
			Inert: true,
		})
		ctx.EndView()
		ctx.PopID()
	}
}
