//go:build windows || (cgo && desktop && ((linux && !android) || (darwin && !ios)))

// Package opengl draws gpu.Frames with OpenGL 3.3, or OpenGL ES 3.0. The
// platform provides the context, which has to be current in every call.
package opengl

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/ffi"
	"ella.to/microui/renderer/internal/gpu/shaders"
)

// From the OpenGL headers.
const (
	glNoError                = 0
	glTriangles              = 4
	glTriangleStrip          = 5
	glOne                    = 1
	glOneMinusSrcAlpha       = 0x0303
	glLess                   = 0x0201
	glCullFace               = 0x0B44
	glDepthTest              = 0x0B71
	glStencilTest            = 0x0B90
	glBlend                  = 0x0BE2
	glScissorTest            = 0x0C11
	glUnpackAlignment        = 0x0CF5
	glTexture2D              = 0x0DE1
	glUnsignedByte           = 0x1401
	glUnsignedInt            = 0x1405
	glFloat                  = 0x1406
	glColor                  = 0x1800
	glDepth                  = 0x1801
	glRGBA                   = 0x1908
	glVersion                = 0x1F02
	glLinear                 = 0x2601
	glTextureMagFilter       = 0x2800
	glTextureMinFilter       = 0x2801
	glTextureWrapS           = 0x2802
	glTextureWrapT           = 0x2803
	glRGBA8                  = 0x8058
	glClampToEdge            = 0x812F
	glDepthComponent24       = 0x81A6
	glTexture0               = 0x84C0
	glArrayBuffer            = 0x8892
	glElementArrayBuffer     = 0x8893
	glStreamDraw             = 0x88E0
	glStaticDraw             = 0x88E4
	glFragmentShader         = 0x8B30
	glVertexShader           = 0x8B31
	glCompileStatus          = 0x8B81
	glLinkStatus             = 0x8B82
	glDrawFramebufferBinding = 0x8CA6
	glFramebufferComplete    = 0x8CD5
	glColorAttachment0       = 0x8CE0
	glDepthAttachment        = 0x8D00
	glFramebuffer            = 0x8D40
	glRenderbuffer           = 0x8D41
)

// functions are the parts of OpenGL that are used.
type functions struct {
	ActiveTexture, AttachShader, BindBuffer, BindFramebuffer, BindRenderbuffer,
	BindTexture, BindVertexArray, BlendFunc, BufferData, CheckFramebufferStatus,
	ClearBufferfv, CompileShader, CreateProgram, CreateShader, DeleteBuffers,
	DeleteFramebuffers, DeleteProgram, DeleteRenderbuffers, DeleteShader,
	DeleteTextures, DeleteVertexArrays, DepthFunc, DepthMask, Disable, DrawArraysInstanced,
	DrawElements, Enable, EnableVertexAttribArray, FramebufferRenderbuffer,
	FramebufferTexture2D, GenBuffers, GenFramebuffers, GenRenderbuffers,
	GenTextures, GenVertexArrays, GetError, GetIntegerv, GetProgramInfoLog,
	GetProgramiv, GetShaderInfoLog, GetShaderiv, GetString, GetUniformLocation,
	LinkProgram, PixelStorei, RenderbufferStorage, ShaderSource, TexImage2D,
	TexParameteri, Uniform4fv, UniformMatrix4fv, UseProgram, VertexAttribDivisor,
	VertexAttribPointer, Viewport uintptr
}

