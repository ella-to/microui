package main

import (
	"fmt"
	"slices"

	"ella.to/microui"
)

func (a *app) today(ctx *microui.Context) {
	u := unit(ctx)
	ctx.LayoutRow([]int{microui.Fr(1), u, u}, 0)
	heading(ctx, "Today")
	if ctx.ButtonEx("", microui.IconMenu, microui.OptNoFrame).Submitted() {
		a.moving = !a.moving
	}
	if ctx.ButtonEx("", microui.IconPlus, 0).Submitted() {
		a.adding = true
		a.draft = draft{goal: 1}
	}

	switch {
	case len(a.habits) == 0:
		empty(ctx)
	case a.moving:
		a.rearrange(ctx)
	default:
		a.list(ctx)
	}
}

// list is the habits as cards. Swiping one shows what can be done with it.
func (a *app) list(ctx *microui.Context) {
	var gone *habit
	for _, h := range a.habits {
		ctx.LayoutRow([]int{-1}, unit(ctx)+2*ctx.Style.Padding)
		_, action := ctx.BeginSwipeRow(h.id,
			[]microui.SwipeAction{{Label: "Reset", Icon: microui.IconRefresh, Fill: h.color}},
			[]microui.SwipeAction{{Label: "Delete", Icon: microui.IconTrash, Fill: red}},
		)
		card(ctx, h)
		ctx.EndSwipeRow()

		switch action {
		case "Reset":
			h.done = 0
		case "Delete":
			gone = h
		}
	}
	if gone != nil { // now that the loop is over
		a.habits = slices.DeleteFunc(a.habits, func(h *habit) bool { return h == gone })
		ctx.Toast(gone.name + " is gone")
	}
}

// rearrange is the habits as rows to drag about.
func (a *app) rearrange(ctx *microui.Context) {
	key := func(h **habit) string { return (*h).id }
	moved := ctx.Reorder(&a.habits, 0, key, func(_ int, h **habit) {
		ctx.Label((*h).name)
	})
	if moved.Changed() {
		ctx.Toast("Looks better already")
	}
}

func empty(ctx *microui.Context) {
	ctx.LayoutRow([]int{-1}, 2*unit(ctx))
	ctx.Icon(microui.IconSun)
	ctx.LayoutRow([]int{-1}, 0)
	ctx.LabelEx("Nothing to do. Enjoy it, or add a habit!", microui.OptAlignCenter)
}

// card is what a row holds. Press the circle to count one more.
func card(ctx *microui.Context, h *habit) {
	u := unit(ctx)
	ctx.LayoutRow([]int{u, microui.Fr(1), u}, -1)
	chip(ctx, h.icon, h.color)
	twoLines(ctx, h.name, fmt.Sprintf("%d of %d", h.done, h.goal))
	if check(ctx, h).Submitted() {
		h.tap()
	}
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
