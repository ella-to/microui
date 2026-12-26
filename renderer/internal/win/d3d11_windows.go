package win

import (
	"errors"
	"syscall"
	"unsafe"

	"ella.to/microui/renderer/internal/gpu"
)

// This file draws gpu.Frames with Direct3D 11.

var (
	d3d11        = syscall.NewLazyDLL("d3d11.dll")
	compiler     = syscall.NewLazyDLL("d3dcompiler_47.dll")
	createDevice = d3d11.NewProc("D3D11CreateDeviceAndSwapChain")
	compile      = compiler.NewProc("D3DCompile")
	iidTexture2D = guid{0x6f15aaf2, 0xd208, 0x4e89, [8]byte{0x9a, 0xb4, 0x48, 0x95, 0x35, 0xd3, 0x4f, 0x9c}}
)

// The same as the shaders of package shaders, in Direct3D's language.
const hlsl = `
cbuffer Target : register(b0) { float4 target; };
cbuffer Place : register(b1) { float4x4 view; float4x4 world; };
Texture2D tex : register(t0);
SamplerState smooth_ : register(s0);

struct Quad {
  float4 at : SV_Position;
  float2 p : A;
  float2 pos : B;
  nointerpolation float4 clip : C;
  nointerpolation float4 color : D;
  nointerpolation float4 uv : E;
  nointerpolation float4 shape : F;
  nointerpolation float3 size : G;
};

Quad quadVertex(float4 a0 : Q0, float4 a1 : Q1, float4 a2 : Q2, float4 a3 : Q3, float4 a4 : Q4, float4 a5 : Q5, uint id : SV_VertexID) {
  Quad o;
  float2 wh = a1.zw;
  float pad = a5.w == 2.0 ? a5.z * 1.5 : 1.0;
  float2 corner = float2(id & 1, id >> 1);
  o.p = lerp(float2(-pad, -pad), wh + pad, corner);
  o.pos = a0.xy + a0.zw * (o.p.x / wh.x) + a1.xy * (o.p.y / wh.y);
  o.clip = a2; o.color = a3; o.uv = a4; o.shape = a5;
  o.size = float3(wh, length(a0.zw) / wh.x);
  float2 n = o.pos / target.xy * 2.0 - 1.0;
  o.at = float4(n.x, -n.y, 0.0, 1.0);
  return o;
}

float coverage(float2 p, float2 wh, float r) {
  if (wh.x <= 0.0 || wh.y <= 0.0) return 0.0;
  if (r <= 0.0) {
    float2 c = saturate(min(p + 0.5, wh) - max(p - 0.5, 0.0));
    return c.x * c.y;
  }
  r = min(r, min(wh.x, wh.y) / 2.0);
  float2 q = abs(p - wh / 2.0) - (wh / 2.0 - r);
  return saturate(0.5 - (min(max(q.x, q.y), 0.0) + length(max(q, 0.0)) - r));
}

float2 erf2(float2 x) {
  float2 s = sign(x), a = abs(x);
  float2 d = 1.0 + (0.278393 + (0.230389 + 0.078108 * (a * a)) * a) * a;
  d *= d;
  return s - s / (d * d);
}

float shadow(Quad o) {
  float2 h = o.size.xy / 2.0, c = o.p - h;
  float sigma = max(o.shape.z / 2.0, 0.5), r = min(o.shape.x, min(h.x, h.y));
  float low = c.y - h.y, high = c.y + h.y;
  float from = clamp(-3.0 * sigma, low, high), to = clamp(3.0 * sigma, low, high);
  float stride = (to - from) / 4.0, y = from + stride / 2.0, v = 0.0;
  [unroll] for (int i = 0; i < 4; i++) {
    float delta = min(h.y - r - abs(c.y - y), 0.0);
    float curved = h.x - r + sqrt(max(0.0, r * r - delta * delta));
    float2 e = 0.5 * erf2((c.x + float2(curved, -curved)) * (0.70710678 / sigma));
    v += (e.x - e.y) * exp(-y * y / (2.0 * sigma * sigma)) / (2.5066283 * sigma) * stride;
    y += stride;
  }
  return v * (1.0 - coverage(o.p - o.uv.xy, o.size.xy, o.shape.x));
}

float4 quadPixel(Quad o) : SV_Target {
  if (o.pos.x < o.clip.x || o.pos.x > o.clip.z || o.pos.y < o.clip.y || o.pos.y > o.clip.w) discard;
  float4 t = tex.SampleLevel(smooth_, lerp(o.uv.xy, o.uv.zw, o.p / o.size.xy), 0.0);
  float c, k = o.size.z;
  if (o.shape.w == 2.0) {
    c = shadow(o);
  } else {
    c = coverage(o.p * k, o.size.xy * k, o.shape.x * k);
    if (o.shape.y > 0.0) {
      float b = o.shape.y * k;
      c -= coverage(o.p * k - b, o.size.xy * k - 2.0 * b, max(o.shape.x * k - b, 0.0));
    }
  }
  float4 color = o.color * c;
  if (o.shape.w == 1.0) color *= t;
  return color;
}

struct Point {
  float4 at : SV_Position;
  float3 facing : A;
  float4 color : B;
};

Point meshVertex(float3 position : POSITION, float3 normal : NORMAL, float4 color : COLOR) {
  Point o;
  o.facing = mul(world, float4(normal, 0.0)).xyz;
  o.color = color;
  o.at = mul(view, float4(position, 1.0));
  return o;
}

float4 meshPixel(Point o) : SV_Target {
  float lit = 0.35 + 0.65 * max(dot(normalize(o.facing), float3(0.37139067, 0.7427813, 0.55708601)), 0.0);
  return float4(o.color.rgb * lit * o.color.a, o.color.a);
}
`

