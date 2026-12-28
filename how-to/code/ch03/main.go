// Chapter 3: several habits, each with buttons that say the same.
package main

import (
	"fmt"
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type habit struct {
	name       string
	done, goal int
}

type app struct {
	habits []*habit
}

func newApp() *app {
	return &app{habits: []*habit{
		{name: "Drink water", goal: 8},
		{name: "Read", goal: 1},
		{name: "Stretch", goal: 2},
	}}
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("Tiny Wins")

	for _, h := range a.habits {
		ctx.PushID(h.name)
		ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1), microui.Fr(1)}, 0)
		ctx.Label(fmt.Sprintf("%s  %d/%d", h.name, h.done, h.goal))
		if ctx.Button("-").Submitted() && h.done > 0 {
			h.done--
		}
		if ctx.Button("+").Submitted() && h.done < h.goal {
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
