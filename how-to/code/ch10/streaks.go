package main

import (
	"fmt"

	"ella.to/microui"
)

func (a *app) streaksTab(ctx *microui.Context) {
	ctx.NavBar("Streaks", nil)
	ctx.BeginBody("streaks", ctx.TabBarHeight())
	defer ctx.EndBody()

	for _, h := range a.habits {
		ctx.PushID(h.id)
		streak := fmt.Sprintf("%d days", h.streak(a.today))
		if ctx.ListRow(h.name, streak, h.icon, true).Submitted() {
			a.nav.Push("/habit/" + h.id)
		}
		ctx.PopID()
	}
}