// load finds the functions with lookup.
func (f *functions) load(lookup func(name string) uintptr) error {
	for _, e := range []struct {
		to   *uintptr
		name string
	}{
		{&f.ActiveTexture, "ActiveTexture"}, {&f.AttachShader, "AttachShader"}, {&f.BindBuffer, "BindBuffer"},
		{&f.BindFramebuffer, "BindFramebuffer"}, {&f.BindRenderbuffer, "BindRenderbuffer"}, {&f.BindTexture, "BindTexture"},
		{&f.BindVertexArray, "BindVertexArray"}, {&f.BlendFunc, "BlendFunc"}, {&f.BufferData, "BufferData"},
		{&f.CheckFramebufferStatus, "CheckFramebufferStatus"}, {&f.ClearBufferfv, "ClearBufferfv"},
		{&f.CompileShader, "CompileShader"}, {&f.CreateProgram, "CreateProgram"}, {&f.CreateShader, "CreateShader"},
		{&f.DeleteBuffers, "DeleteBuffers"}, {&f.DeleteFramebuffers, "DeleteFramebuffers"}, {&f.DeleteProgram, "DeleteProgram"},
		{&f.DeleteRenderbuffers, "DeleteRenderbuffers"}, {&f.DeleteShader, "DeleteShader"}, {&f.DeleteTextures, "DeleteTextures"},
		{&f.DeleteVertexArrays, "DeleteVertexArrays"}, {&f.DepthFunc, "DepthFunc"}, {&f.DepthMask, "DepthMask"},
		{&f.Disable, "Disable"}, {&f.DrawArraysInstanced, "DrawArraysInstanced"}, {&f.DrawElements, "DrawElements"},
		{&f.Enable, "Enable"}, {&f.EnableVertexAttribArray, "EnableVertexAttribArray"},
		{&f.FramebufferRenderbuffer, "FramebufferRenderbuffer"}, {&f.FramebufferTexture2D, "FramebufferTexture2D"},
		{&f.GenBuffers, "GenBuffers"}, {&f.GenFramebuffers, "GenFramebuffers"}, {&f.GenRenderbuffers, "GenRenderbuffers"},
		{&f.GenTextures, "GenTextures"}, {&f.GenVertexArrays, "GenVertexArrays"}, {&f.GetError, "GetError"},
		{&f.GetIntegerv, "GetIntegerv"}, {&f.GetProgramInfoLog, "GetProgramInfoLog"}, {&f.GetProgramiv, "GetProgramiv"},
		{&f.GetShaderInfoLog, "GetShaderInfoLog"}, {&f.GetShaderiv, "GetShaderiv"}, {&f.GetString, "GetString"},
		{&f.GetUniformLocation, "GetUniformLocation"}, {&f.LinkProgram, "LinkProgram"}, {&f.PixelStorei, "PixelStorei"},
		{&f.RenderbufferStorage, "RenderbufferStorage"}, {&f.ShaderSource, "ShaderSource"}, {&f.TexImage2D, "TexImage2D"},
		{&f.TexParameteri, "TexParameteri"}, {&f.Uniform4fv, "Uniform4fv"}, {&f.UniformMatrix4fv, "UniformMatrix4fv"},
		{&f.UseProgram, "UseProgram"}, {&f.VertexAttribDivisor, "VertexAttribDivisor"},
		{&f.VertexAttribPointer, "VertexAttribPointer"}, {&f.Viewport, "Viewport"},
	} {
		if *e.to = lookup("gl" + e.name); *e.to == 0 {
			return fmt.Errorf("opengl: no gl%s: OpenGL 3.3 is needed", e.name)
		}
	}
	return nil
}

// Backend draws with OpenGL.
type Backend struct {
	gl      functions
	es      bool
	version string

	quads, meshes uint32 // programs
	target        uintptr
	view, world   uintptr
	meshFlip      uintptr
	array, buffer uint32 // of the quads
	layers        []layer
	textures      gpu.Cache[uint32]
	shapes        gpu.Cache[shape]
}

// layer is the picture a Pass makes.
type layer struct {
	w, h            int
	fbo, tex, depth uint32
}

// shape is a Mesh in the card's memory.
type shape struct{ array, vertices, indices uint32 }

// New returns a backend for the current context. lookup finds OpenGL's
// functions.
func New(lookup func(name string) uintptr) (*Backend, error) {
	b := &Backend{}
	gl := &b.gl
	if err := gl.load(lookup); err != nil {
		return nil, err
	}
	b.version = goString(ffi.Call(gl.GetString, glVersion))
	b.es = strings.HasPrefix(b.version, "OpenGL ES")

	head := "#version 330 core\n"
	if b.es {
		head = "#version 300 es\nprecision highp float;\nprecision highp int;\nprecision highp sampler2D;\n"
	}
	head += "#define VARY(n)\n"
	var err error
	if b.quads, err = b.program(
		head+"#define VERTEX gl_VertexID\nuniform vec4 target;\n"+shaders.QuadVert,
		head+"uniform sampler2D tex;\n"+shaders.QuadFrag); err != nil {
		return nil, err
	}
	// OpenGL's depth goes from -1 to 1. What it draws into a texture is upside
	// down, unless turned over.
	if b.meshes, err = b.program(
		head+"uniform mat4 view, world;\nuniform vec4 place;\n#define PLACE(p) vec4(p.x, p.y * place.x, p.z * 2.0 - p.w, p.w)\n"+shaders.MeshVert,
		head+shaders.MeshFrag); err != nil {
		return nil, err
	}
	b.target = b.uniform(b.quads, "target")
	b.view, b.world = b.uniform(b.meshes, "view"), b.uniform(b.meshes, "world")
	b.meshFlip = b.uniform(b.meshes, "place")

	b.array = gen(gl.GenVertexArrays)
	b.buffer = gen(gl.GenBuffers)
	ffi.Call(gl.BindVertexArray, uintptr(b.array))
	for i := range uintptr(6) {
		ffi.Call(gl.EnableVertexAttribArray, i)
		ffi.Call(gl.VertexAttribDivisor, i, 1)
	}
	return b, b.err("setting up")
}

