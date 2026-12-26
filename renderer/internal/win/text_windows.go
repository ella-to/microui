package win

import (
	"errors"
	"os"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/desk"
	"ella.to/microui/renderer/internal/host"
)

// This file is the text engine: DirectWrite shapes and measures text, and
// Direct2D draws it, with its emoji in color, into a bitmap in memory.

var (
	dwrite       = syscall.NewLazyDLL("dwrite.dll")
	d2d1         = syscall.NewLazyDLL("d2d1.dll")
	createDWrite = dwrite.NewProc("DWriteCreateFactory")
	createD2D    = d2d1.NewProc("D2D1CreateFactory")
	iidDWrite    = guid{0xb859ee5a, 0xd838, 0x4b5b, [8]byte{0xa2, 0xe8, 0x1a, 0xdc, 0x7d, 0x93, 0xdb, 0x48}}
	iidDWrite5   = guid{0x958db99a, 0xbe2a, 0x4f09, [8]byte{0xaf, 0x7d, 0x65, 0x18, 0x98, 0x03, 0xd1, 0xd3}}
	iidD2D       = guid{0x06152247, 0x6f50, 0x465a, [8]byte{0x92, 0x45, 0x11, 0x8b, 0xfd, 0x3b, 0x60, 0x07}}
	createDC     = gdi32.NewProc("CreateCompatibleDC")
	createDIB    = gdi32.NewProc("CreateDIBSection")
	selectObject = gdi32.NewProc("SelectObject")
	deleteObject = gdi32.NewProc("DeleteObject")
	gdiFlush     = gdi32.NewProc("GdiFlush")
	aliases      = map[string]string{"monospace": "Consolas", "serif": "Georgia", "sans-serif": "Segoe UI", "": "Segoe UI"}
)

// textEngine lays out and draws text.
type textEngine struct {
	write *object // IDWriteFactory
	draw  *object // ID2D1DCRenderTarget
	brush *object // ID2D1SolidColorBrush, black
	fonts map[int32]*textFont
	own   map[string]family // registered ones
	files []string

	// What it draws on.
	dc, bitmap uintptr
	bits       unsafe.Pointer
	w, h       int
}

type textFont struct {
	formats [2]*object // IDWriteTextFormat, from left to right and right to left
	size    float64
}

// family is a font registered by the program.
type family struct {
	name       string  // as the file has it
	collection *object // IDWriteFontCollection
}

func newTextEngine() (*textEngine, error) {
	e := &textEngine{fonts: map[int32]*textFont{}, own: map[string]family{}}
	if err := createDWrite.Find(); err != nil {
		return nil, err
	}
	r, _, _ := createDWrite.Call(0, uintptr(unsafe.Pointer(&iidDWrite)), uintptr(unsafe.Pointer(&e.write)))
	if err := result("starting DirectWrite", r); err != nil {
		return nil, err
	}
	if err := createD2D.Find(); err != nil {
		return nil, err
	}
	var factory *object
	r, _, _ = createD2D.Call(0, uintptr(unsafe.Pointer(&iidD2D)), 0, uintptr(unsafe.Pointer(&factory)))
	if err := result("starting Direct2D", r); err != nil {
		return nil, err
	}
	defer factory.release()
	props := &struct {
		kind, format, alpha uint32
		dpiX, dpiY          float32
		usage, level        uint32
	}{1, 87, 1, 96, 96, 0, 0} // in software, BGRA, premultiplied
	const createDCRenderTarget = 16
	if err := factory.try("making a Direct2D target", createDCRenderTarget, uintptr(unsafe.Pointer(props)), uintptr(unsafe.Pointer(&e.draw))); err != nil {
		props.kind = 0
		if err := factory.try("making a Direct2D target", createDCRenderTarget, uintptr(unsafe.Pointer(props)), uintptr(unsafe.Pointer(&e.draw))); err != nil {
			return nil, err
		}
	}
	const setTextAntialiasMode, grayscale = 34, 2
	e.draw.call(setTextAntialiasMode, grayscale)
	e.dc, _, _ = createDC.Call(0)
	if e.dc == 0 {
		return nil, errors.New("cannot draw text: no device context")
	}
	return e, nil
}

