package gpu

import (
	"math"
	"runtime"
	"sync"
)

// Software draws Frames without a graphics card. It is there for machines
// that have no working one, and to test the others against: it computes for
// each pixel just what their shaders do.
type Software struct {
	layers []*Pixels
}

// Pixels is a picture: RGBA, premultiplied, top row first.
type Pixels struct {
	W, H int
	Pix  []byte
}

// At returns the color of a pixel.
func (p *Pixels) At(x, y int) [4]uint8 {
	return [4]uint8(p.Pix[(y*p.W+x)*4:])
}

// Render draws f. The result is valid until the next call.
func (s *Software) Render(f *Frame) (*Pixels, error) {
	for len(s.layers) < len(f.Passes) {
		s.layers = append(s.layers, &Pixels{})
	}
	for i := range f.Passes {
		p, to := &f.Passes[i], s.layers[i]
		if n := p.W * p.H * 4; cap(to.Pix) < n {
			to.Pix = make([]byte, n)
		} else {
			to.Pix = to.Pix[:n]
		}
		to.W, to.H = p.W, p.H
		c := bytes4(p.Clear)
		if len(to.Pix) > 0 {
			copy(to.Pix, c[:])
			for n := 4; n < len(to.Pix); n *= 2 {
				copy(to.Pix[n:], to.Pix[:n])
			}
		}
		if len(p.Models) > 0 {
			drawModels(to, p.Models)
		}
		s.quads(f, p, to)
	}
	return s.layers[len(f.Passes)-1], nil
}

// Close frees everything.
func (s *Software) Close() { s.layers = nil }

// quads draws a pass's quads, a part of the picture on each processor.
func (s *Software) quads(f *Frame, p *Pass, to *Pixels) {
	if len(p.Draws) == 0 {
		return
	}
	bands := min(runtime.GOMAXPROCS(0), to.H/64+1)
	var wg sync.WaitGroup
	for b := range bands {
		wg.Go(func() {
			y0, y1 := to.H*b/bands, to.H*(b+1)/bands
			for _, d := range p.Draws {
				var tex *Pixels
				switch {
				case d.Tex != nil:
					tex = &Pixels{d.Tex.W, d.Tex.H, d.Tex.Pix}
				case d.Layer > 0:
					tex = s.layers[d.Layer-1]
				}
				for i := d.First; i < d.First+d.Count; i++ {
					drawQuad(to, &f.Quads[i], tex, y0, y1)
				}
			}
		})
	}
	wg.Wait()
}

func bytes4(c [4]float32) (b [4]uint8) {
	for i, v := range c {
		b[i] = uint8(min(max(v, 0), 1)*255 + 0.5)
	}
	return b
}

// blend draws color c over the pixel at d.
func blend(d []byte, c [4]float32) {
	k := 1 - c[3]
	for i := range 4 {
		d[i] = uint8(min(c[i]*255+float32(d[i])*k+0.5, 255))
	}
}

