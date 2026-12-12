package microui

import (
	"strings"
	"testing"
	"time"
)

// labelledID finds the view a screen reader would call label.
func labelledID(t *testing.T, c *Context, label string) ID {
	t.Helper()
	for cmd := range c.Commands() {
		if w := c.WidgetOf(cmd); w != nil && cmd.Type == CommandWidgetBegin && w.View.Label == label {
			return w.ID
		}
	}
	t.Fatalf("nothing is called %q", label)
	return 0
}

// choices is the state of one of each of the controls that choose something.
type choices struct {
	sw, box               bool
	radio                 string
	seg, sel              int
	changes               []string
	text                  string
	progress              float64
	rows                  []int
	busy, refreshed, wide bool
}

func (x *choices) ui(c *Context) {
	c.LayoutRow([]int{-1}, 40)
	note := func(name string, res Result) {
		if res.Changed() {
			x.changes = append(x.changes, name)
		}
	}
	note("switch", c.Switch("Wi-Fi", &x.sw))
	note("checkbox", c.Checkbox("Agree", &x.box))
	note("radio", c.Radio("Small", &x.radio, "s"))
	note("radio", c.Radio("Large", &x.radio, "l"))
	note("segments", c.Segments(&x.seg, "Day", "Week", "Month"))
	note("select", c.Select(&x.sel, "Red", "Green"))
	c.Progress(x.progress)
	c.Divider()
	c.Spinner()
}

func TestChoices(t *testing.T) {
	c := overlayCtx()
	c.Style.IconSize = 20
	x := &choices{}
	frame := func() { screen(c, func() { x.ui(c) }) }
	press := func(label string) {
		t.Helper()
		frame()
		c.InputAction(labelledID(t, c, label))
		frame()
	}
	press("Wi-Fi")
	press("Agree")
	press("Large")
	press("Month")
	if !x.sw || !x.box || x.radio != "l" || x.seg != 2 {
		t.Fatalf("after pressing everything: %+v", x)
	}
	press("Large") // again: it already is
	press("Month")
	if got := strings.Join(x.changes, " "); got != "switch checkbox radio segments" {
		t.Fatalf("changes %q", got)
	}
	press("Wi-Fi")
	if x.sw {
		t.Fatal("the switch does not go off again")
	}
	// The select opens a menu.
	press("Red")
	frame()
	var green ID
	for cmd := range c.Commands() {
		if w := c.WidgetOf(cmd); w != nil && w.Kind == WidgetButton && w.Text == "Green" {
			green = w.ID
		}
	}
	if green == 0 {
		t.Fatal("the select shows no options")
	}
	c.InputAction(green)
	frame()
	frame()
	if x.sel != 1 || card(c) != nil {
		t.Fatalf("selected %d; menu still open: %v", x.sel, card(c) != nil)
	}
}

// TestChoicesAreAccessible checks what screen readers are told.
func TestChoicesAreAccessible(t *testing.T) {
	c := overlayCtx()
	x := &choices{sw: true, seg: 1}
	screen(c, func() { x.ui(c) })
	type info struct {
		role Role
		on   bool
	}
	want := map[string]info{
		"Wi-Fi": {RoleSwitch, true}, "Agree": {RoleCheckbox, false}, "Week": {RoleTab, true}, "Day": {RoleTab, false},
		"Red": {RoleButton, false}, "0%": {RoleImage, false},
	}
	for cmd := range c.Commands() {
		if w := c.WidgetOf(cmd); w != nil && cmd.Type == CommandWidgetBegin && w.View.Label != "" {
			if i, ok := want[w.View.Label]; ok {
				if (info{w.View.Role, w.View.Selected}) != i {
					t.Errorf("%q is %+v, want %+v", w.View.Label, w.View, i)
				}
				delete(want, w.View.Label)
			}
		}
	}
	if len(want) != 0 {
		t.Errorf("missing %v", want)
	}
}

