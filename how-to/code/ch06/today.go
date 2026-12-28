package main

import (
	"fmt"

	"ella.to/microui"
)

func (a *app) today(ctx *microui.Context) {
	u := unit(ctx)
	ctx.LayoutRow([]int{microui.Fr(1), u}, 0)
	heading(ctx, "Today")
	if ctx.ButtonEx("", microui.IconPlus, 0).Submitted() {
		a.adding = true
		a.draft = draft{goal: 1}
	}
	for _, h := range a.habits {
		card(ctx, h)
	}
}

// card is a habit. Press the circle to count one more.
func card(ctx *microui.Context, h *habit) {
	u := unit(ctx)
	ctx.LayoutRow([]int{-1}, 1)
	ctx.BeginView(h.id, microui.View{
		Fill:   ctx.Style.Colors[microui.ColorBase],
		Radius: 16,
	})
	ctx.LayoutRow([]int{u, microui.Fr(1), u}, u)
	chip(ctx, h.icon, h.color)
	twoLines(ctx, h.name, fmt.Sprintf("%d of %d", h.done, h.goal))
	if check(ctx, h).Submitted() {
		h.tap()
	}
	ctx.EndView()
}

// check is the circle: a view that can be pressed.
func check(ctx *microui.Context, h *habit) microui.Result {
	u := unit(ctx)
	v := microui.View{
		Radius:    u / 2,
		Border:    h.color,
		Padding:   -1,
		Pressable: true,
		Role:      microui.RoleCheckbox,
		Label:     h.name,
		Selected:  h.complete(),
	}
	mark := microui.IconPlus
	if h.complete() {
		v.Fill = h.color
		mark = microui.IconCheck
	}
	middle(ctx, u, u)
	res := ctx.BeginView("check", v)
	ctx.LayoutRow([]int{-1}, -1)
	ctx.Icon(mark)
	ctx.EndView()
	return res
}
