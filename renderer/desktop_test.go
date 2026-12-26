package renderer

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/desk"
	"ella.to/microui/renderer/internal/desk/desktest"
)

// These tests use apps on a desktop with a mouse and a keyboard, as a person
// would: all there is of a desktop but the window itself. See desktest.

// runDesktop runs ui in a window of 400 by 600 while script plays the user.
func runDesktop(t *testing.T, sys desk.System, ui func(*microui.Context), script func(*desktest.Desktop, *Native), opts ...RunOption) {
	t.Helper()
	d := desktest.New(t, sys, 800, 1200, 2)
	n := newNative(d.Host)
	d.Script = func() { script(d, n) }
	if err := Run(n, ui, opts...); err != nil {
		t.Fatal(err)
	}
}

// onScreen wraps a UI in a screen.
func onScreen(f func(c *microui.Context)) func(*microui.Context) {
	return func(c *microui.Context) {
		if c.BeginScreen("s").Active() {
			f(c)
			c.EndScreen()
		}
	}
}

func mid(r microui.Rect) (x, y float64) {
	return float64(r.X) + float64(r.W)/2, float64(r.Y) + float64(r.H)/2
}

func near(a, b microui.Color) bool {
	d := func(x, y uint8) bool { return max(x, y)-min(x, y) <= 6 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}

func TestDesktopButton(t *testing.T) {
	presses := 0
	var r microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		if c.Button("Go").Submitted() {
			presses++
		}
		r = c.LastRect
	}), func(d *desktest.Desktop, _ *Native) {
		x, y := mid(r)
		st := NativeStyle().Colors
		at := func() microui.Color { return d.At(float64(r.X)+20, float64(r.Y)+6) }
		if got := at(); !near(got, st[microui.ColorButton]) {
			t.Error("at rest it is", got)
		}
		d.Move(x, y)
		d.Settle()
		if got := at(); !near(got, st[microui.ColorButtonHover]) || d.Cursor != desk.Hand {
			t.Error("under the mouse it is", got, d.Cursor)
		}
		d.Down(x, y)
		if got := at(); !near(got, st[microui.ColorButtonFocus]) || presses != 0 {
			t.Error("pressed it is", got, "after presses:", presses)
		}
		d.Up(x, y)
		if presses != 1 {
			t.Fatal("presses:", presses)
		}
		d.Down(x, y)
		d.Up(x, y+200) // let go of elsewhere: changed their mind
		if presses != 1 {
			t.Error("a press was not called off")
		}
		d.Press(desk.KeyTab, 0)
		d.Press(desk.KeyEnter, 0)
		d.Press(desk.KeySpace, 0)
		if presses != 3 {
			t.Error("with the keyboard: presses:", presses)
		}
	})
}

func TestDesktopIdle(t *testing.T) {
	frames := 0
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		frames++
		c.Label("hello")
		c.Button("Go")
	}), func(d *desktest.Desktop, n *Native) {
		frames, d.Presents = 0, 0
		d.Wait(time.Minute)
		if frames != 0 || d.Presents != 0 {
			t.Errorf("doing nothing took %d frames, of which %d shown", frames, d.Presents)
		}
		n.Invalidate()
		d.Settle()
		if frames != 1 || d.Presents != 0 {
			t.Errorf("nothing changed, yet %d frames, %d shown", frames, d.Presents)
		}
	})
}

