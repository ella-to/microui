package main

import "ella.to/microui"

func (a *app) settingsTab(ctx *microui.Context, below int) {
	ctx.NavBar("Settings", nil)
	ctx.BeginBody("settings", below)
	defer ctx.EndBody()
	l := &a.look

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Segments(&l.mode, "System", "Light", "Dark")

	fr := microui.Fr(1)
	ctx.LayoutRow([]int{fr, fr, fr, fr, fr}, 0)
	for i, t := range themes {
		if swatch(ctx, t, i == l.theme) {
			l.theme = i
		}
	}

	ctx.LayoutRow([]int{-1}, 0)
	if !inText(ctx) { // a terminal has one font, and its own say in it
		ctx.Segments(&l.font, "Sans", "Serif", "Mono")
		ctx.Switch("Larger text", &l.large)
		ctx.Switch("Gems made of characters", &l.ascii)
	}
}

// swatch shows a theme by its accent. It reports whether it was pressed.
func swatch(ctx *microui.Context, t theme, on bool) bool {
	v := microui.View{
		Fill: t.accent, Radius: t.radius, Padding: -1,
		Pressable: true, Role: microui.RoleButton, Label: t.name, Selected: on,
	}
	res := ctx.BeginView(t.name, v)
	ctx.LayoutRow([]int{-1}, -1)
	if on {
		icon(ctx, microui.IconCheck, microui.Hex(0xffffff))
	}
	ctx.EndView()
	return res.Submitted()
}
