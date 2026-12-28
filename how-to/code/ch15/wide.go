package main

import "ella.to/microui"

// wide reports whether there is room for things side by side. Columns are read,
// so it takes room for words, and not only for buttons.
func wide(ctx *microui.Context) bool {
	return ctx.SafeArea().W >= 5*unit(ctx)+72*ctx.TextWidth(ctx.Style.Font, "n")
}

// open shows h: over the list on a phone, and beside it where there is room.
func (a *app) open(ctx *microui.Context, h *habit) {
	path := "/habit/" + h.id
	if wide(ctx) && a.nav.Depth() > 0 {
		a.nav.Replace(path) // there is no going back from one to the other
	} else {
		a.nav.Push(path)
	}
}

// columns is all of it at once: tabs, what they show, and a habit.
func (a *app) columns(ctx *microui.Context) {
	if !ctx.BeginScreenEx("columns", microui.OptNoScroll).Active() {
		return
	}
	defer ctx.EndScreen()

	u := unit(ctx)
	ctx.LayoutRow([]int{5 * u, microui.Fr(1), microui.Fr(1)}, -1)

	ctx.LayoutBeginColumn()
	a.sidebar(ctx)
	ctx.LayoutEndColumn()

	ctx.LayoutBeginColumn()
	a.page(ctx, 0)
	ctx.LayoutEndColumn()

	ctx.LayoutBeginColumn()
	if h := a.at(a.nav.Path()); h != nil {
		a.detail(ctx, h, nil)
	} else {
		ctx.LayoutRow([]int{-1}, -1)
		ctx.LabelEx("Pick a habit", microui.OptAlignCenter)
	}
	ctx.LayoutEndColumn()

	a.confetti(ctx)
}

// sidebar is the tab bar, for where there is room at the side.
func (a *app) sidebar(ctx *microui.Context) {
	ctx.LayoutRow([]int{-1}, 0)
	heading(ctx, "Daybook")
	for i, t := range tabs {
		v := microui.View{
			Radius: ctx.Style.Radius, Padding: -1,
			Pressable: true, Role: microui.RoleTab, Label: t.Label, Selected: i == a.tab,
		}
		if i == a.tab {
			v.Fill = ctx.Style.Colors[microui.ColorButton]
		}
		ctx.LayoutRow([]int{-1}, 0)
		if ctx.BeginView(t.Label, v).Submitted() {
			a.tab = i
		}
		ctx.LayoutRow([]int{unit(ctx), microui.Fr(1)}, -1)
		ctx.Icon(t.Icon)
		ctx.Label(t.Label)
		ctx.EndView()
	}
}
