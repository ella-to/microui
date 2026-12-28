// Chapter 1: show something on the screen.
package main

import (
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct{}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("My Habits")
	ctx.Text("Drink more water.")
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
