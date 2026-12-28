// Chapter 2, step 1: a button and a number.
package main

import (
	"fmt"
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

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
	ctx.Label(fmt.Sprintf("%d glasses", a.glasses))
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
