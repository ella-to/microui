package main

import (
	"strings"
	"testing"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

func TestCube(t *testing.T) {
	a := newApp()
	term := renderer.NewHeadless(60, 30)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	st := term.Style()
	ctx.Style = &st
	frame := func() string {
		ctx.InputViewport(60, 30, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
		renderer.Draw(term, ctx, term.Background())
		return term.Text()
	}
	// cube returns what is below the button.
	cube := func(s string) string { return s[strings.Index(s, "characters"):] }

	a.on = false
	frame()
	still := frame()
	if !strings.Contains(still, "Turn") {
		t.Error("no button in\n" + still)
	}
	if n := len(strings.Fields(cube(still))); n < 8 {
		t.Error("no cube in\n" + still)
	}
	if frame() != still {
		t.Error("it turns, though it is stopped")
	}
	a.angle += 30
	if cube(frame()) == cube(still) {
		t.Error("it looks the same from another side")
	}

	row := strings.Count(still[:strings.Index(still, "Turn")], "\n")
	ctx.InputMouseMove(5, row)
	frame()
	frame()
	ctx.InputMouseDown(5, row, microui.MouseLeft)
	frame()
	ctx.InputMouseUp(5, row, microui.MouseLeft)
	frame()
	if !a.on {
		t.Error("the button did not start it")
	}
	if !ctx.FrameRequested() {
		t.Error("it turns, but asks for no frames")
	}
	if s := frame(); !strings.Contains(s, "Stop") {
		t.Error("the button does not say Stop:\n" + s)
	}
}
