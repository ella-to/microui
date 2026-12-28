package main

import (
	"fmt"
	"time"

	"ella.to/microui"
)

// detail is about one habit. back is what leads back from it, or nil.
func (a *app) detail(ctx *microui.Context, h *habit, back *microui.Router) {
	if h == nil { // a link to one that is gone
		ctx.NavBar("Nothing here", back)
		return
	}
	if ctx.NavBar(h.name, back, microui.IconMore) != 0 {
		a.menu = true
	}
	button := ctx.LastRect // of the bar: the button is at its end
	button.X += button.W - unit(ctx)
	button.W = unit(ctx)
	a.options(ctx, h, button)

	ctx.BeginBody("detail", 0)
	defer ctx.EndBody()

	best, total := h.best()
	fr := microui.Fr(1)
	ctx.LayoutRow([]int{fr, fr, fr}, 1)
	tile(ctx, "Streak", h.streak(a.today), h.color)
	tile(ctx, "Best", best, h.color)
	tile(ctx, "Days", total, h.color)

	a.gem(ctx, h)

	line := ctx.TextHeight(ctx.Style.Font)
	ctx.LayoutRow([]int{-1}, line)
	ctx.Label(fmt.Sprintf("Today: %d of %d", h.log[a.today], h.goal))
	ctx.LayoutRow([]int{-1}, 0)
	n := h.log[a.today]
	if dots(ctx, "today", &n, h.goal, h.color).Changed() {
		a.change(func() { h.log[a.today] = n })
	}

	ctx.LayoutRow([]int{-1}, line)
	ctx.Label("Before that")
	if d, ok := heat(ctx, h, a.today); ok {
		a.change(func() { h.tap(d) })
	}
}

// options is the menu beside anchor, and what it leads to.
func (a *app) options(ctx *microui.Context, h *habit, anchor microui.Rect) {
	if ctx.BeginMenu("options", &a.menu, anchor).Active() {
		if ctx.MenuItem("Reset today", microui.IconRefresh).Submitted() {
			a.change(func() { h.log[a.today] = 0 })
		}
		if ctx.MenuItem("Delete", microui.IconTrash).Submitted() {
			a.deleting = true
		}
		ctx.EndMenu()
	}

	if ctx.BeginDialog("delete", &a.deleting).Active() {
		_, total := h.best()
		ctx.Text(fmt.Sprintf("Delete %q and its %d days?", h.name, total))
		ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
		if ctx.Button("Keep it").Submitted() {
			a.deleting = false
		}
		if ctx.Button("Delete it").Submitted() {
			a.deleting = false
			a.remove(h)
			a.nav.Pop()
			ctx.Toast(h.name + " is gone")
		}
		ctx.EndDialog()
	}
}

// tile is a large number, and what it is.
func tile(ctx *microui.Context, label string, n int, c microui.Color) {
	ctx.BeginView(label, microui.View{Fill: ctx.Style.Colors[microui.ColorBase], Radius: ctx.Style.Radius})
	ctx.LayoutRow([]int{-1}, 0)
	shown := ctx.Tween(label, float64(n), 400*time.Millisecond)
	number(ctx, int(shown+0.5), c)
	ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
	ctx.LabelEx(label, microui.OptAlignCenter)
	ctx.EndView()
}
