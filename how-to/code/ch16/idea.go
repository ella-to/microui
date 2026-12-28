package main

import (
	"math/rand/v2"
	"time"
)

// idea returns an idea after a second, as if it had asked a server.
var idea = func() string {
	time.Sleep(1200 * time.Millisecond)
	ideas := []string{
		"Say thanks", "Walk 10 minutes", "Floss", "Write one line", "Learn a word",
		"Tidy one thing", "Look at the sky", "Practice scales", "Eat a carrot",
	}
	return ideas[rand.IntN(len(ideas))]
}

// think asks for an idea in the background.
func (a *app) think() {
	a.thinking = true
	go func() {
		a.ideas <- idea()
		a.wake()
	}()
}

// thought takes the idea out of the channel, if there is one.
func (a *app) thought() {
	select {
	case name := <-a.ideas:
		a.thinking = false
		a.draft.name = name
	default: // not yet
	}
}
