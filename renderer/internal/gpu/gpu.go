// Package gpu describes what is on a window as a list of things a graphics
// API can draw, and holds the ways of drawing it.
//
// Package desk makes a Frame each time something changed. A Backend draws
// it: with OpenGL (package opengl), Vulkan (package vulkan), Direct3D (in
// internal/win), Metal (in internal/mac) or no graphics API at all (Software,
// here). They all draw the same thing, to within rounding, and Software is
// what the others are tested against.
//
// There is little for a Backend to do. All there is on screen are Quads: a
// rounded rectangle, its border, its shadow or a picture. One shader draws
// them all. Text and icons are pictures. What is transparent, turned or
// clipped to rounded corners as a whole is drawn into a layer first, a Pass
// of its own, which then is a picture like any other. So are 3D models.
package gpu

import (
	"math"
	"sync/atomic"
)

var lastID atomic.Int32

// NewID returns an ID for a Texture or Mesh.
func NewID() int32 { return lastID.Add(1) }

// Kinds of Quad.
const (
	Fill   = 0 // a rounded rectangle, or its border if Border is not 0
	Image  = 1 // a texture or layer, times Color
	Shadow = 2 // of a rounded rectangle, and only outside of it
)

// Quad is one thing to draw. Its layout is that of the shaders' input: six
// vectors of four floats. Lengths are in pixels, colors are premultiplied by
// their alpha.
type Quad struct {
	// The top left corner, and from there the top and left edges. Together
	// they can turn and scale a quad.
	X, Y   float32
	UX, UY float32
	VX, VY float32
	// Its size before that. Radius, Border and Blur are in the same scale.
	W, H float32

	Clip  [4]float32 // left, top, right, bottom: draw nothing beyond
	Color [4]float32
	// Image: the part of the texture to show, from 0 to 1: left, top, right,
	// bottom. Shadow: where what casts it is, relative to the shadow.
	UV [4]float32

	Radius, Border, Blur, Kind float32
}

// QuadSize is the size of a Quad in bytes.
const QuadSize = 24 * 4

// Texture is a picture that lives as long as something draws it. Backends
// upload it the first time they see it, and again when Version changes.
type Texture struct {
	ID      int32 // unique, never reused
	Version int32
	W, H    int
	Pix     []byte // RGBA, premultiplied, 4*W bytes a row, top row first
}

// Draw is a run of Quads sharing a texture.
type Draw struct {
	Tex          *Texture // or nil
	Layer        int      // if Tex is nil: 1 + the index of the Pass whose result to show, or 0
	First, Count int      // in Frame.Quads
}

// Vertex is a corner of a Mesh.
type Vertex struct {
	Pos, Normal [3]float32
	Color       [4]float32
}

// VertexSize is the size of a Vertex in bytes.
const VertexSize = 10 * 4

// Mesh is a 3D shape made of triangles: each three Indices are one. It must
// not change.
type Mesh struct {
	ID       int32 // unique, never reused
	Vertices []Vertex
	Indices  []uint32
}

// Mat4 is a matrix, by columns.
type Mat4 [16]float32

// Mul returns m*o, which does o first.
func (m Mat4) Mul(o Mat4) (r Mat4) {
	for c := range 4 {
		for w := range 4 {
			for k := range 4 {
				r[c*4+w] += m[k*4+w] * o[c*4+k]
			}
		}
	}
	return r
}

