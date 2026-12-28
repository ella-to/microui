// Chapter 16: the finished app, with tests.
//
//	main.go      starts the app, and finds the screen for a path
//	habit.go     what a habit is
//	today.go     the first tab
//	streaks.go   the second
//	detail.go    one habit
//	settings.go  the third
//	wide.go      the layout for big screens
//	platform.go  what is different on each platform
//	save.go      saves the habits
//	store.go     reads and writes a file
//	store_js.go  the same for the browser
//	idea.go      the "Idea?" button
//	gem.go       a prize for 7 days in a row
//	custom.go    our own controls
//	confetti.go  for when everything is done
//	theme.go     what it looks like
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

	parties int // how often everything was finished

	look  look
	paper func(microui.Color) // sets the background color

	dirty   bool       // there is something to save
	writing bool       // it is being saved
	written []byte     // what was saved last
	wrote   chan error // the result

	thinking bool // waiting for an idea
	ideas    chan string

	gems gems

	wake func()             // runs ui again; any goroutine can call it
	keep func([]byte) error // saves the data

	draft    draft
	adding   bool // the form for a new habit is open
	moving   bool // the order is being changed
	menu     bool // the menu of a habit is open
	deleting bool // the "delete?" dialog is open
}

func newApp() *app {
	today := dayOf(time.Now())
	return &app{
		today: today, habits: samples(today),
		gems:  newGems(),
		wrote: make(chan error, 1), ideas: make(chan string, 1),
		paper: func(microui.Color) {}, wake: func() {},
		keep: func([]byte) error { return nil }, // main replaces this with write
	}
}

func (a *app) ui(ctx *microui.Context) {
	a.today = dayOf(time.Now()) // a new day may have started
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
	a.confetti(ctx) // last, so that it's on top
}

// page shows the selected tab. below is the room to leave at the bottom.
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

// change calls f to change a count. If that finishes all habits, it
// starts the confetti.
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
