package microui

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
)

func TestKeyboard(t *testing.T) {
	c := overlayCtx() // 400 by 800, 50 and 30 of which are not safe
	if c.Keyboard() != 0 || c.Visible() != (Rect{W: 400, H: 800}) || c.SafeArea() != (Rect{Y: 50, W: 400, H: 720}) {
		t.Fatal("there is a keyboard from the start")
	}
	c.InputKeyboard(300)
	if c.Keyboard() != 300 || c.Visible() != (Rect{W: 400, H: 500}) || c.SafeArea() != (Rect{Y: 50, W: 400, H: 450}) {
		t.Fatalf("keyboard %d, visible %v, safe %v", c.Keyboard(), c.Visible(), c.SafeArea())
	}
	c.InputKeyboard(10) // less than is not safe anyway
	if c.SafeArea() != (Rect{Y: 50, W: 400, H: 720}) {
		t.Fatalf("safe %v", c.SafeArea())
	}
	c.KeyboardOver = true
	c.InputKeyboard(300)
	if c.SafeArea() != (Rect{Y: 50, W: 400, H: 720}) || c.Visible().H != 500 {
		t.Fatalf("with the keyboard over it, safe %v", c.SafeArea())
	}
	c.InputCorners(55)
	if c.Corners() != 55 {
		t.Fatal("no corners")
	}
}

func TestKeyboardAware(t *testing.T) {
	c := overlayCtx()
	c.KeyboardOver = true
	var inner, above Rect
	frame := func(keyboard int) Rect {
		c.InputKeyboard(keyboard)
		screen(c, func() {
			c.LayoutRow([]int{-1}, 100)
			above = c.LayoutNext()
			c.BeginKeyboardAware("aware")
			c.LayoutRow([]int{-1}, -1)
			inner = c.LayoutNext()
			c.EndKeyboardAware()
		})
		return inner
	}
	if r := frame(0); r != (Rect{X: 10, Y: 170, W: 380, H: 590}) {
		t.Fatalf("without a keyboard it is %v", r)
	}
	if r := frame(300); r != (Rect{X: 10, Y: 170, W: 380, H: 330}) || above.H != 100 {
		t.Fatalf("with one it is %v", r)
	}
	if r := frame(700); r.H > 1 {
		t.Fatalf("with no room left it is %v", r)
	}
	// What is measured is where things are on the surface.
	frame(300)
	screen(c, func() {
		if _, ok := c.ViewRect("nothing"); ok {
			t.Error("measured a view that is not there")
		}
		if r, ok := c.ViewRect("aware"); !ok || r != (Rect{X: 10, Y: 170, W: 380, H: 330}) {
			t.Errorf("measured %v", r)
		}
		if got := c.KeyboardOverlap(Rect{Y: 450, H: 100}); got != 50 {
			t.Errorf("overlap %d, want 50", got)
		}
	})
}

// chat is a list that sticks to its end.
type chat struct {
	c      *Context
	n, h   int // messages, and the height of the list
	id     ID
	cnt    *Container
	native bool
}

func (x *chat) frame() {
	for range 3 {
		screen(x.c, func() {
			x.c.LayoutRow([]int{-1}, x.h)
			x.c.BeginPanelEx("list", OptStickBottom)
			x.cnt = x.c.GetCurrentContainer()
			x.id = x.cnt.idForTest(x.c)
			x.c.LayoutRow([]int{-1}, 20)
			for i := range x.n {
				x.c.Label(fmt.Sprint(i))
			}
			x.c.EndPanel()
		})
	}
}

// fromEnd returns how far from its end the list is scrolled.
func (x *chat) fromEnd() int {
	return x.n*30 - 10 - x.h - x.cnt.Scroll.Y
}

func TestStickBottom(t *testing.T) {
	for name, c := range map[string]*Context{"drawn": layoutCtx(), "native": viewCtx()} {
		t.Run(name, func(t *testing.T) {
			x := &chat{c: c, n: 50, h: 300}
			at := func(want int) {
				t.Helper()
				x.frame()
				if got := x.fromEnd(); got != want {
					t.Fatalf("%d from the end, want %d", got, want)
				}
			}
			at(0) // it opens there
			x.n++ // a message comes
			at(0)
			x.h = 180 // a keyboard comes up
			at(0)
			x.h = 300 // and goes
			at(0)
			x.cnt.Scroll.Y -= 100 // the user reads what came before
			at(100)
			x.h = 180 // and, with a keyboard, sees it still
			at(100)
			x.h = 300
			at(100)
			x.cnt.Scroll.Y += 1000 // back to the end
			x.frame()
			x.n += 5
			at(0)
			x.cnt.Scroll.Y -= 200
			x.frame()
			x.cnt.ScrollToEnd()
			at(0)
			x.n = 2 // everything fits
			x.frame()
			if x.cnt.Scroll.Y != 0 {
				t.Fatalf("a short list is scrolled to %d", x.cnt.Scroll.Y)
			}
		})
	}
}

// TestMeasureText checks that text measured is as large as Text makes it.
func TestMeasureText(t *testing.T) {
	c := layoutCtx()
	if got := c.MeasureText("hello", 1000); got != (Vec2{X: 50, Y: 10}) {
		t.Fatalf("one word is %v", got)
	}
	if got := c.MeasureText("", 100); got != (Vec2{Y: 10}) {
		t.Fatalf("nothing is %v", got)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 500 {
		var b strings.Builder
		for range rng.IntN(30) {
			b.WriteString([]string{"a", "word", "longer", " ", "\n", " and "}[rng.IntN(6)])
		}
		s, width := b.String(), 10+rng.IntN(200)
		c.Style.LineSpacing = rng.IntN(5) - 1
		c.InputViewport(width, 5000, Insets{})
		var used int
		screen(c, func() {
			c.LayoutRow([]int{-1}, 1)
			c.Text(s)
			used = c.getLayout().nextRow - c.Style.Spacing
		})
		if got := c.MeasureText(s, width).Y; got != used {
			t.Fatalf("%q in %d measures %d tall, but Text used %d", s, width, got, used)
		}
	}
}

func TestTappingElsewhere(t *testing.T) {
	for _, keep := range []bool{false, true} {
		x := newNativeForm(TextField{})
		x.c.KeepKeyboard = keep
		x.c.InputFocus(x.ids[0], true)
		x.frame()
		x.c.InputDismiss()
		x.frame()
		if got := len(x.focused()) == 1; got != keep {
			t.Errorf("with KeepKeyboard %v, the field keeps the keyboard: %v", keep, got)
		}
	}
}

// BenchmarkMeasureText measures 1000 messages that have all been measured
// before, as a chat does on every frame.
func BenchmarkMeasureText(b *testing.B) {
	c := layoutCtx()
	msgs := make([]string, 1000)
	for i := range msgs {
		msgs[i] = strings.Repeat("An immediate-mode UI library for Go. ", 1+i%4) + strconv.Itoa(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, m := range msgs {
			c.MeasureText(m, 300)
		}
	}
}
