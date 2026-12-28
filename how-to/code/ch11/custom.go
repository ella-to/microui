package main

import (
	"strconv"
	"time"

	"ella.to/microui"
)

// Icons of our own, drawn in a box of 24 by 24.
var (
	iconDrop = microui.NewIcon("Water", "M12 3 C12 3 5 10.5 5 15 C5 19 8 21.5 12 21.5 C16 21.5 19 19 19 15 C19 10.5 12 3 12 3 Z", false)
	iconBook = microui.NewIcon("Book", "M12 6 C10 4.5 7 4 3 4 L3 18 C7 18 10 18.5 12 20 C14 18.5 17 18 21 18 L21 4 C17 4 14 4.5 12 6 Z M12 6 L12 20", false)
	iconFire = microui.NewIcon("Streak", "M12 2 C13 6 18 8.5 18 14.5 C18 18.5 15.5 21.5 12 21.5 C8.5 21.5 6 18.5 6 14.5 C6 12 7.5 10 8.5 9 C8.5 11 9.5 12 10.5 12 C12 10 11 5.5 12 2 Z", false)
)

// chart draws a bar for each value, with a letter below. The last is today's.
func chart(ctx *microui.Context, values []int, most int, letters string, c microui.Color) {
	line := ctx.TextHeight(ctx.Style.Font)
	ctx.LayoutRow([]int{-1}, 6*line)
	r := ctx.LayoutNext()

	gap := ctx.Style.Spacing
	w := (r.W+gap)/len(values) - gap
	for i, v := range values {
		share := float64(v) / float64(max(most, 1))
		share = ctx.Tween("bar"+strconv.Itoa(i), share, 400*time.Millisecond)
		h := max(int(float64(r.H-line)*share), 1)
		bar := microui.Rect{X: r.X + i*(w+gap), Y: r.Y + r.H - line - h, W: w, H: h}

		fill := c.WithAlpha(110)
		if i == len(values)-1 {
			fill = c
		}
		ctx.DrawRect(bar, fill)
		label := microui.Rect{X: bar.X, Y: r.Y + r.H - line, W: w, H: line}
		ctx.DrawControlText(letters[i:i+1], label, microui.ColorText, microui.OptAlignCenter)
	}
}

// dots is a control: a row of goal boxes, of which *n are full. Press one, or
// drag along them.
func dots(ctx *microui.Context, name string, n *int, goal int, c microui.Color) microui.Result {
	id := ctx.GetID(name)       // 1. who am I?
	r := ctx.LayoutNext()       // 2. where am I?
	ctx.UpdateControl(id, r, 0) // 3. is the mouse on me?

	gap := max(ctx.Style.Spacing/2, 1)
	w := (r.W+gap)/goal - gap

	var res microui.Result // 4. what did it do?
	if ctx.Focus() == id && ctx.MouseDown()&microui.MouseLeft != 0 {
		// A third into a box counts as on it, so that none can be had too.
		at := (ctx.MousePos().X - r.X + (w+gap)*2/3) / (w + gap)
		if at = min(max(at, 0), goal); at != *n {
			*n = at
			res |= microui.ResChange
		}
	}

	for i := range goal { // 5. draw me
		box := microui.Rect{X: r.X + i*(w+gap), Y: r.Y, W: w, H: r.H}
		fill := ctx.Style.Colors[microui.ColorBase]
		if i < *n {
			fill = c
		}
		if ctx.Hover() == id {
			fill = fill.Lerp(microui.Hex(0xffffff), 0.1)
		}
		ctx.DrawRect(box, fill)
	}
	return res
}

// heat shows h's past, a column for each week and as many as fit. It returns
// the day that was pressed, if any.
func heat(ctx *microui.Context, h *habit, today day) (pressed day, ok bool) {
	size := max(ctx.TextHeight(ctx.Style.Font)-4, 1)
	step := size + ctx.Style.Spacing/2
	ctx.LayoutRow([]int{-1}, 7*step)
	r := ctx.LayoutNext()
	id := ctx.GetID("heat")
	ctx.UpdateControl(id, r, 0)
	click := ctx.Focus() == id && ctx.MousePressed()&microui.MouseLeft != 0

	weeks := r.W / step
	monday := today - today.weekday()
	none := ctx.Style.Colors[microui.ColorBase]
	for i := range weeks * 7 {
		week, weekday := i/7, i%7
		d := monday + day(weekday-7*(weeks-1-week))
		if d > today {
			break
		}
		box := microui.Rect{X: r.X + week*step, Y: r.Y + weekday*step, W: size, H: size}
		fill := none
		if share := min(float64(h.log[d])/float64(h.goal), 1); share > 0 {
			fill = none.Lerp(h.color, 0.25+0.75*share)
		}
		ctx.DrawRect(box, fill)
		if click && box.Contains(ctx.MousePos()) {
			pressed, ok = d, true
		}
	}
	return pressed, ok
}