func TestChoicesDrawn(t *testing.T) {
	c := layoutCtx()
	x := &choices{}
	var at Rect
	frame := func() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, 40)
			c.Switch("Wi-Fi", &x.sw)
			at = c.views[c.LastID()].rect
			c.Segments(&x.seg, "Day", "Week")
			c.Radio("Small", &x.radio, "s")
		})
	}
	frame()
	// On its label, on the switch itself, and in between.
	for _, p := range []Vec2{{at.X + 2, at.Center().Y}, {at.X + at.W - 4, at.Center().Y}, at.Center()} {
		was := x.sw
		c.InputMouseMove(p.X, p.Y)
		frame()
		frame()
		c.InputMouseDown(p.X, p.Y, MouseLeft)
		frame()
		c.InputMouseUp(p.X, p.Y, MouseLeft)
		frame()
		if x.sw == was {
			t.Errorf("clicking a drawn switch at %v, of %v, did nothing", p, at)
		}
	}
}

func TestEllipsis(t *testing.T) {
	c := layoutCtx()
	c.TextWidth = func(_ Font, s string) int { return 10 * len([]rune(s)) }
	for _, tt := range []struct {
		s     string
		width int
		want  string
	}{
		{"hello", 50, "hello"},
		{"hello", 49, "hel…"},
		{"héllö", 30, "hé…"},
		{"hello", 10, "…"},
		{"hello", 0, "…"},
		{"", 0, ""},
	} {
		for range 2 { // the second time from the cache
			if got := c.ellipsis(tt.s, tt.width); got != tt.want {
				t.Errorf("%q in %d is %q, want %q", tt.s, tt.width, got, tt.want)
			}
		}
	}
	if n := testing.AllocsPerRun(50, func() { c.ellipsis("hello", 49) }); n != 0 {
		t.Errorf("%v allocations", n)
	}
}

func TestRows(t *testing.T) {
	c := viewCtx()
	var id ID
	var drawn []int
	const n = 1_000_000
	ui := func() {
		id = c.GetCurrentContainer().idForTest(c)
		c.LayoutRow([]int{-1}, 100)
		c.Label("above")
		drawn = drawn[:0]
		for i := range c.Rows(n, 40) {
			if r := c.LayoutNext(); r != (Rect{Y: 110 + i*50, W: 330, H: 40}) {
				t.Fatalf("row %d is at %v", i, r)
			}
			drawn = append(drawn, i)
		}
		if r := c.LayoutNext(); r.Y != 110+n*50 {
			t.Fatalf("what comes after is at %d", r.Y)
		}
	}
	for _, at := range []int{0, 5_000_000, n * 50} {
		c.InputWidgetScroll(id, 0, at)
		screen(c, ui)
		if len(drawn) < 1 || len(drawn) > 65 {
			t.Fatalf("at %d drew %d rows", at, len(drawn))
		}
		if first := (at - 1000) / 50; at > 0 && at < n*50 && (drawn[0] > first || drawn[len(drawn)-1] < (at+1000)/50) {
			t.Fatalf("at %d drew rows %d to %d", at, drawn[0], drawn[len(drawn)-1])
		}
	}
	screen(c, func() { // none, and an early exit
		for range c.Rows(0, 40) {
			t.Fatal("a row of none")
		}
		for range c.Rows(10, 40) {
			break
		}
	})
}

func BenchmarkMillionRows(b *testing.B) {
	c := viewCtx()
	b.ReportAllocs()
	for b.Loop() {
		screen(c, func() {
			for i := range c.Rows(1_000_000, 40) {
				c.PushID(i)
				c.ListRow("Row", "detail", 0, true)
				c.PopID()
			}
		})
	}
}

func TestLayoutGrid(t *testing.T) {
	for width, want := range map[int]int{50: 1, 100: 1, 209: 1, 210: 2, 330: 3, 2000: 16} {
		c := layoutCtx()
		c.InputViewport(width, 500, Insets{})
		screen(c, func() {
			n := c.LayoutGrid(100, 20)
			r := next(c, n)
			if n != want || r[n-1].X+r[n-1].W != width || r[n-1].Y != 0 {
				t.Errorf("at width %d: %d columns, the last at %v; want %d", width, n, r[n-1], want)
			}
		})
	}
}