// Version returns what the driver calls its version.
func (b *Backend) Version() string { return b.version }

func goString(p uintptr) string {
	if p == 0 {
		return ""
	}
	// It is C's memory, which Go's vet cannot know.
	s := *(**byte)(unsafe.Pointer(&p))
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(s), n)) != 0 {
		n++
	}
	return strings.Clone(unsafe.String(s, n))
}

// gen makes one object with one of the glGen functions.
func gen(fn uintptr) uint32 {
	id := new(uint32)
	ffi.Call(fn, 1, uintptr(unsafe.Pointer(id)))
	return *id
}

// del deletes one with one of the glDelete functions.
func del(fn uintptr, id uint32) {
	if id != 0 {
		p := &id
		ffi.Call(fn, 1, uintptr(unsafe.Pointer(p)))
	}
}

// err returns the first error there has been, if any.
func (b *Backend) err(doing string) error {
	if e := ffi.Call(b.gl.GetError) & 0xffff; e != glNoError {
		for range 16 { // there may be more
			if ffi.Call(b.gl.GetError)&0xffff == glNoError {
				break
			}
		}
		return fmt.Errorf("opengl: error %#x %s", e, doing)
	}
	return nil
}

func (b *Backend) uniform(program uint32, name string) uintptr {
	s := append([]byte(name), 0)
	return ffi.Call(b.gl.GetUniformLocation, uintptr(program), uintptr(unsafe.Pointer(&s[0])))
}

func (b *Backend) program(vert, frag string) (uint32, error) {
	gl := &b.gl
	p := uint32(ffi.Call(gl.CreateProgram))
	for _, s := range []struct {
		kind uintptr
		text string
	}{{glVertexShader, vert}, {glFragmentShader, frag}} {
		sh := ffi.Call(gl.CreateShader, s.kind) & 0xffffffff
		text := append([]byte(s.text), 0)
		ptr := new(unsafe.Pointer)
		*ptr = unsafe.Pointer(&text[0])
		ffi.Call(gl.ShaderSource, sh, 1, uintptr(unsafe.Pointer(ptr)), 0)
		ffi.Call(gl.CompileShader, sh)
		if msg, ok := b.check(sh, gl.GetShaderiv, gl.GetShaderInfoLog, glCompileStatus); !ok {
			return 0, errors.New("opengl: cannot compile a shader: " + msg)
		}
		ffi.Call(gl.AttachShader, uintptr(p), sh)
		ffi.Call(gl.DeleteShader, sh) // once the program is
	}
	ffi.Call(gl.LinkProgram, uintptr(p))
	if msg, ok := b.check(uintptr(p), gl.GetProgramiv, gl.GetProgramInfoLog, glLinkStatus); !ok {
		return 0, errors.New("opengl: cannot link a program: " + msg)
	}
	return p, nil
}

func (b *Backend) check(id, status, log, what uintptr) (msg string, ok bool) {
	v := new(int32)
	ffi.Call(status, id, what, uintptr(unsafe.Pointer(v)))
	if *v != 0 {
		return "", true
	}
	buf := make([]byte, 2048)
	n := new(int32)
	ffi.Call(log, id, uintptr(len(buf)), uintptr(unsafe.Pointer(n)), uintptr(unsafe.Pointer(&buf[0])))
	return string(buf[:min(max(int(*n), 0), len(buf))]), false
}