func (e *textEngine) define(id int32, f host.Font) desk.Metrics {
	if old := e.fonts[id]; old != nil {
		old.formats[0].release()
		old.formats[1].release()
		delete(e.fonts, id)
	}
	name, collection := f.Family, (*object)(nil)
	if own, ok := e.own[name]; ok {
		name, collection = own.name, own.collection
	} else if real, ok := aliases[name]; ok {
		name = real
	}
	style := uintptr(0)
	if f.Italic {
		style = 2
	}
	d := &textFont{size: f.Size}
	const (
		createTextFormat                               = 15
		setTextAlignment, setWordWrapping, setReading  = 3, 5, 6
		alignTrailing, noWrap, rightToLeft, normalWide = 1, 1, 1, 5
	)
	for i := range d.formats {
		family, locale := wide(name), wide("en-us")
		r := callFloats(e.write.methods[createTextFormat], 6, []float32{float32(f.Size)}, false,
			uintptr(unsafe.Pointer(e.write)), uintptr(unsafe.Pointer(family)), uintptr(unsafe.Pointer(collection)),
			uintptr(f.Weight), style, normalWide, uintptr(unsafe.Pointer(locale)), uintptr(unsafe.Pointer(&d.formats[i])))
		if err := result("defining a font", r); err != nil {
			println("microui:", err.Error())
			return desk.Metrics{Ascent: f.Size, Descent: f.Size / 4}
		}
		d.formats[i].call(setWordWrapping, noWrap)
	}
	// Its end, on the left, is where the line begins.
	d.formats[1].call(setReading, rightToLeft)
	d.formats[1].call(setTextAlignment, alignTrailing)
	e.fonts[id] = d

	l := e.layout(id, "x")
	if l == nil {
		return desk.Metrics{Ascent: f.Size, Descent: f.Size / 4}
	}
	defer l.release()
	base, height := baseline(l)
	return desk.Metrics{Ascent: base, Descent: height - base}
}

// baseline returns how far below the top of a layout its first line's letters
// stand, and how tall the line is.
func baseline(l *object) (base, height float64) {
	line := new([4]struct {
		length, spaces, newline uint32
		height, baseline        float32
		trimmed                 int32
	})
	n := new(uint32)
	const getLineMetrics = 59
	l.call(getLineMetrics, uintptr(unsafe.Pointer(line)), uintptr(len(line)), uintptr(unsafe.Pointer(n)))
	return float64(line[0].baseline), float64(line[0].height)
}

// layout returns s laid out, an IDWriteTextLayout, for the caller to release.
func (e *textEngine) layout(font int32, s string) *object {
	f := e.fonts[font]
	if f == nil {
		return nil
	}
	format := f.formats[0]
	if desk.RightToLeft(s) {
		format = f.formats[1]
	}
	u := utf16.Encode([]rune(s))
	n := len(u)
	u = append(u, 0)
	out := new(*object)
	const createTextLayout = 18
	r := callFloats(e.write.methods[createTextLayout], 4, []float32{0, 0}, false,
		uintptr(unsafe.Pointer(e.write)), uintptr(unsafe.Pointer(&u[0])), uintptr(n), uintptr(unsafe.Pointer(format)), uintptr(unsafe.Pointer(out)))
	if result("laying out text", r) != nil {
		return nil
	}
	return *out
}

// textMetrics is DWRITE_TEXT_METRICS.
type textMetrics struct {
	left, top, width, widthAll, height, boxW, boxH float32
	depth, lines                                   uint32
}

func measure(l *object) textMetrics {
	m := new(textMetrics)
	const getMetrics = 60
	l.call(getMetrics, uintptr(unsafe.Pointer(m)))
	return *m
}

func (e *textEngine) width(font int32, s string) float64 {
	if s == "" {
		return 0
	}
	l := e.layout(font, s)
	if l == nil {
		return 0
	}
	defer l.release()
	return float64(measure(l).widthAll)
}

func (e *textEngine) clusters(font int32, s string) []desk.Cluster {
	return desk.Split(s, e.joined(font, s))
}