func TestDesktopTyping(t *testing.T) {
	var name, notes string
	submitted := 0
	var a, b microui.Rect
	ui := onScreen(func(c *microui.Context) {
		if c.TextField(&name, microui.TextField{Hint: "Name", MaxLen: 20}).Submitted() {
			submitted++
		}
		a = c.LastRect
		c.LayoutRow([]int{-1}, 120)
		c.Textarea(&notes)
		b = c.LastRect
	})
	for _, sys := range []desk.System{desk.Linux, desk.Windows, desk.Mac} {
		t.Run(fmt.Sprint(sys), func(t *testing.T) {
			name, notes, submitted = "", "", 0
			ctrl, word := desk.Ctrl, desk.Ctrl
			if sys == desk.Mac {
				ctrl, word = desk.Super, desk.Alt
			}
			runDesktop(t, sys, ui, func(d *desktest.Desktop, _ *Native) {
				is := func(want string) {
					t.Helper()
					if name != want {
						t.Fatalf("%q, want %q", name, want)
					}
				}
				d.Click(mid(a))
				if !d.Typing || d.Cursor != desk.IBeam {
					t.Fatal("no text field has the focus")
				}
				d.Write("Hello World")
				is("Hello World")
				d.Press(desk.KeyBackspace, 0)
				d.Press(desk.KeyLeft, 0)
				d.Write("X")
				is("Hello WorXl")
				d.Press(desk.KeyLeft, word|desk.Shift)
				d.Write("y")
				is("Hello yl")
				d.Press('z', ctrl)
				is("Hello WorXl")
				d.Press('z', ctrl|desk.Shift)
				is("Hello yl")

				d.Press('a', ctrl)
				d.Press('c', ctrl)
				if d.Clipboard != "Hello yl" {
					t.Fatalf("copied %q", d.Clipboard)
				}
				d.Press(desk.KeyRight, 0)
				d.Press('v', ctrl)
				is("Hello ylHello yl")
				d.Press('v', ctrl)
				is("Hello ylHello ylHell") // that is all there may be
				d.Press('a', ctrl)
				d.Press('x', ctrl)
				is("")
				if d.Clipboard != "Hello ylHello ylHell" {
					t.Fatalf("cut %q", d.Clipboard)
				}
				d.Clipboard = "two\nlines"
				d.Press('v', ctrl)
				is("two lines")
				d.Press(desk.KeyBackspace, word)
				is("two ")
				d.Press(desk.KeyEnter, 0)
				if submitted != 1 {
					t.Error("submitted:", submitted)
				}

				d.Click(float64(b.X)+30, float64(b.Y)+20)
				d.Write("one\ntwo\nthree")
				if notes != "one\ntwo\nthree" {
					t.Fatalf("%q", notes)
				}
				d.Press(desk.KeyUp, 0)
				d.Write("!")
				if notes != "one\ntwo!\nthree" {
					t.Fatalf("%q", notes)
				}
			})
		})
	}
}

func TestDesktopSelecting(t *testing.T) {
	s := "alpha beta gamma"
	var r microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.LayoutRow([]int{-1}, 0)
		c.Textbox(&s)
		r = c.LastRect
	}), func(d *desktest.Desktop, _ *Native) {
		pad, y := float64(NativeStyle().Padding), float64(r.Y)+20
		at := func(n int) float64 { return float64(r.X) + pad + float64(n)*8 }
		copied := func() string {
			d.Press('c', desk.Ctrl)
			return d.Clipboard
		}
		d.Drag(at(2), y, at(7), y)
		if got := copied(); got != "pha b" {
			t.Errorf("dragging selected %q", got)
		}
		if got := d.At(at(4), float64(r.Y)+15); !near(got, NativeStyle().Colors[microui.ColorSelection]) {
			t.Error("the selection does not show:", got)
		}
		d.Up(at(7), y)
		d.Click(at(7), y)
		d.Down(at(7), y)
		d.Up(at(7), y)
		if got := copied(); got != "beta" {
			t.Errorf("a double click selected %q", got)
		}
		d.Down(at(7), y)
		d.Up(at(7), y)
		if got := copied(); got != s {
			t.Errorf("a triple click selected %q", got)
		}
		d.Click(at(1), y)
		d.SetMods(desk.Shift)
		d.Click(at(3), y)
		if got := copied(); got != "lp" {
			t.Errorf("Shift and a click selected %q", got)
		}

		// The menu of the right button.
		d.Wait(time.Second)
		d.PointerDown(0, at(2), y, desk.ButtonRight, false)
		d.PointerUp(0, at(2), y, desk.ButtonRight, false)
		d.Wait(50 * time.Millisecond)
		d.Click(at(2)+20, y+4+28+14) // Cut, the second
		if s != "aha beta gamma" || d.Clipboard != "lp" {
			t.Errorf("cutting with the menu left %q and copied %q", s, d.Clipboard)
		}
	})
}

func TestDesktopPassword(t *testing.T) {
	s := ""
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.TextField(&s, microui.TextField{Opt: microui.OptPassword})
	}), func(d *desktest.Desktop, _ *Native) {
		d.Press(desk.KeyTab, 0)
		d.Write("sécret")
		d.Press(desk.KeyLeft, 0)
		d.Press(desk.KeyBackspace, 0)
		if s != "sécrt" {
			t.Fatalf("%q", s)
		}
		d.Press('a', desk.Ctrl)
		d.Press('c', desk.Ctrl)
		if d.Clipboard != "" {
			t.Error("a password can be copied")
		}
	})
}

