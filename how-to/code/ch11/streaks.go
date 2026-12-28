package main

import (
	"fmt"

	"ella.to/microui"
)

func (a *app) streaksTab(ctx *microui.Context) {
	ctx.NavBar("Streaks", nil)
	ctx.BeginBody("streaks", ctx.TabBarHeight())
	defer ctx.EndBody()

	// How many habits were complete on each of the last seven days.
	wins := make([]int, 7)
	letters := ""
	for i := range wins {
		d := a.today - day(6-i)
		letters += string("MTWTFSS"[d.weekday()])
		for _, h := range a.habits {
			if h.complete(d) {
				wins[i]++
			}
		}
	}
	chart(ctx, wins, len(a.habits), letters, ctx.Style.Colors[microui.ColorButtonHover])

	for _, h := range a.habits {
		ctx.PushID(h.id)
		streak := fmt.Sprintf("%d days", h.streak(a.today))
		if ctx.ListRow(h.name, streak, h.icon, true).Submitted() {
			a.nav.Push("/habit/" + h.id)
		}
		ctx.PopID()
	}
}
