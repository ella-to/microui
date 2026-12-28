package renderer

import (
	"math"
	"strings"
	"sync"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/host"
)

// This file is about 3D models in a UI. They are drawn with whatever graphics
// API a window is, or else as text.

// Vec3 is a point or direction in space. x goes right, y up, and z toward the
// viewer.
type Vec3 [3]float32

// Vertex is a corner of a Mesh. Normal is the direction the surface faces
// there, which light depends on.
type Vertex struct {
	Pos, Normal Vec3
	Color       microui.Color
}

// Mesh is a 3D shape. Make each once, and keep it.
type Mesh struct{ m gpu.Mesh }

// NewMesh returns a shape made of triangles: each three of indices are the
// corners of one, by where they are in vertices.
func NewMesh(vertices []Vertex, indices []uint32) *Mesh {
	m := &Mesh{gpu.Mesh{ID: gpu.NewID(), Vertices: make([]gpu.Vertex, len(vertices))}}
	for i, v := range vertices {
		c := v.Color
		m.m.Vertices[i] = gpu.Vertex{Pos: v.Pos, Normal: v.Normal, Color: [4]float32{
			float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255,
		}}
	}
	for i := 0; i+2 < len(indices); i += 3 {
		// A graphics card would read beyond the end without a word.
		if n := uint32(len(vertices)); indices[i] < n && indices[i+1] < n && indices[i+2] < n {
			m.m.Indices = append(m.m.Indices, indices[i:i+3]...)
		}
	}
	return m
}

// Cube returns a cube with edges of 1 around the origin. Its faces have the
// given colors: right, left, top, bottom, front and back.
func Cube(colors [6]microui.Color) *Mesh {
	var vs []Vertex
	var is []uint32
	for f, c := range colors {
		axis, sign := f/2, float32(1-f%2*2)
		var n Vec3
		n[axis] = sign
		base := uint32(len(vs))
		for i := range 4 {
			var p Vec3
			p[axis], p[(axis+1)%3], p[(axis+2)%3] = sign/2, float32(i&1)-0.5, float32(i>>1)-0.5
			vs = append(vs, Vertex{Pos: p, Normal: n, Color: c})
		}
		is = append(is, base, base+1, base+2, base+2, base+1, base+3)
	}
	return NewMesh(vs, is)
}

// Transform moves, turns and scales a Model. The zero value leaves it as it
// is.
type Transform struct {
	set bool
	m   gpu.Mat4
}

func (t Transform) matrix() gpu.Mat4 {
	if !t.set {
		return gpu.Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	}
	return t.m
}

func (t Transform) then(m gpu.Mat4) Transform { return Transform{true, m.Mul(t.matrix())} }

// Turn returns t followed by a turn about an axis through the origin, by so
// many degrees, counterclockwise if the axis points at the viewer.
func (t Transform) Turn(axis Vec3, degrees float64) Transform {
	x, y, z := float64(axis[0]), float64(axis[1]), float64(axis[2])
	n := math.Sqrt(x*x + y*y + z*z)
	if n == 0 {
		return t
	}
	x, y, z = x/n, y/n, z/n
	s, c := math.Sincos(degrees * math.Pi / 180)
	k := 1 - c
	f := func(v float64) float32 { return float32(v) }
	return t.then(gpu.Mat4{
		f(x*x*k + c), f(y*x*k + z*s), f(x*z*k - y*s), 0,
		f(x*y*k - z*s), f(y*y*k + c), f(y*z*k + x*s), 0,
		f(x*z*k + y*s), f(y*z*k - x*s), f(z*z*k + c), 0,
		0, 0, 0, 1,
	})
}

// Move returns t followed by a move.
func (t Transform) Move(by Vec3) Transform {
	return t.then(gpu.Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, by[0], by[1], by[2], 1})
}

// Scale returns t followed by making it so many times larger.
func (t Transform) Scale(by float32) Transform {
	return t.then(gpu.Mat4{by, 0, 0, 0, 0, by, 0, 0, 0, 0, by, 0, 0, 0, 0, 1})
}

// Model is a Mesh somewhere in space.
type Model struct {
	Mesh *Mesh
	At   Transform
}