// TestDesktopCompose types with an input method, as for Japanese.
func TestDesktopCompose(t *testing.T) {
	s := "ab"
	changes := 0
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		if c.Textbox(&s).Changed() {
			changes++
		}
	}), func(d *desktest.Desktop, _ *Native) {
		d.Press(desk.KeyTab, 0)
		d.Press(desk.KeyHome, 0)
		d.Press(desk.KeyRight, 0)
		x := d.Caret.X
		d.Compose("にほ", len("にほ"))
		d.Wait(50 * time.Millisecond)
		if s != "ab" || changes != 0 {
			t.Fatalf("what is being composed was typed already: %q", s)
		}
		if d.Caret.X != x+16 {
			t.Errorf("the caret is at %v, want %v", d.Caret.X, x+16)
		}
		if d.KeyDown(desk.KeyBackspace, 0) {
			t.Error("a key meant for the input method was taken")
		}
		d.Type("日本")
		d.Wait(50 * time.Millisecond)
		if s != "a日本b" {
			t.Fatalf("%q", s)
		}
	})
}

// TestDesktopRightToLeft types Hebrew, in which the arrows go the other way
// about.
func TestDesktopRightToLeft(t *testing.T) {
	s := "אבג"
	var r microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.Textbox(&s)
		r = c.LastRect
	}), func(d *desktest.Desktop, _ *Native) {
		right := float64(r.X+r.W) - float64(NativeStyle().Padding)
		d.Click(right-9, float64(r.Y)+20) // after the first letter
		d.Write("x")
		if s != "אxבג" {
			t.Errorf("%q", s)
		}
		d.Press(desk.KeyLeft, 0)
		d.Press(desk.KeyBackspace, 0)
		if s != "אxג" {
			t.Errorf("%q", s)
		}
	})
}

func TestDesktopProgramChangesText(t *testing.T) {
	s := ""
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		if c.Textbox(&s).Changed() {
			s = strings.ToUpper(s)
		}
	}), func(d *desktest.Desktop, _ *Native) {
		d.Press(desk.KeyTab, 0)
		d.Write("abc")
		if s != "ABC" {
			t.Fatalf("%q", s)
		}
	})
}

func TestDesktopTab(t *testing.T) {
	var a, b string
	on := false
	v := float32(0.5)
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.Textbox(&a)
		c.Textbox(&b)
		c.Switch("Wi-Fi", &on)
		c.Slider(&v, 0, 1)
	}), func(d *desktest.Desktop, _ *Native) {
		d.Press(desk.KeyTab, 0)
		d.Write("1")
		d.Press(desk.KeyTab, 0)
		d.Write("2")
		d.Press(desk.KeyTab, desk.Shift)
		d.Write("3")
		if a != "13" || b != "2" {
			t.Errorf("%q and %q", a, b)
		}
		d.Press(desk.KeyTab, 0)
		d.Press(desk.KeyTab, 0)
		d.Press(desk.KeySpace, 0)
		if !on {
			t.Error("the switch did not flip")
		}
		d.Press(desk.KeyTab, 0)
		d.Press(desk.KeyRight, 0)
		if v < 0.54 || v > 0.56 {
			t.Error("the slider is at", v)
		}
	})
}

func TestDesktopSlider(t *testing.T) {
	v := float32(0)
	var r microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.LayoutRow([]int{-1}, 0)
		c.Slider(&v, 0, 100)
		r = c.LastRect
	}), func(d *desktest.Desktop, _ *Native) {
		x, y := mid(r)
		d.Drag(float64(r.X)+9, y, x, y)
		if v < 49 || v > 51 {
			t.Error("dragged to the middle it is at", v)
		}
		d.Move(float64(r.X+r.W)+50, y+100) // it still follows
		d.Up(float64(r.X+r.W)+50, y+100)
		if v != 100 {
			t.Error("dragged beyond its end it is at", v)
		}
		if got := d.At(float64(r.X)+30, y); !near(got, NativeStyle().Colors[microui.ColorButton]) {
			t.Error("its track is", got)
		}
	})
}

