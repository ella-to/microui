// Command gallery is one UI that runs on iOS, Android, the web and the
// terminal:
//
//	go run ./cmd/microui run ios     ./examples/native/gallery
//	go run ./cmd/microui run android ./examples/native/gallery
//	go run ./cmd/microui run web     ./examples/native/gallery
//	go run ./examples/native/gallery
//
// It is a gallery of what microui can do, and an example of an app with several
// screens.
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
	modal modalState
	set   settings
	look  look

	// setTheme has ctx use a dark or a light theme.
	setTheme func(ctx *microui.Context, dark bool)

	nav microui.Router
	tab int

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
	titleFont = renderer.Font{Size: 22, Weight: 700}
)

// pages are what the home screen lists.
var pages = []struct {
	path, title string
	icon        microui.Icon
	draw        func(*app, *microui.Context)
}{
	{"/buttons", "Text and buttons", microui.IconPlay, (*app).buttons},
	{"/controls", "Controls", microui.IconSettings, (*app).controls},
	{"/input", "Text input", microui.IconEdit, (*app).input},
	{"/animation", "Animation and gestures", microui.IconStar, (*app).animation},
	{"/pictures", "Images and icons", microui.IconImage, (*app).pictures},
	{"/modals", "Dialogs, sheets and menus", microui.IconCopy, (*app).modals},
	{"/layout", "Layout", microui.IconMenu, (*app).layout},
	{"/appearance", "Appearance", microui.IconSun, (*app).appearance},
	{"/list", "A long list", microui.IconFile, (*app).list},
}

func (a *app) ui(ctx *microui.Context) {
	// Pick up what background work finished since the last frame.
	select {
	case <-a.saved:
		a.saving = false
		a.status = "Saved"
	default:
	}
	if a.setTheme != nil {
		a.setTheme(ctx, !a.look.system || ctx.Dark())
	}
	ctx.Style.Look = microui.LookThemed
	if a.platform {
		ctx.Style.Look = microui.LookPlatform
	}
	ctx.Route(&a.nav, func(path string) {
		for _, p := range pages {
			if p.path == path {
				ctx.NavBar(p.title, &a.nav)
				ctx.BeginBody("body", 0)
				p.draw(a, ctx)
				ctx.EndBody()
				return
			}
		}
		a.home(ctx)
	})
}

func (a *app) home(ctx *microui.Context) {
	ctx.NavBar("microui", nil)
	ctx.BeginBody("home", ctx.TabBarHeight())
	switch a.tab {
	case 0:
		for _, p := range pages {
			if row(ctx, p.title, p.icon) {
				a.nav.Push(p.path)
			}
		}
	case 1:
		a.text(ctx)
	}
	ctx.EndBody()
	ctx.TabBar(&a.tab,
		microui.Tab{Label: "Gallery", Icon: microui.IconHome},
		microui.Tab{Label: "About", Icon: microui.IconInfo})
}

// row draws a row of a list that leads somewhere, and reports whether it was
// pressed.
func row(ctx *microui.Context, title string, icon microui.Icon) bool {
	ctx.LayoutRow([]int{-1}, 1)
	res := ctx.BeginView(title, microui.View{
		Fill:      ctx.Style.Colors[microui.ColorBase],
		Radius:    ctx.Style.Radius,
		Pressable: true,
		Label:     title,
	})
	size := max(ctx.Style.IconSize, 1)
	ctx.LayoutRow([]int{size, microui.Fr(1), size}, size)
	ctx.Icon(icon)
	ctx.Label(title)
	ctx.Icon(microui.IconForward)
	ctx.EndView()
	return res.Submitted()
}

// settings is what the controls page edits.
type settings struct {
	wifi, agree bool
	size        string
	day         int
	color       int
	volume      float64
	level       int
	date        time.Time
}

func (a *app) controls(ctx *microui.Context) {
	s := &a.set
	if s.date.IsZero() {
		s.date, s.size, s.volume, s.level = time.Now(), "M", 0.5, 3
	}
	ctx.LayoutRow([]int{-1}, 0)
	ctx.Switch("Wi-Fi", &s.wifi)
	ctx.Checkbox("I agree to everything", &s.agree)
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1), microui.Fr(1)}, 0)
	for _, size := range []string{"S", "M", "L"} {
		ctx.Radio(size, &s.size, size)
	}
	ctx.LayoutRow([]int{-1}, 0)
	ctx.Segments(&s.day, "Day", "Week", "Month")
	ctx.Select(&s.color, "Red", "Green", "Blue")
	ctx.DatePicker(&s.date)

	ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1)}, 0)
	ctx.Slider(&s.volume, 0, 1)
	ctx.LabelEx(strconv.Itoa(int(s.volume*100))+"%", microui.OptAlignRight)
	ctx.Slider(&s.level, 1, 5)
	ctx.LabelEx("Level "+strconv.Itoa(s.level), microui.OptAlignRight)
	ctx.LayoutRow([]int{-1}, 0)
	ctx.Progress(s.volume)
	ctx.Divider()
	ctx.ListRow("A row of a list", "with a detail", microui.IconStar, true)
	ctx.ListRow("A row whose title is much too long to fit on a telephone", "detail", 0, false)
}

