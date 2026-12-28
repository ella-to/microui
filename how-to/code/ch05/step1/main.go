// Chapter 5, step 1: a text field and a button.
package main

import (
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	habits []string
	name   string // what is in the text field
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1)}, 0)
	ctx.TextField(&a.name, microui.TextField{Hint: "New habit"})
	if ctx.Button("Add").Submitted() && a.name != "" {
		a.habits = append(a.habits, a.name)
		a.name = ""
	}

	ctx.LayoutRow([]int{-1}, 0)
	for _, name := range a.habits {
		ctx.Label(name)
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
