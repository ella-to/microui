package main

import (
	"ella.to/microui"
	"ella.to/microui/renderer"
)

// theme is a name, a main color and a corner size. The other colors are made
// from the main color.
type theme struct {
	name   string
	accent microui.Color
	radius int
}

var themes = []theme{
	{"Ocean", microui.Hex(0x2f6bff), 12},
	{"Forest", microui.Hex(0x2f9e64), 18},
	{"Sunset", microui.Hex(0xe8590c), 8},
	{"Grape", microui.Hex(0x8b5cf6), 24},
	{"Ink", microui.Hex(0x64748b), 2},
}

// look is what was chosen in the settings.
type look struct {
	mode  int // 0 is like the device, 1 is light, 2 is dark
	theme int // index in themes
	font  int // index in families
	large bool
	ascii bool // gems are made of characters
}

var families = []string{"", "serif", "monospace"} // "" is the normal font of the device

// apply sets the style of everything that is shown after it. It returns the
// background color.
func (l look) apply(ctx *microui.Context) microui.Color {
	// A terminal doesn't tell us if it's dark, but most are.
	dark := l.mode == 2 || l.mode == 0 && (ctx.Dark() || inText(ctx))
	style, paper := renderer.NativeTheme(dark)
	t := themes[l.theme]
	white, black := microui.Hex(0xffffff), microui.Hex(0x000000)

	c := &style.Colors
	if dark {
		c[microui.ColorButton] = t.accent
		c[microui.ColorButtonHover] = t.accent.Lerp(white, 0.2)
		c[microui.ColorButtonFocus] = t.accent.Lerp(black, 0.2)
	} else { // the text is dark here, so buttons must be light
		c[microui.ColorButton] = t.accent.Lerp(white, 0.62)
		c[microui.ColorButtonHover] = t.accent
		c[microui.ColorButtonFocus] = t.accent.Lerp(white, 0.45)
	}
	// Mix a little of the main color into the backgrounds.
	for _, id := range []microui.ColorID{
		microui.ColorBase, microui.ColorBaseHover, microui.ColorBaseFocus,
		microui.ColorWindowBG, microui.ColorPanelBG, microui.ColorTitleBG,
	} {
		c[id] = c[id].Lerp(t.accent, 0.07)
	}

	style.Radius = t.radius
	font := renderer.Font{Family: families[l.font], Size: 16}
	if l.large {
		font.Size = 19
	}
	style.Font = font
	style.TitleFont = renderer.Font{Family: font.Family, Size: font.Size + 1, Weight: 600}

	if inText(ctx) { // a terminal has the same colors, but other sizes
		terminal := renderer.TerminalStyle()
		terminal.Colors = style.Colors
		style = terminal
	}
	*ctx.Style = style
	return paper.Lerp(t.accent, 0.05)
}
