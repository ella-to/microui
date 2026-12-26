package desk

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	_ "image/jpeg" // the formats microui.NewImage takes
	_ "image/png"
	"io"
	"math"
	"net/http"
	"slices"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/gpu"
)

// picture is an image, ready to be drawn. A GIF may have several frames.
type picture struct {
	w, h   int
	frames []frame
	total  time.Duration // how long the frames take, or 0 if they do not move
	since  time.Time
	loops  int // how often to show them, or 0 for ever
	failed error
}

// frame is a picture at several sizes, each half as large as the one before.
// Drawing one much smaller than it is would skip some of its pixels.
type frame struct {
	sizes []*gpu.Texture
	until time.Duration // since the first frame
}

// DefineImage implements host.Host.
func (h *Host) DefineImage(id int32, data []byte) {
	if len(data) == 0 {
		return // it is for SetSurface
	}
	pic := &picture{}
	h.images[id] = pic
	data = bytes.Clone(data)
	go func() { h.deliver(pic, data, nil) }()
}

// deliver decodes a picture, and then shows it.
func (h *Host) deliver(pic *picture, data []byte, err error) {
	var done *picture
	if err == nil {
		done, err = decode(data)
	}
	h.post(func() {
		if err != nil {
			pic.failed = err
			return
		}
		done.since = h.now()
		*pic = *done
	})
}

// maxDownload bounds how large a file is taken from the web.
const maxDownload = 64 << 20

var client = &http.Client{Timeout: time.Minute}

// fetch gets the picture at url, once.
func (h *Host) fetch(url string) {
	if pic := h.urls[url]; pic != nil && pic.failed == nil {
		return
	}
	pic := &picture{}
	h.urls[url] = pic
	go func() {
		data, err := func() ([]byte, error) {
			r, err := client.Get(url)
			if err != nil {
				return nil, err
			}
			defer r.Body.Close()
			if r.StatusCode != http.StatusOK {
				return nil, fmt.Errorf("%s: %s", url, r.Status)
			}
			return io.ReadAll(io.LimitReader(r.Body, maxDownload))
		}()
		h.deliver(pic, data, err)
	}()
}

// picture returns what v shows, or nil if that is not known yet.
func (h *Host) picture(v *view) *picture {
	pic := h.images[v.image]
	if v.url != "" {
		pic = h.urls[v.url]
	}
	if pic == nil || len(pic.frames) == 0 {
		return nil
	}
	return pic
}

// maxPixels bounds the size of a picture, or of all frames of one.
const maxPixels = 100 << 20

func decode(data []byte) (*picture, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPixels/cfg.Height {
		return nil, fmt.Errorf("a picture of %d by %d is too large", cfg.Width, cfg.Height)
	}
	if format == "gif" {
		return decodeGIF(data)
	}
	m, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	rgba := image.NewRGBA(image.Rect(0, 0, m.Bounds().Dx(), m.Bounds().Dy()))
	draw.Draw(rgba, rgba.Rect, m, m.Bounds().Min, draw.Src)
	if format == "jpeg" {
		rgba = upright(rgba, orientation(data))
	}
	return &picture{w: rgba.Rect.Dx(), h: rgba.Rect.Dy(), frames: []frame{{sizes: halves(rgba)}}}, nil
}

