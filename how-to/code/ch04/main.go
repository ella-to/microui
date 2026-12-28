// Chapter 4: a layout. A title, a list that scrolls, and a bar that stays.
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

	ctx.LayoutRow([]int{microui.Fr(1), unit(ctx)}, 0)
	ctx.Label("Tiny Wins")
	ctx.Icon(microui.IconStar)

	footer := unit(ctx)
	ctx.LayoutRow([]int{-1}, -1-footer-ctx.Style.Spacing) // all but the footer
	ctx.BeginPanelEx("habits", microui.OptNoFrame)
	for _, h := range a.habits {
		a.row(ctx, h)
	}
	ctx.EndPanel()

	a.footer(ctx, footer)
}

// row is a habit: an icon, its name over how far it is, and two buttons.
func (a *app) row(ctx *microui.Context, h *habit) {
	ctx.PushID(h.name)
	defer ctx.PopID()

	u := unit(ctx)
	line := ctx.TextHeight(ctx.Style.Font)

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
}

func (a *app) footer(ctx *microui.Context, height int) {
	done, goal := 0, 0
	for _, h := range a.habits {
		done += h.done
		goal += h.goal
	}
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(2)}, height)
	ctx.Label(fmt.Sprintf("%d of %d", done, goal))
	ctx.Progress(float64(done) / float64(goal))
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
