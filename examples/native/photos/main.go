// Command photos shows pictures to look at closer: press one, and it fills the
// screen. There it can be pinched, dragged and tapped twice; a tap hides what is
// around it, and a swipe down puts it away.
//
//	go run ./cmd/microui run ios     ./examples/native/photos
//	go run ./cmd/microui run android ./examples/native/photos
//	go run ./cmd/microui run web     ./examples/native/photos
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"math"
	"slices"
	"strconv"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type photo struct {
	title string
	image *microui.Image
	liked bool
}

type app struct {
	nav    microui.Router
	photos []*photo
	open   *photo // the one that fills the screen
	bare   bool   // and nothing is around it
}

func newApp() *app {
	a := &app{}
	for i, title := range []string{"Dunes", "Reef", "Aurora", "Meadow", "Ember", "Dusk"} {
		w, h := 960, 720
		if i%3 == 1 {
			w, h = h, w // some are taller than wide
		}
		a.photos = append(a.photos, &photo{title: title, image: paint(w, h, float64(i))})
	}
	return a
}

// paint makes a picture with something to see up close; an app would have
// photos instead.
func paint(w, h int, seed float64) *microui.Image {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			u, v := float64(x)/240, float64(y)/240
			wave := math.Sin(u*2+seed) + math.Sin(v*3-seed*2+math.Sin(u*3))
			fine := math.Sin(wave*24) * 24 // thin lines along the waves
			tone := func(shift float64) uint8 {
				return uint8(128 + 90*math.Sin(wave+seed*1.7+shift) + fine)
			}
			m.SetRGBA(x, y, color.RGBA{tone(0), tone(1), tone(2.2), 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, nil); err != nil {
		panic(err)
	}
	img, err := microui.NewImage(b.Bytes())
	if err != nil {
		panic(err)
	}
	return img
}

func (a *app) ui(ctx *microui.Context) {
	ctx.Route(&a.nav, func(string) {
		ctx.NavBar("Photos", nil)
		ctx.BeginBody("photos", 0)
		a.grid(ctx)
		ctx.EndBody()
		if a.open != nil {
			a.viewer(ctx)
		}
	})
}

func (a *app) grid(ctx *microui.Context) {
	side := (ctx.Viewport().W - 3*ctx.Style.Padding) / 2
	for row := range slices.Chunk(a.photos, 2) {
		ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, side)
		for _, p := range row {
			if ctx.BeginView(p.title, microui.View{
				Padding: -1, Radius: ctx.Style.Radius, Clip: true, Pressable: true, Label: p.title,
			}).Submitted() {
				a.open, a.bare = p, false
			}
			ctx.LayoutRow([]int{-1}, -1)
			ctx.Image(p.image, microui.Picture{})
			ctx.EndView()
		}
	}
}

// viewer shows the open photo over everything else.
func (a *app) viewer(ctx *microui.Context) {
	p := a.open
	white := microui.Hex(0xffffff)
	ctx.LayoutSetNext(ctx.Viewport(), false)
	res := ctx.BeginView("viewer", microui.View{
		Fill:    microui.Hex(0x000000),
		Padding: -1,
		// The picture has the drags to itself while it is zoomed.
		Swipe:  microui.SwipeDown,
		Motion: microui.Motion{Enter: microui.Fade | microui.Zoom, Exit: microui.Fade},
		Role:   microui.RoleDialog,
		Label:  p.title,
	})
	ctx.LayoutSetNext(ctx.Viewport(), false)
	if ctx.Image(p.image, microui.Picture{Zoom: true, Label: p.title}).Submitted() {
		a.bare = !a.bare
	}
	if res.Swiped(microui.SwipeDown) {
		a.open = nil
	}

	if !a.bare {
		ink := ctx.Style.Colors[microui.ColorText]
		ctx.Style.Colors[microui.ColorText] = white
		safe, unit := ctx.SafeArea(), ctx.Style.Size.Y+2*ctx.Style.Padding
		ctx.LayoutSetNext(microui.Rect{X: safe.X, Y: safe.Y, W: safe.W, H: unit}, false)
		ctx.BeginView("bar", microui.View{
			Fill: microui.Color{A: 120}, Padding: -1,
			Motion: microui.Motion{Enter: microui.Fade, Exit: microui.Fade},
		})
		ctx.LayoutRow([]int{unit, microui.Fr(1), unit}, unit)
		if ctx.ButtonEx("", microui.IconClose, microui.OptAlignCenter|microui.OptNoFrame).Submitted() {
			a.open = nil
		}
		size := p.image.Size()
		ctx.LabelEx(p.title+" · "+strconv.Itoa(size.X)+"×"+strconv.Itoa(size.Y), microui.OptAlignCenter)
		heart := microui.IconHeart
		if p.liked {
			heart = microui.IconHeartSolid
		}
		ctx.PushID("like")
		if ctx.ButtonEx("", heart, microui.OptAlignCenter|microui.OptNoFrame).Submitted() {
			p.liked = !p.liked
		}
		ctx.PopID()
		ctx.EndView()
		ctx.Style.Colors[microui.ColorText] = ink
	}
	ctx.EndView()
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := renderer.Run(d, newApp().ui); err != nil {
		log.Fatal(err)
	}
}
