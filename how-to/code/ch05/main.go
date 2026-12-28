// Chapter 5: a form for new habits.
package main

import (
	"fmt"
	"log"
	"strings"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type habit struct {
	name       string
	icon       microui.Icon
	done, goal int
}

type app struct {
	habits []*habit
	draft  draft
	adding bool // the form is open
}

// draft is a habit that is being made up.
type draft struct {
	name string
	icon int // which of icons
	goal int
}

var icons = []microui.Icon{
	microui.IconHeart, microui.IconFile, microui.IconSun, microui.IconMoon,
	microui.IconPhone, microui.IconCamera, microui.IconHome, microui.IconStar,
}

func newApp() *app {
	return &app{habits: []*habit{
		{name: "Drink water", icon: microui.IconHeart, goal: 8},
		{name: "Read", icon: microui.IconFile, goal: 1},
		{name: "Stretch", icon: microui.IconSun, goal: 2},
		{name: "Call someone", icon: microui.IconPhone, goal: 1},
	}}
}

// unit is how tall a button is: 48 in a window, 3 in a terminal.
func unit(ctx *microui.Context) int {
	return ctx.Style.Size.Y + 2*ctx.Style.Padding
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{microui.Fr(1), unit(ctx)}, 0)
	ctx.Label("Tiny Wins")
	if ctx.ButtonEx("", microui.IconPlus, 0).Submitted() {
		a.adding = true
		a.draft = draft{goal: 1}
	}
	if a.adding {
		a.form(ctx)
		return
	}

	footer := unit(ctx)
	ctx.LayoutRow([]int{-1}, -1-footer-ctx.Style.Spacing) // all but the footer
	ctx.BeginPanelEx("habits", microui.OptNoFrame)
	for _, h := range a.habits {
		a.row(ctx, h)
	}
	ctx.EndPanel()

	a.footer(ctx, footer)
}

// row is a habit: an icon, its name over how far it is, and two buttons.
func (a *app) row(ctx *microui.Context, h *habit) {
	ctx.PushID(h.name)
	defer ctx.PopID()

	u := unit(ctx)
	line := ctx.TextHeight(ctx.Style.Font)

	ctx.LayoutRow([]int{u, microui.Fr(1), u, u}, 0)
	ctx.Icon(h.icon)

	ctx.LayoutBeginColumn()
	ctx.LayoutRow([]int{-1}, line)
	ctx.Label(h.name)
	ctx.Label(fmt.Sprintf("%d of %d", h.done, h.goal))
	ctx.LayoutEndColumn()

	if ctx.ButtonEx("", microui.IconMinus, 0).Submitted() && h.done > 0 {
		h.done--
	}
	if ctx.ButtonEx("", microui.IconPlus, 0).Submitted() && h.done < h.goal {
		h.done++
	}
}

func (a *app) form(ctx *microui.Context) {
	f := &a.draft

	ctx.LayoutRow([]int{-1}, 0)
	entered := ctx.TextField(&f.name, microui.TextField{
		Hint:   "What would you like to do?",
		MaxLen: 24,
		Return: microui.ReturnDone,
	}).Submitted()

	ctx.LayoutGrid(unit(ctx), unit(ctx))
	for i, icon := range icons {
		ctx.PushID(i)
		opt := microui.OptNoFrame
		if i == f.icon {
			opt = 0
		}
		if ctx.ButtonEx("", icon, opt).Submitted() {
			f.icon = i
		}
		ctx.PopID()
	}

	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(2)}, 0)
	ctx.Label(fmt.Sprintf("%d a day", f.goal))
	ctx.Slider(&f.goal, 1, 10)

	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
	if ctx.Button("Cancel").Submitted() {
		a.adding = false
	}
	name := strings.TrimSpace(f.name)
	ready := microui.OptAlignCenter
	if name == "" {
		ready |= microui.OptNoInteract
	}
	if ctx.ButtonEx("Add", 0, ready).Submitted() || entered && name != "" {
		a.habits = append(a.habits, &habit{name: name, icon: icons[f.icon], goal: f.goal})
		a.adding = false
	}
}

func (a *app) footer(ctx *microui.Context, height int) {
	done, goal := 0, 0
	for _, h := range a.habits {
		done += h.done
		goal += h.goal
	}
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(2)}, height)
	ctx.Label(fmt.Sprintf("%d of %d", done, goal))
	ctx.Progress(float64(done) / float64(goal))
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
