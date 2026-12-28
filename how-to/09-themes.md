# 9. Themes

<img src="assets/09-themes.gif" width="330" alt="Switching between light, dark and several themes as the app runs">

Everything microui draws gets its colors from `ctx.Style`. We've left that alone so far, and
been given a dark one. There's a light one too, and `renderer.NativeTheme` returns either. If
that were all, this chapter would be a single line. But Daybook ought to have a color of its
own, so let's make its buttons blue, a nice strong `#2f6bff`, in both.

![Black text on strong blue is hard to read. On pale blue it isn't](assets/09-contrast.png)

In the dark theme that's perfect. This is the light one, and on the left, where the button has
exactly that blue, you have to look twice to read it. The text on it is the same `ColorText` that's used everywhere else, and in a
light theme that's nearly black. No single blue is right behind both white text and black.

So the button can't have *a color*. It has a rule for getting one: in the dark, the accent as
it is, and in the light, the accent with a good deal of white mixed in.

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

`a.Lerp(b, 0.62)` begins at `a` and goes 62% of the way to `b`. You'll see the strong color
return a line further down, as `ColorButtonHover`. The name undersells it. It's also what
fills switches, sliders and progress bars, and what marks the tab you're on, all of which
have no text on them.

## A theme is a small thing

Once colors come from rules, there's little left to choose:

```go
var themes = []theme{
	{"Ocean", microui.Hex(0x2f6bff), 12},
	{"Forest", microui.Hex(0x2f9e64), 18},
	{"Sunset", microui.Hex(0xe8590c), 8},
	{"Grape", microui.Hex(0x8b5cf6), 24},
	{"Ink", microui.Hex(0x64748b), 2},
}
```

![Ocean, Forest, Sunset and Grape](assets/09-themes.png)

Look closely at these four and you'll find that the backgrounds differ too. Sunset is faintly
warm, Forest faintly green. This is what makes them feel like themes rather than like the same
app with other buttons, and it's done by letting 7% of the accent into every surface:

```go
// A touch of the accent in every surface makes them belong together.
for _, id := range []microui.ColorID{
	microui.ColorBase, microui.ColorBaseHover, microui.ColorBaseFocus,
	microui.ColorWindowBG, microui.ColorPanelBG, microui.ColorTitleBG,
} {
	c[id] = c[id].Lerp(t.accent, 0.07)
}
```

You wouldn't notice it if you weren't told. You would notice if it were missing.

There's a duller half to this work. Every `Radius: 16` and `Radius: 12` that seemed harmless in
chapter 6 has to become `ctx.Style.Radius`, or else Ink, whose corners are nearly square, gets
square buttons on round cards. Themes are good at finding the numbers you meant to come back to.

## In every frame

The style is worked out at the top of `ui`:

```go
a.paper(a.look.apply(ctx))
```

That's every single time, though it hardly ever changes. It feels wrong, and it's a
few dozen assignments, too little to measure next to everything else that goes on. Think of
what we'd need in its place: something to notice that the user has picked another theme,
something to notice that the phone has switched to dark at sunset, and something to update
whatever had been drawn with the old colors. `ctx.Dark()` is simply different one evening, and
the next frame is dark.

Fonts are part of the style and come along in the same way. The empty family is the system's
own, which is usually what people are happiest reading. If you want to bring one with you,
hand it over once, in `main`:

```go aside
//go:embed Lora.ttf
var lora []byte

if n, ok := d.(*renderer.Native); ok { // a terminal has a font, and it isn't yours
	n.RegisterFont("Lora", lora)
}
```

Adding a theme is one line, so do add one. Then try black and white, with no accent at all,
and see which parts of Daybook turn out to have been relying on color to say something.

It's a good-looking app that jumps. A habit is finished and a circle is suddenly full. The last
one is finished and a banner is suddenly there. For something that wants you to feel you've
achieved something, it's rather curt about it.

---

[← 8. Navigation](08-navigation.md) · [Contents](README.md) · [10. Motion →](10-motion.md)
