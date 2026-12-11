// Command keyboard shows what there is to know about the on-screen keyboard
// and the visible part of the screen, and a view that keeps clear of the
// keyboard:
//
//	go run ./cmd/microui run ios     ./examples/native/keyboard
//	go run ./cmd/microui run android ./examples/native/keyboard
package main

import (
	"fmt"
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	text  string
	over  bool // the keyboard comes up over the UI
	aware bool // but this view moves out of its way
	tall  int  // the tallest the keyboard has been
	nav   microui.Router
}

func (a *app) ui(ctx *microui.Context) {
	ctx.KeyboardOver = a.over
	a.tall = max(a.tall, ctx.Keyboard())

	ctx.Route(&a.nav, func(string) {
		ctx.NavBar("Keyboard", nil)
		st := ctx.Style
		field := st.Size.Y + 2*st.Padding

		if a.aware {
			ctx.BeginKeyboardAware("rest")
		} else {
			ctx.LayoutRow([]int{-1}, -1)
			ctx.BeginView("rest", microui.View{Padding: -1})
		}
		ctx.LayoutRow([]int{-1}, -1-field-st.Spacing)
		ctx.BeginPanelEx("body", microui.OptNoFrame)
		ctx.LayoutRow([]int{-1}, 0)
		ctx.ListRow("Keyboard", fmt.Sprint(ctx.Keyboard()), 0, false)
		ctx.ListRow("At its tallest", fmt.Sprint(a.tall), 0, false)
		ctx.ListRow("Visible", size(ctx.Visible()), 0, false)
		ctx.ListRow("Safe", size(ctx.SafeArea()), 0, false)
		ctx.ListRow("Screen corners", fmt.Sprint(ctx.Corners()), 0, false)
		if r, ok := ctx.ViewRect("card"); ok {
			ctx.ListRow("The card below", fmt.Sprintf("%d, %d, %s", r.X, r.Y, size(r)), 0, false)
		}
		ctx.Switch("Keyboard covers the app", &a.over)
		ctx.Switch("but not this view", &a.aware)
		ctx.LayoutRow([]int{-1}, 1)
		ctx.BeginView("card", microui.View{Fill: st.Colors[microui.ColorBase], Radius: st.Radius})
		ctx.Label("A view, to be measured")
		ctx.EndView()
		ctx.EndPanel()

		ctx.LayoutRow([]int{-1}, field)
		ctx.TextField(&a.text, microui.TextField{Hint: "Type here", Return: microui.ReturnDone})
		if a.aware {
			ctx.EndKeyboardAware()
		} else {
			ctx.EndView()
		}

		// A border just inside the visible part of the screen. Its corners
		// follow the screen's own, and its bottom edge the keyboard.
		const inset = 4
		ctx.LayoutSetNext(ctx.Visible().Expand(-inset), false)
		ctx.BeginView("border", microui.View{
			Border: st.Colors[microui.ColorButtonHover],
			Radius: max(ctx.Corners()-inset, 0),
			Inert:  true, // and out of the way
		})
		ctx.EndView()
	})
}

func size(r microui.Rect) string { return fmt.Sprintf("%d × %d", r.W, r.H) }

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := renderer.Run(d, (&app{aware: true}).ui); err != nil {
		log.Fatal(err)
	}
}
