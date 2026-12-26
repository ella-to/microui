// Package gputest checks that something that draws gpu.Frames draws them
// right: like gpu.Software.
package gputest

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"ella.to/microui/renderer/internal/gpu"
)

// W and H are the size of Frame.
const W, H = 320, 240

func quad(kind, x, y, w, h float32) gpu.Quad {
	return gpu.Quad{X: x, Y: y, UX: w, VY: h, W: w, H: h, Clip: [4]float32{0, 0, W, H}, Color: [4]float32{1, 1, 1, 1}, UV: [4]float32{0, 0, 1, 1}, Kind: kind}
}

// checker is a picture of which every part is different.
func checker(id int32, w, h int) *gpu.Texture {
	t := &gpu.Texture{ID: id, W: w, H: h, Pix: make([]byte, w*h*4)}
	for y := range h {
		for x := range w {
			a := 255
			if x < w/4 {
				a = 128
			}
			p := t.Pix[(y*w+x)*4:]
			p[0], p[1], p[2], p[3] = uint8(x*255/w*a/255), uint8(y*255/h*a/255), uint8((x/4+y/4)%2*200*a/255), uint8(a)
		}
	}
	return t
}

// Cube returns a cube with sides of 2 and faces of different colors.
func Cube(id int32) *gpu.Mesh {
	m := &gpu.Mesh{ID: id}
	for f := range 6 {
		axis, sign := f/2, float32(f%2*2-1)
		var n [3]float32
		n[axis] = sign
		c := [4]float32{0.3, 0.3, 0.3, 1}
		c[axis] = 0.6 + 0.4*float32(f%2)
		base := uint32(len(m.Vertices))
		for i := range 4 {
			var p [3]float32
			p[axis], p[(axis+1)%3], p[(axis+2)%3] = sign, float32(i&1*2-1), float32(i>>1*2-1)
			m.Vertices = append(m.Vertices, gpu.Vertex{Pos: p, Normal: n, Color: c})
		}
		m.Indices = append(m.Indices, base, base+1, base+2, base+2, base+1, base+3)
	}
	return m
}

// Turned is a view of something at the origin, as seen by a camera 6 away,
// turned some.
func Turned(aspect float32) (view, world gpu.Mat4) {
	const c, s = 0.8, 0.6
	about := gpu.Mat4{c, 0, -s, 0, 0, 1, 0, 0, s, 0, c, 0, 0, 0, 0, 1}
	tilt := gpu.Mat4{1, 0, 0, 0, 0, c, s, 0, 0, -s, c, 0, 0, 0, 0, 1}
	world = tilt.Mul(about)
	back := gpu.Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, -6, 1}
	const f, near, far = 2, 1, 20
	project := gpu.Mat4{f / aspect, 0, 0, 0, 0, f, 0, 0, 0, 0, far / (near - far), -1, 0, 0, near * far / (near - far), 0}
	return project.Mul(back).Mul(world), world
}

