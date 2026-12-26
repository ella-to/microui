package renderer

import (
	"math"
	"strings"
	"testing"

	"ella.to/microui"
)

var (
	red, green, blue = microui.Hex(0xff0000), microui.Hex(0x00ff00), microui.Hex(0x0000ff)
	black            = microui.Color{A: 255}
)

// asText shows v on a terminal, and returns it and what it shows.
func asText(v *View3D, w, h int) (*Terminal, string) {
	term := NewHeadless(w, h)
	ctx := microui.New()
	Connect(ctx, term)
	st := term.Style()
	st.Padding, st.Spacing = 0, 0
	ctx.Style = &st
	ctx.InputViewport(w, h, microui.Insets{})
	ctx.Begin()
	if ctx.BeginScreen("s").Active() {
		ctx.LayoutRow([]int{-1}, -1)
		v.Show(ctx)
		ctx.EndScreen()
	}
	ctx.End()
	Draw(term, ctx, term.Background())
	return term, term.Text()
}

// filled counts characters that are not spaces.
func filled(s string) int { return len(strings.Join(strings.Fields(s), "")) }

func TestCubeSides(t *testing.T) {
	// Each side in turn faces the eye, and shows its own color.
	sides := [6]microui.Color{red, green, blue, microui.Hex(0xffff00), microui.Hex(0x00ffff), microui.Hex(0xff00ff)}
	cube := Cube(sides)
	seen := map[[3]bool]bool{}
	for _, eye := range []Vec3{{4, 0, 0}, {-4, 0, 0}, {0.001, 4, 0}, {0.001, -4, 0}, {0, 0, 4}, {0, 0, -4}} {
		v := NewView3D()
		v.Camera = Camera{Eye: eye, FOV: 35}
		v.Models = []Model{{Mesh: cube}}
		var c microui.Color
		n := 0
		v.draw(microui.Rect{W: 40, H: 20}, func(s string) int { return len(s) }, 1, func(s string, _ microui.Vec2, col microui.Color) {
			if len(s) > n {
				c, n = col, len(s)
			}
		})
		seen[[3]bool{c.R > 100, c.G > 100, c.B > 100}] = true
	}
	if len(seen) != 6 {
		t.Errorf("the six sides show %d colors: %v", len(seen), seen)
	}
}

func TestViewASCII(t *testing.T) {
	v := NewView3D()
	v.Camera = Camera{Eye: Vec3{0, 0, 5}, FOV: 40}
	if _, s := asText(v, 40, 20); filled(s) != 0 {
		t.Error("nothing to show, but shows\n" + s)
	}

	cube := Cube([6]microui.Color{red, red, red, red, red, red})
	v.Models = []Model{{Mesh: cube}}
	_, s := asText(v, 40, 20)
	// As wide as high, where a character is twice as high as wide.
	w, h := 0, 0
	for line := range strings.Lines(s) {
		if n := filled(line); n > 0 {
			h++
			w = max(w, n)
		}
	}
	if h < 5 || w < 2*h-3 || w > 2*h+3 {
		t.Errorf("%d by %d characters:\n%s", w, h, s)
	}

	v.Models[0].At = Transform{}.Scale(0.5)
	if _, small := asText(v, 40, 20); filled(small) == 0 || filled(small)*3 > filled(s) {
		t.Error("half as large it should cover a quarter:\n" + small)
	}
	v.Models[0].At = Transform{}.Move(Vec3{1, 0, 0})
	_, right := asText(v, 40, 20)
	for line := range strings.Lines(right) {
		if i := strings.IndexFunc(line, func(r rune) bool { return r != ' ' && r != '\n' }); i >= 0 && i < 18 {
			t.Error("to the right is not right:\n" + right)
			break
		}
	}
	v.Models[0].At = Transform{}.Move(Vec3{0, 0, 20})
	if _, s := asText(v, 40, 20); filled(s) != 0 {
		t.Error("it is behind the eye, but shows\n" + s)
	}

	// Whatever its size, it does not fail.
	v.Models[0].At = Transform{}
	for _, size := range [][2]int{{1, 1}, {2, 30}, {90, 1}, {3, 3}} {
		asText(v, size[0], size[1])
	}
}

func TestTransform(t *testing.T) {
	near := func(what string, got, want Vec3) {
		t.Helper()
		for i := range got {
			if math.Abs(float64(got[i]-want[i])) > 1e-6 {
				t.Errorf("%s: %v, want %v", what, got, want)
				return
			}
		}
	}
	at := func(tr Transform, p Vec3) Vec3 {
		m := tr.matrix()
		var out Vec3
		for r := range out {
			out[r] = m[r]*p[0] + m[4+r]*p[1] + m[8+r]*p[2] + m[12+r]
		}
		return out
	}
	near("nothing", at(Transform{}, Vec3{1, 2, 3}), Vec3{1, 2, 3})
	near("moved", at(Transform{}.Move(Vec3{1, 0, -1}), Vec3{1, 2, 3}), Vec3{2, 2, 2})
	near("scaled, then moved", at(Transform{}.Scale(2).Move(Vec3{1, 0, 0}), Vec3{1, 1, 1}), Vec3{3, 2, 2})
	up, right := Vec3{0, 1, 0}, Vec3{1, 0, 0}
	near("turned", at(Transform{}.Turn(up, 90), Vec3{0, 0, 1}), Vec3{1, 0, 0})
	near("turned twice", at(Transform{}.Turn(up, 90).Turn(right, 90), Vec3{0, 1, 0}), Vec3{0, 0, 1})
	near("half way round, in steps", at(Transform{}.Turn(up, 60).Turn(up, 60).Turn(up, 60), Vec3{1, 0, 0}), Vec3{-1, 0, 0})
}
