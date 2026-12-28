// Chapter 7: a list to scroll, swipe and rearrange.
package main

import (
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	habits []*habit
	draft  draft
	adding bool // the form is open
	moving bool // the list is being rearranged
}

func newApp() *app { return &app{habits: samples()} }

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	if a.adding {
		a.form(ctx)
	} else {
		a.today(ctx)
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
