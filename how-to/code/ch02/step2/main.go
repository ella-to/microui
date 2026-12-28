// Chapter 2, step 2: a heart for each glass.
package main

import (
	"fmt"
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

const goal = 8

type app struct {
	glasses int
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("My Habits")

	if ctx.Button("Drink a glass of water").Submitted() {
		a.glasses++
	}
	ctx.Label(fmt.Sprintf("%d of %d glasses", a.glasses, goal))

	fr := microui.Fr(1)
	ctx.LayoutRow([]int{fr, fr, fr, fr, fr, fr, fr, fr}, 0)
	for i := range goal {
		if i < a.glasses {
			ctx.Icon(microui.IconHeartSolid)
		} else {
			ctx.Icon(microui.IconHeart)
		}
	}
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	a := &app{}
	if err := renderer.Run(d, a.ui); err != nil {
		log.Fatal(err)
	}
}
