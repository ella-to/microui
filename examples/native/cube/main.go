// A cube that turns inside a UI, below a button. It is drawn by whatever
// graphics API the window is, which can be changed while it turns:
//
//	go run -tags desktop ./examples/native/cube
//
// starts with the platform's own: Metal on macOS, Direct3D on Windows, OpenGL
// on Linux. To start with another:
//
//	MICROUI_GRAPHICS=vulkan go run -tags desktop ./examples/native/cube
//
// In a terminal, and on phones and the web, the cube is made of characters:
//
//	go run ./examples/native/cube
package main

import (
	"log"
	"math"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	view  *renderer.View3D
	cube  *renderer.Mesh
	on    bool
	angle float64
	last  time.Time

	window  *renderer.Native // or nil, in a terminal
	choices []renderer.Graphics
	choice  int // the one that shows as selected
	err     string
}

func newApp() *app {
	a := &app{on: true, view: renderer.NewView3D()}
	a.cube = renderer.Cube([6]microui.Color{
		microui.Hex(0xff5d5d), microui.Hex(0xffb84d), microui.Hex(0x4fd18b),
		microui.Hex(0x36c5d9), microui.Hex(0x4a7fff), microui.Hex(0xb06bff),
	})
	a.view.Camera = renderer.Camera{Eye: renderer.Vec3{0, 0.4, 3}, FOV: 35}
	a.view.Radius = 16
	return a
}

func (a *app) ui(ctx *microui.Context) {
	// Turn it by how much time has passed, however often this is called.
	now := time.Now()
	if a.on && !a.last.IsZero() {
		a.angle += 60 * min(now.Sub(a.last).Seconds(), 0.1)
	}
	a.last = now
	if a.on {
		ctx.RequestFrame()
	}

	if !ctx.BeginScreen("cube").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
	label := "Stop"
	if !a.on {
		label = "Turn"
	}
	if ctx.Button(label).Submitted() {
		a.on = !a.on
	}
	if a.window != nil {
		ctx.Switch("ASCII", &a.view.ASCII)
	} else {
		ctx.Label("made of characters")
	}

	if len(a.choices) > 0 {
		labels := make([]string, len(a.choices))
		for i, g := range a.choices {
			labels[i] = g.String()
			if g == a.window.Graphics() {
				a.choice = i // also if another was wanted, but does not work
			}
		}
		ctx.LayoutRow([]int{-1}, 0)
		if ctx.Segments(&a.choice, labels...).Changed() {
			a.err = ""
			if err := a.window.SetGraphics(a.choices[a.choice]); err != nil {
				a.err = err.Error()
			}
		}
		if a.err != "" {
			ctx.Text(a.err)
		}
	}

	st := ctx.Style
	a.view.Background = st.Colors[microui.ColorPanelBG]
	a.view.Models = []renderer.Model{{
		Mesh: a.cube,
		At: renderer.Transform{}.
			Turn(renderer.Vec3{0, 1, 0}, a.angle).
			Turn(renderer.Vec3{1, 0, 0}, 28+12*math.Sin(a.angle/40)),
	}}
	ctx.LayoutRow([]int{-1}, -1)
	a.view.Show(ctx)
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	a := newApp()
	if n, ok := d.(*renderer.Native); ok {
		a.window, a.choices = n, n.GraphicsChoices()
	}
	if err := renderer.Run(d, a.ui); err != nil {
		log.Fatal(err)
	}
}
