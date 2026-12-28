# 14. Slow things, saved things

<img src="assets/14-idea.gif" width="330" alt="Asking for an idea, which takes a moment, and adding it">

One rule: **`ui` never waits.** Not for a file, not for a server. While it waits,
the app is frozen.

So let somebody else wait. There are three parts to it.

**1. Send a goroutine**

```go
// think asks for an idea, and carries on.
func (a *app) think() {
	a.thinking = true
	go func() {
		a.ideas <- idea()
		a.wake()
	}()
}
```

**2. Look whether it's back**, in every frame

```go
// thought picks up the idea, if it is there.
func (a *app) thought() {
	select {
	case name := <-a.ideas:
		a.thinking = false
		a.draft.name = name
	default: // not yet
	}
}
```

**3. Wake the app up.** Nothing is happening on the screen, so nothing runs. That's
`a.wake`, set in `main`:

```go aside
a.wake = func() { renderer.Invalidate(d) }
```

Meanwhile, the button spins and can't be pressed twice:

```go
if ctx.ButtonLoading("Idea?", a.thinking).Submitted() {
	a.think()
}
```

## Saving

Nobody should have to press Save. Whatever changes the habits says so, with
`a.dirty = true`. At the end of each frame, this looks at it:

```go
if a.writing || !a.dirty {
	return
}
a.dirty = false
data := pack(a.habits) // now, as only this goroutine may look at them
if slices.Equal(data, a.written) {
	return
}
a.written, a.writing = data, true
go func() {
	a.wrote <- a.keep(data)
	a.wake() // so that what has changed meanwhile is saved as well
}()
```

However fast you press, only one save runs at a time, and the last one has it all.

## Where to?

A file, on most platforms:

```go
// file is where the habits are kept.
func file() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "tinywins", "habits.json"), nil
}
```

And in a browser, which has no files, [`store_js.go`](code/ch14/store_js.go) uses
`localStorage`. Two files, the same two functions, and the rest of the app has no
idea.

> [!WARNING]
> **The goroutine must not touch the app.** `ui` may be reading `a.habits` at that
> very moment. Give it a copy (here, the bytes to write), and get the answer back
> through a channel.

> [!WARNING]
> **Give the channel room for one:** `make(chan string, 1)`. Without it, the
> goroutine gets stuck if nobody is looking.

> [!WARNING]
> **Write a new file, then rename it.** If the battery dies while you're writing over
> the old one, both are gone.

> [!WARNING]
> **There may be nowhere to save.** `os.UserConfigDir` can fail, and a browser's
> private window may refuse. Return an error and carry on: an app that forgets is
> better than one that doesn't start.

## Try it

1. Have `idea` fail now and then. What should people see?
2. Ask a real server, with `net/http`. (In a browser, the server must allow it.)
3. Save the theme as well.

---

[← 13. Every platform](13-every-platform.md) · [Contents](README.md) · [15. A prize, in 3D →](15-3d.md)
