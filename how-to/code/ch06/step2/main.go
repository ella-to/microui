// Chapter 6, step 2: a colored icon.
package main

import (
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type habit struct {
	name       string
	icon       microui.Icon
	color      microui.Color
	done, goal int
}

type app struct {
	habits []*habit
}

func newApp() *app {
	return &app{habits: []*habit{
		{name: "Drink water", icon: microui.IconHeart, color: microui.Hex(0x3b9eff), goal: 8, done: 5},
		{name: "Read", icon: microui.IconFile, color: microui.Hex(0xffb224), goal: 1, done: 1},
		{name: "Stretch", icon: microui.IconSun, color: microui.Hex(0xf76b6b), goal: 2, done: 1},
	}}
}

// unit is how tall a button is: 48 in a window, 3 in a terminal.
func unit(ctx *microui.Context) int {
	return ctx.Style.Size.Y + 2*ctx.Style.Padding
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("My Habits")
	for _, h := range a.habits {
		card(ctx, h)
	}
}

func card(ctx *microui.Context, h *habit) {
	u := unit(ctx)
	ctx.LayoutRow([]int{-1}, 1)
	ctx.BeginView(h.name, microui.View{
		Fill:   microui.Hex(0x232838),
		Radius: 16,
	})
	ctx.LayoutRow([]int{u, microui.Fr(1)}, u)
	chip(ctx, h.icon, h.color)
	ctx.Label(h.name)
	ctx.EndView()
}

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

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := renderer.Run(d, newApp().ui); err != nil {
		log.Fatal(err)
	}
}
