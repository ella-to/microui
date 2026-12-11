// Command chat is a messenger, showing a list and a text field that move with
// the on-screen keyboard:
//
//   - As the keyboard comes up, the field and the messages rise with it, in
//     the same animation.
//   - Drag the messages down over the keyboard and it follows your finger,
//     with the field on top of it; let go and it goes away or comes back.
//     Nothing else puts it away: not sending a message, nor tapping one.
//   - The messages stay where they are relative to the end of the list, and a
//     new one scrolls into view if you are there.
//
// None of it is the app's doing: the list has OptStickBottom, and the layout
// is in the part of the screen that is clear of the keyboard, which microui
// lays out anew at every step of the keyboard's way.
//
//	go run ./cmd/microui run ios     ./examples/native/chat
//	go run ./cmd/microui run android ./examples/native/chat
package main

import (
	"log"
	"strconv"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type message struct {
	text string
	mine bool
	sent time.Time
}

type app struct {
	messages []message
	draft    string
	typing   bool
	sent     bool           // a message, just now
	nav      microui.Router // of just the one screen
	field    microui.ID     // the text field

	replies    chan string // from the one at the other end
	replyTime  time.Duration
	invalidate func()
}

func newApp(invalidate func()) *app {
	a := &app{replies: make(chan string, 8), replyTime: 1200 * time.Millisecond, invalidate: invalidate}
	lines := []string{
		"Hey! Have you tried microui yet?",
		"Not yet. What is it?",
		"An immediate-mode UI library for Go. The same code runs on iOS, Android, the web and in a terminal.",
		"Does it feel native though? Like, does the keyboard behave?",
		"Tap the field and see. Then drag the messages down, slowly, over the keyboard.",
		"سلام! پیام‌های فارسی هم درست کار می‌کنند 👋🏽",
	}
	for i := range 30 {
		a.messages = append(a.messages, message{text: lines[i%len(lines)], mine: i%2 == 1})
	}
	return a
}

func (a *app) send() {
	if a.draft == "" {
		return
	}
	text := a.draft
	a.messages = append(a.messages, message{text: text, mine: true, sent: time.Now()})
	a.draft = ""
	a.typing, a.sent = true, true
	go func() {
		time.Sleep(a.replyTime)
		a.replies <- "You said \"" + text + "\". Tell me more."
		a.invalidate()
	}()
}

func (a *app) ui(ctx *microui.Context) {
	select {
	case text := <-a.replies:
		a.messages = append(a.messages, message{text: text, sent: time.Now()})
		a.typing = false
	default:
	}
	// The keyboard stays up until it is dragged away.
	ctx.KeepKeyboard = true
	ctx.Route(&a.nav, func(string) {
		ctx.NavBar("Ada Lovelace", nil)

		st := ctx.Style
		field := st.Size.Y + 2*st.Padding
		composer := field + 2*st.Spacing
		ctx.LayoutRow([]int{-1}, -1-composer-st.Spacing)
		ctx.BeginPanelEx("messages", microui.OptNoFrame|microui.OptStickBottom)
		if a.sent {
			ctx.GetCurrentContainer().ScrollToEnd()
			a.sent = false
		}
		for i := range a.messages {
			a.bubble(ctx, i)
		}
		if a.typing {
			ctx.LayoutRow([]int{field}, field)
			ctx.Spinner()
		}
		ctx.EndPanel()

		ctx.LayoutRow([]int{-1}, composer)
		ctx.BeginView("composer", microui.View{Padding: st.Spacing, Fill: st.Colors[microui.ColorTitleBG]})
		ctx.LayoutRow([]int{microui.Fr(1), field}, field)
		typing := a.field != 0 && ctx.Focus() == a.field
		res := ctx.TextField(&a.draft, microui.TextField{Hint: "Message", Return: microui.ReturnSend})
		a.field = ctx.LastID()
		if ctx.ButtonEx("", microui.IconSend, microui.OptAlignCenter).Submitted() || res.Submitted() {
			a.send()
			if typing {
				ctx.SetFocus(a.field) // go on
			}
		}
		ctx.EndView()
	})
}

// bubble draws a message, as wide as its text needs.
func (a *app) bubble(ctx *microui.Context, i int) {
	m := &a.messages[i]
	st := ctx.Style
	ctx.LayoutRow([]int{-1}, 1)
	pad := st.Padding
	most := ctx.Viewport().W*3/4 - 2*pad
	size := ctx.MeasureText(m.text, most)

	ctx.LayoutRow([]int{-1}, size.Y+2*pad)
	r := ctx.LayoutNext()
	if r.Intersect(ctx.GetClipRect()).Empty() {
		return // far out of sight: its room is all it takes
	}
	v := microui.View{Fill: st.Colors[microui.ColorBase], Radius: 18, Padding: pad}
	box := microui.Rect{X: r.X, Y: r.Y, W: size.X + 2*pad, H: r.H}
	if m.mine {
		v.Fill = st.Colors[microui.ColorButton]
		box.X = r.X + r.W - box.W
	}
	if time.Since(m.sent) < time.Second { // not when it is merely scrolled back to
		v.Motion = microui.Motion{Enter: microui.Fade | microui.Zoom | microui.EdgeBottom | microui.Near}
	}
	ctx.LayoutSetNext(box, false)
	ctx.PushID(strconv.Itoa(i))
	ctx.BeginView("bubble", v)
	ctx.LayoutRow([]int{-1}, ctx.TextHeight(st.Font))
	ctx.Text(m.text)
	ctx.EndView()
	ctx.PopID()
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