// Camera is where 3D models are seen from.
type Camera struct {
	Eye    Vec3    // where it is; the zero value is (0, 0, 3)
	Target Vec3    // what it looks at
	FOV    float64 // how much it sees from bottom to top, in degrees; 0 is 45
}

func (c Camera) defaults() Camera {
	if c.Eye == c.Target {
		c.Eye = Vec3{c.Target[0], c.Target[1], c.Target[2] + 3}
	}
	if c.FOV <= 0 || c.FOV >= 180 {
		c.FOV = 45
	}
	return c
}

// View3D shows 3D models in a UI. Make one with NewView3D for each place that
// does, and keep it.
//
//	view.Models = []renderer.Model{{Mesh: cube, At: renderer.Transform{}.Turn(renderer.Vec3{0, 1, 0}, angle)}}
//	ctx.LayoutRow([]int{-1}, 300)
//	view.Show(ctx)
//
// To animate them, change Models from frame to frame, and call
// ctx.RequestFrame for there to be another.
//
// In a window, the graphics card draws them. Elsewhere, on phones, in browsers
// and in terminals, they are drawn as text: see ASCII.
type View3D struct {
	Camera     Camera
	Models     []Model
	Background microui.Color
	Radius     int // of its corners, in a window

	// ASCII has them drawn as text also where there is a graphics card.
	// Font is what with; it has to be one whose letters are all as wide. The
	// zero value is a small one of the system's.
	ASCII bool
	Font  Font

	image *microui.Image
	art   asciiArt
}

// views finds the View3D an image stands for.
var views sync.Map // int32 to *View3D

// showView3D is (*Native).drawView3D in programs that have a View3D, so that
// others are not made larger by it.
var showView3D func(n *Native, w *microui.Widget) bool
var haveView3D sync.Once

// NewView3D returns an empty view.
func NewView3D() *View3D {
	v := &View3D{image: microui.LiveImage()}
	haveView3D.Do(func() { showView3D = (*Native).drawView3D })
	views.Store(v.image.ID(), v)
	return v
}

// Show shows the models in the next layout cell.
func (v *View3D) Show(ctx *microui.Context) {
	if v.ASCII || !ctx.Widgets.Has(microui.WidgetImage) {
		r := ctx.LayoutNext()
		if r.Intersect(ctx.GetClipRect()).Empty() {
			return
		}
		var font microui.Font
		if ctx.Widgets.Has(microui.WidgetImage) {
			font = v.font()
		}
		if v.Background.A > 0 {
			ctx.DrawRect(r, v.Background)
		}
		v.draw(r, func(s string) int { return ctx.TextWidth(font, s) }, ctx.TextHeight(font),
			func(s string, at microui.Vec2, c microui.Color) { ctx.DrawText(font, s, at, c) })
		return
	}
	ctx.Image(v.image, microui.Picture{Radius: v.Radius})
}

func (v *View3D) font() Font {
	f := v.Font
	if f.Family == "" {
		f.Family = "monospace"
	}
	if f.Size <= 0 {
		f.Size = 10
	}
	return f
}

// surface returns the models as a host takes them.
func (v *View3D) surface() host.Surface {
	c := v.Camera.defaults()
	s := host.Surface{Eye: c.Eye, Target: c.Target, FOV: float32(c.FOV)}
	b := v.Background
	a := float32(b.A) / 255
	s.Background = [4]float32{float32(b.R) / 255 * a, float32(b.G) / 255 * a, float32(b.B) / 255 * a, a}
	for _, m := range v.Models {
		if m.Mesh != nil {
			s.Models = append(s.Models, gpu.Model{Mesh: &m.Mesh.m, World: m.At.matrix()})
		}
	}
	return s
}

