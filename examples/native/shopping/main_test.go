package main

import (
	"strings"
	"testing"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

// TestShopping adds something to the list by typing it, as a user would.
func TestShopping(t *testing.T) {
	a := &app{}
	term := renderer.NewHeadless(80, 40)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	st := term.Style()
	ctx.Style = &st
	frame := func() string {
		ctx.InputViewport(80, 40, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
		renderer.Draw(term, ctx, term.Background())
		return term.Text()
	}
	click := func(label string) {
		t.Helper()
		for y, line := range strings.Split(frame(), "\n") {
			before, _, ok := strings.Cut(line, label)
			if !ok {
				continue
			}
			x := renderer.StringWidth(before)
			ctx.InputMouseMove(x, y)
			frame()
			frame()
			ctx.InputMouseDown(x, y, microui.MouseLeft)
			frame()
			ctx.InputMouseUp(x, y, microui.MouseLeft)
			frame()
			return
		}
		t.Fatalf("no %q on the screen", label)
	}

	click("What do you need?")
	for _, name := range []string{"Bread", "Milk"} {
		ctx.InputText(name)
		frame()
		ctx.InputKeyDown(microui.KeyReturn)
		ctx.InputKeyUp(microui.KeyReturn)
		frame()
		frame() // the field has been emptied, and is ready for the next one
	}
	if got := frame(); !strings.Contains(got, "Milk") || !strings.Contains(got, "2 to get") {
		t.Fatalf("after adding two things:\n%s", got)
	}

	click("Bread")
	if got := frame(); !strings.Contains(got, "1 to get") {
		t.Fatalf("after ticking one:\n%s", got)
	}
	click("Remove")
	if got := frame(); strings.Contains(got, "Bread") || len(a.items) != 1 {
		t.Fatalf("after removing it:\n%s", got)
	}
}