// look is what the appearance page edits.
type look struct {
	system bool // follow the device's setting
}

func (a *app) appearance(ctx *microui.Context) {
	ctx.LayoutRow([]int{-1}, 0)
	ctx.Switch("Follow the device's dark mode", &a.look.system)
	mode := "light"
	if ctx.Dark() {
		mode = "dark"
	}
	ctx.ListRow("The device is in", mode+" mode", microui.IconMoon, false)
	ctx.ListRow("Text size", strconv.FormatFloat(ctx.TextScale(), 'f', 2, 64), microui.IconEdit, false)

	// As many tiles in a row as fit.
	unit := ctx.Style.Size.X
	ctx.LayoutGrid(unit, unit)
	for i := range 12 {
		ctx.PushID(i)
		ctx.BeginView("tile", microui.View{Fill: ctx.Style.Colors[microui.ColorBase], Radius: ctx.Style.Radius, Shadow: 8})
		ctx.LayoutRow([]int{-1}, -1)
		ctx.LabelEx(strconv.Itoa(i+1), microui.OptAlignCenter)
		ctx.EndView()
		ctx.PopID()
	}
}

// modalState is what the modals page has open.
type modalState struct {
	dialog, sheet, menu bool
	note                string
	comment             string
}

func (a *app) modals(ctx *microui.Context) {
	m := &a.modal
	ctx.LayoutRow([]int{-1}, 0)
	if ctx.Button("Open a dialog").Submitted() {
		m.dialog = true
	}
	if ctx.BeginDialog("dialog", &m.dialog).Active() {
		heading(ctx, titleFont, "Delete it?")
		ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
		ctx.Text("A dialog is as tall as what is in it. Press outside it, or go back, to close it.")
		ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
		if ctx.Button("Cancel").Submitted() {
			m.dialog = false
		}
		if ctx.Button("Delete").Submitted() {
			m.dialog = false
			ctx.Toast("Deleted")
		}
		ctx.EndDialog()
	}

	if ctx.Button("Open a sheet").Submitted() {
		m.sheet = true
	}
	if ctx.BeginSheet("sheet", &m.sheet).Active() {
		heading(ctx, titleFont, "Leave a comment")
		ctx.LayoutRow([]int{-1}, 0)
		sent := ctx.TextField(&m.comment, microui.TextField{Hint: "Drag me down to close", Return: microui.ReturnSend}).Submitted()
		if ctx.Button("Send").Submitted() || sent {
			m.sheet = false
			ctx.Toast("Sent: " + m.comment)
			m.comment = ""
		}
		ctx.EndSheet()
	}

	if ctx.ButtonEx("Open a menu", microui.IconMore, microui.OptAlignCenter).Submitted() {
		m.menu = true
	}
	if ctx.BeginMenu("menu", &m.menu, ctx.LastRect).Active() {
		if ctx.MenuItem("Rename", microui.IconEdit).Submitted() {
			m.note = "Renamed"
		}
		if ctx.MenuItem("Share", microui.IconShare).Submitted() {
			m.note = "Shared"
		}
		if ctx.MenuItem("Delete", microui.IconTrash).Submitted() {
			m.note = "Deleted"
		}
		ctx.EndMenu()
	}
	if ctx.Button("Show a toast").Submitted() {
		ctx.Toast("Hello from a toast")
	}
	ctx.LayoutRow([]int{-1}, ctx.TextHeight(ctx.Style.Font))
	ctx.LabelEx(m.note, microui.OptAlignCenter)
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
	a.cells = a.cells[:0]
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

const rows = 100_000

func (a *app) list(ctx *microui.Context) {
	for i := range ctx.Rows(rows, 0) {
		ctx.PushID(i)
		detail := ""
		if i == a.opened {
			detail = "opened"
		}
		if ctx.ListRow("Row "+strconv.Itoa(i), detail, 0, true).Submitted() {
			a.opened = i
		}
		ctx.PopID()
	}
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	a := newApp(func() { renderer.Invalidate(d) })
	if n, ok := d.(*renderer.Native); ok {
		a.setTheme = func(ctx *microui.Context, dark bool) {
			*ctx.Style, n.BG = renderer.NativeTheme(dark)
		}
	}
	if err := renderer.Run(d, a.ui); err != nil {
		log.Fatal(err)
	}
}