func TestLayoutCenter(t *testing.T) {
	c := layoutCtx()
	screen(c, func() {
		c.LayoutCenter(100, 20)
		if r := c.LayoutNext(); r != (Rect{X: 115, W: 100, H: 20}) {
			t.Errorf("centered at %v", r)
		}
		if r := c.LayoutNext(); r.Y != 30 {
			t.Errorf("the next cell is at %v", r)
		}
	})
}

func TestRefresh(t *testing.T) {
	c := overlayCtx()
	busy := false
	var res Result
	var id ID
	frame := func() {
		screen(c, func() {
			res = c.BeginRefresh("r", 0, busy)
			c.Label("x")
			c.EndRefresh()
		})
		if w := widgetOfKind(c, WidgetView); w != nil {
			id = w.ID
		}
	}
	frame()
	c.InputGesture(id, ResSwipe(SwipeDown))
	frame()
	if !res.Submitted() {
		t.Fatal("pulling down did nothing")
	}
	busy = true
	frame()
	if w := widgetOfKind(c, WidgetView); w.View.Offset.Y == 0 || w.View.Swipe != 0 {
		t.Fatalf("while busy it is %+v", w.View)
	}
}

// tuning is what the sliders and dates of a test edit.
type tuning struct {
	volume float64
	level  int
	day    time.Time
}

func TestNativeSlider(t *testing.T) {
	c := overlayCtx()
	c.Widgets |= Widgets(WidgetSlider, WidgetDate)
	x := &tuning{volume: 5, level: 3}
	var ids [2]ID
	var res [2]Result
	frame := func() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, 40)
			res[0] = c.Slider(&x.volume, 0, 10)
			ids[0] = c.LastID()
			res[1] = c.Slider(&x.level, 1, 5)
			ids[1] = c.LastID()
		})
	}
	frame()
	if w := widgetOfKind(c, WidgetSlider); w == nil || w.Value != 0.5 {
		t.Fatalf("the slider is %+v", w)
	}
	c.InputSlide(ids[0], 0.75)
	c.InputSlide(ids[1], 0.6) // between 3 and 4
	frame()
	if x.volume != 7.5 || x.level != 3 || !res[0].Changed() || res[1].Changed() || !c.FrameRequested() {
		t.Fatalf("slid to %v and %v; results %v", x.volume, x.level, res)
	}
	frame()
	if res[0] != 0 || x.volume != 7.5 {
		t.Fatal("one slide changed it twice")
	}
	c.InputSlide(ids[1], 0.9)
	frame()
	if x.level != 5 {
		t.Fatalf("slid to %d, want the nearest step", x.level)
	}
}

func TestDatePicker(t *testing.T) {
	c := overlayCtx()
	c.Widgets |= Widgets(WidgetDate)
	x := &tuning{day: time.Date(2026, 12, 10, 15, 4, 5, 0, time.UTC)}
	var id ID
	var res Result
	frame := func() {
		screen(c, func() {
			res = c.DatePicker(&x.day)
			id = c.LastID()
		})
	}
	frame()
	if w := widgetOfKind(c, WidgetDate); w == nil || w.Text != "2026-12-10" {
		t.Fatalf("shows %+v", w)
	}
	c.InputEdit(id, "2027-02-28")
	frame()
	if want := time.Date(2027, 2, 28, 15, 4, 5, 0, time.UTC); !x.day.Equal(want) || !res.Changed() {
		t.Fatalf("picked %v, want %v: the time of day stays", x.day, want)
	}
	for _, s := range []string{"nonsense", "2027-13-01", "2027-02-28"} {
		c.InputEdit(id, s)
		if frame(); res != 0 {
			t.Errorf("picking %q changed the date to %v", s, x.day)
		}
	}
	if n := testing.AllocsPerRun(50, frame); n != 0 {
		t.Errorf("%v allocations per frame", n)
	}
}