// Draw draws f into the framebuffer that is bound.
func (b *Backend) Draw(f *gpu.Frame) error {
	gl := &b.gl
	screen := new(int32)
	ffi.Call(gl.GetIntegerv, glDrawFramebufferBinding, uintptr(unsafe.Pointer(screen)))

	ffi.Call(gl.Disable, glCullFace)
	ffi.Call(gl.Disable, glScissorTest)
	ffi.Call(gl.Disable, glStencilTest)
	ffi.Call(gl.Enable, glBlend)
	ffi.Call(gl.BlendFunc, glOne, glOneMinusSrcAlpha)
	ffi.Call(gl.ActiveTexture, glTexture0)
	if len(f.Quads) > 0 {
		ffi.Call(gl.BindBuffer, glArrayBuffer, uintptr(b.buffer))
		ffi.Call(gl.BufferData, glArrayBuffer, uintptr(len(f.Quads)*gpu.QuadSize), uintptr(unsafe.Pointer(&f.Quads[0])), glStreamDraw)
	}

	for len(b.layers) < len(f.Passes)-1 {
		b.layers = append(b.layers, layer{})
	}
	for i := range f.Passes {
		p := &f.Passes[i]
		flip := float32(1)
		if i < len(f.Passes)-1 {
			flip = -1
			if err := b.layer(&b.layers[i], p); err != nil {
				return err
			}
		} else {
			ffi.Call(gl.BindFramebuffer, glFramebuffer, uintptr(uint32(*screen)))
		}
		ffi.Call(gl.Viewport, 0, 0, uintptr(p.W), uintptr(p.H))
		ffi.Call(gl.ClearBufferfv, glColor, 0, uintptr(unsafe.Pointer(&p.Clear)))
		if len(p.Models) > 0 {
			if err := b.models(p.Models, flip); err != nil {
				return err
			}
		}
		if len(p.Draws) == 0 {
			continue
		}
		ffi.Call(gl.UseProgram, uintptr(b.quads))
		target := &[4]float32{float32(p.W), float32(p.H), flip, 0}
		ffi.Call(gl.Uniform4fv, b.target, 1, uintptr(unsafe.Pointer(target)))
		ffi.Call(gl.BindVertexArray, uintptr(b.array))
		ffi.Call(gl.BindBuffer, glArrayBuffer, uintptr(b.buffer))
		for _, d := range p.Draws {
			if d.Count == 0 {
				continue
			}
			var tex uint32
			switch {
			case d.Tex != nil:
				var err error
				tex, err = b.textures.Get(d.Tex.ID, d.Tex.Version, func() (uint32, error) {
					return b.texture(d.Tex.W, d.Tex.H, d.Tex.Pix), nil
				}, b.freeTexture)
				if err != nil {
					return err
				}
			case d.Layer > 0:
				tex = b.layers[d.Layer-1].tex
			}
			ffi.Call(gl.BindTexture, glTexture2D, uintptr(tex))
			// Before OpenGL 4.2, instances always begin with the first.
			for i := range uintptr(6) {
				ffi.Call(gl.VertexAttribPointer, i, 4, glFloat, 0, gpu.QuadSize, uintptr(d.First)*gpu.QuadSize+i*16)
			}
			ffi.Call(gl.DrawArraysInstanced, glTriangleStrip, 0, 4, uintptr(d.Count))
		}
	}
	b.textures.EndFrame(b.freeTexture)
	b.shapes.EndFrame(b.freeShape)
	return b.err("drawing")
}

// texture makes a texture, empty if pix is nil, and leaves it bound.
func (b *Backend) texture(w, h int, pix []byte) uint32 {
	gl := &b.gl
	t := gen(gl.GenTextures)
	ffi.Call(gl.BindTexture, glTexture2D, uintptr(t))
	for _, p := range [][2]uintptr{{glTextureMinFilter, glLinear}, {glTextureMagFilter, glLinear}, {glTextureWrapS, glClampToEdge}, {glTextureWrapT, glClampToEdge}} {
		ffi.Call(gl.TexParameteri, glTexture2D, p[0], p[1])
	}
	ffi.Call(gl.PixelStorei, glUnpackAlignment, 4)
	ffi.Call(gl.TexImage2D, glTexture2D, 0, glRGBA8, uintptr(w), uintptr(h), 0, glRGBA, glUnsignedByte, uintptr(unsafe.Pointer(unsafe.SliceData(pix))))
	return t
}

func (b *Backend) freeTexture(t uint32) { del(b.gl.DeleteTextures, t) }

// layer binds l's framebuffer, made to fit p.
func (b *Backend) layer(l *layer, p *gpu.Pass) error {
	gl := &b.gl
	if l.w != p.W || l.h != p.H {
		b.freeLayer(l)
		l.w, l.h = p.W, p.H
		l.tex = b.texture(p.W, p.H, nil)
		l.fbo = gen(gl.GenFramebuffers)
		ffi.Call(gl.BindFramebuffer, glFramebuffer, uintptr(l.fbo))
		ffi.Call(gl.FramebufferTexture2D, glFramebuffer, glColorAttachment0, glTexture2D, uintptr(l.tex), 0)
	}
	ffi.Call(gl.BindFramebuffer, glFramebuffer, uintptr(l.fbo))
	if len(p.Models) > 0 && l.depth == 0 {
		l.depth = gen(gl.GenRenderbuffers)
		ffi.Call(gl.BindRenderbuffer, glRenderbuffer, uintptr(l.depth))
		ffi.Call(gl.RenderbufferStorage, glRenderbuffer, glDepthComponent24, uintptr(p.W), uintptr(p.H))
		ffi.Call(gl.FramebufferRenderbuffer, glFramebuffer, glDepthAttachment, glRenderbuffer, uintptr(l.depth))
	}
	if s := ffi.Call(gl.CheckFramebufferStatus, glFramebuffer) & 0xffff; s != glFramebufferComplete {
		return fmt.Errorf("opengl: cannot draw into a texture of %d by %d: %#x", p.W, p.H, s)
	}
	return nil
}