// joined is clusters, with letters that share a glyph in one.
func (e *textEngine) joined(font int32, s string) (out []desk.Cluster) {
	if s == "" {
		return nil
	}
	l := e.layout(font, s)
	if l == nil {
		return nil
	}
	defer l.release()
	// Where each UTF-16 unit is in s.
	var at []int
	for i, r := range s {
		for range utf16.RuneLen(r) {
			at = append(at, i)
		}
	}
	at = append(at, len(s))
	end := func(i, n int) int { return min(max(i+n, i+1), len(at)-1) }

	for i := 0; i < len(at)-1; {
		x, y := new(float32), new(float32)
		m := new(struct {
			position, length         uint32
			left, top, width, height float32
			level                    uint32
			text, trimmed            int32
		})
		const hitTestTextPosition = 65
		if l.try("", hitTestTextPosition, uintptr(i), 0, uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(y)), uintptr(unsafe.Pointer(m))) != nil {
			return clusterMetrics(l, s, at) // Wine does not know
		}
		next := end(int(m.position), int(m.length))
		out = append(out, desk.Cluster{Start: at[i], End: at[next], Left: float64(m.left), Right: float64(m.left + m.width), RTL: m.level&1 != 0})
		i = next
	}
	least := out[0].Left
	for _, c := range out {
		least = min(least, c.Left)
	}
	for i := range out {
		out[i].Left -= least
		out[i].Right -= least
	}
	return out
}

// clusterMetrics works out where characters are from how wide they are and
// which way they go. at says where in s each UTF-16 unit is.
func clusterMetrics(l *object, s string, at []int) (out []desk.Cluster) {
	const getClusterMetrics, rightToLeft = 62, 1 << 4
	all := make([]struct {
		width         float32
		length, flags uint16
	}, len(at))
	n := new(uint32)
	if l.try("", getClusterMetrics, uintptr(unsafe.Pointer(&all[0])), uintptr(len(all)), uintptr(unsafe.Pointer(n))) != nil {
		return nil
	}
	i := 0
	for _, m := range all[:*n] {
		next := min(i+max(int(m.length), 1), len(at)-1)
		// For now, Right is the width.
		out = append(out, desk.Cluster{Start: at[i], End: at[next], Right: float64(m.width), RTL: m.flags&rightToLeft != 0})
		i = next
	}
	// Runs of one direction follow each other in that of the whole text, and
	// so do the characters in each in its own.
	base := desk.RightToLeft(s)
	var order []int
	for i := 0; i < len(out); {
		j := i + 1
		for j < len(out) && out[j].RTL == out[i].RTL {
			j++
		}
		run := make([]int, j-i)
		for k := range run {
			run[k] = i + k
			if out[i].RTL {
				run[k] = j - 1 - k
			}
		}
		if base {
			order = append(run, order...)
		} else {
			order = append(order, run...)
		}
		i = j
	}
	x := 0.0
	for _, i := range order {
		w := out[i].Right
		out[i].Left, out[i].Right = x, x+w
		x += w
	}
	return out
}

// render draws s.
func (e *textEngine) render(font int32, s string, ink microui.Color, scale float64) desk.Glyphs {
	l := e.layout(font, s)
	if l == nil {
		return desk.Glyphs{}
	}
	defer l.release()
	m := measure(l)
	base, _ := baseline(l)
	// Letters may reach beyond their line: it is cut to size after.
	pad := int(e.fonts[font].size*scale/2) + 2
	w, h := int(float64(m.widthAll)*scale)+2*pad+1, int(float64(m.height)*scale)+2*pad+1
	if !e.room(w, h) {
		return desk.Glyphs{}
	}

	const (
		createBrush, drawTextLayout, setTransform, clearAll, beginDraw, endDraw, bindDC = 8, 28, 30, 47, 48, 49, 57
		colorFonts                                                                      = 4
	)
	all := &[4]int32{0, 0, int32(e.w), int32(e.h)}
	if e.draw.try("", bindDC, e.dc, uintptr(unsafe.Pointer(all))) != nil {
		return desk.Glyphs{}
	}
	color := &[4]float32{float32(ink.R) / 255, float32(ink.G) / 255, float32(ink.B) / 255, float32(ink.A) / 255}
	brush := new(*object)
	e.draw.call(beginDraw)
	e.draw.call(clearAll, uintptr(unsafe.Pointer(&[4]float32{})))
	if e.draw.try("", createBrush, uintptr(unsafe.Pointer(color)), 0, uintptr(unsafe.Pointer(brush))) == nil {
		top := pad + int(base*scale+0.5)
		k := float32(scale)
		e.draw.call(setTransform, uintptr(unsafe.Pointer(&[6]float32{k, 0, 0, k, float32(pad) - m.left*k, float32(float64(top) - base*scale)})))
		callFloats(e.draw.methods[drawTextLayout], 1, []float32{0, 0}, true,
			uintptr(unsafe.Pointer(e.draw)), uintptr(unsafe.Pointer(l)), uintptr(unsafe.Pointer(*brush)), colorFonts)
		(*brush).release()
	}
	err := e.draw.try("drawing text", endDraw, 0, 0)
	gdiFlush.Call()
	if err != nil {
		println("microui:", err.Error())
		return desk.Glyphs{}
	}
	return e.cut(w, h, pad, pad+int(base*scale+0.5))
}

