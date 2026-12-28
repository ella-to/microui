package main

import (
	"encoding/json"
	"log"
	"slices"
)

// saved is a habit as it is written down. Icons and colors are kept as where
// they are in our lists: what is behind them may differ from build to build.
type saved struct {
	ID, Name    string
	Icon, Color int
	Goal        int
	Log         map[day]int
}

func pack(habits []*habit) []byte {
	out := []saved{}
	for _, h := range habits {
		out = append(out, saved{h.id, h.name, slices.Index(icons, h.icon), slices.Index(colors, h.color), h.goal, h.log})
	}
	data, err := json.Marshal(out)
	if err != nil {
		panic(err) // there is nothing in it that could fail
	}
	return data
}

func unpack(data []byte) ([]*habit, error) {
	var in []saved
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, err
	}
	habits := []*habit{}
	for _, s := range in {
		if s.Log == nil {
			s.Log = map[day]int{}
		}
		habits = append(habits, &habit{
			id: s.ID, name: s.Name, goal: max(s.Goal, 1), log: s.Log,
			icon:  icons[min(max(s.Icon, 0), len(icons)-1)],
			color: colors[min(max(s.Color, 0), len(colors)-1)],
		})
	}
	return habits, nil
}

// load is called once, before there is a window.
func (a *app) load() {
	data, err := read()
	if err != nil || len(data) == 0 {
		return // the first time, or there is nowhere to keep things
	}
	habits, err := unpack(data)
	if err != nil {
		log.Print("cannot read what was saved: ", err)
		return
	}
	a.habits, a.written = habits, data
}

// save writes the habits down if they have changed. It is called in every
// frame, and does not wait: the writing is done elsewhere.
func (a *app) save() {
	select {
	case err := <-a.wrote:
		a.writing = false
		if err != nil {
			log.Print("cannot save: ", err)
		}
	default:
	}
	if a.writing || !a.dirty {
		return
	}
	a.dirty = false
	data := pack(a.habits) // now, as only this goroutine may look at them
	if slices.Equal(data, a.written) {
		return
	}
	a.written, a.writing = data, true
	go func() {
		a.wrote <- a.keep(data)
		a.wake() // so that what has changed meanwhile is saved as well
	}()
}
