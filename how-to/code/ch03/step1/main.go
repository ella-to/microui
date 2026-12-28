// Chapter 3, step 1: three habits, one by one.
package main

import (
	"fmt"
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	water, read, stretch int
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("My Habits")

	ctx.Label(fmt.Sprintf("Drink water: %d", a.water))
	if ctx.Button("I drank a glass").Submitted() {
		a.water++
	}
	ctx.Label(fmt.Sprintf("Read: %d", a.read))
	if ctx.Button("I read a bit").Submitted() {
		a.read++
	}
	ctx.Label(fmt.Sprintf("Stretch: %d", a.stretch))
	if ctx.Button("I stretched").Submitted() {
		a.stretch++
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