// room makes the bitmap at least w by h.
func (e *textEngine) room(w, h int) bool {
	if w <= e.w && h <= e.h {
		return true
	}
	w, h = max(w, e.w, 256), max(h, e.h, 64)
	info := &struct {
		size                    uint32
		w, h                    int32
		planes, bits            uint16
		compression, sizeImage  uint32
		xPels, yPels            int32
		used, important, colors uint32
	}{size: 40, w: int32(w), h: -int32(h), planes: 1, bits: 32} // from the top down
	bits := new(unsafe.Pointer)
	b, _, _ := createDIB.Call(e.dc, uintptr(unsafe.Pointer(info)), 0, uintptr(unsafe.Pointer(bits)), 0, 0)
	if b == 0 {
		return false
	}
	selectObject.Call(e.dc, b)
	if e.bitmap != 0 {
		deleteObject.Call(e.bitmap)
	}
	e.bitmap, e.bits, e.w, e.h = b, *bits, w, h
	return true
}

// cut returns what there is in the w by h pixels at the top left of the
// bitmap, given where in them the text begins.
func (e *textEngine) cut(w, h, x, y int) desk.Glyphs {
	from := unsafe.Slice((*uint32)(e.bits), e.w*e.h)
	pix := make([]byte, 0, w*h*4)
	for j := range h {
		for _, p := range from[j*e.w : j*e.w+w] { // blue comes first
			pix = append(pix, byte(p>>16), byte(p>>8), byte(p), byte(p>>24))
		}
	}
	return desk.Trim(pix, w, h, x, y)
}

// register makes a font file available as name. DirectWrite can do so since
// Windows 10.
func (e *textEngine) register(name string, data []byte) error {
	f5, err := e.write.query(&iidDWrite5)
	if err != nil {
		return err
	}
	defer f5.release()
	t, err := os.CreateTemp("", "microui-*.ttf")
	if err != nil {
		return err
	}
	e.files = append(e.files, t.Name())
	_, err = t.Write(data)
	t.Close()
	if err != nil {
		return err
	}
	const (
		createFontFileReference, createFontSetBuilder, collectionFromSet = 7, 43, 37
		addFontFile, createFontSet                                       = 7, 6
		getFontFamily, getFamilyNames, getStringLength, getString        = 4, 6, 7, 8
	)
	var file, builder, set, collection, fam, names *object
	defer func() {
		for _, o := range []*object{file, builder, set, fam, names} {
			o.release()
		}
	}()
	path := wide(t.Name())
	size := uint32(0)
	buf := make([]uint16, 256)
	for _, step := range []func() error{
		func() error {
			return f5.try("opening it", createFontFileReference, uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&file)))
		},
		func() error { return f5.try("making a set", createFontSetBuilder, uintptr(unsafe.Pointer(&builder))) },
		func() error { return builder.try("reading it", addFontFile, uintptr(unsafe.Pointer(file))) },
		func() error { return builder.try("making a set", createFontSet, uintptr(unsafe.Pointer(&set))) },
		func() error {
			return f5.try("making a collection", collectionFromSet, uintptr(unsafe.Pointer(set)), uintptr(unsafe.Pointer(&collection)))
		},
		func() error {
			return collection.try("looking into it", getFontFamily, 0, uintptr(unsafe.Pointer(&fam)))
		},
		func() error { return fam.try("looking for its name", getFamilyNames, uintptr(unsafe.Pointer(&names))) },
		func() error {
			return names.try("looking for its name", getStringLength, 0, uintptr(unsafe.Pointer(&size)))
		},
		func() error {
			return names.try("looking for its name", getString, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		},
	} {
		if err := step(); err != nil {
			return err
		}
	}
	e.own[name] = family{syscall.UTF16ToString(buf), collection}
	return nil
}

func (e *textEngine) close() {
	for _, f := range e.files {
		os.Remove(f)
	}
}
