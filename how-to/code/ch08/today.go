package main

import (
	"fmt"

	"ella.to/microui"
)

func (a *app) todayTab(ctx *microui.Context) {
	switch ctx.NavBar("Today", nil, microui.IconMenu, microui.IconPlus) {
	case microui.IconMenu:
		a.moving = !a.moving
	case microui.IconPlus:
		a.adding = true
		a.draft = draft{goal: 1}
	}

	ctx.BeginBody("today", ctx.TabBarHeight())
	defer ctx.EndBody()
	switch {
	case len(a.habits) == 0:
		empty(ctx)
	case a.moving:
		a.rearrange(ctx)
	default:
		a.list(ctx)
	}
}

// list is the habits as cards. Pressing one opens it, and swiping shows what
// can be done with it.
func (a *app) list(ctx *microui.Context) {
	for _, h := range a.habits {
		ctx.LayoutRow([]int{-1}, unit(ctx)+2*ctx.Style.Padding)
		res, action := ctx.BeginSwipeRow(h.id, nil, []microui.SwipeAction{
			{Label: "Reset", Icon: microui.IconRefresh, Fill: h.color},
		})
		a.card(ctx, h)
		ctx.EndSwipeRow()

		switch {
		case action == "Reset":
			h.log[a.today] = 0
		case res.Submitted():
			a.nav.Push("/habit/" + h.id)
		}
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
func (a *app) card(ctx *microui.Context, h *habit) {
	u := unit(ctx)
	ctx.LayoutRow([]int{u, microui.Fr(1), u}, -1)
	chip(ctx, h.icon, h.color)
	twoLines(ctx, h.name, fmt.Sprintf("%d of %d", h.log[a.today], h.goal))
	if check(ctx, h, h.complete(a.today)).Submitted() {
		h.tap(a.today)
	}
}

// check is the circle: a view that can be pressed.
func check(ctx *microui.Context, h *habit, done bool) microui.Result {
	u := unit(ctx)
	v := microui.View{
		Radius:    u / 2,
		Border:    h.color,
		Padding:   -1,
		Pressable: true,
		Role:      microui.RoleCheckbox,
		Label:     h.name,
		Selected:  done,
	}
	mark := microui.IconPlus
	if done {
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
