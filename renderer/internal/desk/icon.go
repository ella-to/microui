package desk

import (
	"math"
	"strconv"
	"strings"
)

// icon is an icon's path, in a 24 by 24 box, made of straight lines.
type icon struct {
	lines [][]point
	solid bool // filled rather than drawn with lines 2 wide
}

type point struct{ x, y float64 }

// flatten turns a path into lines. The path is made of the commands M, L, C
// and Z: see microui.Icon.Path.
func flatten(path string) (lines [][]point) {
	f := strings.Fields(strings.NewReplacer("M", " M ", "L", " L ", "C", " C ", "Z", " Z ", ",", " ").Replace(path))
	num := func(i int) float64 {
		if i >= len(f) {
			return 0
		}
		v, _ := strconv.ParseFloat(f[i], 64)
		return v
	}
	var cur []point
	end := func() {
		if len(cur) > 0 {
			lines = append(lines, cur)
		}
		cur = nil
	}
	cmd := ""
	for i := 0; i < len(f); {
		if strings.Contains("MLCZ", f[i]) {
			cmd = f[i]
			i++
			if cmd == "Z" && len(cur) > 0 {
				first := cur[0]
				cur = append(cur, first)
				end()
				cur = []point{first} // more may follow from there
			}
			if cmd == "Z" {
				continue
			}
			if i >= len(f) {
				break
			}
		}
		switch cmd {
		case "M":
			if len(cur) == 1 {
				cur = nil // left by Z
			}
			end()
			cur = []point{{num(i), num(i + 1)}}
			i += 2
			cmd = "L"
		case "L":
			cur = append(cur, point{num(i), num(i + 1)})
			i += 2
		case "C":
			if len(cur) == 0 {
				cur = []point{{}}
			}
			a := cur[len(cur)-1]
			b, c, d := point{num(i), num(i + 1)}, point{num(i + 2), num(i + 3)}, point{num(i + 4), num(i + 5)}
			const steps = 16
			for k := 1; k <= steps; k++ {
				t := float64(k) / steps
				u := 1 - t
				w0, w1, w2, w3 := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
				cur = append(cur, point{w0*a.x + w1*b.x + w2*c.x + w3*d.x, w0*a.y + w1*b.y + w2*c.y + w3*d.y})
			}
			i += 6
		default:
			return lines // no path at all
		}
	}
	if len(cur) > 1 {
		end()
	}
	return lines
}

// draw returns how much of each pixel the icon covers, at size by size.
func (ic *icon) draw(size int) []byte {
	k := float64(size) / 24
	scaled := make([][]point, len(ic.lines))
	for i, l := range ic.lines {
		scaled[i] = make([]point, len(l))
		for j, p := range l {
			scaled[i][j] = point{p.x * k, p.y * k}
		}
	}
	if ic.solid {
		return fillLines(scaled, size)
	}
	return strokeLines(scaled, size, k)
}

// drawArc returns three quarters of a ring with lines so wide.
func drawArc(size int, width float64) []byte {
	var l []point
	r := float64(size)/2 - width/2 - 0.5
	for i := range 49 {
		sin, cos := math.Sincos(float64(i) / 48 * 1.5 * math.Pi)
		l = append(l, point{float64(size)/2 + r*cos, float64(size)/2 + r*sin})
	}
	return strokeLines([][]point{l}, size, width/2)
}

// strokeLines draws lines reaching half to each side, with round ends and
// corners: what is that near to a line is on it.
func strokeLines(lines [][]point, size int, half float64) []byte {
	out := make([]byte, size*size)
	for _, l := range lines {
		for i := range l {
			a := l[i]
			b := a
			if i+1 < len(l) {
				b = l[i+1]
			} else if len(l) > 1 {
				break
			}
			reach := half + 1
			x0, x1 := max(int(min(a.x, b.x)-reach), 0), min(int(max(a.x, b.x)+reach)+1, size)
			y0, y1 := max(int(min(a.y, b.y)-reach), 0), min(int(max(a.y, b.y)+reach)+1, size)
			dx, dy := b.x-a.x, b.y-a.y
			n := dx*dx + dy*dy
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					px, py := float64(x)+0.5-a.x, float64(y)+0.5-a.y
					t := 0.0
					if n > 0 {
						t = min(max((px*dx+py*dy)/n, 0), 1)
					}
					d := math.Hypot(px-t*dx, py-t*dy)
					c := uint8(min(max(half+0.5-d, 0), 1)*255 + 0.5)
					if at := &out[y*size+x]; c > *at {
						*at = c
					}
				}
			}
		}
	}
	return out
}

// fillLines fills what the lines go around. Each row of pixels is cut into
// thinner ones, whose ends are exact.
func fillLines(lines [][]point, size int) []byte {
	const thin = 8
	cover := make([]float64, size*size)
	type crossing struct {
		x   float64
		way int
	}
	var xs []crossing
	for row := range size * thin {
		y := (float64(row) + 0.5) / thin
		xs = xs[:0]
		for _, l := range lines {
			for i := range l {
				a, b := l[i], l[(i+1)%len(l)]
				if (a.y <= y) == (b.y <= y) {
					continue
				}
				way := 1
				if a.y > b.y {
					way = -1
				}
				xs = append(xs, crossing{a.x + (y-a.y)/(b.y-a.y)*(b.x-a.x), way})
			}
		}
		for i := 1; i < len(xs); i++ {
			for j := i; j > 0 && xs[j].x < xs[j-1].x; j-- {
				xs[j], xs[j-1] = xs[j-1], xs[j]
			}
		}
		wind := 0
		for i := range xs {
			if wind != 0 {
				x0, x1 := max(xs[i-1].x, 0), min(xs[i].x, float64(size))
				for x := int(x0); x < size && float64(x) < x1; x++ {
					cover[row/thin*size+x] += (min(x1, float64(x+1)) - max(x0, float64(x))) / thin
				}
			}
			wind += xs[i].way
		}
	}
	out := make([]byte, len(cover))
	for i, c := range cover {
		out[i] = uint8(min(max(c, 0), 1)*255 + 0.5)
	}
	return out
}
