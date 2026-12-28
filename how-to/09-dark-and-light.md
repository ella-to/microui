# 9. Dark, light and colors

**The situation:** the app is dark. That's good at night, but outside in the sun Maya can't read it. She'd also
like it in green, because that's her favorite color.

<img src="assets/09-themes.gif" width="330" alt="Changing between light, dark and different colors">

## Step 1: light and dark

All colors, fonts and sizes are in `ctx.Style`. If you change the style, the whole app changes.

microui has a light and a dark style ready for you:

```go aside
style, background := renderer.NativeTheme(dark)
*ctx.Style = style
```

`ctx.Dark()` tells you if the phone or computer is set to dark. So we can follow it, or let Maya choose:

```go
dark := l.mode == 2 || l.mode == 0 && ctx.Dark()
```

`mode` 0 means "same as the device", 1 is always light, 2 is always dark.

## Step 2: your own colors

A theme in our app is a name, one main color, and how round the corners are:

```go
var themes = []theme{
	{"Ocean", microui.Hex(0x2f6bff), 12},
	{"Forest", microui.Hex(0x2f9e64), 18},
	{"Sunset", microui.Hex(0xe8590c), 8},
	{"Grape", microui.Hex(0x8b5cf6), 24},
	{"Ink", microui.Hex(0x64748b), 2},
}
```

![Four of the themes](assets/09-themes.png)

Now we use that color for the buttons. This is where many people make a mistake. Look at the button on the left:

![Black text on dark blue is hard to read, on light blue it's easy](assets/09-contrast.png)

In the light theme the text is black, and black on strong blue is hard to read. So in the light theme we mix the
color with white first:

```go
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
```

`a.Lerp(b, 0.62)` mixes two colors. 0 is only `a`, 1 is only `b`, and 0.62 is a bit more than half `b`.

`ColorButtonHover` isn't only for hovering. Switches, sliders, progress bars and the selected tab use it too.
They have no text on them, so they can have the strong color.

## Step 3: a little color everywhere

If only the buttons change, it doesn't look like a new theme. So we mix 7% of the main color into the
backgrounds too:

```go
// Mix a little of the main color into the backgrounds.
for _, id := range []microui.ColorID{
	microui.ColorBase, microui.ColorBaseHover, microui.ColorBaseFocus,
	microui.ColorWindowBG, microui.ColorPanelBG, microui.ColorTitleBG,
} {
	c[id] = c[id].Lerp(t.accent, 0.07)
}
```

You hardly see it, but it makes everything fit together.

## Step 4: use the theme

We do this at the start of `ui`, before anything is shown:

```go
a.paper(a.look.apply(ctx))
```

`a.look` is what Maya chose in the settings. `apply` does steps 1 to 3 and returns the background color. `a.paper` sets that
color behind everything.

It runs every time, also when nothing changed. That's no problem, it's very fast. And it means that when the
phone changes to dark in the evening, the app does too.

Then we need a settings screen, so Maya can choose. It's one more tab, with things you know already:
[`settings.go`](code/ch09/settings.go).

## Step 5: fonts

The font is in the style too:

```go
font := renderer.Font{Family: families[l.font], Size: 16}
if l.large {
	font.Size = 19
}
style.Font = font
```

An empty `Family` is the normal font of the device. If you want to bring your own font, add the file to your
program:

```go aside
//go:embed Lora.ttf
var lora []byte
```

and register it in `main`:

```go aside
if n, ok := d.(*renderer.Native); ok { // not in a terminal
	n.RegisterFont("Lora", lora)
}
```

Here's the [finished code of this chapter](code/ch09).

## If something goes wrong

**Some corners don't change with the theme.** Somewhere you wrote a number, like `Radius: 16`. Use
`ctx.Style.Radius`.

## Try it

Add a theme with your own favorite color. It's one line.

**Next:** Maya finishes her last habit for today, and a check mark appears. That's all. It should feel better than
that.

---

[← 8. More screens](08-more-screens.md) · [Contents](README.md) · [10. Animation →](10-animation.md)
