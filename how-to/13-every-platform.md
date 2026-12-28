# 13. Every platform

![A window, a terminal, a browser and a phone's size](assets/13-everywhere.png)

You've been writing for every platform since chapter 1. This is the last bit:
feeling at home on each.

| | How it's shown | Measured in |
|---|---|---|
| iPhone, Android | the platform's own controls | points |
| Browser | the page's own elements | CSS pixels |
| macOS, Windows, Linux window | the graphics card | points |
| Terminal | characters | characters |

## Ask what it can do

Not "is this Windows?" but "are there views here?"

```go
// inText reports whether all there is are characters: in a terminal.
func inText(ctx *microui.Context) bool { return !ctx.Widgets.Has(microui.WidgetView) }
```

That's true for a terminal only. It leaves out what makes no sense there:

```go
if !inText(ctx) { // a terminal has one font, and its own say in it
	ctx.Segments(&l.font, "Sans", "Serif", "Mono")
	ctx.Switch("Larger text", &l.large)
}
```

## A window of your own

```go
// open returns what to draw with: a window of our size where there are
// windows, the whole screen of a phone or a browser's page, or else the
// terminal.
func open() (renderer.Driver, error) {
	n, err := renderer.NewWindow(renderer.Window{
		Title: "Tiny Wins", Width: 960, Height: 720, MinWidth: 320, MinHeight: 480,
	})
	if err == nil {
		return n, nil
	}
	return renderer.New()
}
```

`NewWindow` makes a window where there are windows. On phones and the web there's
nothing to configure, and it just works. In a terminal build it returns an error,
and we take what `New` gives us.

## Shortcuts

```go
if ctx.Focus() != 0 || a.adding || a.deleting || a.menu {
	return // somebody is typing, or something else is in front
}
```

`TextInput` is what was typed, `KeyPressed` the keys that type nothing: arrows,
Escape. A phone has neither, so nothing happens there, and nobody has to check.

> [!WARNING]
> **`ctx.Focus() != 0` first.** Without it, typing "banana" into a field opens the
> "new habit" form at the first *n*.

## Different code for different platforms

Go does this by itself. A file called `store_js.go` is only built for the web. One
that begins with `//go:build !js` is built for all the others. You'll need that in
the next chapter.

> [!WARNING]
> **A terminal doesn't tell you if it's dark.** `ctx.Dark()` is false there. Most
> terminals are dark, so this app assumes so.

> [!TIP]
> **Want iPhone buttons on an iPhone?** `ctx.Style.Look = microui.LookPlatform`
> leaves the looks of buttons and fields to the platform. Your colors no longer
> apply to those.

## Try it

1. Play with `go run ./how-to/code/ch13` in a terminal, with only the keyboard.
2. Add <kbd>/</kbd> to search. Where should it show?
3. Run it in a browser, then make the page as narrow as a phone.

---

[← 12. Every screen size](12-every-size.md) · [Contents](README.md) · [14. Slow things, saved things →](14-slow-things.md)
