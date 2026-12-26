package microui

import (
	"encoding/binary"
	"errors"
	"sync"
	"sync/atomic"
)

// Image is a picture to show with Context.Image. Make each once, and keep it.
type Image struct {
	id   int32
	url  string
	data []byte
	size Vec2
}

var lastImage atomic.Int32

// NewImage returns the image that data, a PNG, JPEG or GIF file, holds.
func NewImage(data []byte) (*Image, error) {
	size, err := imageSize(data)
	if err != nil {
		return nil, errors.New("microui: not a PNG, JPEG or GIF image: " + err.Error())
	}
	return &Image{id: lastImage.Add(1), data: data, size: size}, nil
}

// LiveImage returns an image without a picture: the renderer shows something
// of its own in its place, such as a renderer.View3D.
func LiveImage() *Image {
	return &Image{id: lastImage.Add(1), size: Vec2{X: 1, Y: 1}}
}

// imageSize reads how large the image in a PNG, JPEG or GIF file is from its
// header. Only that is needed, and the image package's decoders would add
// hundreds of kilobytes to every program, which matters on the web.
func imageSize(b []byte) (Vec2, error) {
	be := binary.BigEndian
	switch {
	case len(b) >= 8 && string(b[:8]) == "\x89PNG\r\n\x1a\n":
		// The first chunk is IHDR: width and height, then bit depth and color type.
		if len(b) < 8+8+13 || string(b[12:16]) != "IHDR" || be.Uint32(b[8:]) != 13 {
			return Vec2{}, errors.New("png: no IHDR chunk")
		}
		w, h := be.Uint32(b[16:]), be.Uint32(b[20:])
		if w == 0 || h == 0 || w > 1<<31-1 || h > 1<<31-1 || !pngFormat(b[24], b[25]) {
			return Vec2{}, errors.New("png: bad IHDR chunk")
		}
		return Vec2{X: int(w), Y: int(h)}, nil
	case len(b) >= 6 && (string(b[:6]) == "GIF87a" || string(b[:6]) == "GIF89a"):
		if len(b) < 10 {
			return Vec2{}, errors.New("gif: too short")
		}
		le := binary.LittleEndian
		return Vec2{X: int(le.Uint16(b[6:])), Y: int(le.Uint16(b[8:]))}, nil
	case len(b) >= 2 && b[0] == 0xff && b[1] == 0xd8:
		return jpegSize(b)
	}
	return Vec2{}, errors.New("unknown format")
}

// jpegSize reads the size of a JPEG from its first start of frame, reading
// markers the way image/jpeg does: stray bytes between segments are passed
// over, as libjpeg does.
func jpegSize(b []byte) (Vec2, error) {
	short := errors.New("jpeg: no start of frame")
	p := 2
	next := func() (byte, bool) {
		if p >= len(b) {
			return 0, false
		}
		p++
		return b[p-1], true
	}
	for {
		x0, ok0 := next()
		x1, ok1 := next()
		if !ok0 || !ok1 {
			return Vec2{}, short
		}
		for x0 != 0xff {
			x0 = x1
			if x1, ok1 = next(); !ok1 {
				return Vec2{}, short
			}
		}
		m := x1
		if m == 0 {
			continue // "\xff\x00" is data
		}
		for m == 0xff { // fill bytes
			if m, ok1 = next(); !ok1 {
				return Vec2{}, short
			}
		}
		if m == 0xd9 || m == 0xda { // the end, or a scan before any frame
			return Vec2{}, short
		}
		if m >= 0xd0 && m <= 0xd7 { // restart markers have no length
			continue
		}
		if p+2 > len(b) {
			return Vec2{}, short
		}
		n := int(binary.BigEndian.Uint16(b[p:])) - 2
		p += 2
		if n < 0 || p+n > len(b) {
			return Vec2{}, errors.New("jpeg: bad segment length")
		}
		// Starts of frame are 0xc0 to 0xcf, but for 0xc4, 0xc8 and 0xcc.
		if m >= 0xc0 && m <= 0xcf && m != 0xc4 && m != 0xc8 && m != 0xcc {
			if n < 5 {
				return Vec2{}, errors.New("jpeg: short start of frame")
			}
			be := binary.BigEndian
			return Vec2{X: int(be.Uint16(b[p+3:])), Y: int(be.Uint16(b[p+1:]))}, nil
		}
		p += n
	}
}