// Frame returns a frame with everything that can be in one.
func Frame() *gpu.Frame {
	f := &gpu.Frame{}
	add := func(q ...gpu.Quad) (first int) {
		first = len(f.Quads)
		f.Quads = append(f.Quads, q...)
		return first
	}
	// A cube, in front of another.
	view, world := Turned(1)
	aside := gpu.Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 1.2, 0.4, -1.5, 1}
	cube := Cube(1)
	f.Passes = append(f.Passes, gpu.Pass{W: 80, H: 80, Clear: [4]float32{0.1, 0.1, 0.2, 1}, Models: []gpu.Model{
		{Mesh: cube, View: view, World: world}, {Mesh: cube, View: view.Mul(aside), World: world.Mul(aside)},
	}})

	// A layer, with a layer in it.
	inner := quad(gpu.Fill, 4, 4, 32, 20)
	inner.Color = [4]float32{0, 0.5, 0, 0.5}
	inner.Clip = [4]float32{0, 0, 40, 28}
	f.Passes = append(f.Passes, gpu.Pass{W: 40, H: 28, Clear: [4]float32{0.4, 0, 0, 0.4}, Draws: []gpu.Draw{{First: add(inner), Count: 1}}})
	outer := quad(gpu.Image, 10, 6, 40, 28)
	dot := quad(gpu.Fill, 30, 20, 24, 24)
	dot.Radius, dot.Color = 12, [4]float32{0.9, 0.8, 0, 1}
	f.Passes = append(f.Passes, gpu.Pass{W: 60, H: 50, Draws: []gpu.Draw{{Layer: 2, First: add(outer), Count: 1}, {First: add(dot), Count: 1}}})

	screen := gpu.Pass{W: W, H: H, Clear: [4]float32{0.9, 0.92, 0.95, 1}}
	draw := func(tex *gpu.Texture, layer int, q ...gpu.Quad) {
		screen.Draws = append(screen.Draws, gpu.Draw{Tex: tex, Layer: layer, First: add(q...), Count: len(q)})
	}

	shadow := quad(gpu.Shadow, 20, 28, 90, 50)
	shadow.Radius, shadow.Blur, shadow.Color, shadow.UV = 12, 24, [4]float32{0, 0, 0, 0.35}, [4]float32{0, -8, 0, 0}
	card := quad(gpu.Fill, 20, 20, 90, 50)
	card.Radius, card.Color = 12, [4]float32{0.2, 0.4, 0.8, 0.8}
	border := card
	border.Border, border.Color = 2, [4]float32{0, 0, 0, 1}
	plain := quad(gpu.Fill, 60, 50, 80, 40)
	plain.Color = [4]float32{0.5, 0, 0.1, 0.6}
	between := quad(gpu.Fill, 10.5, 100.25, 60.5, 10.5)
	between.Color = [4]float32{0, 0, 0, 1}
	cut := quad(gpu.Fill, 150, 10, 60, 60)
	cut.Radius, cut.Color, cut.Clip = 30, [4]float32{0, 0.6, 0.6, 1}, [4]float32{160, 0, 200, 50}
	draw(nil, 0, shadow, card, border, plain, between, cut)

	pic := checker(10, 32, 24)
	same, large, small, round, tinted := quad(gpu.Image, 220, 10, 32, 24), quad(gpu.Image, 220, 40, 80, 50), quad(gpu.Image, 260, 10, 20, 18),
		quad(gpu.Image, 160, 80, 50, 50), quad(gpu.Image, 220, 100, 32, 24)
	round.Radius, round.UV = 14, [4]float32{0.25, 0, 0.75, 1}
	tinted.Color = [4]float32{0.5, 0.1, 0.1, 0.5}
	draw(pic, 0, same, large, small, round, tinted)

	// Turned about.
	turned := quad(gpu.Image, 90, 130, 60, 50)
	turned.UX, turned.UY, turned.VX, turned.VY = 48, 36, -30, 40
	turned.Color = [4]float32{0.8, 0.8, 0.8, 0.8}
	draw(nil, 3, turned)
	rounded := quad(gpu.Image, 160, 140, 80, 80)
	rounded.Radius = 16
	draw(nil, 1, rounded)
	draw(checker(11, 16, 16), 0, quad(gpu.Image, 260, 140, 16, 16))

	f.Passes = append(f.Passes, screen)
	return f
}

// Compare fails the test if two pictures look different. Drivers round in
// their own ways, and disagree about pixels just at the edge of a triangle.
func Compare(t testing.TB, name string, got, want *gpu.Pixels) {
	t.Helper()
	if got.W != want.W || got.H != want.H {
		t.Fatalf("%s: %d by %d, want %d by %d", name, got.W, got.H, want.W, want.H)
	}
	off, worst, at := 0, 0, ""
	for y := range want.H {
		for x := range want.W {
			a, b := got.At(x, y), want.At(x, y)
			d := 0
			for i := range a {
				d = max(d, int(a[i])-int(b[i]), int(b[i])-int(a[i]))
			}
			if d > 3 {
				off++
			}
			if d > worst {
				worst, at = d, fmt.Sprintf("(%d,%d): %v, want %v", x, y, a, b)
			}
		}
	}
	t.Logf("%s: %d of %d pixels differ by more than 3; the most is %d at %s", name, off, want.W*want.H, worst, at)
	if off > want.W*want.H/400 {
		dir := os.Getenv("MICROUI_TEST_OUTPUT")
		if dir == "" {
			dir = os.TempDir()
		}
		os.MkdirAll(dir, 0o755)
		Save(filepath.Join(dir, name+"-got.png"), got)
		Save(filepath.Join(dir, name+"-want.png"), want)
		t.Errorf("%s: %d pixels are wrong; see the pictures in %s", name, off, dir)
	}
}

// Save writes a picture to a PNG file.
func Save(path string, p *gpu.Pixels) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, &image.RGBA{Pix: p.Pix, Stride: p.W * 4, Rect: image.Rect(0, 0, p.W, p.H)})
}
