# 13. Platforms

Between chapter 6 and now we've added cards, round buttons, swiping, themes, animation and
drawings, and didn't look at a terminal once. A terminal has no pixels. It has a grid of
characters, each with a color and a background. You'd be justified in expecting the worst.

![Daybook in a window, a terminal, a browser and at the size of a phone](assets/13-everywhere.png)

Most of it simply works. Cards became areas of color, round buttons became square ones, actions
that are swiped on a phone stand beside the row, and the week's chart is made of blocks. The
drawings of chapter 11 came through because their sizes were taken from the style. For the same
reason, what still has to differ between these four fits into one short file, and that file is what
this chapter is about.

## A color that got out

One thing did go wrong, and it had been wrong for three chapters.

![Bands of color running over the whole column behind the cards](assets/13-clip.png)

The fill behind each card runs down the entire column. To fill a card, `level` needs to know where
the card is, and at first it asked `ctx.GetClipRect()`: the area that can currently be drawn in. In
a window, each card is a surface of its own, so that area *is* the card, and the result was
perfect. In a terminal, a card is just a region of the grid. What can be drawn in is the whole list,
and so that's what got filled, once for each habit.

Nothing on any other platform could have shown us this. The code asked for one thing while meaning
another, and the two happened to be the same everywhere we'd looked. `level` is now handed a
rectangle that came from the layout, and that's the version you read in chapter 10. It's a good
reason to run a program somewhere unlike your own machine now and then, even if you don't expect
anybody to use it there.

## Asking the right question

A few settings make no sense in a terminal. It has a single font, chosen by its owner, so there
shouldn't be a choice of three. The question to ask is not *is this a terminal*, but whether it has
the thing you're about to use:

```go
// inText reports whether all there is are characters: in a terminal.
func inText(ctx *microui.Context) bool { return !ctx.Widgets.Has(microui.WidgetView) }
```

```go
if !inText(ctx) { // a terminal has one font, and its own say in it
	ctx.Segments(&l.font, "Sans", "Serif", "Mono")
	ctx.Switch("Larger text", &l.large)
}
```

The answer stays right if a renderer comes along that hadn't been thought of.

There's one thing a terminal doesn't know about itself, which is whether it's dark. `ctx.Dark()`
returns false there, and Daybook would come up in its light theme, a glaring sheet of white
on somebody's dark desktop. Most terminals are dark, so that's what we assume, and there's a setting for
those who disagree.

## Opening a window

Until now a window was whatever `renderer.New` thought reasonable. `NewWindow` lets us say:

```go
// open returns what to draw with: a window of our size where there are
// windows, the whole screen of a phone or a browser's page, or else the
// terminal.
func open() (renderer.Driver, error) {
	n, err := renderer.NewWindow(renderer.Window{
		Title: "Daybook", Width: 960, Height: 720, MinWidth: 320, MinHeight: 480,
	})
	if err == nil {
		return n, nil
	}
	return renderer.New()
}
```

On a phone and on the web there's no size to choose, and it returns what `New` would. In a program
built for the terminal it returns an error, and then we take `New`'s word for it. So these few
lines are right in all of them.

## Hands on a keyboard

Whoever runs Daybook in a terminal won't want to reach for the mouse. Arrows move through the
habits, the space bar counts, and <kbd>n</kbd> opens the form. The keys that were typed are in
`ctx.TextInput()`, those that type nothing in `ctx.KeyPressed()`, and on a phone both are empty,
so there's nobody to protect from this code. Except for one case:

```go
if ctx.Focus() != 0 || a.adding || a.deleting || a.menu {
	return // somebody is typing, or something else is in front
}
```

Without it, all goes well until somebody names a habit *Practice banjo*, and at the first *n* the
form is wiped and starts over.

## When the platform really is different

Sometimes there's no way around writing something twice. Go has this built in: a file whose name
ends in `_js.go` is only compiled for the web, and one that starts with `//go:build !js` for
everything else. Give both the same functions and the rest of the program needn't know. We
haven't needed that so far. The next chapter does.

Spend a few minutes with the terminal version and no mouse, and see where you get stuck. Whatever
it is, somebody with a window will be stuck there too.

When you've had enough, quit, and start it again. All your habits are gone, as they've been every
time since chapter 2. We've put this off long enough.

---

[← 12. Screen sizes](12-screen-sizes.md) · [Contents](README.md) · [14. Saving and waiting →](14-saving.md)
