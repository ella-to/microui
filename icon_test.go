package microui

import (
	"bytes"
	"image"
	"image/png"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestIconPaths checks that every icon is something a renderer can draw: only
// commands it knows, with the right number of coordinates, all in the box.
func TestIconPaths(t *testing.T) {
	command := regexp.MustCompile(`([A-Z])([^A-Z]*)`)
	for i := IconClose; i < IconMax; i++ {
		path, _ := i.Path()
		if path == "" || i.Name() == "" || i.Glyph() == 0 {
			t.Errorf("icon %d is incomplete", i)
		}
		first := true
		for _, m := range command.FindAllStringSubmatch(path, -1) {
			if first && m[1] != "M" {
				t.Errorf("%s does not start by moving: %s", i.Name(), path)
			}
			first = false
			want, known := map[string]int{"M": 2, "L": 2, "C": 6, "Z": 0}[m[1]]
			nums := strings.Fields(m[2])
			if !known || len(nums) != want {
				t.Errorf("%s has %q in %s", i.Name(), m[0], path)
			}
			for _, n := range nums {
				if v, err := strconv.ParseFloat(n, 64); err != nil || v < 0 || v > 24 {
					t.Errorf("%s strays to %q", i.Name(), n)
				}
			}
		}
	}
	for _, i := range []Icon{0, -1, 9999} {
		if p, _ := i.Path(); p != "" || i.Name() != "" {
			t.Errorf("icon %d exists", i)
		}
	}
}

func TestNewIcon(t *testing.T) {
	a := NewIcon("Dot", "O 12 12 3", true)
	b := NewIcon("Dash", "M4 12 L20 12", false)
	if a < IconMax || b == a {
		t.Fatalf("new icons are %d and %d", a, b)
	}
	if p, solid := a.Path(); !solid || !strings.HasPrefix(p, "M15 12 C15 ") || strings.Contains(p, "O") {
		t.Errorf("a circle became %q", p)
	}
	if p, _ := b.Path(); p != "M4 12 L20 12" || b.Name() != "Dash" {
		t.Errorf("second icon is %q, %q", b.Name(), p)
	}
}

func TestIconButton(t *testing.T) {
	c := viewCtx()
	c.Style.IconSize = 16
	presses := 0
	var id ID
	opt := OptAlignCenter
	frame := func() {
		screen(c, func() {
			c.LayoutRow([]int{100}, 40)
			if c.ButtonEx("", IconTrash, opt).Submitted() {
				presses++
			}
			id = c.LastID()
		})
	}
	frame()
	w := widgetOfKind(c, WidgetView)
	if w == nil || w.View.Label != "Delete" || w.View.Role != RoleButton || w.Rect != (Rect{W: 100, H: 40}) {
		t.Fatalf("an icon button is %+v", w)
	}
	for cmd := range c.Commands() {
		if cmd.Type == CommandIcon && cmd.Rect != (Rect{X: 42, Y: 12, W: 16, H: 16}) {
			t.Errorf("its icon is at %v", cmd.Rect)
		}
	}
	c.InputAction(id)
	frame()
	if presses != 1 {
		t.Fatalf("%d presses, want 1", presses)
	}
	opt |= OptNoInteract
	c.InputAction(id)
	frame()
	if presses != 1 {
		t.Fatal("a disabled icon button was pressed")
	}
}

func pngOf(w, h int) []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

func TestImage(t *testing.T) {
	m, err := NewImage(pngOf(40, 20))
	if err != nil {
		t.Fatal(err)
	}
	if m.Size() != (Vec2{X: 40, Y: 20}) || m.HeightFor(100) != 50 {
		t.Fatalf("size %v, 100 wide is %d tall", m.Size(), m.HeightFor(100))
	}
	if _, err := NewImage([]byte("not an image")); err == nil {
		t.Fatal("made an image of text")
	}
	u := ImageURL("https://example.com/a.png")
	if u != ImageURL("https://example.com/a.png") || u == ImageURL("https://example.com/b.png") || u.ID() == m.ID() {
		t.Fatal("images are confused")
	}
	for name, c := range map[string]*Context{"drawn": layoutCtx(), "native": viewCtx()} {
		c.Widgets |= map[string]WidgetSet{"native": Widgets(WidgetImage)}[name]
		screen(c, func() {
			c.LayoutRow([]int{50}, 50)
			c.Image(m, Picture{Label: "A cat"})
			c.Image(nil, Picture{}) // not here yet
		})
		w := widgetOfKind(c, WidgetImage)
		if (w != nil) != (name == "native") {
			t.Errorf("%s: widget %v", name, w)
		}
		if w != nil && (w.Image != m || w.Text != "A cat" || w.Zoom) {
			t.Errorf("widget %+v", w)
		}
	}
}

func TestZoom(t *testing.T) {
	m := ImageURL("https://example.com/zoom.png")
	c := viewCtx()
	c.Widgets |= Widgets(WidgetImage)
	taps, zoom := 0, true
	frame := func() *Widget {
		screen(c, func() {
			c.LayoutRow([]int{50}, 50)
			if c.Image(m, Picture{Zoom: zoom, Fit: FitContain}).Submitted() {
				taps++
			}
		})
		return widgetOfKind(c, WidgetImage)
	}
	w := frame()
	if w == nil || !w.Zoom || taps != 0 {
		t.Fatalf("widget %+v, %d taps", w, taps)
	}
	id := w.ID
	c.InputAction(id)
	frame()
	frame()
	if taps != 1 {
		t.Fatalf("%d taps, want 1", taps)
	}
	// One on its way when the picture became an ordinary one is lost.
	zoom = false
	c.InputAction(id)
	frame()
	zoom = true
	frame()
	if taps != 1 {
		t.Fatalf("%d taps, want still 1", taps)
	}
}
