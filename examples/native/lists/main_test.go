package main

import (
	"strings"
	"testing"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

// testLists returns the app, and a function running a frame of it on a
// headless terminal that returns what it shows.
func testLists() (*app, *microui.Context, func() string) {
	a := newApp()
	term := renderer.NewHeadless(90, 60)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	st := term.Style()
	ctx.Style = &st
	return a, ctx, func() string {
		ctx.InputViewport(90, 60, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
		renderer.Draw(term, ctx, term.Background())
		return term.Text()
	}
}

// find returns where the nth (from 0) occurrence of label is on screen.
func find(t *testing.T, screen, label string, n int) (x, y int) {
	t.Helper()
	for y, line := range strings.Split(screen, "\n") {
		if i := strings.Index(line, label); i >= 0 {
			if n == 0 {
				return renderer.StringWidth(line[:i]), y
			}
			n--
		}
	}
	t.Fatalf("no %q in\n%s", label, screen)
	return 0, 0
}

func TestRearrange(t *testing.T) {
	a, ctx, frame := testLists()
	frame()
	x, y := find(t, frame(), "Water the plants", 0)
	_, to := find(t, frame(), "Fix the bike", 0)
	move := func(y int) {
		ctx.InputMouseMove(x, y)
		frame()
		frame()
	}
	move(y)
	ctx.InputMouseDown(x, y, microui.MouseLeft)
	frame()
	move((y + to) / 2)
	move(to)
	ctx.InputMouseUp(x, to, microui.MouseLeft)
	if s := frame(); a.tasks[2].title != "Water the plants" || !strings.Contains(s, "Rearranged") {
		t.Fatalf("after dragging the first task to third it is %q there:\n%s", a.tasks[2].title, s)
	}
}

func TestDelete(t *testing.T) {
	a, ctx, frame := testLists()
	a.tab = 1
	frame()
	x, y := find(t, frame(), "Delete", 1)
	ctx.InputMouseMove(x, y)
	frame()
	frame()
	ctx.InputMouseDown(x, y, microui.MouseLeft)
	frame()
	ctx.InputMouseUp(x, y, microui.MouseLeft)
	if s := frame(); len(a.mails) != 19 || a.mails[1].from == "Alan Turing" || !strings.Contains(s, "Deleted mail from Alan Turing") {
		t.Fatalf("after deleting the second mail:\n%s", s)
	}
}
