package main

import (
	"fmt"
	"math"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

const gemDays = 7 // how long a streak earns one

// cut makes a gem: a ring of corners, a flat top above it and a point below.
func cut(c microui.Color) *renderer.Mesh {
	const sides = 8
	var vs []renderer.Vertex
	var is []uint32
	// Each triangle has corners of its own, so that light stops at its edges.
	face := func(a, b, c3 renderer.Vec3, shade float64) {
		n := cross(sub(b, a), sub(c3, a))
		if dot(n, a) < 0 { // it is to point outward
			n = renderer.Vec3{-n[0], -n[1], -n[2]}
		}
		for _, p := range []renderer.Vec3{a, b, c3} {
			is = append(is, uint32(len(vs)))
			vs = append(vs, renderer.Vertex{Pos: p, Normal: n, Color: c.Lerp(microui.Hex(0xffffff), shade)})
		}
	}
	at := func(i int, r, y float64) renderer.Vec3 {
		s, co := math.Sincos(float64(i) / sides * 2 * math.Pi)
		return renderer.Vec3{float32(r * co), float32(y), float32(r * s)}
	}
	top, tip := renderer.Vec3{0, 0.45, 0}, renderer.Vec3{0, -0.8, 0}
	for i := range sides {
		shade := 0.12 * float64(i%2)
		wide, next := at(i, 0.75, 0.15), at(i+1, 0.75, 0.15)
		up, upNext := at(i, 0.42, 0.45), at(i+1, 0.42, 0.45)
		face(top, up, upNext, 0.45)
		face(up, wide, next, 0.25+shade)
		face(up, next, upNext, 0.15+shade)
		face(wide, tip, next, shade)
	}
	return renderer.NewMesh(vs, is)
}

func sub(a, b renderer.Vec3) renderer.Vec3 {
	return renderer.Vec3{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}
func dot(a, b renderer.Vec3) float32 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func cross(a, b renderer.Vec3) renderer.Vec3 {
	return renderer.Vec3{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// gems is what turning them takes.
type gems struct {
	view  *renderer.View3D
	mesh  map[microui.Color]*renderer.Mesh // each is made once
	angle float64
	last  time.Time
}

func newGems() gems {
	v := renderer.NewView3D()
	v.Camera = renderer.Camera{Eye: renderer.Vec3{0, 0.9, 3}, FOV: 34}
	return gems{view: v, mesh: map[microui.Color]*renderer.Mesh{}}
}

// gem shows the one that h has earned, or how long there is to go.
func (a *app) gem(ctx *microui.Context, h *habit) {
	ctx.LayoutRow([]int{-1}, 4*unit(ctx))
	if left := gemDays - h.streak(a.today); left > 0 {
		ctx.LabelEx(fmt.Sprintf("%d more days to a gem", left), microui.OptAlignCenter)
		return
	}

	g := &a.gems
	if g.mesh[h.color] == nil {
		g.mesh[h.color] = cut(h.color)
	}
	// By the clock, not by the frame: screens differ in how many they show.
	now := time.Now()
	g.angle += 70 * min(now.Sub(g.last).Seconds(), 0.1)
	g.last = now
	ctx.RequestFrame()

	g.view.ASCII = a.look.ascii
	g.view.Models = []renderer.Model{{
		Mesh: g.mesh[h.color],
		At:   renderer.Transform{}.Turn(renderer.Vec3{0, 1, 0}, g.angle),
	}}
	g.view.Show(ctx)
}
