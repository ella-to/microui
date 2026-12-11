package main

import (
	"strings"
	"testing"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

// testApp returns the app and a function running one frame of it on a
// headless terminal, returning what that shows.
func testApp(w, h int, page string) (*app, func() string, *microui.Context) {
	a := newApp(func() {})
	if page != "/" {
		a.nav.Push(page)
	}
	a.saveTime = 0
	term := renderer.NewHeadless(w, h)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	st := term.Style()
	ctx.Style = &st
	frame := func() string {
		ctx.InputViewport(w, h, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
		renderer.Draw(term, ctx, term.Background())
		return term.Text()
	}
	return a, frame, ctx
}

func TestLayoutLinesUp(t *testing.T) {
	for _, width := range []int{60, 61, 80, 137} {
		a, frame, ctx := testApp(width, 100, "/layout")
		frame()
		frame() // scrollbars settle
		c := a.cells
		if len(c) != 11 {
			t.Fatalf("%d cells, want 11", len(c))
		}
		right := c[2].X + c[2].W
		for _, i := range []int{4, 6, 8, 10} { // the last cell of every row
			if got := c[i].X + c[i].W; got != right {
				t.Errorf("width %d: cell %d ends at %d, the first row at %d", width, i, got, right)
			}
		}
		// Widest and narrowest third differ by rounding alone.
		if d := max(c[0].W, c[1].W, c[2].W) - min(c[0].W, c[1].W, c[2].W); d > 1 {
			t.Errorf("width %d: thirds are %d, %d, %d", width, c[0].W, c[1].W, c[2].W)
		}
		// The tall column and the stack beside it start and end together.
		tall, top, bottom := c[7], c[8], c[9]
		if tall.Y != top.Y || top.X != tall.X+tall.W+ctx.Style.Spacing {
			t.Errorf("width %d: column %v is not beside stack %v", width, tall, top)
		}
		if bottom.Y+bottom.H != tall.Y+tall.H {
			t.Errorf("width %d: column ends at %d but stack at %d", width, tall.Y+tall.H, bottom.Y+bottom.H)
		}
	}
}

func TestSave(t *testing.T) {
	a, frame, ctx := testApp(80, 60, "/buttons")
	a.saveTime = time.Hour // it never finishes by itself
	if s := frame(); !strings.Contains(s, "Nothing saved yet") {
		t.Fatalf("first frame shows\n%s", s)
	}
	click(t, ctx, frame, "Save")
	if !a.saving {
		t.Fatal("clicking Save did nothing")
	}
	if s := frame(); !strings.Contains(s, "Saving...") {
		t.Fatalf("while saving:\n%s", s)
	}
	a.saved <- struct{}{} // now it does
	if s := frame(); a.saving || !strings.Contains(s, "Saved") {
		t.Fatalf("after saving:\n%s", s)
	}
}

func TestForm(t *testing.T) {
	a, frame, ctx := testApp(80, 100, "/input")
	ctx.SetClipboard = func(string) {}
	frame()
	typed := func(s string) { ctx.InputText(s); frame() }
	enter := func() {
		ctx.InputKeyDown(microui.KeyReturn)
		frame()
		ctx.InputKeyUp(microui.KeyReturn)
		frame()
		frame()
	}
	click(t, ctx, frame, "Name")
	typed("Ada")
	enter() // each Return moves on to the next field
	typed("ada@example.com")
	enter()
	typed("pa55")
	enter()
	typed("abcdefghij")
	if f := a.form; f.name != "Ada" || f.email != "ada@example.com" || f.password != "pa55" || f.code != "ABCDEFGH" {
		t.Fatalf("form is %+v", f)
	}
	if s := frame(); strings.Contains(s, "pa55") || !strings.Contains(s, "****") {
		t.Fatalf("the password shows:\n%s", s)
	}
	enter()
	if s := frame(); !strings.Contains(s, "Welcome, Ada!") {
		t.Fatalf("after Return on the last field:\n%s", s)
	}
	click(t, ctx, frame, "Copy")
	if s := frame(); !strings.Contains(s, "Copied") {
		t.Fatalf("after copying:\n%s", s)
	}
}

func TestTap(t *testing.T) {
	a, frame, ctx := testApp(80, 60, "/buttons")
	frame()
	click(t, ctx, frame, "Tap me")
	click(t, ctx, frame, "Tap me")
	if s := frame(); a.taps != 2 || !strings.Contains(s, "Tapped 2 times") {
		t.Fatalf("after two taps:\n%s", s)
	}
	click(t, ctx, frame, "Reset")
	if a.taps != 0 {
		t.Fatal("Reset did nothing")
	}
}

// click presses the mouse on the first occurrence of label on screen.
func click(t *testing.T, ctx *microui.Context, frame func() string, label string) {
	t.Helper()
	for y, line := range strings.Split(frame(), "\n") {
		i := strings.Index(line, label)
		if i < 0 {
			continue
		}
		x := renderer.StringWidth(line[:i])
		ctx.InputMouseMove(x, y)
		frame()
		frame()
		ctx.InputMouseDown(x, y, microui.MouseLeft)
		frame()
		ctx.InputMouseUp(x, y, microui.MouseLeft)
		frame()
		return
	}
	t.Fatalf("no %q on screen", label)
}

// TestPages opens every page from the home screen, and goes back.
func TestPages(t *testing.T) {
	for _, p := range pages {
		a, frame, ctx := testApp(80, 100, "/")
		click(t, ctx, frame, p.title)
		if a.nav.Path() != p.path {
			t.Fatalf("pressing %q led to %q", p.title, a.nav.Path())
		}
		for range 3 {
			frame()
		}
		ctx.InputBack()
		frame()
		if a.nav.Path() != "/" {
			t.Fatalf("going back led to %q", a.nav.Path())
		}
	}
}

func TestControls(t *testing.T) {
	a, frame, ctx := testApp(80, 120, "/controls")
	frame()
	click(t, ctx, frame, "Wi-Fi")
	click(t, ctx, frame, "Week")
	click(t, ctx, frame, "Red")
	click(t, ctx, frame, "Blue")
	if s := a.set; !s.wifi || s.day != 1 || s.color != 2 {
		t.Fatalf("settings are %+v", s)
	}
}

func TestModals(t *testing.T) {
	a, frame, ctx := testApp(80, 60, "/modals")
	frame()
	click(t, ctx, frame, "Open a dialog")
	if s := frame(); !strings.Contains(s, "Delete it?") {
		t.Fatalf("no dialog:\n%s", s)
	}
	click(t, ctx, frame, "Cancel")
	if s := frame(); strings.Contains(s, "Delete it?") || a.modal.dialog {
		t.Fatalf("the dialog stayed:\n%s", s)
	}
	click(t, ctx, frame, "Open a menu")
	click(t, ctx, frame, "Rename")
	if s := frame(); a.modal.menu || !strings.Contains(s, "Renamed") {
		t.Fatalf("after picking from the menu:\n%s", s)
	}
	click(t, ctx, frame, "Show a toast")
	if s := frame(); !strings.Contains(s, "Hello from a toast") {
		t.Fatalf("no toast:\n%s", s)
	}
}
