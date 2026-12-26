package gpu_test

import (
	"os"
	"testing"

	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/gputest"
)

func render(t testing.TB, f *gpu.Frame) *gpu.Pixels {
	t.Helper()
	p, err := new(gpu.Software).Render(f)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// one returns a frame of a white window with q on it.
func one(q gpu.Quad, tex *gpu.Texture) *gpu.Frame {
	q.Clip = [4]float32{0, 0, 40, 40}
	return &gpu.Frame{
		Quads:  []gpu.Quad{q},
		Passes: []gpu.Pass{{W: 40, H: 40, Clear: [4]float32{1, 1, 1, 1}, Draws: []gpu.Draw{{Tex: tex, Count: 1}}}},
	}
}

func box(kind, x, y, w, h float32, c [4]float32) gpu.Quad {
	return gpu.Quad{X: x, Y: y, UX: w, VY: h, W: w, H: h, Color: c, UV: [4]float32{0, 0, 1, 1}, Kind: kind}
}

func TestFill(t *testing.T) {
	red := [4]float32{1, 0, 0, 1}
	p := render(t, one(box(gpu.Fill, 10, 10, 20, 20, red), nil))
	white, full := [4]uint8{255, 255, 255, 255}, [4]uint8{255, 0, 0, 255}
	for _, c := range []struct {
		x, y int
		want [4]uint8
	}{{9, 15, white}, {10, 10, full}, {29, 29, full}, {30, 29, white}, {15, 30, white}} {
		if got := p.At(c.x, c.y); got != c.want {
			t.Errorf("(%d,%d) is %v, want %v", c.x, c.y, got, c.want)
		}
	}

	q := box(gpu.Fill, 10, 10, 20, 20, red)
	q.Radius = 10
	p = render(t, one(q, nil))
	if p.At(10, 10) != white || p.At(20, 20) != full || p.At(20, 10)[1] > 40 {
		t.Error("a circle is not round:", p.At(10, 10), p.At(20, 20), p.At(20, 10))
	}
	q.Border = 2
	p = render(t, one(q, nil))
	if p.At(20, 20) != white || p.At(20, 11) != full {
		t.Error("a border is not hollow:", p.At(20, 20), p.At(20, 11))
	}

	// Half covering a pixel gives half the color, and so does being half there.
	p = render(t, one(box(gpu.Fill, 10.5, 10, 10, 10, red), nil))
	if g := p.At(10, 15)[1]; g < 126 || g > 129 {
		t.Error("an edge between pixels gives", g)
	}
	p = render(t, one(box(gpu.Fill, 10, 10, 10, 10, [4]float32{0.5, 0, 0, 0.5}), nil))
	if g := p.At(15, 15); g[0] != 255 || g[1] < 126 || g[1] > 129 {
		t.Error("half transparent red on white is", g)
	}
}

func TestShadow(t *testing.T) {
	q := box(gpu.Shadow, 12, 12, 16, 16, [4]float32{0, 0, 0, 1})
	q.Blur, q.Radius, q.UV = 8, 4, [4]float32{}
	p := render(t, one(q, nil))
	if p.At(20, 20)[0] != 255 {
		t.Error("the shadow is on what casts it, which may be transparent")
	}
	if a, b, c := p.At(29, 20)[0], p.At(32, 20)[0], p.At(39, 20)[0]; !(a < b && b < c && c > 250) {
		t.Error("the shadow does not fade:", a, b, c)
	}
}

// TestWhole checks that drawing fast, where nothing is between pixels, gives
// the same as doing it the long way.
func TestWhole(t *testing.T) {
	tex := &gpu.Texture{ID: 1, W: 8, H: 8, Pix: make([]byte, 8*8*4)}
	for i := range tex.Pix {
		tex.Pix[i] = uint8(i % 4 * 60)
		if i%4 == 3 {
			tex.Pix[i] = uint8(180 + i/8)
		}
	}
	for _, c := range []struct {
		q   gpu.Quad
		tex *gpu.Texture
	}{
		{box(gpu.Fill, 5, 5, 20, 9, [4]float32{0.1, 0.2, 0.3, 0.4}), nil},
		{box(gpu.Image, 5, 5, 8, 8, [4]float32{1, 1, 1, 1}), tex},
		{box(gpu.Image, 5, 5, 8, 8, [4]float32{0.2, 0.4, 0.3, 0.5}), tex},
	} {
		fast := one(c.q, c.tex)
		slow := one(c.q, c.tex)
		slow.Quads[0].Radius = 0.0001 // too little to see, but not none
		gputest.Compare(t, "whole", render(t, fast), render(t, slow))
	}
}

func TestModels(t *testing.T) {
	p := render(t, gputest.Frame())
	// Of the faces of the cube, the one on top is lit the most.
	seen := map[[4]uint8]bool{}
	for y := 140; y < 220; y++ {
		for x := 160; x < 240; x++ {
			seen[p.At(x, y)] = true
		}
	}
	if len(seen) < 4 {
		t.Errorf("a cube has only %d colors", len(seen))
	}
	if dir := os.Getenv("MICROUI_TEST_OUTPUT"); dir != "" {
		gputest.Save(dir+"/software.png", p)
	}
}

// TestNear checks that what is behind the camera is cut off rather than
// drawn inside out.
func TestNear(t *testing.T) {
	m := &gpu.Mesh{ID: 5, Vertices: []gpu.Vertex{
		{Pos: [3]float32{-0.5, 0, 0.5}, Color: [4]float32{1, 0, 0, 1}},
		{Pos: [3]float32{0.5, 0, 0.5}, Color: [4]float32{1, 0, 0, 1}},
		{Pos: [3]float32{0, 0.9, -0.5}, Color: [4]float32{1, 0, 0, 1}},
	}, Indices: []uint32{0, 1, 2}}
	id := gpu.Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	p := render(t, &gpu.Frame{Passes: []gpu.Pass{{W: 40, H: 40, Clear: [4]float32{0, 0, 0, 1}, Models: []gpu.Model{{Mesh: m, View: id, World: id}}}}})
	if p.At(20, 18)[0] == 0 || p.At(20, 5)[0] != 0 {
		t.Error("near plane:", p.At(20, 18), p.At(20, 5))
	}
}

func TestCache(t *testing.T) {
	var c gpu.Cache[int]
	made, freed := 0, 0
	get := func(id, version int32) int {
		v, _ := c.Get(id, version, func() (int, error) { made++; return made, nil }, func(int) { freed++ })
		return v
	}
	if get(1, 0) != 1 || get(1, 0) != 1 || get(2, 0) != 2 {
		t.Fatal("not cached")
	}
	if get(1, 1) != 3 || freed != 1 {
		t.Fatal("a new version is not made anew")
	}
	for range 400 {
		get(2, 0)
		c.EndFrame(func(int) { freed++ })
	}
	if freed != 2 || get(2, 0) != 2 {
		t.Fatalf("%d freed; what is in use should stay, the rest go", freed)
	}
}

func BenchmarkSoftware(b *testing.B) {
	f, s := gputest.Frame(), new(gpu.Software)
	for b.Loop() {
		s.Render(f)
	}
}
