package microui

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"  // formats every platform can show
	_ "image/jpeg" //
	_ "image/png"  //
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
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("microui: not a PNG, JPEG or GIF image: " + err.Error())
	}
	return &Image{id: lastImage.Add(1), data: data, size: Vec2{X: cfg.Width, Y: cfg.Height}}, nil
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
}

// Image shows m in the next layout cell. m may be nil, for one that is yet to
// come: its place is held.
func (c *Context) Image(m *Image, p Picture) {
	r := c.LayoutNext()
	cr := c.GetClipRect()
	if checkClipRect(r, cr) == clipAll {
		return
	}
	if m == nil || !c.Widgets.Has(WidgetImage) {
		c.DrawRect(r, c.Style.Colors[ColorBase])
		if p.Label != "" {
			c.DrawControlText(p.Label, r, ColorText, OptAlignCenter)
		}
		return
	}
	c.pushWidget(CommandWidget, Widget{
		Kind: WidgetImage, ID: hashUint64(c.idSeed(), uint64(uint32(m.id))), Rect: r,
		Image: m, Fit: p.Fit, Radius: p.Radius, Text: p.Label,
	})
}