// drawQuad draws the rows from y0 to y1 of a quad.
func drawQuad(to *Pixels, q *Quad, tex *Pixels, y0, y1 int) {
	if q.W <= 0 || q.H <= 0 {
		return
	}
	pad := float32(1)
	if q.Kind == Shadow {
		pad = q.Blur * 1.5
	}
	// What it covers.
	left, top := float32(math.Inf(1)), float32(math.Inf(1))
	right, bottom := -left, -top
	for _, c := range [4][2]float32{{-pad, -pad}, {q.W + pad, -pad}, {-pad, q.H + pad}, {q.W + pad, q.H + pad}} {
		x := q.X + q.UX*c[0]/q.W + q.VX*c[1]/q.H
		y := q.Y + q.UY*c[0]/q.W + q.VY*c[1]/q.H
		left, right = min(left, x), max(right, x)
		top, bottom = min(top, y), max(bottom, y)
	}
	floor := func(f float32) int { return int(math.Floor(float64(f))) }
	ceil := func(f float32) int { return int(math.Ceil(float64(f))) }
	px0, px1 := max(floor(max(left, q.Clip[0])), 0), min(ceil(min(right, q.Clip[2])), to.W)
	py0, py1 := max(floor(max(top, q.Clip[1])), y0), min(ceil(min(bottom, q.Clip[3])), y1)
	if px0 >= px1 || py0 >= py1 {
		return
	}

	straight := q.UY == 0 && q.VX == 0 && q.UX == q.W && q.VY == q.H
	whole := func(f float32) bool { return f == float32(int(f)) }
	aligned := straight && whole(q.X) && whole(q.Y) && whole(q.W) && whole(q.H)
	clipped := whole(q.Clip[0]) && whole(q.Clip[1]) && whole(q.Clip[2]) && whole(q.Clip[3])
	if aligned && clipped && q.Radius == 0 && q.Border == 0 {
		x0, x1 := max(px0, int(q.X)), min(px1, int(q.X+q.W))
		ya, yb := max(py0, int(q.Y)), min(py1, int(q.Y+q.H))
		switch {
		case q.Kind == Fill:
			fillRows(to, q.Color, x0, x1, ya, yb)
			return
		case q.Kind == Image && tex != nil && q.UV == [4]float32{0, 0, 1, 1} && tex.W == int(q.W) && tex.H == int(q.H):
			copyRows(to, tex, q, x0, x1, ya, yb)
			return
		}
	}

	// From the pixel back to the quad.
	det := q.UX*q.VY - q.UY*q.VX
	if det == 0 {
		return
	}
	k := float32(math.Hypot(float64(q.UX), float64(q.UY))) / q.W
	for y := py0; y < py1; y++ {
		for x := px0; x < px1; x++ {
			fx, fy := float32(x)+0.5, float32(y)+0.5
			if fx < q.Clip[0] || fx > q.Clip[2] || fy < q.Clip[1] || fy > q.Clip[3] {
				continue
			}
			dx, dy := fx-q.X, fy-q.Y
			u, v := (dx*q.VY-dy*q.VX)/det, (dy*q.UX-dx*q.UY)/det
			lx, ly := u*q.W, v*q.H
			var cov float32
			if q.Kind == Shadow {
				cov = shadowAt(lx, ly, q)
			} else {
				cov = coverage(lx*k, ly*k, q.W*k, q.H*k, q.Radius*k)
				if q.Border > 0 {
					b := q.Border * k
					cov -= coverage(lx*k-b, ly*k-b, q.W*k-2*b, q.H*k-2*b, max(q.Radius*k-b, 0))
				}
			}
			if cov <= 0 {
				continue
			}
			c := q.Color
			if q.Kind == Image {
				if tex == nil {
					continue
				}
				t := sample(tex, q.UV[0]+(q.UV[2]-q.UV[0])*u, q.UV[1]+(q.UV[3]-q.UV[1])*v)
				for i := range c {
					c[i] *= t[i]
				}
			}
			for i := range c {
				c[i] *= cov
			}
			blend(to.Pix[(y*to.W+x)*4:][:4], c)
		}
	}
}

// fillRows fills part of a picture with one color.
func fillRows(to *Pixels, c [4]float32, x0, x1, y0, y1 int) {
	if x0 >= x1 {
		return
	}
	if c[3] < 1 {
		// 256 is all of it.
		k := uint32((1-c[3])*256 + 0.5)
		var add [4]uint32
		for i := range add {
			add[i] = uint32(c[i]*255*256 + 128)
		}
		for y := y0; y < y1; y++ {
			row := to.Pix[(y*to.W+x0)*4 : (y*to.W+x1)*4]
			for i := 0; i+3 < len(row); i += 4 {
				d := row[i : i+4 : i+4]
				d[0] = uint8(min((add[0]+uint32(d[0])*k)>>8, 255))
				d[1] = uint8(min((add[1]+uint32(d[1])*k)>>8, 255))
				d[2] = uint8(min((add[2]+uint32(d[2])*k)>>8, 255))
				d[3] = uint8(min((add[3]+uint32(d[3])*k)>>8, 255))
			}
		}
		return
	}
	b := bytes4(c)
	for y := y0; y < y1; y++ {
		row := to.Pix[(y*to.W+x0)*4 : (y*to.W+x1)*4]
		copy(row, b[:])
		for n := 4; n < len(row); n *= 2 {
			copy(row[n:], row[:n])
		}
	}
}

