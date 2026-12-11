// Command shopping is a shopping list: the app that the guide builds step by
// step. It runs on iOS, Android, the web and in a terminal:
//
//	go run ./cmd/microui run ios     ./examples/native/shopping
//	go run ./cmd/microui run android ./examples/native/shopping
//	go run ./cmd/microui run web     ./examples/native/shopping
//	go run ./examples/native/shopping
package main

import (
	"fmt"
	"log"
	"slices"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type item struct {
	name string
	got  bool
}

type app struct {
	items []*item
	draft string // what is being typed
}

func (a *app) add(name string) {
	if name != "" {
		a.items = append(a.items, &item{name: name})
	}
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("shopping").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("Shopping list")

	// A field and a button, side by side.
	ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1)}, 0)
	entered := ctx.TextField(&a.draft, microui.TextField{Hint: "What do you need?"}).Submitted()
	field := ctx.LastID()
	if ctx.Button("Add").Submitted() || entered {
		a.add(a.draft)
		a.draft = ""
		ctx.SetFocus(field) // ready for the next one
	}

	ctx.LayoutRow([]int{-1}, 0)
	left := 0
	for _, it := range a.items {
		ctx.Checkbox(it.name, &it.got)
		if !it.got {
			left++
		}
	}

	ctx.Label(fmt.Sprintf("%d to get", left))
	if left < len(a.items) && ctx.Button("Remove what I've got").Submitted() {
		a.items = slices.DeleteFunc(a.items, func(it *item) bool { return it.got })
	}
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	a := &app{items: []*item{
		{name: "Bread", got: true},
		{name: "Olive oil"},
		{name: "Tomatoes"},
		{name: "Saffron"},
	}}
	if err := renderer.Run(d, a.ui); err != nil {
		log.Fatal(err)
	}
}
