package main

import (
	"encoding/json"
	"log"
	"slices"
)

// saved is a habit in the file. For the icon and the color, it has their index
// in our lists.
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
		panic(err) // this can't happen with this data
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

// load reads the saved habits. It is called once, at the start.
func (a *app) load() {
	data, err := read()
	if err != nil || len(data) == 0 {
		return // the first start, or nothing can be saved here
	}
	habits, err := unpack(data)
	if err != nil {
		log.Print("cannot read what was saved: ", err)
		return
	}
	a.habits, a.written = habits, data
}

// save saves the habits in the background if they have changed. ui calls it
// every time.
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
	data := pack(a.habits) // before the goroutine starts
	if slices.Equal(data, a.written) {
		return
	}
	a.written, a.writing = data, true
	go func() {
		a.wrote <- a.keep(data)
		a.wake() // run ui again, in case something changed meanwhile
	}()
}
