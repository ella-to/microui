//go:build cgo && desktop && !ios

package mac

/*
#include "mac_darwin.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"

	"ella.to/microui/renderer/internal/gpu"
)

// metal draws gpu.Frames with Metal.
type metal struct {
	view, m  unsafe.Pointer
	layers   []metalLayer
	textures gpu.Cache[unsafe.Pointer]
	shapes   gpu.Cache[metalShape]
}

// metalLayer is what a gpu.Pass is drawn into.
type metalLayer struct {
	w, h         int
	color, depth unsafe.Pointer
}

type metalShape struct{ vertices, indices unsafe.Pointer }

func freeObject(o unsafe.Pointer) { C.mtlFree(o) }

func (s metalShape) free() { C.mtlFree(s.vertices); C.mtlFree(s.indices) }

func (l *metalLayer) free() {
	C.mtlFree(l.color)
	C.mtlFree(l.depth)
	*l = metalLayer{}
}

// newMetal starts Metal for a view, or for none, in tests.
func newMetal(view unsafe.Pointer) (*metal, error) {
	msg := make([]byte, 2048)
	m := C.mtlOpen(view, (*C.char)(unsafe.Pointer(&msg[0])), C.int(len(msg)))
	if m == nil {
		return nil, errors.New("metal: " + C.GoString((*C.char)(unsafe.Pointer(&msg[0]))))
	}
	return &metal{view: view, m: m}, nil
}

// Draw implements gpu.Backend.
func (m *metal) Draw(f *gpu.Frame) error { return m.draw(f, nil) }

// draw draws f in the window or, in tests, into a target instead.
func (m *metal) draw(f *gpu.Frame, instead unsafe.Pointer) error {
	for len(m.layers) < len(f.Passes)-1 {
		m.layers = append(m.layers, metalLayer{})
	}
	for i := range len(f.Passes) - 1 {
		p, l := &f.Passes[i], &m.layers[i]
		if l.w != p.W || l.h != p.H {
			l.free()
			l.w, l.h = p.W, p.H
			l.color = C.mtlTarget(m.m, C.int(p.W), C.int(p.H), 0)
		}
		if len(p.Models) > 0 && l.depth == nil {
			l.depth = C.mtlTarget(m.m, C.int(p.W), C.int(p.H), 1)
		}
		if l.color == nil || len(p.Models) > 0 && l.depth == nil {
			return fmt.Errorf("metal: no memory to draw %d by %d", p.W, p.H)
		}
	}
	w, h := f.Size()
	var quads unsafe.Pointer
	if len(f.Quads) > 0 {
		quads = unsafe.Pointer(&f.Quads[0])
	}
	if C.mtlBegin(m.m, C.int(w), C.int(h), quads, C.int(len(f.Quads)*gpu.QuadSize), instead) == 0 {
		return nil // nowhere to draw right now
	}
	var failed error
	for i := range f.Passes {
		if err := m.pass(f, i); err != nil {
			failed = err
			break
		}
	}
	msg := make([]byte, 512)
	if C.mtlEnd(m.m, C.muiLiveResize(), (*C.char)(unsafe.Pointer(&msg[0])), C.int(len(msg))) == 0 && failed == nil {
		failed = errors.New("metal: " + C.GoString((*C.char)(unsafe.Pointer(&msg[0]))))
	}
	m.textures.EndFrame(freeObject)
	m.shapes.EndFrame(metalShape.free)
	return failed
}

func (m *metal) pass(f *gpu.Frame, i int) error {
	p := &f.Passes[i]
	var to, depth unsafe.Pointer
	if i < len(f.Passes)-1 {
		to = m.layers[i].color
		if len(p.Models) > 0 {
			depth = m.layers[i].depth
		}
	}
	C.mtlPass(m.m, to, depth, C.int(p.W), C.int(p.H), (*C.float)(&p.Clear[0]))
	for i := range p.Models {
		model := &p.Models[i]
		if len(model.Mesh.Vertices) == 0 || len(model.Mesh.Indices) == 0 {
			continue
		}
		s, err := m.shapes.Get(model.Mesh.ID, 0, func() (metalShape, error) {
			v, x := model.Mesh.Vertices, model.Mesh.Indices
			s := metalShape{
				C.mtlBuffer(m.m, unsafe.Pointer(&v[0]), C.int(len(v)*gpu.VertexSize)),
				C.mtlBuffer(m.m, unsafe.Pointer(&x[0]), C.int(len(x)*4)),
			}
			if s.vertices == nil || s.indices == nil {
				return s, errors.New("metal: no memory for a mesh")
			}
			return s, nil
		}, metalShape.free)
		if err != nil {
			return err
		}
		place := [2]gpu.Mat4{model.View, model.World}
		C.mtlModel(m.m, s.vertices, s.indices, C.int(len(model.Mesh.Indices)), (*C.float)(&place[0][0]))
	}
	for _, d := range p.Draws {
		if d.Count == 0 {
			continue
		}
		var t unsafe.Pointer
		switch {
		case d.Tex != nil:
			var err error
			t, err = m.textures.Get(d.Tex.ID, d.Tex.Version, func() (unsafe.Pointer, error) {
				t := C.mtlTexture(m.m, C.int(d.Tex.W), C.int(d.Tex.H), unsafe.Pointer(&d.Tex.Pix[0]))
				if t == nil {
					return nil, errors.New("metal: no memory for a texture")
				}
				return t, nil
			}, freeObject)
			if err != nil {
				return err
			}
		case d.Layer > 0:
			t = m.layers[d.Layer-1].color
		}
		C.mtlDraw(m.m, t, C.int(d.First), C.int(d.Count))
	}
	return nil
}

// Close implements gpu.Backend.
func (m *metal) Close() {
	m.textures.Clear(freeObject)
	m.shapes.Clear(metalShape.free)
	for i := range m.layers {
		m.layers[i].free()
	}
	C.mtlFree(m.m)
	if m.view != nil {
		C.muiCloseView(m.view)
	}
}

// read returns what was drawn into a target.
func (m *metal) read(target unsafe.Pointer, w, h int) *gpu.Pixels {
	pix := make([]byte, w*h*4)
	C.mtlRead(m.m, target, C.int(w), C.int(h), unsafe.Pointer(&pix[0]))
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+2] = pix[i+2], pix[i]
	}
	return &gpu.Pixels{W: w, H: h, Pix: pix}
}

// target makes one to draw into, for tests.
func (m *metal) target(w, h int) unsafe.Pointer { return C.mtlTarget(m.m, C.int(w), C.int(h), 0) }
