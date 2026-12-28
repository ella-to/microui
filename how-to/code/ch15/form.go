package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"ella.to/microui"
)

// draft is a habit that is being made up.
type draft struct {
	name  string
	icon  int // which of icons
	color int // which of colors
	goal  int
}

// sheet is the form for a new habit, over whatever there is.
func (a *app) sheet(ctx *microui.Context) {
	if !ctx.BeginSheet("new", &a.adding).Active() {
		return
	}
	defer ctx.EndSheet()

	f := &a.draft
	ctx.LayoutRow([]int{-1}, 0)
	heading(ctx, "New habit")
	ctx.LayoutRow([]int{microui.Fr(1), 2*unit(ctx) + ctx.Style.Spacing}, 0)
	entered := ctx.TextField(&f.name, microui.TextField{
		Hint:   "What would you like to do?",
		MaxLen: 24,
		Return: microui.ReturnDone,
	}).Submitted()
	if ctx.ButtonLoading("Idea?", a.thinking).Submitted() {
		a.think()
	}

	ctx.LayoutGrid(unit(ctx), unit(ctx))
	for i, ic := range icons {
		if pick(ctx, "icon"+ic.Name(), i == f.icon, colors[f.color], ic) {
			f.icon = i
		}
	}
	ctx.LayoutGrid(unit(ctx), unit(ctx))
	for i, c := range colors {
		if pick(ctx, fmt.Sprint("color", i), i == f.color, c, microui.IconHeartSolid) {
			f.color = i
		}
	}

	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(2)}, 0)
	ctx.Label(fmt.Sprintf("%d a day", f.goal))
	ctx.Slider(&f.goal, 1, 10)

	ctx.LayoutRow([]int{-1}, 0)
	name := strings.TrimSpace(f.name)
	ready := microui.OptAlignCenter
	if name == "" {
		ready |= microui.OptNoInteract
	}
	if ctx.ButtonEx("Add habit", 0, ready).Submitted() || entered && name != "" {
		a.habits = append(a.habits, &habit{
			id:   strconv.FormatInt(time.Now().UnixNano(), 36),
			name: name, icon: icons[f.icon], color: colors[f.color], goal: f.goal,
			log: map[day]int{},
		})
		a.adding = false
		a.dirty = true
		ctx.Toast("Added. One tiny win a day!")
	}
}

// pick is one of several to choose from. It reports whether it was pressed.
func pick(ctx *microui.Context, name string, on bool, c microui.Color, i microui.Icon) bool {
	v := microui.View{Radius: ctx.Style.Radius, Padding: -1, Pressable: true, Label: name, Selected: on}
	if on {
		v.Fill = c.WithAlpha(60)
		v.Border = c
	}
	res := ctx.BeginView(name, v)
	ctx.LayoutRow([]int{-1}, -1)
	icon(ctx, i, c)
	ctx.EndView()
	return res.Submitted()
}