func decodeGIF(data []byte) (*picture, error) {
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	w, h := g.Config.Width, g.Config.Height
	pic := &picture{w: w, h: h}
	if g.LoopCount < 0 {
		pic.loops = 1
	} else if g.LoopCount > 0 {
		pic.loops = g.LoopCount + 1
	}
	// Each frame is drawn over what the ones before left.
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, m := range g.Image {
		if (i+1)*w*h > maxPixels {
			break
		}
		before := canvas
		if g.Disposal[i] == gif.DisposalPrevious {
			before = &image.RGBA{Pix: slices.Clone(canvas.Pix), Stride: canvas.Stride, Rect: canvas.Rect}
		}
		draw.Draw(canvas, m.Bounds(), m, m.Bounds().Min, draw.Over)
		wait := time.Duration(g.Delay[i]) * 10 * time.Millisecond
		if wait < 20*time.Millisecond {
			wait = 100 * time.Millisecond // as browsers have it
		}
		pic.total += wait
		pic.frames = append(pic.frames, frame{halves(canvas), pic.total})
		switch g.Disposal[i] {
		case gif.DisposalBackground:
			draw.Draw(canvas, m.Bounds(), image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			canvas = before
		}
	}
	if len(pic.frames) == 1 {
		pic.total = 0
	}
	return pic, nil
}

// halves returns m at its size, half of it, and so on.
func halves(m *image.RGBA) (out []*gpu.Texture) {
	w, h, pix := m.Rect.Dx(), m.Rect.Dy(), slices.Clone(m.Pix)
	for {
		// Graphics cards have a limit.
		if w <= 8192 && h <= 8192 {
			out = append(out, &gpu.Texture{ID: gpu.NewID(), W: w, H: h, Pix: pix})
		}
		if len(out) > 0 && (w <= 16 || h <= 16) {
			return out
		}
		w2, h2 := max(w/2, 1), max(h/2, 1)
		half := make([]byte, w2*h2*4)
		for y := range h2 {
			a := pix[min(y*2, h-1)*w*4:]
			b := pix[min(y*2+1, h-1)*w*4:]
			for x := range w2 {
				l, r := min(x*2, w-1)*4, min(x*2+1, w-1)*4
				o := half[(y*w2+x)*4:][:4]
				for c := range o {
					o[c] = uint8((int(a[l+c]) + int(a[r+c]) + int(b[l+c]) + int(b[r+c]) + 2) / 4)
				}
			}
		}
		w, h, pix = w2, h2, half
	}
}

// orientation returns how a camera was held, as a JPEG's Exif data says: 1 to
// 8, or 1 if it does not say.
func orientation(b []byte) int {
	for p := 2; p+4 <= len(b) && b[p] == 0xff; {
		m, n := b[p+1], int(binary.BigEndian.Uint16(b[p+2:]))
		if m == 0xda || n < 2 || p+2+n > len(b) {
			break
		}
		seg := b[p+4 : p+2+n]
		p += 2 + n
		if m != 0xe1 || len(seg) < 14 || string(seg[:6]) != "Exif\x00\x00" {
			continue
		}
		t := seg[6:]
		var order binary.ByteOrder = binary.LittleEndian
		if t[0] == 'M' {
			order = binary.BigEndian
		}
		at := int(order.Uint32(t[4:]))
		if at < 8 || at+2 > len(t) {
			break
		}
		for i := range int(order.Uint16(t[at:])) {
			e := at + 2 + i*12
			if e+12 > len(t) {
				break
			}
			if order.Uint16(t[e:]) == 0x0112 {
				if o := int(order.Uint16(t[e+8:])); o >= 1 && o <= 8 {
					return o
				}
			}
		}
		break
	}
	return 1
}

// upright turns and mirrors m as its orientation says.
func upright(m *image.RGBA, o int) *image.RGBA {
	if o <= 1 {
		return m
	}
	w, h := m.Rect.Dx(), m.Rect.Dy()
	ow, oh := w, h
	if o >= 5 {
		ow, oh = h, w
	}
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))
	for y := range oh {
		for x := range ow {
			var sx, sy int
			switch o {
			case 2:
				sx, sy = w-1-x, y
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sx, sy = x, h-1-y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			copy(out.Pix[y*out.Stride+x*4:][:4], m.Pix[sy*m.Stride+sx*4:][:4])
		}
	}
	return out
}

// frame returns which frame of a picture to show, and when that changes.
func (pic *picture) frame(now time.Time) (f *frame, next time.Time) {
	if pic.total == 0 {
		return &pic.frames[0], next
	}
	t := now.Sub(pic.since)
	if n := int(t / pic.total); pic.loops > 0 && n >= pic.loops {
		return &pic.frames[len(pic.frames)-1], next
	}
	start := pic.since.Add(t / pic.total * pic.total)
	t %= pic.total
	for i := range pic.frames {
		if f = &pic.frames[i]; t < f.until {
			return f, start.Add(f.until)
		}
	}
	return f, next
}

// picture draws a picture in r.
func (p *painter) picture(pic *picture, r Rect, radius float64, fit microui.Fit) {
	if r.W <= 0 || r.H <= 0 || p.hidden(r) {
		return
	}
	f, next := pic.frame(p.now)
	if !next.IsZero() {
		p.h.wake(next)
	}
	iw, ih := float64(pic.w), float64(pic.h)
	uv := [4]float32{0, 0, 1, 1}
	wide := r.W // how wide all of it would be
	switch fit {
	case microui.FitCover:
		k := max(r.W/iw, r.H/ih)
		wide = iw * k
		cx, cy := r.W/(iw*k), r.H/(ih*k)
		uv = [4]float32{float32((1 - cx) / 2), float32((1 - cy) / 2), float32((1 + cx) / 2), float32((1 + cy) / 2)}
	case microui.FitContain:
		k := min(r.W/iw, r.H/ih)
		w, h := iw*k, ih*k
		if w < r.W-radius || h < r.H-radius {
			radius = 0 // the corners are beyond the picture
		}
		r = Rect{r.X + (r.W-w)/2, r.Y + (r.H-h)/2, w, h}
		wide = w
	}
	tex := f.sizes[0]
	for _, s := range f.sizes {
		if float64(s.W) >= math.Floor(wide*p.scale) {
			tex = s
		}
	}
	x, y := p.px(r.X), p.py(r.Y)
	q := p.pixels(gpu.Image, x, y, p.px(r.X+r.W)-x, p.py(r.Y+r.H)-y, [4]float32{1, 1, 1, 1}, tex, 0)
	q.UV, q.Radius = uv, float32(radius*p.scale)
}