// copyRows draws a texture as large as it is.
func copyRows(to, tex *Pixels, q *Quad, x0, x1, y0, y1 int) {
	if x0 >= x1 {
		return
	}
	plain := q.Color == [4]float32{1, 1, 1, 1}
	var c [4]uint32
	for i := range c {
		c[i] = uint32(q.Color[i]*256 + 0.5)
	}
	for y := y0; y < y1; y++ {
		src := tex.Pix[((y-int(q.Y))*tex.W+x0-int(q.X))*4:]
		dst := to.Pix[(y*to.W+x0)*4 : (y*to.W+x1)*4]
		for i := 0; i+3 < len(dst); i += 4 {
			s, d := src[i:i+4:i+4], dst[i:i+4:i+4]
			if s[3] == 0 {
				continue // premultiplied, so all are
			}
			r, g, b, a := uint32(s[0]), uint32(s[1]), uint32(s[2]), uint32(s[3])
			if !plain {
				r, g, b, a = (r*c[0]+128)>>8, (g*c[1]+128)>>8, (b*c[2]+128)>>8, (a*c[3]+128)>>8
			}
			if a >= 255 {
				d[0], d[1], d[2], d[3] = uint8(r), uint8(g), uint8(b), 255
				continue
			}
			k := 255 - a
			d[0] = uint8(min(r+(uint32(d[0])*k+127)/255, 255))
			d[1] = uint8(min(g+(uint32(d[1])*k+127)/255, 255))
			d[2] = uint8(min(b+(uint32(d[2])*k+127)/255, 255))
			d[3] = uint8(min(a+(uint32(d[3])*k+127)/255, 255))
		}
	}
}

func clamp01(f float32) float32 { return min(max(f, 0), 1) }

// coverage returns how much of the pixel around (x, y) a rounded rectangle
// of size w by h at the origin covers.
func coverage(x, y, w, h, r float32) float32 {
	if w <= 0 || h <= 0 {
		return 0
	}
	if r <= 0 {
		cx := clamp01(min(x+0.5, w) - max(x-0.5, 0))
		cy := clamp01(min(y+0.5, h) - max(y-0.5, 0))
		return cx * cy
	}
	r = min(r, w/2, h/2)
	qx, qy := abs(x-w/2)-(w/2-r), abs(y-h/2)-(h/2-r)
	d := min(max(qx, qy), 0) + sqrt(max(qx, 0)*max(qx, 0)+max(qy, 0)*max(qy, 0)) - r
	return clamp01(0.5 - d)
}

func abs(f float32) float32  { return float32(math.Abs(float64(f))) }
func sqrt(f float32) float32 { return float32(math.Sqrt(float64(f))) }
func exp(f float32) float32  { return float32(math.Exp(float64(f))) }

// erf approximates the error function.
func erf(x float32) float32 {
	s, a := float32(1), abs(x)
	if x < 0 {
		s = -1
	}
	d := 1 + (0.278393+(0.230389+0.078108*(a*a))*a)*a
	d *= d
	return s - s/(d*d)
}

// shadowAt returns how dark the shadow of a rounded rectangle is at (x, y):
// the rectangle blurred, in closed form across and by four samples down.
// Nothing falls on the rectangle itself, as it may be see-through.
func shadowAt(x, y float32, q *Quad) float32 {
	sigma := max(q.Blur/2, 0.5)
	hw, hh := q.W/2, q.H/2
	r := min(q.Radius, hw, hh)
	cx, cy := x-hw, y-hh
	low, high := cy-hh, cy+hh
	start, end := min(max(-3*sigma, low), high), min(max(3*sigma, low), high)
	step := (end - start) / 4
	at := start + step/2
	var v float32
	for range 4 {
		delta := min(hh-r-abs(cy-at), 0)
		curved := hw - r + sqrt(max(0, r*r-delta*delta))
		n := 0.70710678 / sigma
		v += (0.5*erf((cx+curved)*n) - 0.5*erf((cx-curved)*n)) *
			exp(-at*at/(2*sigma*sigma)) / (2.5066283 * sigma) * step
		at += step
	}
	return v * (1 - coverage(x-q.UV[0], y-q.UV[1], q.W, q.H, q.Radius))
}

// sample returns the color of a texture at (u, v), between its pixels.
func sample(t *Pixels, u, v float32) (c [4]float32) {
	x, y := u*float32(t.W)-0.5, v*float32(t.H)-0.5
	x0, y0 := float32(math.Floor(float64(x))), float32(math.Floor(float64(y)))
	fx, fy := x-x0, y-y0
	ix := func(i int) int { return min(max(i, 0), t.W-1) }
	iy := func(i int) int { return min(max(i, 0), t.H-1) }
	at := func(x, y int, k float32) {
		if k == 0 {
			return
		}
		p := t.Pix[(iy(y)*t.W+ix(x))*4:][:4]
		for i := range c {
			c[i] += float32(p[i]) * k / 255
		}
	}
	at(int(x0), int(y0), (1-fx)*(1-fy))
	at(int(x0)+1, int(y0), fx*(1-fy))
	at(int(x0), int(y0)+1, (1-fx)*fy)
	at(int(x0)+1, int(y0)+1, fx*fy)
	return c
}

// ---- 3D -----------------------------------------------------------------------

