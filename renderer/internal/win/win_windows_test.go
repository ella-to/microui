package win

import (
	"testing"
	"unsafe"

	"ella.to/microui/renderer/internal/desk/desktest"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/gputest"
	"ella.to/microui/renderer/internal/host"
)

func testCanvas(t *testing.T) uintptr {
	class := wide("STATIC")
	w, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, 0x80000000, 0, 0, gputest.W, gputest.H, 0, 0, 0, 0)
	if w == 0 {
		t.Skip("cannot make a window:", err)
	}
	return w
}

func TestDirect3D(t *testing.T) {
	d, err := newD3D(testCanvas(t))
	if err != nil {
		t.Skip(err)
	}
	defer d.Close()
	f := gputest.Frame()
	for range 3 { // the second time, everything is there already
		if err := d.Draw(f); err != nil {
			t.Fatal(err)
		}
	}

	// Again into a texture, to be copied to one that can be read.
	var l d3dLayer
	if err := d.fit(&l, &gpu.Pass{W: gputest.W, H: gputest.H}); err != nil {
		t.Fatal(err)
	}
	if err := d.draw(f, l.target); err != nil {
		t.Fatal(err)
	}
	desc := &textureDesc{w: gputest.W, h: gputest.H, mips: 1, count: 1, format: formatRGBA8, samples: 1, usage: 3, cpu: 0x20000}
	copyOf := new(*object)
	if err := d.dev.try("making a texture", devTexture2D, uintptr(unsafe.Pointer(desc)), 0, uintptr(unsafe.Pointer(copyOf))); err != nil {
		t.Fatal(err)
	}
	d.ctx.call(ctxCopy, uintptr(unsafe.Pointer(*copyOf)), uintptr(unsafe.Pointer(l.picture.tex)))
	m := new(struct {
		p          unsafe.Pointer
		row, depth uint32
	})
	if err := d.ctx.try("reading it", ctxMap, uintptr(unsafe.Pointer(*copyOf)), 0, 1, 0, uintptr(unsafe.Pointer(m))); err != nil {
		t.Fatal(err)
	}
	got := &gpu.Pixels{W: gputest.W, H: gputest.H}
	for y := range gputest.H {
		got.Pix = append(got.Pix, unsafe.Slice((*byte)(unsafe.Add(m.p, y*int(m.row))), gputest.W*4)...)
	}
	d.ctx.call(ctxUnmap, uintptr(unsafe.Pointer(*copyOf)), 0)
	want, _ := new(gpu.Software).Render(f)
	gputest.Compare(t, "direct3d", got, want)
}

func TestText(t *testing.T) {
	e, err := newTextEngine()
	if err != nil {
		t.Skip(err)
	}
	desktest.Text(t, &platform{text: e, dpi: 96})
}

// TestFloats checks the one thing Go does not do for calls to Windows.
func TestFloats(t *testing.T) {
	e, err := newTextEngine()
	if err != nil {
		t.Skip(err)
	}
	defer e.close()
	// CreateTextFormat has a float in the middle of its arguments;
	// GetFontSize gives it back, through a register, so measure instead.
	for _, size := range []float64{10, 20, 40} {
		e.define(1, host.Font{Size: size, Weight: 400})
		if w := e.width(1, "MMMM"); w < size*2 || w > size*5 {
			t.Errorf("at %v, MMMM is %v wide", size, w)
		}
	}
}
