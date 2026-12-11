package main

import (
	"testing"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

func TestBoard(t *testing.T) {
	a := newApp()
	term := renderer.NewHeadless(90, 60)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	st := term.Style()
	ctx.Style = &st
	frame := func() {
		ctx.InputViewport(90, 60, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
	}
	drag := func(x0, y0, x1, y1 int) {
		ctx.InputMouseMove(x0, y0)
		frame()
		frame()
		ctx.InputMouseDown(x0, y0, microui.MouseLeft)
		frame()
		ctx.InputMouseMove((x0+x1)/2, (y0+y1)/2)
		frame()
		ctx.InputMouseMove(x1, y1)
		frame()
		ctx.InputMouseUp(x1, y1, microui.MouseLeft)
		frame()
		frame()
	}
	names := func(i int) (s string) {
		for _, c := range a.columns[i].cards {
			s += c.title + " "
		}
		return s
	}
	frame()
	frame()
	// Columns are about 29 wide; cards are 3 tall and 4 apart, from 5 down.
	drag(10, 6, 45, 6)
	if names(0) != "Sketch Survey Budget " || names(1) != "Design Build Test " {
		t.Fatalf("after dragging the first card to the top of the second column: %q, %q", names(0), names(1))
	}
	drag(10, 6, 10, 58)
	if names(0) != "Survey Budget " {
		t.Fatalf("after dropping one on the bin: %q", names(0))
	}
	drag(10, 6, 45, 0)
	if names(0) != "Survey Budget " || names(1) != "Design Build Test " {
		t.Fatalf("after dropping one nowhere: %q, %q", names(0), names(1))
	}
}
