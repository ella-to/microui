# 14. Save the data

**The situation:** Maya writes to you: "I had a streak of five days, and today everything is gone!" Of course. We never saved
anything.

Saving can take a moment, and that's a problem in an app. So first we'll learn how to do slow things.

## Step 1: something slow

Let's add a button "Idea?" to the form. It suggests a habit. It takes one second, as if it asked a server.

<img src="assets/14-idea.gif" width="330" alt="Pressing Idea. The button spins for a second, then an idea is in the field">

What happens if you wait for one second inside `ui`? For that second, the app is frozen: nothing moves, and no button works. So
never wait inside `ui`. Do it in a goroutine:

```go
// think asks for an idea in the background.
func (a *app) think() {
	a.thinking = true
	go func() {
		a.ideas <- idea()
		a.wake()
	}()
}
```

The goroutine must not change the app's data, because `ui` could be reading it at the same moment. So it puts the result into a
channel instead.

`ui` looks into that channel every time it runs:

```go
// thought takes the idea out of the channel, if there is one.
func (a *app) thought() {
	select {
	case name := <-a.ideas:
		a.thinking = false
		a.draft.name = name
	default: // not yet
	}
}
```

If there's something in it, we use it. If not, `default` continues at once.

There's one more thing: `a.wake()`. `ui` only runs when something happens, for example a press or a key. When the goroutine is
done, microui doesn't know about it. So we have to tell it to run `ui` again. In `main`, `wake` is set to `renderer.Invalidate`,
which does that.

## Step 2: save in the background

Now we can save in the same way. Whenever a habit changes, we set `a.dirty = true`. At the end of `ui` we check it:

```go
if a.writing || !a.dirty {
	return
}
a.dirty = false
data := pack(a.habits) // before the goroutine starts
if slices.Equal(data, a.written) {
	return
}
a.written, a.writing = data, true
go func() {
	a.wrote <- a.keep(data)
	a.wake() // run ui again, in case something changed meanwhile
}()
```

- If we're already saving, or nothing has changed, there's nothing to do.
- We make the JSON first, and start the goroutine after that. So the goroutine has its own copy, and Maya can keep pressing
  buttons.
- If something changes while it's saving, `dirty` is true again, and it saves once more afterwards.

When the app starts, `main` reads the file and turns the JSON back into habits.

## Step 3: write the file

```go
// Write a new file first, so that the old one is safe until this is done.
if err := os.WriteFile(name+".new", data, 0o600); err != nil {
	return err
}
return os.Rename(name+".new", name)
```

We write a new file first, then rename it to the right name. Why? If the computer turns off while the file is being written, you
have half a file, and all habits are lost. This way, the old file stays until the new one is complete.

## Step 4: save in the browser

A browser has no files, but it has `localStorage`. So here we need the two files from chapter 13: [`store.go`](code/ch14/store.go)
and [`store_js.go`](code/ch14/store_js.go). Both have a function `read` and a function `write`.

Some browsers don't allow `localStorage`, for example in some private windows. Then the app should still start, only without
saving:

```go
// storage returns localStorage. Some browsers don't allow it and throw an
// exception. Go can only recover from that if it happens in a Call.
func storage() js.Value {
	return js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
}
```

It has to be written this way. With the shorter `js.Global().Get("localStorage")`, the app crashes in those browsers, and
`recover` doesn't help. We tried it.

Here's the [finished code of this chapter](code/ch14).

## If something goes wrong

**The result only appears when you move the mouse.** You forgot `a.wake()` at the end of the goroutine.

**Nothing is saved, and there's no error.** Check that `main` sets `a.keep = write`.

## Try it

The theme isn't saved yet. Save it too. What should your app do with an old file that has no theme in it?

**Next:** Maya has watered her plants for seven days in a row. She deserves a prize.

---

[← 13. Terminal, window, web and phone](13-other-platforms.md) · [Contents](README.md) · [15. A prize in 3D →](15-3d-prize.md)