func TestDesktopDate(t *testing.T) {
	date := time.Date(2026, 3, 31, 15, 4, 0, 0, time.UTC)
	var r microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.LayoutRow([]int{200}, 0)
		c.DatePicker(&date)
		r = c.LastRect
	}), func(d *desktest.Desktop, _ *Native) {
		is := func(want string) {
			t.Helper()
			if got := date.Format("2006-01-02 15:04"); got != want {
				t.Fatalf("%s, want %s", got, want)
			}
		}
		d.Click(mid(r))
		// March 2026 begins on a Sunday: the 10th is in the second row.
		x0, y0 := float64(r.X)+8+17, float64(r.Y+r.H)+4+8+40+24+17
		d.Click(x0+2*34, y0+34)
		is("2026-03-10 15:04")
		d.Click(mid(r))
		d.Press(desk.KeyRight, 0)
		d.Press(desk.KeyDown, 0)
		d.Press(desk.KeyEnter, 0)
		is("2026-03-18 15:04")
		d.Press(desk.KeyTab, 0)
		d.Press(desk.KeyTab, 0)
		d.Press(desk.KeySpace, 0)
		d.Press(desk.KeyPageDown, 0)
		d.Press(desk.KeyEscape, 0)
		is("2026-03-18 15:04")
	})
}

func TestDesktopScrolling(t *testing.T) {
	seen := map[int]bool{}
	pressed := -1
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		clear(seen)
		for i := range c.Rows(1000, 0) {
			seen[i] = true
			c.PushID(i)
			if c.ListRow(fmt.Sprint("row ", i), "", 0, false).Submitted() {
				pressed = i
			}
			c.PopID()
		}
	}), func(d *desktest.Desktop, _ *Native) {
		d.Move(200, 300)
		d.Wheel(0, 560, true) // ten rows
		d.Settle()
		d.Click(200, 14+24)
		if pressed != 10 {
			t.Error("after scrolling ten rows, the first is", pressed)
		}
		d.Wheel(0, 560, false) // this time a wheel, which goes smoothly
		d.Wait(30 * time.Millisecond)
		d.Settle()
		d.Click(200, 14+24)
		if pressed != 20 {
			t.Error("after ten more, the first is", pressed)
		}
		d.Press(desk.KeyEnd, 0)
		d.Settle()
		if !seen[999] {
			t.Error("End does not go to the end")
		}
		d.Press(desk.KeyHome, 0)
		d.Settle()

		// The scrollbar's thumb.
		d.Drag(400-5, 10, 400-5, 300)
		d.Up(400-5, 300)
		d.Settle()
		if !seen[500] {
			t.Error("dragging the thumb halfway does not go halfway")
		}

		// A finger, and how it goes on after a flick.
		d.Press(desk.KeyHome, 0)
		d.Settle()
		pressed = -1
		d.Swipe(200, 500, 200, 100, 80*time.Millisecond)
		d.Settle()
		if pressed != -1 {
			t.Error("scrolling with a finger pressed a row")
		}
		if seen[10] || !seen[30] {
			t.Error("a flick does not go on")
		}
	})
}

func TestDesktopSwipeRow(t *testing.T) {
	var got []string
	runDesktop(t, desk.Mac, onScreen(func(c *microui.Context) {
		c.LayoutRow([]int{-1}, 64)
		res, action := c.BeginSwipeRow("mail", []microui.SwipeAction{{Label: "Pin"}}, []microui.SwipeAction{{Label: "Delete", Fill: microui.Hex(0xff0000)}, {Label: "Archive"}})
		c.Label("Hello")
		c.EndSwipeRow()
		if action != "" {
			got = append(got, action)
		}
		if res.Submitted() {
			got = append(got, "pressed")
		}
	}), func(d *desktest.Desktop, _ *Native) {
		d.Click(200, 40)
		// A little, to see the actions, and press one.
		d.Drag(300, 40, 200, 40)
		d.Up(200, 40)
		d.Settle()
		if c := d.At(380, 20); !near(c, microui.Hex(0xff0000)) {
			t.Error("the action behind the row is", c)
		}
		d.Click(380, 40)
		d.Settle()
		// All the way does the first, whichever side.
		d.Drag(380, 40, 60, 40)
		d.Up(60, 40)
		d.Settle()
		d.Drag(20, 40, 360, 40)
		d.Up(360, 40)
		d.Settle()
		// Not far enough: it goes back, and a click is a click.
		d.Drag(300, 40, 280, 40)
		d.Wait(time.Second)
		d.Move(290, 40)
		d.Up(290, 40)
		d.Settle()
		d.Click(200, 40)
		if s := strings.Join(got, " "); s != "pressed Delete Delete Pin pressed" {
			t.Error("got:", s)
		}
	})
}