// corner is a vertex on the screen.
type corner struct {
	x, y, z, w float32 // before dividing by w
	n          [3]float32
	c          [4]float32
}

func (a corner) lerp(b corner, t float32) corner {
	mix := func(p, q float32) float32 { return p + (q-p)*t }
	r := corner{x: mix(a.x, b.x), y: mix(a.y, b.y), z: mix(a.z, b.z), w: mix(a.w, b.w)}
	for i := range r.n {
		r.n[i] = mix(a.n[i], b.n[i])
	}
	for i := range r.c {
		r.c[i] = mix(a.c[i], b.c[i])
	}
	return r
}

func drawModels(to *Pixels, models []Model) {
	depth := make([]float32, to.W*to.H)
	for i := range depth {
		depth[i] = 1
	}
	for i := range models {
		m := &models[i]
		at := func(v *Vertex) corner {
			p, n := v.Pos, v.Normal
			row := func(m *Mat4, r int, w float32, p [3]float32) float32 {
				return m[r]*p[0] + m[4+r]*p[1] + m[8+r]*p[2] + m[12+r]*w
			}
			c := corner{x: row(&m.View, 0, 1, p), y: row(&m.View, 1, 1, p), z: row(&m.View, 2, 1, p), w: row(&m.View, 3, 1, p), c: v.Color}
			for r := range c.n {
				c.n[r] = row(&m.World, r, 0, n)
			}
			return c
		}
		ix := m.Mesh.Indices
		for t := 0; t+2 < len(ix); t += 3 {
			tri := [3]corner{at(&m.Mesh.Vertices[ix[t]]), at(&m.Mesh.Vertices[ix[t+1]]), at(&m.Mesh.Vertices[ix[t+2]])}
			// Cut off what is nearer than the near plane, at z = 0.
			var poly [4]corner
			n := 0
			for i := range tri {
				a, b := tri[i], tri[(i+1)%3]
				if a.z >= 0 {
					poly[n] = a
					n++
				}
				if (a.z >= 0) != (b.z >= 0) {
					poly[n] = a.lerp(b, a.z/(a.z-b.z))
					n++
				}
			}
			for i := 2; i < n; i++ {
				triangle(to, depth, &poly[0], &poly[i-1], &poly[i])
			}
		}
	}
}

func triangle(to *Pixels, depth []float32, a, b, c *corner) {
	if a.w <= 0 || b.w <= 0 || c.w <= 0 {
		return
	}
	w, h := float32(to.W), float32(to.H)
	sx := func(p *corner) float32 { return (p.x/p.w*0.5 + 0.5) * w }
	sy := func(p *corner) float32 { return (0.5 - p.y/p.w*0.5) * h }
	ax, ay, bx, by, cx, cy := sx(a), sy(a), sx(b), sy(b), sx(c), sy(c)
	area := (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
	if area == 0 {
		return
	}
	x0, x1 := max(int(min(ax, bx, cx)), 0), min(int(max(ax, bx, cx))+1, to.W)
	y0, y1 := max(int(min(ay, by, cy)), 0), min(int(max(ay, by, cy))+1, to.H)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px, py := float32(x)+0.5, float32(y)+0.5
			// How near it is to each corner.
			u := ((bx-px)*(cy-py) - (by-py)*(cx-px)) / area
			v := ((cx-px)*(ay-py) - (cy-py)*(ax-px)) / area
			t := 1 - u - v
			if u < 0 || v < 0 || t < 0 {
				continue
			}
			z := u*a.z/a.w + v*b.z/b.w + t*c.z/c.w
			if z >= depth[y*to.W+x] || z > 1 {
				continue
			}
			depth[y*to.W+x] = z
			// The same, in space rather than on the screen.
			u, v, t = u/a.w, v/b.w, t/c.w
			s := u + v + t
			u, v, t = u/s, v/s, t/s
			var n [3]float32
			for i := range n {
				n[i] = u*a.n[i] + v*b.n[i] + t*c.n[i]
			}
			size := sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])
			lit := float32(Ambient)
			if size > 0 {
				lit += (1 - Ambient) * max((n[0]*Light[0]+n[1]*Light[1]+n[2]*Light[2])/size, 0)
			}
			var out [4]float32
			out[3] = u*a.c[3] + v*b.c[3] + t*c.c[3]
			for i := range 3 {
				out[i] = (u*a.c[i] + v*b.c[i] + t*c.c[i]) * lit * out[3]
			}
			blend(to.Pix[(y*to.W+x)*4:][:4], out)
		}
	}
}
