package microui

import (
	"bytes"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"testing"
)

// TestImageSize compares imageSize with the image package's decoders, on
// images of many sizes and kinds, and on broken ones.
func TestImageSize(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	var files [][]byte
	for range 60 {
		w, h := 1+rnd.IntN(700), 1+rnd.IntN(700)
		r := image.Rect(0, 0, w, h)
		var b bytes.Buffer
		switch rnd.IntN(6) {
		case 0:
			png.Encode(&b, image.NewRGBA(r))
		case 1:
			png.Encode(&b, image.NewGray16(r))
		case 2:
			png.Encode(&b, image.NewPaletted(r, color.Palette{color.Black, color.White}))
		case 3:
			jpeg.Encode(&b, image.NewYCbCr(r, image.YCbCrSubsampleRatio420), &jpeg.Options{Quality: 1 + rnd.IntN(100)})
		case 4:
			jpeg.Encode(&b, image.NewGray(r), nil)
		default:
			gif.Encode(&b, image.NewPaletted(r, palette.Plan9), nil)
		}
		files = append(files, b.Bytes())
	}
	// A JPEG with segments before its frame, as cameras write.
	var b bytes.Buffer
	jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 33, 17)), nil)
	j := b.Bytes()
	app := []byte{0xff, 0xe1, 0, 8, 'E', 'x', 'i', 'f', 0, 0, 0xff, 0xff}
	files = append(files, append(append(append([]byte{}, j[:2]...), app...), j[2:]...))

	for i, f := range files {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(f))
		if err != nil {
			t.Fatalf("file %d: %v", i, err)
		}
		got, err := imageSize(f)
		if err != nil || got != (Vec2{cfg.Width, cfg.Height}) {
			t.Fatalf("file %d: %v, %v; want %dx%d", i, got, err, cfg.Width, cfg.Height)
		}
		// Broken copies may be refused, but nothing may panic, and what the
		// decoders accept must be read the same.
		for range 200 {
			g := append([]byte{}, f[:rnd.IntN(len(f)+1)]...)
			for range rnd.IntN(3) {
				if len(g) > 0 {
					g[rnd.IntN(len(g))] = byte(rnd.IntN(256))
				}
			}
			got, err := imageSize(g)
			if cfg, _, derr := image.DecodeConfig(bytes.NewReader(g)); derr == nil && (err != nil || got != (Vec2{cfg.Width, cfg.Height})) {
				t.Fatalf("file %d broken: %v, %v; the decoder says %dx%d", i, got, err, cfg.Width, cfg.Height)
			}
		}
	}
	for _, junk := range []string{"", "not an image", "\x89PNG\r\n\x1a\n", "GIF8", "\xff\xd8", "\xff\xd8\xff\xd9"} {
		if _, err := imageSize([]byte(junk)); err == nil {
			t.Errorf("%q was taken for an image", junk)
		}
	}
}