func TestDesktopReorder(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	changed := 0
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		if c.Reorder(&items, 40, func(s *string) string { return *s }, func(i int, s *string) { c.Label(*s) }).Changed() {
			changed++
		}
	}), func(d *desktest.Desktop, _ *Native) {
		d.Drag(100, 12+20, 100, 12+20+48*2)
		if strings.Join(items, "") != "bcad" || changed != 0 {
			t.Errorf("while dragging: %v, changed %d", items, changed)
		}
		if d.Cursor != desk.Grabbing {
			t.Error("the cursor is", d.Cursor)
		}
		d.Up(100, 12+20+48*2)
		d.Settle()
		if strings.Join(items, "") != "bcad" || changed != 1 {
			t.Errorf("after: %v, changed %d", items, changed)
		}
		// A finger has to hold it first, as it may want to scroll.
		d.PointerDown(1, 100, 32, desk.ButtonLeft, true)
		d.Wait(400 * time.Millisecond)
		d.PointerMove(1, 100, 32+48, true)
		d.Wait(50 * time.Millisecond)
		d.PointerUp(1, 100, 32+48, desk.ButtonLeft, true)
		d.Settle()
		if strings.Join(items, "") != "cbad" {
			t.Error("with a finger:", items)
		}
	})
}

func TestDesktopDragAndDrop(t *testing.T) {
	var dropped any
	var card, bin microui.Rect
	over := false
	runDesktop(t, desk.Windows, onScreen(func(c *microui.Context) {
		c.LayoutRow([]int{100, 100}, 60)
		c.BeginView("card", microui.View{Fill: microui.Hex(0x00ff00), Drag: microui.DragHold, DragData: 42})
		c.EndView()
		card = c.LastRect
		c.BeginView("bin", microui.View{Fill: microui.Hex(0xff0000)})
		c.EndView()
		bin = c.LastRect
		over = c.DragOver(bin)
		if v, ok := c.DropOn(bin); ok {
			dropped = v
		}
	}), func(d *desktest.Desktop, _ *Native) {
		x0, y0 := mid(card)
		x1, y1 := mid(bin)
		d.Drag(x0, y0, x1, y1)
		if !over {
			t.Error("it is not over the bin")
		}
		if c := d.At(x1, y1); !near(c, microui.Hex(0x00ff00)) {
			t.Error("what is dragged is not in front:", c)
		}
		d.Up(x1, y1)
		d.Settle()
		if dropped != 42 {
			t.Error("dropped", dropped)
		}
		if c := d.At(x0, y0); !near(c, microui.Hex(0x00ff00)) {
			t.Error("it did not go back:", c)
		}
	})
}

func TestDesktopOverlays(t *testing.T) {
	var dialog, sheet, menu bool
	behind, chosen := 0, ""
	var button microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		if c.Button("Behind").Submitted() {
			behind++
		}
		button = c.LastRect
		if c.BeginMenu("menu", &menu, c.LastRect).Active() {
			if c.MenuItem("One", 0).Submitted() {
				chosen = "one"
			}
			c.EndMenu()
		}
		if c.BeginDialog("dialog", &dialog).Active() {
			c.Text("Sure?")
			c.EndDialog()
		}
		if c.BeginSheet("sheet", &sheet).Active() {
			c.LayoutRow([]int{-1}, 200)
			c.Label("sheet")
			c.EndSheet()
		}
	}), func(d *desktest.Desktop, n *Native) {
		open := func(b *bool) {
			*b = true
			n.Invalidate()
			d.Settle()
		}
		x, y := mid(button)
		open(&dialog)
		d.Click(x, y)
		if behind != 0 || dialog {
			t.Error("a press beside a dialog should close it and nothing else:", behind, dialog)
		}
		d.Settle()
		open(&dialog)
		d.Press(desk.KeyEscape, 0)
		if dialog {
			t.Error("Escape does not close a dialog")
		}
		open(&sheet)
		d.Drag(200, 450, 200, 590)
		d.Up(200, 590)
		if sheet {
			t.Error("a sheet cannot be pulled down")
		}
		d.Settle()
		open(&menu)
		d.Click(float64(button.X)+30, float64(button.Y+button.H)+30)
		if chosen != "one" || menu {
			t.Error("the menu:", chosen, menu)
		}
		d.Settle()
		d.Click(x, y)
		if behind != 1 {
			t.Error("the button behind cannot be pressed any more")
		}
	})
}

