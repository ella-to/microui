// Chapter 16: the finished app, with tests.
//
//	main.go      starts it, and finds the screen for a path
//	habit.go     what it is about
//	today.go     the first tab
//	streaks.go   the second
//	detail.go    one habit
//	settings.go  the third
//	wide.go      how it is laid out where there is room
//	platform.go  what differs from one platform to another
//	save.go      keeps the habits
//	store.go     where: in a file
//	store_js.go  where: in a browser
//	idea.go      something slow
//	gem.go       what a week without a gap earns
//	custom.go    controls of our own
//	confetti.go  for when all is done
//	theme.go     what it looks like
//	form.go      the sheet for a new one
//	parts.go     small pieces that screens are made of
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

	dirty   bool       // there is something to save
	writing bool       // it is being saved
	written []byte     // what was saved last
	wrote   chan error // how it went

	thinking bool // of a new habit
	ideas    chan string

	gems gems

	wake func()             // asks for a frame, from any goroutine
	keep func([]byte) error // writes down what is to be saved

	draft    draft
	adding   bool // the sheet for a new habit is open
	moving   bool // the list is being rearranged
	menu     bool // of a habit
	deleting bool // the question whether to
}

func newApp() *app {
	today := dayOf(time.Now())
	return &app{
		today: today, habits: samples(today),
		gems:  newGems(),
		wrote: make(chan error, 1), ideas: make(chan string, 1),
		paper: func(microui.Color) {}, wake: func() {},
		keep: func([]byte) error { return nil }, // main has it saved for real
	}
}

func (a *app) ui(ctx *microui.Context) {
	a.today = dayOf(time.Now()) // it may be past midnight
	a.paper(a.look.apply(ctx))
	a.thought()
	defer a.save()
	a.keys(ctx)

	if wide(ctx) {
		a.columns(ctx)
	} else {
		ctx.Route(&a.nav, func(path string) {
			if strings.HasPrefix(path, "/habit/") {
				a.detail(ctx, a.at(path), &a.nav)
				return
			}
			a.home(ctx)
		})
	}
	a.sheet(ctx)
}

func (a *app) home(ctx *microui.Context) {
	a.page(ctx, ctx.TabBarHeight())
	ctx.TabBar(&a.tab, tabs...)
	a.confetti(ctx) // last, so on top
}

// page is what the selected tab shows. It leaves room for what comes below.
func (a *app) page(ctx *microui.Context, below int) {
	switch a.tab {
	case 0:
		a.todayTab(ctx, below)
	case 1:
		a.streaksTab(ctx, below)
	case 2:
		a.settingsTab(ctx, below)
	}
}

var tabs = []microui.Tab{
	{Label: "Today", Icon: microui.IconCheck},
	{Label: "Streaks", Icon: iconFire},
	{Label: "Settings", Icon: microui.IconSettings},
}

// at returns the habit that is at a path, or nil.
func (a *app) at(path string) *habit {
	id := strings.TrimPrefix(path, "/habit/")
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
	a.dirty = true
	if !before && a.allDone() {
		a.parties++
	}
}

func (a *app) allDone() bool {
	return !slices.ContainsFunc(a.habits, func(h *habit) bool { return !h.complete(a.today) })
}

func (a *app) remove(h *habit) {
	a.dirty = true
	a.habits = slices.DeleteFunc(a.habits, func(o *habit) bool { return o == h })
}

func main() {
	d, err := open()
	if err != nil {
		log.Fatal(err)
	}
	a := newApp()
	a.wake = func() { renderer.Invalidate(d) }
	a.keep = write
	a.load()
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
