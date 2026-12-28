package main

import (
	"time"

	"ella.to/microui"
)

type habit struct {
	id    string // stays the same, whatever it is called
	name  string
	icon  microui.Icon
	color microui.Color
	goal  int
	log   map[day]int // how often on each day
}

// day is a date, as days since 1970: easy to count with.
type day int

func dayOf(t time.Time) day {
	y, m, d := t.Date()
	return day(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / (24 * 60 * 60))
}

// weekday is 0 on Mondays.
func (d day) weekday() day { return (d + 3) % 7 } // 1970 began on a Thursday

func (h *habit) complete(d day) bool { return h.log[d] >= h.goal }

// tap counts one more, and after the last starts over.
func (h *habit) tap(d day) {
	if h.complete(d) {
		h.log[d] = 0
	} else {
		h.log[d]++
	}
}

// streak is how many days in a row were complete. Today may still become so.
func (h *habit) streak(today day) int {
	n := 0
	if h.complete(today) {
		n = 1
	}
	for d := today - 1; h.complete(d); d-- {
		n++
	}
	return n
}

// best is the longest streak there was, and total how many days were
// complete.
func (h *habit) best() (best, total int) {
	for d := range h.log {
		if !h.complete(d) {
			continue
		}
		total++
		if !h.complete(d + 1) { // the last of a streak
			n := 1
			for h.complete(d - day(n)) {
				n++
			}
			best = max(best, n)
		}
	}
	return best, total
}

var icons = []microui.Icon{
	iconDrop, iconBook, microui.IconHeart, microui.IconSun, microui.IconMoon,
	microui.IconPhone, microui.IconCamera, microui.IconHome, iconFire,
}

var red = microui.Hex(0xe5484d) // for what cannot be undone

var colors = []microui.Color{
	microui.Hex(0x3b9eff), microui.Hex(0xffb224), microui.Hex(0xf76b6b),
	microui.Hex(0xb07cff), microui.Hex(0x3ecf8e),
}

// samples are habits that somebody has had for a while.
func samples(today day) []*habit {
	habits := []*habit{
		{id: "water", name: "Drink water", icon: iconDrop, color: colors[0], goal: 8},
		{id: "read", name: "Read", icon: iconBook, color: colors[1], goal: 1},
		{id: "stretch", name: "Stretch", icon: microui.IconSun, color: colors[2], goal: 2},
		{id: "call", name: "Call someone", icon: microui.IconPhone, color: colors[3], goal: 1},
	}
	since := []int{4, 12, 1, 3} // when each was missed last, in days ago
	for i, h := range habits {
		h.log = map[day]int{}
		for ago := 1; ago < 120; ago++ {
			luck := (ago*ago*(i+3) + ago*7) % 11 // looks random, but never changes
			if ago < since[i] || ago > since[i] && luck > 2 {
				h.log[today-day(ago)] = h.goal
			} else if luck > 1 {
				h.log[today-day(ago)] = h.goal / 2
			}
		}
	}
	habits[0].log[today] = 5
	habits[1].log[today] = 1
	habits[2].log[today] = 1
	return habits
}
