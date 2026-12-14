package main

import (
	"strings"
	"testing"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

func TestPhotos(t *testing.T) {
	a := newApp()
	term := renderer.NewHeadless(60, 60)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	st := term.Style()
	ctx.Style = &st
	frame := func() string {
		ctx.InputViewport(60, 60, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
		renderer.Draw(term, ctx, term.Background())
		return term.Text()
	}
	click := func(x, y int) string {
		ctx.InputMouseMove(x, y)
		frame()
		frame()
		ctx.InputMouseDown(x, y, microui.MouseLeft)
		frame()
		ctx.InputMouseUp(x, y, microui.MouseLeft)
		frame()
		return frame()
	}
	frame()
	frame()
	if s := click(45, 10); !a.open || a.photo != a.photos[1] || !strings.Contains(s, "Reef · 720×960") {
		t.Fatalf("pressing the second photo opened %v:\n%s", a.photo, s)
	}
	if s := click(2, 1); a.open || strings.Contains(s, "720×960") {
		t.Fatalf("the photo is still there:\n%s", s)
	}
	click(10, 10)
	if !a.open || a.photo != a.photos[0] {
		t.Fatal("the first photo did not open")
	}
	ctx.InputBack()
	frame()
	if a.open {
		t.Fatal("going back does not close it")
	}
}
