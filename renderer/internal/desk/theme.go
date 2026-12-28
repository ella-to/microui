package desk

import (
	"ella.to/microui"
	"ella.to/microui/renderer/internal/host"
)

// style is what a button, field or other control looks like.
type style struct {
	platform  bool
	font      int32
	ink       microui.Color
	fill      [4]microui.Color // at rest, under the mouse, pressed or focused; border
	radius    float64
	accent    microui.Color
	selection microui.Color
}

// systemFont is the font of controls with the system's look. The UI's fonts
// have positive numbers.
const systemFont = -1

// style returns how v is to look: as the UI's style says or, with
// microui.LookPlatform, much like the system's own controls. They are drawn
// here all the same, so that they can be animated and clipped like the rest.
func (h *Host) style(v *view) style {
	if v.state&statePlatform == 0 {
		return style{font: v.font, ink: v.ink, fill: v.fill, radius: v.radius, accent: v.accent[0], selection: v.accent[1]}
	}
	size := map[System]float64{Mac: 13, Windows: 14, Linux: 14.5}[h.sys] * h.look.TextScale
	if f := h.fonts[systemFont]; f == nil || f.spec.Size != size {
		h.DefineFont(systemFont, host.Font{Size: size, Weight: 400})
		h.dropTexts(systemFont)
	}
	accent := h.look.Accent
	if accent.A == 0 {
		accent = map[System]microui.Color{Mac: microui.Hex(0x007aff), Windows: microui.Hex(0x0067c0), Linux: microui.Hex(0x3584e4)}[h.sys]
	}
	s := style{platform: true, font: systemFont, accent: accent, selection: accent.WithAlpha(110)}
	// Whether the system is dark says less than whether the window is.
	dark := h.contrast() == microui.Hex(0xffffff)
	white := func(a uint8) microui.Color { return microui.Color{R: 255, G: 255, B: 255, A: a} }
	black := func(a uint8) microui.Color { return microui.Color{A: a} }
	s.ink = black(217)
	if dark {
		s.ink = white(235)
	}
	field := v.kind != kindButton && v.kind != kindSlider
	switch {
	case h.sys == Mac && dark:
		s.radius, s.fill = 6, [4]microui.Color{white(56), white(56), white(90), white(20)}
		if field {
			s.fill = [4]microui.Color{white(18), white(18), white(18), white(36)}
		}
	case h.sys == Mac:
		s.radius, s.fill = 6, [4]microui.Color{white(255), white(255), microui.Hex(0xe4e4e4), black(38)}
	case h.sys == Windows && dark:
		s.radius, s.fill = 4, [4]microui.Color{white(15), white(21), white(8), white(24)}
	case h.sys == Windows:
		s.radius, s.fill = 4, [4]microui.Color{white(255), microui.Hex(0xf6f6f6), microui.Hex(0xf2f2f2), black(30)}
	case dark:
		s.radius, s.fill = 9, [4]microui.Color{white(26), white(38), white(76), {}}
	default:
		s.radius, s.fill = 9, [4]microui.Color{black(20), black(31), black(61), {}}
	}
	if v.kind == kindSlider {
		s.fill[2] = s.ink.WithAlpha(50)
	}
	return s
}

// dropTexts forgets the pictures of text in a font.
func (h *Host) dropTexts(font int32) {
	for k := range h.texts {
		if k.font == font {
			delete(h.texts, k)
		}
	}
}
