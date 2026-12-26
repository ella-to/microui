//go:build desktop

// Package smoke opens a real window, and tries in it what the tests without
// one cannot. It needs a desktop:
//
//	go test -tags desktop ./renderer/internal/smoke
//
// and on a Linux machine without one, xvfb-run before that.
package smoke

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

// main runs what tests ask for on the main goroutine, where windows live.
var main = make(chan func())

func TestMain(m *testing.M) {
	code := make(chan int)
	go func() { code <- m.Run() }()
	for {
		select {
		case f := <-main:
			f()
		case c := <-code:
			os.Exit(c)
		}
	}
}

func run(d *renderer.Native, ui func(*microui.Context), ctx context.Context) error {
	done := make(chan error, 1)
	main <- func() { done <- renderer.Run(d, ui, renderer.WithContext(ctx)) }
	return <-done
}

// TestStopped stops a window before it opens, and one that never rests. The
// tests after it show that another can follow.
func TestStopped(t *testing.T) {
	for _, early := range []bool{true, false} {
		d, err := renderer.NewWindow(renderer.Window{Title: "microui test"})
		if err != nil {
			t.Skip(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		if early {
			cancel()
		}
		frame := 0
		err = run(d, func(c *microui.Context) {
			c.RequestFrame()
			if c.BeginScreen("s").Active() {
				c.Label(fmt.Sprint(frame))
				c.EndScreen()
			}
			if frame++; frame == 10 {
				cancel()
			}
		}, ctx)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		if frame > 40 {
			t.Error("it drew", frame-10, "frames more before it closed")
		}
	}
}

// TestWindow draws a bit of everything with each graphics API in turn, while
// the window is open, and then closes it.
func TestWindow(t *testing.T) {
	d, err := renderer.NewWindow(renderer.Window{Title: "microui test", Width: 480, Height: 640, MinWidth: 200, MinHeight: 200})
	if err != nil {
		t.Skip(err)
	}
	choices := d.GraphicsChoices()
	if len(choices) < 3 {
		t.Error("graphics APIs:", choices)
	}
	cube := renderer.Cube([6]microui.Color{microui.Hex(0xff0000), microui.Hex(0x00ff00), microui.Hex(0x0000ff), microui.Hex(0xffff00), microui.Hex(0x00ffff), microui.Hex(0xff00ff)})
	view := renderer.NewView3D()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	const each = 20 // frames
	frame, name, on, v := 0, "سلام, World 👋🏽", true, float32(0.4)
	date := time.Now()
	worked := 0
	var size microui.Rect
	ui := func(c *microui.Context) {
		if i := frame / each; i > len(choices) {
			t.Error("still drawing after it was told to stop")
			return
		} else if frame%each == 0 {
			if i == len(choices) {
				cancel()
			} else if err := d.SetGraphics(choices[i]); err != nil {
				// Not every machine has a driver for each. The last needs none.
				t.Logf("%s: %v", choices[i], err)
				if i == len(choices)-1 {
					t.Error("even that does not work")
				}
			} else if d.Graphics() != choices[i] {
				t.Errorf("drawing with %s, want %s", d.Graphics(), choices[i])
			} else {
				worked++
			}
		}
		frame++
		c.RequestFrame()
		size = c.Viewport()
		if !c.BeginScreen("s").Active() {
			return
		}
		defer c.EndScreen()
		c.LayoutRow([]int{-1}, 0)
		c.Button(fmt.Sprintf("Frame %d", frame))
		c.Textbox(&name)
		c.Switch("Switch", &on)
		c.Slider(&v, 0, 1)
		c.DatePicker(&date)
		c.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 160)
		view.Models = []renderer.Model{{Mesh: cube, At: renderer.Transform{}.Turn(renderer.Vec3{1, 2, 0}, float64(frame*3))}}
		view.Show(c)
		c.BeginView("turned", microui.View{Fill: microui.Hex(0x336699), Radius: 20, Shadow: 16, Turn: float32(frame), Fade: 0.3, Clip: true})
		c.Label("Turned")
		c.EndView()
	}
	if err := run(d, ui, ctx); err != nil {
		t.Fatal(err)
	}
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatal("the window did not draw", len(choices)*each, "frames in time, but", frame)
	}
	if worked == 0 {
		t.Error("nothing drew")
	}
	if size.W != 480 || size.H != 640 {
		t.Error("the window is", size.W, "by", size.H)
	}
	t.Logf("%s: %d of %v worked, %d frames", runtime.GOOS, worked, choices, frame)
}