const (
	formatRGBA8   = 28
	formatRGBA32  = 2
	formatRGB32   = 6
	formatUint32  = 42
	formatDepth32 = 40

	bindVertex, bindIndex, bindConstant, bindShader, bindTarget, bindDepth = 1, 2, 4, 8, 0x20, 0x40
)

// d3d draws in a window with Direct3D 11.
type d3d struct {
	canvas  uintptr // the window
	dev     *object
	ctx     *object
	chain   *object // IDXGISwapChain
	back    *object // its render target view
	w, h    int
	depthOn *object // states
	depthNo *object
	blend   *object
	raster  *object
	sampler *object

	quadV, quadP, quadIn *object
	meshV, meshP, meshIn *object
	target, place        *object // constants
	quads                *object // instances
	room                 int     // for so many

	layers   []d3dLayer
	textures gpu.Cache[d3dTexture]
	shapes   gpu.Cache[d3dShape]
	blank    d3dTexture
}

type d3dTexture struct{ tex, view *object }

func (t d3dTexture) free() { t.view.release(); t.tex.release() }

type d3dLayer struct {
	w, h          int
	picture       d3dTexture
	target        *object
	depth, depthV *object
}

func (l *d3dLayer) free() {
	l.target.release()
	l.depthV.release()
	l.depth.release()
	l.picture.view.release()
	l.picture.tex.release()
	*l = d3dLayer{}
}

type d3dShape struct{ vertices, indices *object }

func (s d3dShape) free() { s.vertices.release(); s.indices.release() }

