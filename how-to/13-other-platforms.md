# 13. Terminal, window, web and phone

**The situation:** at work, you always have a terminal open. It would be nice to have your habits there too, and to use them
without the mouse.

![The same app in a window, a terminal, a browser and at the size of a phone](assets/13-everywhere.png)

## Step 1: does it still work?

We haven't looked at the terminal since chapter 5. Try it:

```sh
go run ./how-to/code/ch13
```

Nearly everything works. Cards are areas of color, and round buttons are square. We used `unit` and the height of a line for all
sizes, so everything fits.

Only a few things should be different on each platform. We put them all into one file,
[`platform.go`](code/ch13/platform.go).

## Step 2: hide what doesn't make sense

In the settings, Maya can choose a font. In a terminal that does nothing, because the terminal has its own font. So we hide it
there:

```go
// inText reports whether the app runs in a terminal.
func inText(ctx *microui.Context) bool { return !ctx.Widgets.Has(microui.WidgetView) }
```

```go
if !inText(ctx) { // a terminal has its own font
	ctx.Segments(&l.font, "Sans", "Serif", "Mono")
	ctx.Switch("Larger text", &l.large)
}
```

## Step 3: use the keyboard

We want these keys:

| Key | What it does |
|---|---|
| <kbd>↑</kbd> <kbd>↓</kbd> | go to another habit |
| <kbd>Space</kbd> | count one more |
| <kbd>n</kbd> | new habit |
| <kbd>1</kbd> <kbd>2</kbd> <kbd>3</kbd> | go to another tab |

There are two functions for this. `ctx.TextInput()` returns the letters that were typed. `ctx.KeyPressed()` returns the other
keys, like the arrows.

```go
switch ctx.TextInput() {
case "1", "2", "3":
	a.tab = int(ctx.TextInput()[0] - '1')
case "n":
	a.adding = true
	a.draft = draft{goal: 1}
case " ":
	if h != nil {
		a.change(func() { h.tap(a.today) })
	}
}
```

(`h` is the habit that's open.) The arrows work like this:

```go
step := 0
if ctx.KeyPressed()&microui.KeyDown != 0 {
	step = 1
}
if ctx.KeyPressed()&microui.KeyUp != 0 {
	step = -1
}
if step != 0 && len(a.habits) > 0 {
	i := slices.Index(a.habits, h) // -1 if none is open
	i = min(max(i+step, 0), len(a.habits)-1)
	a.open(ctx, a.habits[i])
}
```

Before that, we need one check:

```go
if ctx.Focus() != 0 || a.adding || a.deleting || a.menu {
	return // somebody is typing, or a form or dialog is open
}
```

`Focus` is 0 when nobody is using a text field. Without this check, typing "Learn piano" as the name of a habit would open a new
form at the first `n`.

## Step 4: choose the size of the window

For a computer, we want to say how big the window is when it opens:

```go
// open opens a window. In a terminal there is none, so it opens the terminal.
func open() (renderer.Driver, error) {
	n, err := renderer.NewWindow(renderer.Window{
		Title: "My Habits", Width: 960, Height: 720, MinWidth: 320, MinHeight: 480,
	})
	if err == nil {
		return n, nil
	}
	return renderer.New()
}
```

This is safe everywhere. In the browser and on a phone the size is ignored. In a terminal there's no window, so it returns an
error, and we use `renderer.New` as before.

## Step 5: different code for one platform

Sometimes one platform needs its own code. In Go you do that with two files:

| File | Used for |
|---|---|
| `store_js.go` | only the browser, because the name ends with `_js` |
| `store.go`, with `//go:build !js` in the first line | everything else |

Both files have the same functions, so the rest of the app doesn't have to care. We'll use this in the next chapter.

Here's the [finished code of this chapter](code/ch13).

## If something goes wrong

**The app is bright white in a dark terminal.** A terminal doesn't tell us if it's dark, so `ctx.Dark()` is false there. Most
terminals are dark, so our app starts with the dark theme there.

## Try it

Use the app in the terminal for a while without touching the mouse. What can't you do? Add a key for it.

**Next:** you close the terminal, and open the app again the next morning. All your habits are gone.

---

[← 12. Big screens](12-big-screens.md) · [Contents](README.md) · [14. Save the data →](14-save.md)
