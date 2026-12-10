// Command native is one UI that runs on iOS, Android, the web and the
// terminal:
//
//	go run ./cmd/microui run ios     ./examples/native
//	go run ./cmd/microui run android ./examples/native
//	go run ./cmd/microui run web     ./examples/native
//	go run ./examples/native
//
// It shows static text, buttons, loading buttons and layout.
package main

import (
	"log"
	"strconv"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	taps   int
	saving bool
	saved  chan struct{} // signalled by the goroutine doing the saving
	status string

	platform   bool           // use the platform's own look
	opened     int            // last list row opened
	invalidate func()         // redraw; safe from any goroutine
	saveTime   time.Duration  // how long a pretend save takes
	cells      []microui.Rect // layout cells of the last frame, for tests
}

func newApp(invalidate func()) *app {
	return &app{
		saved:      make(chan struct{}, 1),
		status:     "Nothing saved yet",
		opened:     -1,
		invalidate: invalidate,
		saveTime:   2 * time.Second,
	}
}

var (
	titleFont   = renderer.Font{Size: 30, Weight: 700}
	sectionFont = renderer.Font{Size: 13, Weight: 600}
)

func (a *app) ui(ctx *microui.Context) {
	// Pick up what background work finished since the last frame.
	select {
	case <-a.saved:
		a.saving = false
		a.status = "Saved"
	default:
	}
	a.cells = a.cells[:0]

	if !ctx.BeginScreen("main").Active() {
		return
	}
	defer ctx.EndScreen()

	if a.platform {
		ctx.Style.Look = microui.LookPlatform
	} else {
		ctx.Style.Look = microui.LookThemed
	}

	a.text(ctx)
	a.buttons(ctx)
	a.layout(ctx)
	a.list(ctx)
}

// heading draws a line of text in font.
func heading(ctx *microui.Context, font renderer.Font, text string) {
	old := ctx.Style.Font
	ctx.Style.Font = font
	ctx.LayoutRow([]int{-1}, ctx.TextHeight(font))
	ctx.Text(text)
	ctx.Style.Font = old
}

func (a *app) text(ctx *microui.Context) {
	heading(ctx, titleFont, "microui")
	ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
	ctx.Text("One immediate-mode UI, native widgets everywhere. Text is measured by the platform and wrapped by microui, so rows, columns and line breaks agree. Unicode too: سلام, 你好, 👋🏽.")
}

func (a *app) buttons(ctx *microui.Context) {
	heading(ctx, sectionFont, "BUTTONS")
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
	if ctx.Button("Tap me").Submitted() {
		a.taps++
	}
	if ctx.Button("Reset").Submitted() {
		a.taps = 0
	}
	ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
	ctx.LabelEx("Tapped "+strconv.Itoa(a.taps)+" times", microui.OptAlignCenter)

	ctx.LayoutRow([]int{-1}, 0)
	if ctx.ButtonLoading("Save", a.saving).Submitted() {
		a.saving = true
		a.status = "Saving..."
		go func() {
			time.Sleep(a.saveTime)
			a.saved <- struct{}{}
			a.invalidate()
		}()
	}
	ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
	ctx.LabelEx(a.status, microui.OptAlignCenter)

	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
	look := "Platform look"
	if a.platform {
		look = "Themed look"
	}
	if ctx.Button(look).Submitted() {
		a.platform = !a.platform
	}
	ctx.ButtonEx("Disabled", 0, microui.OptAlignCenter|microui.OptNoInteract)
}

// cell draws the next layout cell as a tile showing its width.
func (a *app) cell(ctx *microui.Context) {
	r := ctx.LayoutNext()
	a.cells = append(a.cells, r)
	ctx.DrawRect(r, ctx.Style.Colors[microui.ColorBase])
	ctx.DrawControlText(strconv.Itoa(r.W), r, microui.ColorText, microui.OptAlignCenter)
}

func (a *app) layout(ctx *microui.Context) {
	heading(ctx, sectionFont, "LAYOUT")
	unit := ctx.Style.Size.X

	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1), microui.Fr(1)}, 0) // thirds
	for range 3 {
		a.cell(ctx)
	}
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(2)}, 0) // 1:2
	for range 2 {
		a.cell(ctx)
	}
	ctx.LayoutRow([]int{unit, -1}, 0) // fixed, then the rest
	for range 2 {
		a.cell(ctx)
	}

	// A column beside a stack. Both start at the same height.
	ctx.LayoutRow([]int{unit, -1}, 0)
	ctx.LayoutBeginColumn()
	ctx.LayoutRow([]int{-1}, 2*(ctx.Style.Size.Y+2*ctx.Style.Padding)+ctx.Style.Spacing)
	a.cell(ctx)
	ctx.LayoutEndColumn()
	ctx.LayoutBeginColumn()
	ctx.LayoutRow([]int{-1}, 0)
	a.cell(ctx)
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
	a.cell(ctx)
	a.cell(ctx)
	ctx.LayoutEndColumn()
}

const rows = 1000

func (a *app) list(ctx *microui.Context) {
	heading(ctx, sectionFont, "LIST OF "+strconv.Itoa(rows))
	control := ctx.Style.Size.Y + 2*ctx.Style.Padding
	ctx.LayoutRow([]int{-1}, control*6)
	ctx.BeginPanel("list")
	ctx.LayoutRow([]int{microui.Fr(1), ctx.Style.Size.X}, 0)
	for i := range rows {
		ctx.PushID(i)
		if i == a.opened {
			ctx.Label("Row " + strconv.Itoa(i) + " (opened)")
		} else {
			ctx.Label("Row " + strconv.Itoa(i))
		}
		if ctx.Button("Open").Submitted() {
			a.opened = i
		}
		ctx.PopID()
	}
	ctx.EndPanel()
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	a := newApp(func() { renderer.Invalidate(d) })
	if err := renderer.Run(d, a.ui); err != nil {
		log.Fatal(err)
	}
}