// Camera returns the transform from the world to what a camera at eye sees,
// looking at target with y up. fov is from bottom to top, in degrees.
func Camera(eye, target [3]float32, fov, aspect float32) Mat4 {
	sub := func(a, b [3]float32) [3]float32 { return [3]float32{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
	dot := func(a, b [3]float32) float32 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
	cross := func(a, b [3]float32) [3]float32 {
		return [3]float32{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
	}
	unit := func(a [3]float32) [3]float32 {
		n := float32(math.Sqrt(float64(dot(a, a))))
		if n == 0 {
			return [3]float32{0, 0, 1}
		}
		return [3]float32{a[0] / n, a[1] / n, a[2] / n}
	}
	back := unit(sub(eye, target))
	up := [3]float32{0, 1, 0}
	if back[0] == 0 && back[2] == 0 {
		up = [3]float32{0, 0, -1} // looking straight down
	}
	right := unit(cross(up, back))
	up = cross(back, right)
	see := Mat4{
		right[0], up[0], back[0], 0, right[1], up[1], back[1], 0, right[2], up[2], back[2], 0,
		-dot(right, eye), -dot(up, eye), -dot(back, eye), 1,
	}
	if fov <= 0 || fov >= 180 {
		fov = 45
	}
	d := sub(eye, target)
	away := max(float32(math.Sqrt(float64(dot(d, d)))), 0.01)
	near, far := away/100, away*100
	f := float32(1 / math.Tan(float64(fov)*math.Pi/360))
	project := Mat4{f / aspect, 0, 0, 0, 0, f, 0, 0, 0, 0, far / (near - far), -1, 0, 0, near * far / (near - far), 0}
	return project.Mul(see)
}

// Model is a Mesh somewhere.
type Model struct {
	Mesh  *Mesh
	View  Mat4 // from the mesh to the screen: x right, y up, z 0 (near) to 1
	World Mat4 // from the mesh to the world, for lighting
}

// Light is the direction light comes from, in the world. Each backend's
// shader has a copy. A surface facing it has its full color, one facing away
// Ambient of it.
var Light = [3]float32{0.37139067, 0.7427813, 0.55708601}

const Ambient = 0.35

// Pass is a picture being made: a layer, or, last of all, the window. It has
// Draws or Models but not both, and the window has no Models.
type Pass struct {
	W, H   int
	Clear  [4]float32
	Draws  []Draw
	Models []Model // with a depth buffer
}

// Frame is what a window shows. A Pass only uses the results of ones before
// it. The last is the window itself.
type Frame struct {
	Passes []Pass
	Quads  []Quad
}

// Size returns the size of the window.
func (f *Frame) Size() (w, h int) {
	p := &f.Passes[len(f.Passes)-1]
	return p.W, p.H
}

// Reset empties f, keeping its memory.
func (f *Frame) Reset() {
	f.Passes = f.Passes[:0]
	f.Quads = f.Quads[:0]
}

// Equal reports whether f and o show the same.
func (f *Frame) Equal(o *Frame) bool {
	if len(f.Passes) != len(o.Passes) || len(f.Quads) != len(o.Quads) {
		return false
	}
	for i := range f.Quads {
		if f.Quads[i] != o.Quads[i] {
			return false
		}
	}
	for i := range f.Passes {
		a, b := &f.Passes[i], &o.Passes[i]
		if a.W != b.W || a.H != b.H || a.Clear != b.Clear || len(a.Draws) != len(b.Draws) || len(a.Models) != len(b.Models) {
			return false
		}
		for j := range a.Draws {
			if a.Draws[j] != b.Draws[j] {
				return false
			}
		}
		for j := range a.Models {
			if a.Models[j] != b.Models[j] {
				return false
			}
		}
	}
	return true
}

// Backend draws Frames.
type Backend interface {
	// Draw draws f. An error means the backend is of no more use: the
	// graphics card is gone, say.
	Draw(f *Frame) error
	// Close frees everything.
	Close()
}

// Painter is the other kind of thing that draws Frames: it makes a picture of
// one, for the platform to show. Software and package vulkan do.
type Painter interface {
	// Render draws f. The result is valid until the next call.
	Render(f *Frame) (*Pixels, error)
	Close()
}

// Cache keeps what a backend has made of textures or meshes, by ID, for as
// long as they are being drawn.
type Cache[T any] struct {
	m     map[int32]*cached[T]
	frame int
}

type cached[T any] struct {
	v       T
	version int32
	used    int
}

// keepFrames is how many frames something may go undrawn before it is freed.
const keepFrames = 90

// Get returns what make made for id and version. If there is one of another
// version, that is freed.
func (c *Cache[T]) Get(id, version int32, make func() (T, error), free func(T)) (T, error) {
	e := c.m[id]
	if e != nil && e.version != version {
		free(e.v)
		delete(c.m, id)
		e = nil
	}
	if e == nil {
		v, err := make()
		if err != nil {
			return v, err
		}
		if c.m == nil {
			c.m = map[int32]*cached[T]{}
		}
		e = &cached[T]{v: v, version: version}
		c.m[id] = e
	}
	e.used = c.frame
	return e.v, nil
}

// EndFrame frees what has not been used for a while.
func (c *Cache[T]) EndFrame(free func(T)) {
	c.frame++
	if c.frame%keepFrames != 0 {
		return
	}
	for id, e := range c.m {
		if c.frame-e.used > keepFrames {
			free(e.v)
			delete(c.m, id)
		}
	}
}

// Clear frees everything.
func (c *Cache[T]) Clear(free func(T)) {
	for _, e := range c.m {
		free(e.v)
	}
	clear(c.m)
}
