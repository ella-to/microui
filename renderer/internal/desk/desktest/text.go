package desktest

import (
	"fmt"
	"math"
	"sync/atomic"
	"testing"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/desk"
	"ella.to/microui/renderer/internal/host"
)

// Text checks a platform's text engine: that what it says about where text is
// adds up, for all kinds of text.
func Text(t *testing.T, p desk.Platform) {
	const normal, large, bold, mono = 101, 102, 103, 104
	m := p.DefineFont(normal, host.Font{Size: 16, Weight: 400})
	p.DefineFont(large, host.Font{Size: 32, Weight: 400})
	p.DefineFont(bold, host.Font{Size: 16, Weight: 800, Italic: true})
	p.DefineFont(mono, host.Font{Family: "monospace", Size: 16, Weight: 400})
	if m.Ascent < 8 || m.Ascent > 24 || m.Descent < 1 || m.Descent > 12 {
		t.Errorf("a font of 16 reaches %v up and %v down", m.Ascent, m.Descent)
	}
	if w := p.TextWidth(normal, ""); w != 0 {
		t.Error("nothing is", w, "wide")
	}
	if i, w := p.TextWidth(mono, "iiiiiiii"), p.TextWidth(mono, "WWWWWWWW"); math.Abs(i-w) > 0.5 {
		t.Error("monospace is not:", i, w)
	}
	// Not exactly twice: macOS's font is spaced closer when it is large.
	if a, b := p.TextWidth(normal, "Hello, World"), p.TextWidth(large, "Hello, World"); math.Abs(a*2-b) > b*0.12 {
		t.Error("twice as large is not about twice as wide:", a, b)
	}
	if a, b := p.TextWidth(normal, "a"), p.TextWidth(normal, "a  "); b < a+4 {
		t.Error("spaces at the end are not counted:", a, b)
	}

	for _, c := range []struct {
		name, s string
		least   int // clusters
		most    int
		rtl     bool // the first one
	}{
		{"latin", "Hello, fine World", 17, 17, false},
		{"spaces", "a  b ", 5, 5, false},
		{"accents", "e\u0301a\u0308o", 3, 3, false},
		{"persian", "سلام دنیا", 7, 9, true},
		{"hebrew", "שלום", 4, 4, true},
		{"mixed", "abc שלום def", 12, 12, false},
		{"japanese", "日本語", 3, 3, false},
		{"emoji", "a👋🏽b", 3, 4, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := p.TextWidth(normal, c.s)
			cl := p.Clusters(normal, c.s)
			if len(cl) < c.least || len(cl) > c.most {
				t.Errorf("%d characters, want %d to %d: %v", len(cl), c.least, c.most, cl)
			}
			at, sum, left, right := 0, 0.0, math.Inf(1), math.Inf(-1)
			for _, k := range cl {
				if k.Start != at || k.End <= k.Start {
					t.Errorf("a character is %d:%d, after one that ends at %d", k.Start, k.End, at)
				}
				if k.Right < k.Left {
					t.Errorf("%q is less than nothing wide", c.s[k.Start:k.End])
				}
				at = k.End
				sum += k.Right - k.Left
				left, right = min(left, k.Left), max(right, k.Right)
			}
			if at != len(c.s) {
				t.Errorf("the last character ends at %d of %d", at, len(c.s))
			}
			if math.Abs(sum-w) > 1.5 || math.Abs(left) > 1 || math.Abs(right-w) > 1.5 {
				t.Errorf("%v wide, but the characters are %v and go from %v to %v", w, sum, left, right)
			}
			if len(cl) > 0 && cl[0].RTL != c.rtl {
				t.Error("goes from right to left:", cl[0].RTL)
			}
			if c.rtl && len(cl) > 1 && cl[0].Left < cl[len(cl)-1].Left {
				t.Error("the first character is not at the right:", cl)
			}
			for _, scale := range []float64{1, 1.5, 2} {
				g := p.DrawText(normal, c.s, microui.Hex(0x3060c0), scale)
				if g.W <= 0 || g.H <= 0 || len(g.Pix) != g.W*g.H*4 {
					t.Fatalf("at %v: %d by %d with %d bytes", scale, g.W, g.H, len(g.Pix))
				}
				if g.Left < -8 || float64(g.Left+g.W) > w*scale+8 || g.Top >= 0 || float64(-g.Top) > 32*scale {
					t.Errorf("at %v: drawn at %d,%d, %d by %d", scale, g.Left, g.Top, g.W, g.H)
				}
				x0, x1 := g.W, 0
				for i := 0; i < len(g.Pix); i += 4 {
					a := g.Pix[i+3]
					if g.Pix[i] > a || g.Pix[i+1] > a || g.Pix[i+2] > a {
						t.Fatal("not premultiplied:", g.Pix[i:i+4])
					}
					if a > 0 {
						x := i / 4 % g.W
						x0, x1 = min(x0, x), max(x1, x+1)
					}
				}
				if got := float64(x1-x0) / scale; got < w*0.6-6 || got > w+6 {
					t.Errorf("at %v: %v of %v wide is drawn", scale, got, w)
				}
			}
		})
	}

	// The color is that asked for, premultiplied.
	g := p.DrawText(large, "■MMM", microui.Color{R: 200, G: 100, B: 0, A: 128}, 2)
	best := [4]byte{}
	for i := 0; i < len(g.Pix); i += 4 {
		if g.Pix[i+3] > best[3] {
			best = [4]byte(g.Pix[i:])
		}
	}
	if d := func(a byte, b int) bool { return int(a) < b-6 || int(a) > b+6 }; d(best[3], 128) || d(best[0], 100) || d(best[1], 50) || d(best[2], 0) {
		t.Error("half transparent orange is", best)
	}
	if g := p.DrawText(normal, "   ", microui.Hex(0), 1); g.W != 0 && g.H != 0 {
		for i := 3; i < len(g.Pix); i += 4 {
			if g.Pix[i] != 0 {
				t.Fatal("spaces can be seen")
			}
		}
	}
	if g, plain := p.DrawText(large, "a", microui.Hex(0), 1), p.DrawText(normal, "a", microui.Hex(0), 1); g.H <= plain.H {
		t.Error("larger is not taller")
	}
}

var registered atomic.Int32

// Fonts checks that a font registered from a file is used. data is that of a
// font with an unusual width.
func Fonts(t *testing.T, p desk.Platform, data []byte) {
	// A name of its own each time: a font stays for as long as the program.
	family := fmt.Sprint("My Own ", registered.Add(1))
	p.DefineFont(110, host.Font{Family: family, Size: 40, Weight: 400})
	before := p.TextWidth(110, "iiiiiiii")
	p.RegisterFont(family, data)
	p.DefineFont(110, host.Font{Family: family, Size: 40, Weight: 400})
	after := p.TextWidth(110, "iiiiiiii")
	wide := p.TextWidth(110, "WWWWWWWW")
	if math.Abs(after-wide) > 0.5 || math.Abs(before-after) < 1 {
		t.Errorf("a registered monospace font has i %v and W %v wide; before, i was %v", after, wide, before)
	}
}
