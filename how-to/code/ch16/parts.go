package main

import (
	"strconv"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

// unit is how tall a button is: 48 in a window, 3 in a terminal.
func unit(ctx *microui.Context) int {
	return ctx.Style.Size.Y + 2*ctx.Style.Padding
}

// large returns a larger and bolder font of the same family.
func large(font microui.Font) renderer.Font {
	f, _ := font.(renderer.Font)
	f.Size, f.Weight = 28, 700
	return f
}

// heading is a label in large type.
func heading(ctx *microui.Context, text string) {
	old := ctx.Style.Font
	ctx.Style.Font = large(old)
	ctx.Label(text)
	ctx.Style.Font = old
}

// number is a number in large type, in a color of its own.
func number(ctx *microui.Context, n int, c microui.Color) {
	font, ink := ctx.Style.Font, ctx.Style.Colors[microui.ColorText]
	ctx.Style.Font = large(font)
	ctx.Style.Colors[microui.ColorText] = c
	ctx.LabelEx(strconv.Itoa(n), microui.OptAlignCenter)
	ctx.Style.Font, ctx.Style.Colors[microui.ColorText] = font, ink
}

// middle has the next thing be w by h, in the middle of the next cell.
func middle(ctx *microui.Context, w, h int) {
	r := ctx.LayoutNext()
	ctx.LayoutSetNext(microui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-h)/2, W: w, H: h}, false)
}

// icon is an icon in a color of its own, in the middle of the next cell.
func icon(ctx *microui.Context, i microui.Icon, c microui.Color) {
	size := max(ctx.Style.IconSize, 1)
	middle(ctx, size, size)
	ctx.DrawIcon(i, ctx.LayoutNext(), c)
}

// chip is a colored square with an icon.
func chip(ctx *microui.Context, i microui.Icon, c microui.Color) {
	u := unit(ctx)
	middle(ctx, u, u)
	ctx.BeginView("chip", microui.View{Fill: c.WithAlpha(60), Radius: ctx.Style.Radius, Padding: -1})
	ctx.LayoutRow([]int{-1}, -1)
	icon(ctx, i, c)
	ctx.EndView()
}

// twoLines is a title with something fainter under it, in one cell.
func twoLines(ctx *microui.Context, title, detail string) {
	r := ctx.LayoutNext()
	line := ctx.TextHeight(ctx.Style.Font)
	r.Y += (r.H - 2*line) / 2
	r.H = line
	ctx.LayoutSetNext(r, false)
	ctx.Label(title)

	ink := ctx.Style.Colors[microui.ColorText]
	ctx.Style.Colors[microui.ColorText] = ink.WithAlpha(150)
	r.Y += line
	ctx.LayoutSetNext(r, false)
	ctx.Label(detail)
	ctx.Style.Colors[microui.ColorText] = ink
}