// TestDesktopMotion watches a view move, appear and go.
func TestDesktopMotion(t *testing.T) {
	x, there := 0, false
	red := microui.Hex(0xff0000)
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.LayoutSetNext(microui.Rect{X: x, Y: 100, W: 50, H: 50}, false)
		c.BeginView("box", microui.View{Fill: red, Motion: microui.Motion{Change: true, Duration: 200 * time.Millisecond, Curve: microui.Linear}})
		c.EndView()
		if there {
			c.LayoutSetNext(microui.Rect{X: 0, Y: 300, W: 50, H: 50}, false)
			c.BeginView("fades", microui.View{Fill: red, Motion: microui.Motion{Enter: microui.Fade, Exit: microui.Fade, Duration: 200 * time.Millisecond, Curve: microui.Linear}})
			c.EndView()
		}
	}), func(d *desktest.Desktop, n *Native) {
		x = 200
		n.Invalidate()
		d.Wait(110 * time.Millisecond)
		if a, b := d.At(125, 125), d.At(225, 125); !near(a, red) || near(b, red) {
			t.Error("halfway it is not halfway:", a, b)
		}
		d.Settle()
		if !near(d.At(225, 125), red) || near(d.At(125, 125), red) {
			t.Error("it did not arrive")
		}
		there = true
		n.Invalidate()
		d.Wait(110 * time.Millisecond)
		if c := d.At(25, 325); c.R < 90 || c.R > 190 {
			t.Error("halfway through appearing it is", c)
		}
		d.Settle()
		there = false
		n.Invalidate()
		d.Wait(110 * time.Millisecond)
		if c := d.At(25, 325); c.R < 90 || c.R > 190 {
			t.Error("halfway through going it is", c)
		}
		d.Settle()
		if c := d.At(25, 325); near(c, red) || c.R > 60 {
			t.Error("it is still there:", c)
		}
	})
}

// TestDesktopTurned presses something that is turned and scaled.
func TestDesktopTurned(t *testing.T) {
	presses := 0
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.LayoutSetNext(microui.Rect{X: 100, Y: 200, W: 200, H: 20}, false)
		if c.BeginView("bar", microui.View{Fill: microui.Hex(0x00ff00), Pressable: true, Turn: 90}).Submitted() {
			presses++
		}
		c.EndView()
	}), func(d *desktest.Desktop, _ *Native) {
		if !near(d.At(200, 130), microui.Hex(0x00ff00)) || near(d.At(120, 210), microui.Hex(0x00ff00)) {
			t.Error("it is not drawn upright")
		}
		d.Click(200, 130)
		d.Click(120, 210) // where it would be
		if presses != 1 {
			t.Error("presses:", presses)
		}
	})
}

func TestDesktopRouter(t *testing.T) {
	var r microui.Router
	var shown []string
	runDesktop(t, desk.Mac, func(c *microui.Context) {
		shown = shown[:0]
		c.Route(&r, func(path string) {
			shown = append(shown, path)
			if path == "/" {
				if c.Button("Open").Submitted() {
					r.Push("/more")
				}
				return
			}
			c.Label("more")
		})
	}, func(d *desktest.Desktop, _ *Native) {
		last := func() string { return shown[len(shown)-1] }
		d.Click(40, 20)
		d.Settle()
		if last() != "/more" {
			t.Fatal("it shows", shown)
		}
		d.Drag(5, 300, 300, 300) // from the edge
		d.Up(300, 300)
		d.Settle()
		if last() != "/" {
			t.Fatal("after swiping back it shows", shown)
		}
		d.Click(40, 20)
		d.Settle()
		d.Press('[', desk.Super)
		d.Settle()
		if last() != "/" {
			t.Fatal("after going back with the keyboard it shows", shown)
		}
	})
}

func pngOf(w, h int, c color.Color) []byte {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		m.Set(i%w, i/w, c)
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}

