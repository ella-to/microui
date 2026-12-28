// Chapter 4, step 2: the count under the name.
package main

import (
	"fmt"
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type habit struct {
	name       string
	icon       microui.Icon
	done, goal int
}

type app struct {
	habits []*habit
}

func newApp() *app {
	return &app{habits: []*habit{
		{name: "Drink water", icon: microui.IconHeart, goal: 8},
		{name: "Read", icon: microui.IconFile, goal: 1},
		{name: "Stretch", icon: microui.IconSun, goal: 2},
		{name: "Call someone", icon: microui.IconPhone, goal: 1},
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

	u := unit(ctx)
	line := ctx.TextHeight(ctx.Style.Font)
	for _, h := range a.habits {
		ctx.PushID(h.name)
		ctx.LayoutRow([]int{u, microui.Fr(1), u, u}, 0)
		ctx.Icon(h.icon)

		ctx.LayoutBeginColumn()
		ctx.LayoutRow([]int{-1}, line)
		ctx.Label(h.name)
		ctx.Label(fmt.Sprintf("%d of %d", h.done, h.goal))
		ctx.LayoutEndColumn()

		if ctx.ButtonEx("", microui.IconMinus, 0).Submitted() && h.done > 0 {
			h.done--
		}
		if ctx.ButtonEx("", microui.IconPlus, 0).Submitted() && h.done < h.goal {
			h.done++
		}
		ctx.PopID()
	}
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
