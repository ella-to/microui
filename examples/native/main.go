// Command native is one UI that runs on iOS, Android, the web and the
// terminal:
//
//	go run ./cmd/microui run ios     ./examples/native
//	go run ./cmd/microui run android ./examples/native
//	go run ./cmd/microui run web     ./examples/native
//	go run ./examples/native
//
// It shows static text, buttons, loading buttons, text input and layout.
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct {
	taps   int
	saving bool
	saved  chan struct{} // signalled by the goroutine doing the saving
	status string

	form  form
	anim  animState
	liked bool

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
		form:       form{notes: "Select, copy and paste me.\nسلام دنیا 👋🏽\n"},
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
	a.input(ctx)
	a.animation(ctx)
	a.pictures(ctx)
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

// form is what the text input section edits. A text field's identity is the
// address of its value, so values live here rather than in local variables.
type form struct {
	name, email, password, code, notes string

	link    string
	copied  bool
	message string
	next    bool // the next field drawn takes the keyboard
}

func (a *app) input(ctx *microui.Context) {
	heading(ctx, sectionFont, "TEXT INPUT")
	f := &a.form

	// field draws a field that Return leaves for the one after it.
	field := func(buf *string, opt microui.TextField) microui.Result {
		ctx.LayoutRow([]int{-1}, 0)
		res := ctx.TextField(buf, opt)
		if f.next {
			ctx.SetFocus(ctx.LastID())
			f.next = false
		}
		if res.Submitted() && opt.Return == microui.ReturnNext {
			f.next = true
		}
		return res
	}
	field(&f.name, microui.TextField{
		Hint:     "Name",
		Caps:     microui.CapsWords,
		Autofill: microui.AutofillName,
		Return:   microui.ReturnNext,
	})
	field(&f.email, microui.TextField{
		Hint:      "Email",
		Keyboard:  microui.KeyboardEmail,
		Autofill:  microui.AutofillEmail,
		Caps:      microui.CapsNone,
		NoCorrect: true,
		Return:    microui.ReturnNext,
	})
	field(&f.password, microui.TextField{
		Hint:     "Password",
		Autofill: microui.AutofillNewPassword,
		Return:   microui.ReturnNext,
		Opt:      microui.OptPassword,
	})
	done := field(&f.code, microui.TextField{
		Hint:      "Invite code, 8 letters at most",
		MaxLen:    8,
		Caps:      microui.CapsAll,
		NoCorrect: true,
		Return:    microui.ReturnDone,
	})
	if done.Changed() {
		f.code = strings.ToUpper(f.code) // the program has the last word
	}

	ctx.LayoutRow([]int{-1}, 0)
	if ctx.Button("Sign up").Submitted() || done.Submitted() {
		if f.name == "" {
			f.message = "Please enter a name"
		} else {
			f.message = "Welcome, " + f.name + "!"
		}
	}
	if f.message != "" {
		ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
		ctx.LabelEx(f.message, microui.OptAlignCenter)
	}

	// Read-only: it can be selected and copied, here or with the button.
	if f.link == "" {
		f.link = "https://ella.to/microui"
	}
	ctx.LayoutRow([]int{microui.Fr(1), ctx.Style.Size.X}, 0)
	ctx.TextField(&f.link, microui.TextField{ReadOnly: true, SelectOnFocus: true})
	label := "Copy"
	if f.copied {
		label = "Copied"
	}
	if ctx.Button(label).Submitted() {
		ctx.Copy(f.link)
		f.copied = true
	}

	ctx.LayoutRow([]int{-1}, 3*(ctx.Style.Size.Y+2*ctx.Style.Padding))
	ctx.TextField(&f.notes, microui.TextField{Multiline: true, Hint: "Notes"})
	ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
	ctx.LabelEx(strconv.Itoa(utf8.RuneCountInString(f.notes))+" characters", microui.OptAlignRight)
}

// animState is what the animation section shows.
type animState struct {
	shown, right, spun bool
	rows               []string
	next               int
	note               string
}

func (a *app) animation(ctx *microui.Context) {
	heading(ctx, sectionFont, "ANIMATION AND GESTURES")
	s := &a.anim
	accent := ctx.Style.Colors[microui.ColorButton]
	surface := ctx.Style.Colors[microui.ColorBase]

	// Appear and disappear.
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1), microui.Fr(1)}, 0)
	if ctx.Button("Show card").Submitted() {
		s.shown = !s.shown
	}
	if ctx.Button("Move").Submitted() {
		s.right = !s.right
	}
	if ctx.Button("Spin").Submitted() {
		s.spun = !s.spun
	}
	if s.shown {
		ctx.LayoutRow([]int{-1}, 1)
		ctx.BeginView("card", microui.View{
			Fill:   surface,
			Radius: 16,
			Shadow: 12,
			Motion: microui.Motion{
				Enter: microui.Fade | microui.Zoom,
				Exit:  microui.Fade | microui.EdgeRight,
				Curve: microui.Spring,
			},
		})
		ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
		ctx.Text("I am a view. I zoomed in, and I will slide away.")
		ctx.EndView()
	}

	// Move and turn. The two boxes share a row; what animates is where they
	// are, so nothing here counts time.
	size := ctx.Style.Size.Y + 2*ctx.Style.Padding
	ctx.LayoutRow([]int{-1}, size)
	track := ctx.LayoutNext()
	box := microui.Rect{X: track.X, Y: track.Y, W: size, H: size}
	if s.right {
		box.X = track.X + track.W - size
	}
	pose := microui.View{
		Fill:   accent,
		Radius: ctx.Style.Radius,
		Motion: microui.Motion{Change: true, Duration: 500 * time.Millisecond, Curve: microui.Spring},
	}
	if s.spun {
		pose.Turn, pose.Scale, pose.Radius = 135, 0.7, size/2
	}
	ctx.LayoutSetNext(box, false)
	ctx.BeginView("box", pose)
	ctx.EndView()

	// Rows to swipe away.
	for i := 0; i < len(s.rows); i++ {
		name := s.rows[i]
		ctx.LayoutRow([]int{-1}, 1)
		res := ctx.BeginView(name, microui.View{
			Fill:      surface,
			Radius:    ctx.Style.Radius,
			Pressable: true,
			LongPress: true,
			Swipe:     microui.SwipeLeft | microui.SwipeRight,
			Motion:    microui.Motion{Enter: microui.Fade, Exit: microui.Fade, Change: true},
		})
		ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
		ctx.Label(name)
		ctx.EndView()
		switch {
		case res.Swiped(microui.SwipeLeft | microui.SwipeRight):
			s.note = "Swiped " + name
			s.rows = append(s.rows[:i:i], s.rows[i+1:]...)
			i--
		case res.LongPressed():
			s.note = "Held " + name
		case res.Submitted():
			s.note = "Tapped " + name
		}
	}
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
	if ctx.Button("Add a row").Submitted() {
		s.next++
		s.rows = append([]string{"Swipe me " + strconv.Itoa(s.next)}, s.rows...)
	}
	ctx.Label(s.note)
}