func (b *Backend) freeLayer(l *layer) {
	del(b.gl.DeleteFramebuffers, l.fbo)
	del(b.gl.DeleteTextures, l.tex)
	del(b.gl.DeleteRenderbuffers, l.depth)
	*l = layer{}
}

func (b *Backend) models(models []gpu.Model, flip float32) error {
	gl := &b.gl
	ffi.Call(gl.Enable, glDepthTest)
	ffi.Call(gl.DepthFunc, glLess)
	ffi.Call(gl.DepthMask, 1)
	far := &[1]float32{1}
	ffi.Call(gl.ClearBufferfv, glDepth, 0, uintptr(unsafe.Pointer(far)))
	ffi.Call(gl.UseProgram, uintptr(b.meshes))
	place := &[4]float32{flip}
	ffi.Call(gl.Uniform4fv, b.meshFlip, 1, uintptr(unsafe.Pointer(place)))
	for i := range models {
		m := &models[i]
		if len(m.Mesh.Indices) == 0 || len(m.Mesh.Vertices) == 0 {
			continue
		}
		s, err := b.shapes.Get(m.Mesh.ID, 0, func() (shape, error) { return b.shape(m.Mesh), nil }, b.freeShape)
		if err != nil {
			return err
		}
		ffi.Call(gl.BindVertexArray, uintptr(s.array))
		ffi.Call(gl.UniformMatrix4fv, b.view, 1, 0, uintptr(unsafe.Pointer(&m.View)))
		ffi.Call(gl.UniformMatrix4fv, b.world, 1, 0, uintptr(unsafe.Pointer(&m.World)))
		ffi.Call(gl.DrawElements, glTriangles, uintptr(len(m.Mesh.Indices)), glUnsignedInt, 0)
	}
	ffi.Call(gl.Disable, glDepthTest)
	return nil
}

func (b *Backend) shape(m *gpu.Mesh) (s shape) {
	gl := &b.gl
	s.array = gen(gl.GenVertexArrays)
	s.vertices, s.indices = gen(gl.GenBuffers), gen(gl.GenBuffers)
	ffi.Call(gl.BindVertexArray, uintptr(s.array))
	ffi.Call(gl.BindBuffer, glArrayBuffer, uintptr(s.vertices))
	ffi.Call(gl.BufferData, glArrayBuffer, uintptr(len(m.Vertices)*gpu.VertexSize), uintptr(unsafe.Pointer(&m.Vertices[0])), glStaticDraw)
	ffi.Call(gl.BindBuffer, glElementArrayBuffer, uintptr(s.indices))
	ffi.Call(gl.BufferData, glElementArrayBuffer, uintptr(len(m.Indices)*4), uintptr(unsafe.Pointer(&m.Indices[0])), glStaticDraw)
	for i, a := range [][2]uintptr{{3, 0}, {3, 12}, {4, 24}} { // how many floats, from which byte
		ffi.Call(gl.EnableVertexAttribArray, uintptr(i))
		ffi.Call(gl.VertexAttribPointer, uintptr(i), a[0], glFloat, 0, gpu.VertexSize, a[1])
	}
	return s
}

func (b *Backend) freeShape(s shape) {
	del(b.gl.DeleteVertexArrays, s.array)
	del(b.gl.DeleteBuffers, s.vertices)
	del(b.gl.DeleteBuffers, s.indices)
}

// Close frees everything.
func (b *Backend) Close() {
	b.textures.Clear(b.freeTexture)
	b.shapes.Clear(b.freeShape)
	for i := range b.layers {
		b.freeLayer(&b.layers[i])
	}
	b.layers = nil
	del(b.gl.DeleteBuffers, b.buffer)
	del(b.gl.DeleteVertexArrays, b.array)
	ffi.Call(b.gl.DeleteProgram, uintptr(b.quads))
	ffi.Call(b.gl.DeleteProgram, uintptr(b.meshes))
}
