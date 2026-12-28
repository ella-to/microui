// Chapter 8: more than one screen.
//
//	main.go      starts the app, and finds the screen for a path
//	habit.go     what a habit is
//	today.go     the first tab
//	streaks.go   the second
//	detail.go    one habit
//	form.go      the form for a new habit
//	parts.go     small pieces that all screens use
package main

import (
	"log"
	"slices"
	"strings"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	habits []*habit
	today  day

	nav microui.Router
	tab int

	draft    draft
	adding   bool // the form for a new habit is open
	moving   bool // the order is being changed
	menu     bool // the menu of a habit is open
	deleting bool // the "delete?" dialog is open
}

func newApp() *app {
	today := dayOf(time.Now())
	return &app{today: today, habits: samples(today)}
}

func (a *app) ui(ctx *microui.Context) {
	a.today = dayOf(time.Now()) // a new day may have started

	ctx.Route(&a.nav, func(path string) {
		if id, ok := strings.CutPrefix(path, "/habit/"); ok {
			a.detail(ctx, a.find(id))
			return
		}
		a.home(ctx)
	})
	a.sheet(ctx)
}

func (a *app) home(ctx *microui.Context) {
	switch a.tab {
	case 0:
		a.todayTab(ctx)
	case 1:
		a.streaksTab(ctx)
	}
	ctx.TabBar(&a.tab,
		microui.Tab{Label: "Today", Icon: microui.IconCheck},
		microui.Tab{Label: "Streaks", Icon: microui.IconStar},
	)
}

// find returns the habit called id, or nil.
func (a *app) find(id string) *habit {
	i := slices.IndexFunc(a.habits, func(h *habit) bool { return h.id == id })
	if i < 0 {
		return nil
	}
	return a.habits[i]
}

func (a *app) remove(h *habit) {
	a.habits = slices.DeleteFunc(a.habits, func(o *habit) bool { return o == h })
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
