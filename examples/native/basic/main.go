// Command basic is about the smallest app there is: some text, a text field
// and a button. It runs on iOS, Android, the web and in a terminal:
//
//	go run ./cmd/microui run ios     ./examples/native/basic
//	go run ./cmd/microui run android ./examples/native/basic
//	go run ./cmd/microui run web     ./examples/native/basic
//	go run ./examples/native/basic
package main

import (
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	name  string
	greet string
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("main").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("What is your name?")
	entered := ctx.TextField(&a.name, microui.TextField{
		Hint:   "Name",
		Return: microui.ReturnDone,
	}).Submitted()
	if ctx.Button("Say hello").Submitted() || entered {
		a.greet = "Hello, " + a.name + "!"
	}
	ctx.Label(a.greet)
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := renderer.Run(d, (&app{}).ui); err != nil {
		log.Fatal(err)
	}
}