// BenchmarkListRowsOffscreen is a list of 1000 rows drawn without Rows, so
// nearly all of them are out of sight.
func BenchmarkListRowsOffscreen(b *testing.B) {
	c := viewCtx()
	b.ReportAllocs()
	for b.Loop() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, 40)
			for i := range 1000 {
				c.PushID(i)
				c.ListRow("Row", "detail", 0, true)
				c.PopID()
			}
		})
	}
}

// BenchmarkChoicesOffscreen is 300 switches, checkboxes and radio buttons,
// nearly all of them out of sight.
func BenchmarkChoicesOffscreen(b *testing.B) {
	c := viewCtx()
	var on [300]bool
	choice := 0
	b.ReportAllocs()
	for b.Loop() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, 40)
			for i := range 100 {
				c.Switch("Switch", &on[i])
				c.Checkbox("Box", &on[100+i])
				c.PushID(i)
				c.Radio("Radio", &choice, i)
				c.PopID()
			}
		})
	}
}

// TestOffscreenStillResponds presses controls in the frame they are out of
// sight, as when a tap arrives just as they scroll away.
func TestOffscreenStillResponds(t *testing.T) {
	c := viewCtx()
	var on, box bool
	choice := 0
	ids := map[string]ID{}
	ui := func(gap int) func() {
		return func() {
			c.LayoutRow([]int{-1}, gap)
			c.LayoutNext()
			c.LayoutRow([]int{-1}, 40)
			c.Switch("Switch", &on)
			ids["switch"] = c.LastID()
			c.Checkbox("Box", &box)
			ids["box"] = c.LastID()
			c.Radio("One", &choice, 1)
			ids["radio"] = c.LastID()
			if c.ListRow("Row", "", 0, false).Submitted() {
				ids["pressed"] = 1
			}
			ids["row"] = c.LastID()
		}
	}
	screen(c, ui(0))
	screen(c, ui(0)) // IDs settle after the first frame
	for _, name := range []string{"switch", "box", "radio", "row"} {
		c.InputAction(ids[name])
	}
	screen(c, ui(5000)) // all far below the screen now
	if !on || !box || choice != 1 || ids["pressed"] != 1 {
		t.Fatalf("pressed out of sight: switch %v, checkbox %v, radio %d, row %v", on, box, choice, ids["pressed"] == 1)
	}
	if w := widgetOfKind(c, WidgetView); w != nil {
		t.Fatalf("a view out of sight was drawn: %+v", w.Rect)
	}
}

// BenchmarkVisibleControls is a screenful of native controls in sight.
func BenchmarkVisibleControls(b *testing.B) {
	c := viewCtx()
	c.Widgets |= Widgets(WidgetTextbox, WidgetSlider)
	c.InputViewport(400, 2000, Insets{})
	var on [10]bool
	var text [5]string
	var level [5]float64
	b.ReportAllocs()
	for b.Loop() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, 40)
			for i := range 10 {
				c.PushID(i)
				c.ListRow("Row", "detail", IconStar, true)
				c.Button("Open")
				c.Switch("Switch", &on[i])
				c.PopID()
			}
			for i := range 5 {
				c.Textbox(&text[i])
				c.Slider(&level[i], 0, 1)
			}
		})
	}
}

// BenchmarkScrollNewRows scrolls a list by a row a frame, so that a row never
// seen before appears in every frame, as when flinging through a long list.
func BenchmarkScrollNewRows(b *testing.B) {
	c := viewCtx()
	frame := 0
	b.ReportAllocs()
	for b.Loop() {
		screen(c, func() {
			c.GetCurrentContainer().Scroll.Y = frame * 50 % 4_000_000
			for i := range c.Rows(100_000, 40) {
				c.PushID(i)
				c.ListRow("Row", "", 0, true)
				c.PopID()
			}
		})
		frame++
	}
}
