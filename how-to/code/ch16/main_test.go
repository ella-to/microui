package main

import (
	"strings"
	"testing"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

// user is somebody using the app, in a terminal that is not there.
type user struct {
	t    *testing.T
	app  *app
	ctx  *microui.Context
	term *renderer.Terminal
	w, h int
}

func newUser(t *testing.T, w, h int) *user {
	u := &user{t: t, app: newApp(), ctx: microui.New(), term: renderer.NewHeadless(w, h), w: w, h: h}
	renderer.Connect(u.ctx, u.term)
	st := u.term.Style()
	u.ctx.Style = &st
	u.look()
	return u
}

// look draws a frame, and returns what is on the screen.
func (u *user) look() string {
	u.ctx.InputViewport(u.w, u.h, microui.Insets{})
	u.ctx.Begin()
	u.app.ui(u.ctx)
	u.ctx.End()
	renderer.Draw(u.term, u.ctx, u.term.Background())
	return u.term.Text()
}

func (u *user) sees(text string) bool { return strings.Contains(u.look(), text) }

func (u *user) mustSee(text string) {
	u.t.Helper()
	if s := u.look(); !strings.Contains(s, text) {
		u.t.Fatalf("there is no %q in\n%s", text, s)
	}
}

// click clicks on a text, so many characters to the right of where it begins.
func (u *user) click(text string, right int) {
	u.t.Helper()
	for y, line := range strings.Split(u.look(), "\n") {
		before, _, found := strings.Cut(line, text)
		if !found {
			continue
		}
		x := renderer.StringWidth(before) + right
		u.ctx.InputMouseMove(x, y)
		u.look() // one frame to find the window under the mouse,
		u.look() // and one to find the control
		u.ctx.InputMouseDown(x, y, microui.MouseLeft)
		u.look()
		u.ctx.InputMouseUp(x, y, microui.MouseLeft)
		u.look()
		return
	}
	u.t.Fatalf("there is no %q to click in\n%s", text, u.look())
}

func (u *user) types(text string) {
	u.ctx.InputText(text)
	u.look()
}

func TestAddHabit(t *testing.T) {
	u := newUser(t, 44, 50)
	kept := make(chan []byte, 1)
	u.app.keep = func(data []byte) error { kept <- data; return nil }

	u.types("n") // the shortcut
	u.mustSee("New habit")
	u.click("What would you like to do?", 2)
	u.types("Water the plants")
	u.click("Add habit", 2)
	u.mustSee("Water the plants")
	if data := <-kept; !strings.Contains(string(data), "Water the plants") {
		t.Errorf("it is not in what was saved: %s", data)
	}
}

func TestParty(t *testing.T) {
	u := newUser(t, 44, 50)
	for _, h := range u.app.habits[1:] {
		h.log[u.app.today] = h.goal
	}
	water := u.app.habits[0]
	water.log[u.app.today] = water.goal - 1
	if u.sees("Everything is done") {
		t.Fatal("too early")
	}
	u.app.change(func() { water.tap(u.app.today) })
	u.mustSee("Everything is done")
	if u.app.parties != 1 {
		t.Error("no confetti")
	}
}

func TestNarrowAndWide(t *testing.T) {
	u := newUser(t, 44, 50)
	u.click("Drink water", 2)
	u.mustSee("Best")
	if u.sees("Read") {
		t.Error("on a phone, one covers the other")
	}
	u.w = 120 // turn it on its side
	u.term = renderer.NewHeadless(u.w, u.h)
	renderer.Connect(u.ctx, u.term)
	u.mustSee("Best")
	u.mustSee("Read")
}

func TestStreak(t *testing.T) {
	for _, c := range []struct {
		days string // the last is today; x is complete
		want int
	}{
		{"", 0},
		{"x", 1},
		{"xxx", 3},
		{"xx.", 2}, // today is not over
		{"xx..", 0},
		{"x.xx", 2},
	} {
		h := &habit{goal: 1, log: map[day]int{}}
		for i, r := range c.days {
			if r == 'x' {
				h.log[day(i)] = 1
			}
		}
		if got := h.streak(day(len(c.days) - 1)); got != c.want {
			t.Errorf("%q is a streak of %d, want %d", c.days, got, c.want)
		}
	}
}

func TestSaved(t *testing.T) {
	a := newApp()
	got, err := unpack(pack(a.habits))
	if err != nil {
		t.Fatal(err)
	}
	for i, h := range a.habits {
		if got[i].name != h.name || got[i].color != h.color || got[i].streak(a.today) != h.streak(a.today) {
			t.Errorf("%+v became %+v", h, got[i])
		}
	}
	if _, err := unpack([]byte("half a fi")); err == nil {
		t.Error("nonsense is not an error")
	}
}

// TestAnySize looks at every screen in many sizes. It checks only that nothing
// breaks: there is no wrong size.
func TestAnySize(t *testing.T) {
	for w := 1; w < 160; w += 13 {
		for h := 1; h < 60; h += 11 {
			u := newUser(t, w, h)
			for u.app.tab = range tabs {
				u.look()
			}
			u.app.nav.Push("/habit/water")
			u.look()
			u.app.nav.Push("/habit/of-somebody-else")
			u.look()
			u.app.adding = true
			u.look()
		}
	}
}