func TestDesktopImages(t *testing.T) {
	blue := microui.Hex(0x0000ff)
	data := pngOf(40, 20, color.RGBA{B: 255, A: 255})
	served := 0
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		served++
		w.Write(data)
	}))
	defer web.Close()
	own, err := microui.NewImage(data)
	if err != nil {
		t.Fatal(err)
	}
	var g bytes.Buffer
	pal := color.Palette{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}}
	a, b := image.NewPaletted(image.Rect(0, 0, 8, 8), pal), image.NewPaletted(image.Rect(0, 0, 8, 8), pal)
	for i := range b.Pix {
		b.Pix[i] = 1
	}
	gif.EncodeAll(&g, &gif.GIF{Image: []*image.Paletted{a, b}, Delay: []int{50, 50}, Config: image.Config{ColorModel: pal, Width: 8, Height: 8}})
	moving, err := microui.NewImage(g.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	remote := microui.ImageURL(web.URL + "/x.png")
	var r [4]microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.LayoutRow([]int{100, 100, 100}, 100)
		c.Image(own, microui.Picture{})
		r[0] = c.LastRect
		c.Image(own, microui.Picture{Fit: microui.FitContain})
		r[1] = c.LastRect
		c.Image(remote, microui.Picture{Radius: 50})
		r[2] = c.LastRect
		c.Image(moving, microui.Picture{})
		r[3] = c.LastRect
	}), func(d *desktest.Desktop, _ *Native) {
		d.Until("the pictures show", func() bool {
			x, y := mid(r[2])
			x0, y0 := mid(r[0])
			return near(d.At(x, y), blue) && near(d.At(x0, y0), blue)
		})
		x, y := float64(r[0].X)+2, float64(r[0].Y)+2
		if !near(d.At(x, y), blue) {
			t.Error("it does not cover its cell")
		}
		if near(d.At(float64(r[1].X)+50, float64(r[1].Y)+5), blue) || !near(d.At(float64(r[1].X)+50, float64(r[1].Y)+50), blue) {
			t.Error("it is not contained in its cell")
		}
		if near(d.At(float64(r[2].X)+4, float64(r[2].Y)+4), blue) {
			t.Error("its corners are not round")
		}
		if served != 1 {
			t.Error("fetched", served, "times")
		}
		seen := map[microui.Color]bool{}
		for range 8 {
			x, y := mid(r[3])
			seen[d.At(x, y)] = true
			d.Wait(250 * time.Millisecond)
		}
		if len(seen) != 2 {
			t.Error("a moving picture shows", seen)
		}
	})
}

func TestDesktopZoom(t *testing.T) {
	m := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for i := range 100 * 100 {
		m.Set(i%100, i/100, color.RGBA{uint8(i % 100 * 2), uint8(i / 100 * 2), 0, 255})
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	img, _ := microui.NewImage(b.Bytes())
	taps := 0
	var r microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		c.LayoutRow([]int{200}, 200)
		if c.Image(img, microui.Picture{Zoom: true}).Submitted() {
			taps++
		}
		r = c.LastRect
	}), func(d *desktest.Desktop, _ *Native) {
		x, y := mid(r)
		x, y = x-60, y-60
		d.Until("the picture shows", func() bool { return d.At(x, y).R > 20 })
		before, corner := d.At(x, y), d.At(x-20, y-20)
		d.Click(x, y)
		d.Settle()
		if taps != 1 {
			t.Fatal("taps:", taps)
		}
		d.SetMods(desk.Ctrl)
		for range 10 {
			d.Wheel(0, -20, true)
			d.Wait(20 * time.Millisecond)
		}
		d.SetMods(0)
		d.Settle()
		if !near(d.At(x, y), before) || near(d.At(x-20, y-20), corner) {
			t.Error("it did not zoom about the mouse:", d.At(x, y), before)
		}
		d.Drag(x, y, x+30, y)
		d.Wait(time.Second)
		if !near(d.At(x+30, y), before) {
			t.Error("it cannot be moved:", d.At(x+30, y), before)
		}
		d.Up(x+30, y)
		d.Press('0', 0)
		d.Settle()
		if taps != 1 || !near(d.At(x-20, y-20), corner) {
			t.Error("it does not go back to whole; taps:", taps)
		}
		// Two fingers.
		d.PointerDown(1, x, y, desk.ButtonLeft, true)
		d.PointerDown(2, x+40, y, desk.ButtonLeft, true)
		d.PointerMove(1, x-40, y, true)
		d.PointerMove(2, x+80, y, true)
		d.PointerUp(1, x-40, y, desk.ButtonLeft, true)
		d.PointerUp(2, x+80, y, desk.ButtonLeft, true)
		d.Settle()
		if near(d.At(x-20, y-20), corner) {
			t.Error("pinching does nothing")
		}
	})
}

