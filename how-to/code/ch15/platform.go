package main

import (
	"slices"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

// open returns what to draw with: a window of our size where there are
// windows, the whole screen of a phone or a browser's page, or else the
// terminal.
func open() (renderer.Driver, error) {
	n, err := renderer.NewWindow(renderer.Window{
		Title: "Tiny Wins", Width: 960, Height: 720, MinWidth: 320, MinHeight: 480,
	})
	if err == nil {
		return n, nil
	}
	return renderer.New()
}

// inText reports whether all there is are characters: in a terminal.
func inText(ctx *microui.Context) bool { return !ctx.Widgets.Has(microui.WidgetView) }

// keys are shortcuts, for where there is a keyboard. Elsewhere no key is ever
// pressed, so there is nothing to ask first.
func (a *app) keys(ctx *microui.Context) {
	if ctx.Focus() != 0 || a.adding || a.deleting || a.menu {
		return // somebody is typing, or something else is in front
	}
	h := a.at(a.nav.Path())
	switch ctx.TextInput() {
	case "1", "2", "3":
		a.tab = int(ctx.TextInput()[0] - '1')
	case "n":
		a.adding = true
		a.draft = draft{goal: 1}
	case " ":
		if h != nil {
			a.change(func() { h.tap(a.today) })
		}
	}

	step := 0
	if ctx.KeyPressed()&microui.KeyDown != 0 {
		step = 1
	}
	if ctx.KeyPressed()&microui.KeyUp != 0 {
		step = -1
	}
	if step != 0 && len(a.habits) > 0 {
		i := slices.Index(a.habits, h) // -1 if none is open
		i = min(max(i+step, 0), len(a.habits)-1)
		a.open(ctx, a.habits[i])
	}
	if ctx.KeyPressed()&microui.KeyEscape != 0 {
		a.nav.Pop()
	}
}