// newD3D starts Direct3D on a window.
func newD3D(canvas uintptr) (*d3d, error) {
	d := &d3d{canvas: canvas}
	if err := d.start(); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

func (d *d3d) start() error {
	if err := createDevice.Find(); err != nil {
		return err
	}
	if err := compile.Find(); err != nil {
		return err
	}
	d.w, d.h = clientSize(d.canvas)
	type chainDesc struct {
		w, h, hzNum, hzDen, format, scanline, scaling uint32
		samples, quality, usage, buffers              uint32
		window                                        uintptr
		windowed                                      int32
		effect, flags                                 uint32
	}
	desc := &chainDesc{
		w: uint32(d.w), h: uint32(d.h), format: formatRGBA8, samples: 1, usage: 0x20, buffers: 2, window: d.canvas, windowed: 1,
		effect: 4, // flip, discarding
	}
	const hardware, warp, sdk = 1, 5, 7
	var err error
	// On a card; or else on the processor, which Windows is quick at. Before
	// Windows 10, windows were not flipped but copied to.
	for _, try := range [][2]uint32{{hardware, 4}, {hardware, 0}, {warp, 4}, {warp, 0}} {
		desc.effect = try[1]
		desc.buffers = 1 + try[1]/4
		r, _, _ := createDevice.Call(0, uintptr(try[0]), 0, 0, 0, 0, sdk, uintptr(unsafe.Pointer(desc)),
			uintptr(unsafe.Pointer(&d.chain)), uintptr(unsafe.Pointer(&d.dev)), 0, uintptr(unsafe.Pointer(&d.ctx)))
		if err = result("starting Direct3D 11", r); err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	if err := d.programs(); err != nil {
		return err
	}
	return d.states()
}

// Methods of ID3D11Device.
const (
	devBuffer, devTexture2D, devShaderView, devTargetView, devDepthView, devInputLayout = 3, 5, 7, 9, 10, 11
	devVertexShader, devPixelShader, devBlend, devDepth, devRaster, devSampler          = 12, 15, 20, 21, 22, 23
)

// Methods of ID3D11DeviceContext.
const (
	ctxVSConstants, ctxPSTextures, ctxPSShader, ctxPSSamplers, ctxVSShader, ctxDrawIndexed = 7, 8, 9, 10, 11, 12
	ctxMap, ctxUnmap, ctxInputLayout, ctxVertexBuffers, ctxIndexBuffer, ctxDrawInstanced   = 14, 15, 17, 18, 19, 21
	ctxTopology, ctxTargets, ctxBlend, ctxDepth, ctxRaster, ctxViewports, ctxUpdate        = 24, 33, 35, 36, 43, 44, 48
	ctxClearTarget, ctxClearDepth, ctxClearState, ctxCopy                                  = 50, 53, 110, 47
)

type inputElement struct {
	name                                      *byte
	index, format, slot, offset, class, steps uint32
}

func (d *d3d) programs() error {
	build := func(entry, target string) (*object, error) {
		src, e, t := []byte(hlsl), append([]byte(entry), 0), append([]byte(target), 0)
		var code, msg *object
		r, _, _ := compile.Call(uintptr(unsafe.Pointer(&src[0])), uintptr(len(src)), 0, 0, 0,
			uintptr(unsafe.Pointer(&e[0])), uintptr(unsafe.Pointer(&t[0])), 0, 0, uintptr(unsafe.Pointer(&code)), uintptr(unsafe.Pointer(&msg)))
		if err := result("compiling "+entry, r); err != nil {
			if msg != nil {
				err = errors.New(err.Error() + ": " + string(blob(msg)))
				msg.release()
			}
			return nil, err
		}
		msg.release()
		return code, nil
	}
	for _, p := range []struct {
		entry, target string
		method        int
		to, layout    **object
		in            []inputElement
	}{
		{"quadVertex", "vs_4_0", devVertexShader, &d.quadV, &d.quadIn, func() (in []inputElement) {
			for i := range uint32(6) {
				in = append(in, inputElement{&[]byte("Q\x00")[0], i, formatRGBA32, 0, i * 16, 1, 1})
			}
			return in
		}()},
		{"quadPixel", "ps_4_0", devPixelShader, &d.quadP, nil, nil},
		{"meshVertex", "vs_4_0", devVertexShader, &d.meshV, &d.meshIn, []inputElement{
			{&[]byte("POSITION\x00")[0], 0, formatRGB32, 0, 0, 0, 0}, {&[]byte("NORMAL\x00")[0], 0, formatRGB32, 0, 12, 0, 0},
			{&[]byte("COLOR\x00")[0], 0, formatRGBA32, 0, 24, 0, 0},
		}},
		{"meshPixel", "ps_4_0", devPixelShader, &d.meshP, nil, nil},
	} {
		code, err := build(p.entry, p.target)
		if err != nil {
			return err
		}
		b := blob(code)
		err = d.dev.try("loading "+p.entry, p.method, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, uintptr(unsafe.Pointer(p.to)))
		if err == nil && p.layout != nil {
			err = d.dev.try("describing "+p.entry, devInputLayout, uintptr(unsafe.Pointer(&p.in[0])), uintptr(len(p.in)),
				uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(p.layout)))
		}
		code.release()
		if err != nil {
			return err
		}
	}
	return nil
}

// blob returns what an ID3DBlob holds, for as long as it is there.
func blob(o *object) []byte {
	p := o.call(3)
	return unsafe.Slice(*(**byte)(unsafe.Pointer(&p)), o.call(4))
}

func (d *d3d) states() error {
	type targetBlend struct{ on, src, dst, op, srcA, dstA, opA, mask uint32 }
	blend := &struct {
		coverage, independent int32
		targets               [8]targetBlend
	}{}
	blend.targets[0] = targetBlend{1, 2, 6, 1, 2, 6, 1, 15} // one, one minus source alpha
	type depthDesc struct {
		on              int32
		write, compare  uint32
		stencil         int32
		masks           uint32
		front, backFace [4]uint32
	}
	face := [4]uint32{1, 1, 1, 8}
	deep, flat := &depthDesc{1, 1, 2, 0, 0xffff, face, face}, &depthDesc{0, 0, 8, 0, 0xffff, face, face}
	raster := &struct {
		fill, cull uint32
		ccw, bias  int32
		clamp      float32
		slope      float32
		clip       int32
		rest       [3]int32
	}{fill: 3, cull: 1, clip: 1}
	sampler := &struct {
		filter, u, v, w     uint32
		bias                float32
		anisotropy, compare uint32
		border              [4]float32
		least, most         float32
	}{filter: 0x15, u: 3, v: 3, w: 3, anisotropy: 1, compare: 1, most: 1e30}
	for _, err := range []error{
		d.dev.try("blending", devBlend, uintptr(unsafe.Pointer(blend)), uintptr(unsafe.Pointer(&d.blend))),
		d.dev.try("a depth state", devDepth, uintptr(unsafe.Pointer(deep)), uintptr(unsafe.Pointer(&d.depthOn))),
		d.dev.try("a depth state", devDepth, uintptr(unsafe.Pointer(flat)), uintptr(unsafe.Pointer(&d.depthNo))),
		d.dev.try("a rasterizer", devRaster, uintptr(unsafe.Pointer(raster)), uintptr(unsafe.Pointer(&d.raster))),
		d.dev.try("a sampler", devSampler, uintptr(unsafe.Pointer(sampler)), uintptr(unsafe.Pointer(&d.sampler))),
	} {
		if err != nil {
			return err
		}
	}
	var err error
	if d.target, err = d.buffer(16, bindConstant, nil, false); err != nil {
		return err
	}
	if d.place, err = d.buffer(128, bindConstant, nil, false); err != nil {
		return err
	}
	d.blank, err = d.texture(1, 1, []byte{0, 0, 0, 0}, bindShader)
	return err
}

// buffer makes a buffer with data in it, or if dynamic one to be filled for
// each frame.
func (d *d3d) buffer(size int, bind uint32, data unsafe.Pointer, dynamic bool) (*object, error) {
	desc := &struct{ size, usage, bind, cpu, misc, stride uint32 }{size: uint32(size), bind: bind}
	if dynamic {
		desc.usage, desc.cpu = 2, 0x10000
	}
	var init unsafe.Pointer
	if data != nil {
		init = unsafe.Pointer(&struct {
			p          unsafe.Pointer
			row, slice uint32
		}{p: data})
	}
	out := new(*object)
	err := d.dev.try("making a buffer", devBuffer, uintptr(unsafe.Pointer(desc)), uintptr(init), uintptr(unsafe.Pointer(out)))
	return *out, err
}

type textureDesc struct{ w, h, mips, count, format, samples, quality, usage, bind, cpu, misc uint32 }

func (d *d3d) texture(w, h int, pix []byte, bind uint32) (t d3dTexture, err error) {
	desc := &textureDesc{w: uint32(w), h: uint32(h), mips: 1, count: 1, format: formatRGBA8, samples: 1, bind: bind}
	var init unsafe.Pointer
	if pix != nil {
		init = unsafe.Pointer(&struct {
			p          unsafe.Pointer
			row, slice uint32
		}{unsafe.Pointer(&pix[0]), uint32(w * 4), 0})
	}
	tex, view := new(*object), new(*object)
	if err := d.dev.try("making a texture", devTexture2D, uintptr(unsafe.Pointer(desc)), uintptr(init), uintptr(unsafe.Pointer(tex))); err != nil {
		return t, err
	}
	t.tex = *tex
	if err := d.dev.try("making a view", devShaderView, uintptr(unsafe.Pointer(t.tex)), 0, uintptr(unsafe.Pointer(view))); err != nil {
		t.free()
		return d3dTexture{}, err
	}
	t.view = *view
	return t, nil
}

// fit makes a layer suit a pass.
func (d *d3d) fit(l *d3dLayer, p *gpu.Pass) error {
	if l.w != p.W || l.h != p.H {
		l.free()
		var err error
		if l.picture, err = d.texture(p.W, p.H, nil, bindShader|bindTarget); err != nil {
			return err
		}
		if err := d.dev.try("making a target", devTargetView, uintptr(unsafe.Pointer(l.picture.tex)), 0, uintptr(unsafe.Pointer(&l.target))); err != nil {
			return err
		}
		l.w, l.h = p.W, p.H
	}
	if len(p.Models) > 0 && l.depth == nil {
		desc := &textureDesc{w: uint32(p.W), h: uint32(p.H), mips: 1, count: 1, format: formatDepth32, samples: 1, bind: bindDepth}
		if err := d.dev.try("making a depth buffer", devTexture2D, uintptr(unsafe.Pointer(desc)), 0, uintptr(unsafe.Pointer(&l.depth))); err != nil {
			return err
		}
		return d.dev.try("making a depth buffer", devDepthView, uintptr(unsafe.Pointer(l.depth)), 0, uintptr(unsafe.Pointer(&l.depthV)))
	}
	return nil
}

// screen makes the window's own target as large as the frame.
func (d *d3d) screen(w, h int) error {
	if d.back != nil && w == d.w && h == d.h {
		return nil
	}
	const getBuffer, resizeBuffers = 9, 13
	d.ctx.call(ctxTargets, 0, 0, 0)
	d.back.release()
	d.back = nil
	if err := d.chain.try("resizing", resizeBuffers, 0, uintptr(w), uintptr(h), 0, 0); err != nil {
		return err
	}
	d.w, d.h = w, h
	tex := new(*object)
	if err := d.chain.try("getting the window's buffer", getBuffer, 0, uintptr(unsafe.Pointer(&iidTexture2D)), uintptr(unsafe.Pointer(tex))); err != nil {
		return err
	}
	defer (*tex).release()
	return d.dev.try("making a target", devTargetView, uintptr(unsafe.Pointer(*tex)), 0, uintptr(unsafe.Pointer(&d.back)))
}

// Draw implements gpu.Backend.
func (d *d3d) Draw(f *gpu.Frame) error {
	w, h := f.Size()
	if err := d.screen(w, h); err != nil {
		return err
	}
	if err := d.draw(f, d.back); err != nil {
		return err
	}
	const present, occluded = 8, 0x087A0001
	r := d.chain.call(present, 0, 0)
	if uint32(r) == occluded {
		return nil
	}
	return result("showing a frame", r)
}

// draw draws f, its last pass into the given target.
func (d *d3d) draw(f *gpu.Frame, screen *object) error {
	ctx := d.ctx
	if n := len(f.Quads); n > 0 {
		if n > d.room {
			d.quads.release()
			d.quads = nil
			d.room = max(n*3/2, 512)
			var err error
			if d.quads, err = d.buffer(d.room*gpu.QuadSize, bindVertex, nil, true); err != nil {
				d.room = 0
				return err
			}
		}
		m := new(struct {
			p          unsafe.Pointer
			row, depth uint32
		})
		const discard = 4
		if err := ctx.try("filling a buffer", ctxMap, uintptr(unsafe.Pointer(d.quads)), 0, discard, 0, uintptr(unsafe.Pointer(m))); err != nil {
			return err
		}
		copy(unsafe.Slice((*gpu.Quad)(m.p), n), f.Quads)
		ctx.call(ctxUnmap, uintptr(unsafe.Pointer(d.quads)), 0)
	}
	for len(d.layers) < len(f.Passes)-1 {
		d.layers = append(d.layers, d3dLayer{})
	}

	constants := &[2]*object{d.target, d.place}
	ctx.call(ctxVSConstants, 0, 2, uintptr(unsafe.Pointer(constants)))
	ctx.call(ctxPSSamplers, 0, 1, uintptr(unsafe.Pointer(&d.sampler)))
	ctx.call(ctxBlend, uintptr(unsafe.Pointer(d.blend)), 0, 0xffffffff)
	ctx.call(ctxRaster, uintptr(unsafe.Pointer(d.raster)))
	for i := range f.Passes {
		p := &f.Passes[i]
		to, depth := screen, (*object)(nil)
		if i < len(f.Passes)-1 {
			l := &d.layers[i]
			if err := d.fit(l, p); err != nil {
				return err
			}
			to, depth = l.target, l.depthV
		}
		none := new(*object)
		ctx.call(ctxPSTextures, 0, 1, uintptr(unsafe.Pointer(none))) // what is drawn into cannot be drawn
		if len(p.Models) == 0 {
			depth = nil
		}
		target := &[1]*object{to}
		ctx.call(ctxTargets, 1, uintptr(unsafe.Pointer(target)), uintptr(unsafe.Pointer(depth)))
		ctx.call(ctxClearTarget, uintptr(unsafe.Pointer(to)), uintptr(unsafe.Pointer(&p.Clear)))
		view := &[6]float32{0, 0, float32(p.W), float32(p.H), 0, 1}
		ctx.call(ctxViewports, 1, uintptr(unsafe.Pointer(view)))
		if len(p.Models) > 0 {
			if err := d.models(p.Models, depth); err != nil {
				return err
			}
			continue
		}
		if len(p.Draws) == 0 {
			continue
		}
		size := &[4]float32{float32(p.W), float32(p.H)}
		ctx.call(ctxUpdate, uintptr(unsafe.Pointer(d.target)), 0, 0, uintptr(unsafe.Pointer(size)), 0, 0)
		ctx.call(ctxDepth, uintptr(unsafe.Pointer(d.depthNo)), 0)
		ctx.call(ctxInputLayout, uintptr(unsafe.Pointer(d.quadIn)))
		ctx.call(ctxTopology, 5) // a strip of triangles
		stride, offset := new(uint32), new(uint32)
		*stride = gpu.QuadSize
		ctx.call(ctxVertexBuffers, 0, 1, uintptr(unsafe.Pointer(&d.quads)), uintptr(unsafe.Pointer(stride)), uintptr(unsafe.Pointer(offset)))
		ctx.call(ctxVSShader, uintptr(unsafe.Pointer(d.quadV)), 0, 0)
		ctx.call(ctxPSShader, uintptr(unsafe.Pointer(d.quadP)), 0, 0)
		for _, q := range p.Draws {
			if q.Count == 0 {
				continue
			}
			t := d.blank
			switch {
			case q.Tex != nil:
				var err error
				if t, err = d.textures.Get(q.Tex.ID, q.Tex.Version, func() (d3dTexture, error) {
					return d.texture(q.Tex.W, q.Tex.H, q.Tex.Pix, bindShader)
				}, d3dTexture.free); err != nil {
					return err
				}
			case q.Layer > 0:
				t = d.layers[q.Layer-1].picture
			}
			views := &[1]*object{t.view}
			ctx.call(ctxPSTextures, 0, 1, uintptr(unsafe.Pointer(views)))
			ctx.call(ctxDrawInstanced, 4, uintptr(q.Count), 0, uintptr(q.First))
		}
	}
	d.textures.EndFrame(d3dTexture.free)
	d.shapes.EndFrame(d3dShape.free)
	return nil
}

func (d *d3d) models(models []gpu.Model, depth *object) error {
	ctx := d.ctx
	// ClearDepthStencilView takes a float.
	const clearDepth = 1
	callFloats(ctx.methods[ctxClearDepth], 3, []float32{1}, false, uintptr(unsafe.Pointer(ctx)), uintptr(unsafe.Pointer(depth)), clearDepth, 0)
	ctx.call(ctxDepth, uintptr(unsafe.Pointer(d.depthOn)), 0)
	ctx.call(ctxInputLayout, uintptr(unsafe.Pointer(d.meshIn)))
	ctx.call(ctxTopology, 4) // triangles
	ctx.call(ctxVSShader, uintptr(unsafe.Pointer(d.meshV)), 0, 0)
	ctx.call(ctxPSShader, uintptr(unsafe.Pointer(d.meshP)), 0, 0)
	for i := range models {
		m := &models[i]
		if len(m.Mesh.Vertices) == 0 || len(m.Mesh.Indices) == 0 {
			continue
		}
		s, err := d.shapes.Get(m.Mesh.ID, 0, func() (s d3dShape, err error) {
			if s.vertices, err = d.buffer(len(m.Mesh.Vertices)*gpu.VertexSize, bindVertex, unsafe.Pointer(&m.Mesh.Vertices[0]), false); err != nil {
				return s, err
			}
			s.indices, err = d.buffer(len(m.Mesh.Indices)*4, bindIndex, unsafe.Pointer(&m.Mesh.Indices[0]), false)
			return s, err
		}, d3dShape.free)
		if err != nil {
			return err
		}
		place := &[2]gpu.Mat4{m.View, m.World}
		ctx.call(ctxUpdate, uintptr(unsafe.Pointer(d.place)), 0, 0, uintptr(unsafe.Pointer(place)), 0, 0)
		buffers, stride, offset := &[1]*object{s.vertices}, new(uint32), new(uint32)
		*stride = gpu.VertexSize
		ctx.call(ctxVertexBuffers, 0, 1, uintptr(unsafe.Pointer(buffers)), uintptr(unsafe.Pointer(stride)), uintptr(unsafe.Pointer(offset)))
		ctx.call(ctxIndexBuffer, uintptr(unsafe.Pointer(s.indices)), formatUint32, 0)
		ctx.call(ctxDrawIndexed, uintptr(len(m.Mesh.Indices)), 0, 0)
	}
	return nil
}

// Close implements gpu.Backend.
func (d *d3d) Close() {
	d.textures.Clear(d3dTexture.free)
	d.shapes.Clear(d3dShape.free)
	for i := range d.layers {
		d.layers[i].free()
	}
	d.blank.free()
	if d.ctx != nil {
		d.ctx.call(ctxClearState)
	}
	for _, o := range []*object{
		d.quads, d.target, d.place, d.quadV, d.quadP, d.quadIn, d.meshV, d.meshP, d.meshIn,
		d.depthOn, d.depthNo, d.blend, d.raster, d.sampler, d.back, d.chain, d.ctx, d.dev,
	} {
		o.release()
	}
	*d = d3d{canvas: d.canvas}
	destroyWindow.Call(d.canvas)
}
