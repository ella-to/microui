# 9. Themes

<img src="assets/09-themes.gif" width="330" alt="Changing the theme while the app runs">

![Ocean, Forest, Sunset and Grape](assets/09-themes.png)

All that microui draws gets its looks from `ctx.Style`. Change that, and everything
changes at once.

A theme here is three things: a name, a color, and how round corners are.

```go
var themes = []theme{
	{"Ocean", microui.Hex(0x2f6bff), 12},
	{"Forest", microui.Hex(0x2f9e64), 18},
	{"Sunset", microui.Hex(0xe8590c), 8},
	{"Grape", microui.Hex(0x8b5cf6), 24},
	{"Ink", microui.Hex(0x64748b), 2},
}
```

## Everything follows from one color

Start from microui's own light or dark, then mix the accent in:

```go
c := &style.Colors
if dark {
	c[microui.ColorButton] = t.accent
	c[microui.ColorButtonHover] = t.accent.Lerp(white, 0.2)
	c[microui.ColorButtonFocus] = t.accent.Lerp(black, 0.2)
} else { // text is dark here, also on buttons
	c[microui.ColorButton] = t.accent.Lerp(white, 0.62)
	c[microui.ColorButtonHover] = t.accent
	c[microui.ColorButtonFocus] = t.accent.Lerp(white, 0.45)
}
```

```go
// A touch of the accent in every surface makes them belong together.
for _, id := range []microui.ColorID{
	microui.ColorBase, microui.ColorBaseHover, microui.ColorBaseFocus,
	microui.ColorWindowBG, microui.ColorPanelBG, microui.ColorTitleBG,
} {
	c[id] = c[id].Lerp(t.accent, 0.07)
}
```

`a.Lerp(b, 0.07)` is `a`, 7% of the way to `b`. That little bit, in every surface,
is what makes a theme feel like one.

## Do it every frame

```go
a.paper(a.look.apply(ctx))
```

First thing in `ui`. It costs next to nothing. In return, when the phone goes dark
at sunset, `ctx.Dark()` changes and so do you.

## Fonts

```go
font := renderer.Font{Family: families[l.font], Size: 16}
if l.large {
	font.Size = 19
}
style.Font = font
```

`""` is the system's own font, usually the best choice. To bring one along,
`RegisterFont` takes a TTF or OTF file:

```go aside
//go:embed Lora.ttf
var lora []byte

if n, ok := d.(*renderer.Native); ok { // a terminal has no fonts
	n.RegisterFont("Lora", lora)
}
```

> [!WARNING]
> **Text on a button is `ColorText`.** In a light theme that's dark, so a strong blue
> button would be unreadable. Use a pale one there. It's why `apply` has an `if dark`.

> [!WARNING]
> **`ColorButtonHover` is more than hover.** Switches, sliders, progress bars and the
> selected tab use it too. Make it your accent, not something subtle.

> [!TIP]
> Hard-coded a `Radius: 16` somewhere? Now's the time to change it to
> `ctx.Style.Radius`. Themes find every shortcut you took.

## Try it

1. Add a theme with your favorite color. One line.
2. Make a black-and-white one. What needs a second look?
3. Let people choose the radius with a slider.

---

[← 8. More than one screen](08-screens.md) · [Contents](README.md) · [10. Make it move →](10-motion.md)
