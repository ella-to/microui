package desk

import (
	"encoding/binary"
	"math"
	"slices"
	"strings"
	"time"

	"ella.to/microui"
)

// Kinds of views, states and traits. The numbers are those of package scene.
const (
	kindGroup = iota + 1
	kindClip
	kindScroll
	kindButton
	kindBox
	kindText
	kindIcon
	kindField
	kindArea
	kindView
	kindImage
	kindSlider
	kindDate
	kindZoom
)

const (
	stateLoading = 1 << iota
	stateDisabled
	statePlatform
	stateCenter
	stateRight
	stateFocused
	stateInert
	statePressable
	stateLongPress
	stateClip
	stateSelected
	stateDrag
	swipeShift = 16
)

const (
	traitPassword      = 1 << 17
	traitReadOnly      = 1 << 18
	traitSelectOnFocus = 1 << 19
)

// reader reads a batch.
type reader struct {
	b []byte
}

func (r *reader) u32() uint32 {
	v := binary.LittleEndian.Uint32(r.b)
	r.b = r.b[4:]
	return v
}
func (r *reader) i32() int32   { return int32(r.u32()) }
func (r *reader) num() float64 { return float64(r.i32()) }
func (r *reader) f32() float64 { return float64(math.Float32frombits(r.u32())) }
func (r *reader) color() microui.Color {
	c := r.u32()
	return microui.Color{A: uint8(c >> 24), R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c)}
}
func (r *reader) str() string {
	n := int(r.u32())
	s := string(r.b[:n])
	r.b = r.b[(n+3)&^3:]
	return s
}

// Apply implements host.Host. See scene.go of internal/scene for the format.
func (h *Host) Apply(ops []byte) {
	r := &reader{ops}
	now := h.now()
	var entering []*view
	for len(r.b) > 0 {
		w := r.u32()
		slot := int(w >> 8)
		switch w & 255 {
		case 1: // create
			k := r.u32()
			v := &view{kind: int(k & 255), slot: int32(slot), parent: h.views[k>>8], fresh: true}
			v.pose.alpha, v.pose.scale = 1, 1
			switch v.kind {
			case kindField, kindArea:
				v.field = &field{v: v, goal: -1}
			case kindZoom:
				v.zoom = &zoom{v: v, k: 1}
			}
			for len(h.views) <= slot {
				h.views = append(h.views, nil)
			}
			h.views[slot] = v
			v.parent.kids = append(v.parent.kids, v)
			entering = append(entering, v)
		case 2: // remove
			v := h.views[slot]
			h.views[slot] = nil
			h.gone(v)
			v.detach()
		case 3: // move
			v := h.views[slot]
			before := r.u32()
			v.detach()
			at := len(v.parent.kids)
			if before != 0 {
				at = slices.Index(v.parent.kids, h.views[before])
			}
			v.parent.kids = slices.Insert(v.parent.kids, at, v)
		case 4:
			h.props(h.views[slot], r.u32(), r, now)
		case 5:
			h.bg = r.color()
		case 6: // forget
			h.gone(h.views[slot])
			h.views[slot] = nil
		case 7: // exit
			v := h.views[slot]
			h.views[slot] = nil
			h.gone(v)
			ms := time.Duration(r.u32()) * time.Millisecond
			v.leaving = now.Add(ms)
			if v.motion.exit != 0 {
				v.play = &play{effect: v.motion.exit, curve: v.motion.curve, start: now, for_: v.motion.for_, out: true}
			}
		default:
			panic("microui: bad batch")
		}
	}
	for _, v := range entering {
		v.fresh = false
		if v.motion.enter != 0 && v.slot >= 0 {
			v.play = &play{effect: v.motion.enter, curve: v.motion.curve, start: now, for_: v.motion.for_}
		}
	}
	on, off := h.focusOn, h.focusOff
	h.focusOn, h.focusOff = nil, nil
	switch {
	case on != nil && on.slot >= 0:
		h.setFocus(on, false)
	case off != nil && off == h.focus:
		h.setFocus(nil, false)
	}
	h.refresh()
}

