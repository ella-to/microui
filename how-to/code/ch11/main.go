// Chapter 11: controls that we draw ourselves.
//
//	main.go     starts it, and finds the screen for a path
//	habit.go    what it is about
//	today.go    the first tab
//	streaks.go  the second
//	detail.go   one habit
//	settings.go the third
//	custom.go  controls of our own
//	confetti.go for when all is done
//	theme.go    what it looks like
//	form.go     the sheet for a new one
//	parts.go    small pieces that screens are made of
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

	parties int // how many there have been

	look  look
	paper func(microui.Color) // sets the color behind it all

	draft    draft
	adding   bool // the sheet for a new habit is open
	moving   bool // the list is being rearranged
	menu     bool // of a habit
	deleting bool // the question whether to
}

func newApp() *app {
	today := dayOf(time.Now())
	return &app{today: today, habits: samples(today), paper: func(microui.Color) {}}
}

func (a *app) ui(ctx *microui.Context) {
	a.today = dayOf(time.Now()) // it may be past midnight
	a.paper(a.look.apply(ctx))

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
	case 2:
		a.settingsTab(ctx)
	}
	ctx.TabBar(&a.tab,
		microui.Tab{Label: "Today", Icon: microui.IconCheck},
		microui.Tab{Label: "Streaks", Icon: iconFire},
		microui.Tab{Label: "Settings", Icon: microui.IconSettings},
	)
	a.confetti(ctx) // last, so on top
}

// find returns the habit called id, or nil.
func (a *app) find(id string) *habit {
	i := slices.IndexFunc(a.habits, func(h *habit) bool { return h.id == id })
	if i < 0 {
		return nil
	}
	return a.habits[i]
}

// change calls f, which counts something, and celebrates if that was the last
// of the day.
func (a *app) change(f func()) {
	before := a.allDone()
	f()
	if !before && a.allDone() {
		a.parties++
	}
}

func (a *app) allDone() bool {
	return !slices.ContainsFunc(a.habits, func(h *habit) bool { return !h.complete(a.today) })
}

func (a *app) remove(h *habit) {
	a.habits = slices.DeleteFunc(a.habits, func(o *habit) bool { return o == h })
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	a := newApp()
	switch d := d.(type) {
	case *renderer.Native:
		a.paper = func(c microui.Color) { d.BG = c }
	case *renderer.Terminal:
		a.paper = func(c microui.Color) { d.BG = c }
	}
	if err := renderer.Run(d, a.ui); err != nil {
		log.Fatal(err)
	}
}
