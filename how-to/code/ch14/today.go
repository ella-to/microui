package main

import (
	"fmt"
	"time"

	"ella.to/microui"
)

func (a *app) todayTab(ctx *microui.Context, below int) {
	switch ctx.NavBar("Today", nil, microui.IconMenu, microui.IconPlus) {
	case microui.IconMenu:
		a.moving = !a.moving
	case microui.IconPlus:
		a.adding = true
		a.draft = draft{goal: 1}
	}

	ctx.BeginBody("today", below)
	defer ctx.EndBody()
	if a.allDone() && len(a.habits) > 0 {
		banner(ctx)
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
			a.change(func() { h.log[a.today] = 0 })
		case res.Submitted():
			a.open(ctx, h)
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
		a.dirty = true
		ctx.Toast("Looks better already")
	}
}

// banner comes with a bounce, and goes quietly.
func banner(ctx *microui.Context) {
	ctx.LayoutRow([]int{-1}, unit(ctx))
	ctx.BeginView("banner", microui.View{
		Fill:    ctx.Style.Colors[microui.ColorButton],
		Radius:  ctx.Style.Radius,
		Padding: -1,
		Motion: microui.Motion{
			Enter: microui.Fade | microui.Zoom | microui.EdgeTop | microui.Near,
			Exit:  microui.Fade,
			Curve: microui.Spring,
		},
	})
	ctx.LayoutRow([]int{-1}, -1)
	ctx.LabelEx("All done. What a day!", microui.OptAlignCenter)
	ctx.EndView()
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
	ctx.LayoutRow([]int{-1}, -1)
	r := ctx.LayoutNext()
	level(ctx, r, float64(h.log[a.today])/float64(h.goal), h.color)
	ctx.LayoutSetNext(r, false) // the same cell again, for what is on top
	ctx.LayoutBeginColumn()
	defer ctx.LayoutEndColumn()

	ctx.LayoutRow([]int{u, microui.Fr(1), u}, -1)
	chip(ctx, h.icon, h.color)
	twoLines(ctx, h.name, fmt.Sprintf("%d of %d", h.log[a.today], h.goal))
	if check(ctx, h, h.complete(a.today)).Submitted() {
		a.change(func() { h.tap(a.today) })
	}
}

// level fills a row from the left, as far as full says.
func level(ctx *microui.Context, r microui.Rect, full float64, c microui.Color) {
	full = ctx.Tween("level", min(full, 1), 500*time.Millisecond)
	r.X -= ctx.Style.Padding // to the edge of the row
	r.W = int(float64(r.W+2*ctx.Style.Padding) * full)
	ctx.DrawRect(r, c.WithAlpha(36))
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
		Scale:     0.88,
		Motion:    microui.Motion{Change: true, Curve: microui.Spring, Duration: 450 * time.Millisecond},
	}
	if inText(ctx) { // where a line is a whole character wide
		v.Border = microui.Color{}
		v.Fill = h.color.WithAlpha(110)
	}
	mark := microui.IconPlus
	if done {
		v.Fill = h.color
		v.Scale = 1
		mark = microui.IconCheck
	}
	middle(ctx, u, u)
	res := ctx.BeginView("check", v)
	ctx.LayoutRow([]int{-1}, -1)
	ctx.Icon(mark)
	ctx.EndView()
	return res
}