// gradient is an image made here; an app would embed or download its own.
var gradient = func() *microui.Image {
	m := image.NewRGBA(image.Rect(0, 0, 256, 160))
	for y := range 160 {
		for x := range 256 {
			m.Set(x, y, color.RGBA{uint8(x), uint8(80 + y/2), uint8(255 - x/2), 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		panic(err)
	}
	img, err := microui.NewImage(b.Bytes())
	if err != nil {
		panic(err)
	}
	return img
}()

func (a *app) pictures(ctx *microui.Context) {
	heading(ctx, sectionFont, "IMAGES AND ICONS")
	unit := ctx.Style.Size.Y + 2*ctx.Style.Padding
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1), microui.Fr(1)}, 2*unit)
	radius := ctx.Style.Radius
	ctx.Image(gradient, microui.Picture{Radius: radius, Label: "Cover"})
	ctx.Image(gradient, microui.Picture{Radius: radius, Fit: microui.FitContain, Label: "Contain"})
	ctx.Image(microui.ImageURL("https://go.dev/blog/go-brand/Go-Logo/PNG/Go-Logo_Blue.png"),
		microui.Picture{Fit: microui.FitContain, Label: "The Go logo, from the web"})

	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1), unit, unit}, 0)
	ctx.ButtonEx("Share", microui.IconShare, microui.OptAlignCenter)
	ctx.ButtonEx("Delete", microui.IconTrash, microui.OptAlignCenter|microui.OptNoInteract)
	ctx.ButtonEx("", microui.IconPlus, microui.OptAlignCenter)
	heart := microui.IconHeart
	if a.liked {
		heart = microui.IconHeartSolid
	}
	ctx.PushID("like")
	if ctx.ButtonEx("", heart, microui.OptAlignCenter|microui.OptNoFrame).Submitted() {
		a.liked = !a.liked
	}
	ctx.PopID()

	const perRow = 9
	ctx.LayoutRow(slices.Repeat([]int{microui.Fr(1)}, perRow), unit/4*3)
	for icon := microui.IconClose; icon < microui.IconMax; icon++ {
		ctx.Icon(icon)
	}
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