// pngFormat reports whether a PNG's bit depth and color type go together.
func pngFormat(depth, color byte) bool {
	switch color {
	case 0: // gray
		return depth == 1 || depth == 2 || depth == 4 || depth == 8 || depth == 16
	case 3: // palette
		return depth == 1 || depth == 2 || depth == 4 || depth == 8
	case 2, 4, 6: // color, gray and alpha, color and alpha
		return depth == 8 || depth == 16
	}
	return false
}

var imageURLs sync.Map // string to *Image

// ImageURL returns the image at an https address. Renderers with native
// widgets load it when it is first shown, and cache it; others cannot show
// it. Calling this again with the same address returns the same Image.
func ImageURL(url string) *Image {
	if m, ok := imageURLs.Load(url); ok {
		return m.(*Image)
	}
	m, _ := imageURLs.LoadOrStore(url, &Image{id: lastImage.Add(1), url: url})
	return m.(*Image)
}

// ID identifies the image.
func (m *Image) ID() int32 { return m.id }

// URL returns the image's address, or "" if it was made from data.
func (m *Image) URL() string { return m.url }

// Data returns the file the image was made from, or nil if it has an address.
func (m *Image) Data() []byte { return m.data }

// Size returns the image's size in pixels, or zero if it is not known.
func (m *Image) Size() Vec2 { return m.size }

// HeightFor returns how tall the image is when w wide, for giving its row
// that height. Images from an address are taken to be square.
func (m *Image) HeightFor(w int) int {
	if m.size.X <= 0 {
		return w
	}
	return w * m.size.Y / m.size.X
}

// Fit is how an image fills a space of another shape.
type Fit uint8

const (
	FitCover   Fit = iota // fill it, cutting off what does not fit
	FitContain            // show it whole, leaving room at the sides
	FitStretch            // distort it
)

// Picture configures how an image is shown.
type Picture struct {
	Fit    Fit
	Radius int
	// Label describes it to those who cannot see it.
	Label string
	// Zoom lets the user look closer: by pinching, by tapping twice, by
	// clicking twice, or with the wheel and Ctrl held. Dragging moves a picture
	// that has been zoomed. One that has not leaves drags to what it is in, so
	// a View around it can still be swiped, and a list scrolled.
	//
	// It is shown whole at first, whatever Fit is, and it takes taps, which
	// Image returns. The platform does all of this itself: the UI is not run
	// for it, and is not told how far the picture is zoomed. Only renderers
	// with native widgets can; elsewhere it is like any other picture.
	Zoom bool
}

// Image shows m in the next layout cell. m may be nil, for one that is yet to
// come: its place is held.
//
// The result is Submitted when a picture that can be zoomed is tapped once,
// for showing and hiding what is around it. Others are never: put them in a
// View that is Pressable.
func (c *Context) Image(m *Image, p Picture) Result {
	r := c.LayoutNext()
	cr := c.GetClipRect()
	if checkClipRect(r, cr) == clipAll {
		return 0
	}
	if m == nil || !c.Widgets.Has(WidgetImage) {
		c.DrawRect(r, c.Style.Colors[ColorBase])
		if p.Label != "" {
			c.DrawControlText(p.Label, r, ColorText, OptAlignCenter)
		}
		return 0
	}
	id := hashUint64(c.idSeed(), uint64(uint32(m.id)))
	w := c.pushWidget(CommandWidget, WidgetImage, id, r)
	w.Image, w.Fit, w.Radius, w.Text, w.Zoom = m, p.Fit, p.Radius, p.Label, p.Zoom
	if c.takeAction(id) && p.Zoom {
		return ResSubmit
	}
	return 0
}