// drawView3D shows the view that w is of, if it is of one.
func (n *Native) drawView3D(w *microui.Widget) bool {
	e, ok := views.Load(w.Image.ID())
	if !ok {
		return false
	}
	v := e.(*View3D)
	if s, ok := n.host.(host.Surfacer); ok {
		s.SetSurface(w.Image.ID(), v.surface())
		n.scene.Image(w)
		return true
	}
	// Phones and browsers have no such thing here.
	font := v.font()
	if v.Background.A > 0 {
		n.FillRect(w.Rect, v.Background)
	}
	v.draw(w.Rect, func(s string) int { return n.TextWidth(font, s) }, n.TextHeight(font),
		func(s string, at microui.Vec2, c microui.Color) { n.DrawText(font, s, at, c) })
	return true
}

// ---- as text ---------------------------------------------------------------------------

// shades are characters from dark to bright. What they cover of their cell is
// about their share of the brightest.
const shades = " .:-=+*#%@"

// asciiArt draws 3D models as text: for each character there is room for, it
// works out how bright what is behind it is, as a graphics card's shader does
// for each pixel, and picks one that looks as bright.
type asciiArt struct {
	soft  gpu.Software
	line  []byte
	color []microui.Color
}

// cell pixels: each character is made of so many, to tell where an edge is.
const (
	cellW = 2
	cellH = 4
)

// draw draws the models in r with text that is measured by width and put on
// the screen by put.
func (v *View3D) draw(r microui.Rect, width func(string) int, height int, put func(string, microui.Vec2, microui.Color)) {
	const probe = 32
	wide := float64(width(strings.Repeat("M", probe))) / probe
	if wide <= 0 || height <= 0 {
		return
	}
	cols, rows := int(float64(r.W)/wide), r.H/height
	if cols <= 0 || rows <= 0 {
		return
	}
	cols, rows = min(cols, 400), min(rows, 200)
	aspect := float32(r.W) / float32(r.H)
	if height == 1 && wide == 1 {
		aspect /= 2 // a terminal, whose cells are twice as tall as wide
	}

	s := v.surface()
	pass := gpu.Pass{W: cols * cellW, H: rows * cellH}
	view := gpu.Camera(s.Eye, s.Target, s.FOV, aspect)
	for _, m := range s.Models {
		pass.Models = append(pass.Models, gpu.Model{Mesh: m.Mesh, World: m.World, View: view.Mul(m.World)})
	}
	pix, err := v.art.soft.Render(&gpu.Frame{Passes: []gpu.Pass{pass}})
	if err != nil {
		return
	}

	left := r.X + (r.W-int(float64(cols)*wide))/2
	top := r.Y + (r.H-rows*height)/2
	for y := range rows {
		v.art.line, v.art.color = v.art.line[:0], v.art.color[:0]
		for x := range cols {
			ch, c := shade(pix, x, y)
			v.art.line = append(v.art.line, ch)
			v.art.color = append(v.art.color, c)
		}
		// A piece of text for each run of one color.
		for from := 0; from < cols; {
			if v.art.line[from] == ' ' {
				from++
				continue
			}
			to := from + 1
			for to < cols && v.art.line[to] != ' ' && v.art.color[to] == v.art.color[from] {
				to++
			}
			at := microui.Vec2{X: left + int(float64(from)*wide+0.5), Y: top + y*height}
			put(string(v.art.line[from:to]), at, v.art.color[from])
			from = to
		}
	}
}

// shade returns the character for a cell, and its color.
func shade(pix *gpu.Pixels, x, y int) (byte, microui.Color) {
	var sum [4]int
	for j := range cellH {
		for i := range cellW {
			p := pix.At(x*cellW+i, y*cellH+j)
			for k := range sum {
				sum[k] += int(p[k])
			}
		}
	}
	const n = cellW * cellH
	if sum[3] == 0 {
		return ' ', microui.Color{}
	}
	bright := max(sum[0], sum[1], sum[2]) / n // of 255, less where it is only partly covered
	if bright == 0 {
		return shades[1], microui.Color{R: 40, G: 40, B: 40, A: 255}
	}
	// The character says how bright it is, and its color which color. Fewer
	// colors make longer pieces of text.
	hue := func(v int) uint8 { return uint8(min(v/n*255/bright, 255) &^ 15) }
	return shades[max(bright*(len(shades)-1)/255, 1)], microui.Color{R: hue(sum[0]) | 15, G: hue(sum[1]) | 15, B: hue(sum[2]) | 15, A: 255}
}