// gone cuts a view's ties to what is going on: package scene has let go of it.
func (h *Host) gone(v *view) {
	v.slot = -1
	if h.focus == v {
		h.focus = nil
	}
	if h.popup != nil && h.popup.owner() == v {
		h.closePopup()
	}
}

func (h *Host) props(v *view, m uint32, r *reader, now time.Time) {
	was := v.target()
	seen := v.current(now) // as it is, from where it moves on
	if m&1 != 0 {
		v.x, v.y, v.w, v.h = r.num(), r.num(), r.num(), r.num()
		if v.zoom != nil {
			v.zoom.reset()
		}
	}
	if m&2 != 0 {
		v.clip = [4]float64{r.num(), r.num(), r.num(), r.num()}
	}
	if m&4 != 0 {
		s := r.str()
		if v.field != nil {
			v.field.set(s)
		} else {
			v.text = s
		}
	}
	if m&8 != 0 {
		v.font = r.i32()
	}
	if m&16 != 0 {
		v.ink = r.color()
	}
	if m&32 != 0 {
		for i := range v.fill {
			v.fill[i] = r.color()
		}
	}
	if m&64 != 0 {
		v.radius = r.num()
	}
	if m&128 != 0 {
		v.state = r.u32()
		if v.field != nil {
			// Only when it says so: it is not told again what it did not change.
			if v.state&stateFocused != 0 && h.focus != v {
				h.focusOn = v
			} else if v.state&stateFocused == 0 && h.focus == v {
				h.focusOff = v
			}
		}
	}
	if m&256 != 0 {
		v.icon = r.i32()
	}
	if m&512 != 0 {
		v.contentW, v.contentH = r.num(), r.num()
	}
	if m&1024 != 0 {
		x, y := r.num(), r.num()
		// A user in the middle of scrolling is at a fraction of a unit.
		if math.Abs(x-v.scrollX) >= 1 || math.Abs(y-v.scrollY) >= 1 {
			h.stopFling(v)
			v.scrollX, v.scrollY = x, y
		}
	}
	if m&2048 != 0 {
		v.pad = r.num()
	}
	if m&4096 != 0 {
		v.hint = r.str()
	}
	if m&8192 != 0 {
		v.traits = r.u32()
	}
	if m&16384 != 0 {
		v.accent = [2]microui.Color{r.color(), r.color()}
	}
	if m&32768 != 0 {
		v.shadow = r.num()
	}
	if m&65536 != 0 {
		v.pose = pose{alpha: r.f32(), scale: r.f32(), turn: r.f32(), x: r.num(), y: r.num()}
	}
	if m&131072 != 0 {
		w := r.u32()
		v.motion = motion{enter: microui.Effect(w), exit: microui.Effect(w >> 8), curve: microui.Curve(w >> 16), change: w>>24 != 0}
		v.motion.for_ = time.Duration(r.u32()) * time.Millisecond
		if h.look.Calm {
			v.motion.for_ = min(v.motion.for_, 150*time.Millisecond)
		}
	}
	if m&262144 != 0 {
		v.image, v.fit = r.i32(), microui.Fit(r.u32())
		v.url = r.str()
		if v.zoom != nil {
			v.zoom.reset()
		}
		if v.url != "" {
			h.fetch(v.url)
		}
	}
	if m&524288 != 0 {
		v.value = r.f32()
	}
	if m&1048576 != 0 {
		v.revealRight, v.revealLeft, v.handle = r.num(), r.num(), r.num()
	}
	// The view goes to its new place on its own, unless a hand is on it.
	if v.motion.change && !v.fresh && !h.look.Calm && !v.held && v.target() != was {
		v.tween = &tween{from: seen, start: now, for_: v.motion.for_, curve: v.motion.curve}
	}
}

// DefineIcon implements host.Host.
func (h *Host) DefineIcon(id int32, path string, solid bool) {
	h.icons[id] = &icon{lines: flatten(path), solid: solid}
}

// clean returns s with what cannot be in a line of text replaced.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		return r
	}, s)
}
