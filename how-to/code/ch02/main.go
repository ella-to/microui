// Chapter 2: a button, a number, and hearts that follow it.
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
	ctx.Label("Tiny Wins")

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

	if a.glasses >= goal {
		ctx.LayoutRow([]int{-1}, 0)
		ctx.LabelEx("That's your tiny win for today!", microui.OptAlignCenter)
		if ctx.Button("Start again").Submitted() {
			a.glasses = 0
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
