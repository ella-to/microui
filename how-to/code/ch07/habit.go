package main

import "ella.to/microui"

type habit struct {
	id         string // never changes, even if the name does
	name       string
	icon       microui.Icon
	color      microui.Color
	done, goal int
}

func (h *habit) complete() bool { return h.done >= h.goal }

// tap counts one more. If the goal was already reached, it goes back to 0.
func (h *habit) tap() {
	if h.complete() {
		h.done = 0
	} else {
		h.done++
	}
}

var icons = []microui.Icon{
	microui.IconHeart, microui.IconFile, microui.IconSun, microui.IconMoon,
	microui.IconPhone, microui.IconCamera, microui.IconHome, microui.IconStar,
}

var red = microui.Hex(0xe5484d) // for deleting

var colors = []microui.Color{
	microui.Hex(0x3b9eff), microui.Hex(0xffb224), microui.Hex(0xf76b6b),
	microui.Hex(0xb07cff), microui.Hex(0x3ecf8e),
}

func samples() []*habit {
	return []*habit{
		{id: "water", name: "Drink water", icon: microui.IconHeart, color: colors[0], goal: 8, done: 5},
		{id: "read", name: "Read", icon: microui.IconFile, color: colors[1], goal: 1, done: 1},
		{id: "stretch", name: "Stretch", icon: microui.IconSun, color: colors[2], goal: 2, done: 1},
		{id: "call", name: "Call someone", icon: microui.IconPhone, color: colors[3], goal: 1},
	}
}