// TestDesktopKeys checks that a UI with controls of its own hears of keys and
// buttons, as in a terminal.
func TestDesktopKeys(t *testing.T) {
	var keys microui.Key
	var mouse microui.MouseButton
	typed, shortcut := "", ""
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		keys |= c.KeyPressed()
		mouse |= c.MousePressed()
		if c.KeyDown()&microui.KeyCtrl != 0 {
			shortcut += c.TextInput()
		} else {
			typed += c.TextInput()
		}
	}), func(d *desktest.Desktop, _ *Native) {
		d.Write("hi")
		d.Press(desk.KeyLeft, 0)
		d.Press('s', desk.Ctrl)
		d.Press('c', desk.Ctrl)
		d.PointerDown(0, 50, 50, desk.ButtonRight, false)
		d.PointerUp(0, 50, 50, desk.ButtonRight, false)
		d.Settle()
		if typed != "hi" || shortcut != "sc" {
			t.Errorf("typed %q, shortcuts %q", typed, shortcut)
		}
		if want := microui.KeyLeft | microui.KeyCtrl | microui.KeyCopy; keys != want {
			t.Errorf("keys %b, want %b", keys, want)
		}
		if mouse != microui.MouseRight {
			t.Error("mouse:", mouse)
		}
	})
}

func TestDesktopResize(t *testing.T) {
	var w int
	dark := true
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		w = c.Viewport().W
		dark = c.Dark()
	}), func(d *desktest.Desktop, _ *Native) {
		if w != 400 || !dark {
			t.Error(w, dark)
		}
		d.Resize(1000, 900, 1.25)
		if w != 800 { // at once: the edge is moving
			t.Error("resized, it is laid out for", w)
		}
		if fw, fh := d.Frame.Size(); fw != 1000 || fh != 900 {
			t.Error("the frame is", fw, fh)
		}
		d.SetAppearance(desk.Appearance{TextScale: 1.2})
		d.Settle()
		if dark {
			t.Error("still dark")
		}
	})
}

// TestDesktopLooks draws everything in the systems' own looks.
func TestDesktopLooks(t *testing.T) {
	for _, sys := range []desk.System{desk.Linux, desk.Windows, desk.Mac} {
		for _, dark := range []bool{true, false} {
			s, v, date, presses := "text", float32(0.5), time.Now(), 0
			var r microui.Rect
			runDesktop(t, sys, func(c *microui.Context) {
				*c.Style, _ = NativeTheme(dark)
				c.Style.Look = microui.LookPlatform
				onScreen(func(c *microui.Context) {
					if c.Button("OK").Submitted() {
						presses++
					}
					r = c.LastRect
					c.Textbox(&s)
					c.Slider(&v, 0, 1)
					c.DatePicker(&date)
				})(c)
			}, func(d *desktest.Desktop, _ *Native) {
				d.Click(mid(r))
				d.Settle()
				if presses != 1 {
					t.Error("presses:", presses)
				}
			})
		}
	}
}

// TestDesktopLoading checks that a button that is busy turns, and does
// nothing.
func TestDesktopLoading(t *testing.T) {
	presses, busy := 0, true
	var r microui.Rect
	runDesktop(t, desk.Linux, onScreen(func(c *microui.Context) {
		if c.ButtonLoading("Save", busy).Submitted() {
			presses++
		}
		r = c.LastRect
	}), func(d *desktest.Desktop, n *Native) {
		d.Presents = 0
		d.Wait(time.Second)
		if d.Presents < 50 || d.Presents > 70 {
			t.Error("in a second it turned", d.Presents, "times")
		}
		d.Click(mid(r))
		if presses != 0 {
			t.Error("it can be pressed")
		}
		busy = false
		n.Invalidate()
		d.Settle()
		d.Presents = 0
		d.Move(300, 500)
		d.Settle()
		d.Presents = 0
		d.Wait(time.Second)
		if d.Presents != 0 {
			t.Error("it still turns")
		}
	})
}
