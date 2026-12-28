# 14. Saving and waiting

Writing a file isn't hard. What's hard is *when*, and the reason is a rule that has been in the
background since the second chapter: `ui` has to return quickly. While it's running, nothing is
drawn and nobody's finger is noticed. If it waits for a disk, the app stops for a moment. If it
waits for a server, it stops for as long as the server likes.

It's easiest to see with something that's slow on purpose. The form has a new button, for when you
can't think of anything.

<img src="assets/14-idea.gif" width="330" alt="Asking for an idea. The button spins until it arrives in the field">

The idea takes a second to arrive, as it would from a server. During that second the button turns,
and everything else goes on working. The waiting is done by a goroutine:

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

It must not touch the app. At any moment `ui` might be reading what it's writing. So it puts what
it found into a channel, which was made with room for one, so that it can leave the idea there and
go even if nobody is looking. In every frame `ui` checks:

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

There's one piece missing, and its absence is baffling the first time. The goroutine is finished,
the idea is in the channel, and the button keeps turning until you happen to move the mouse. `ui`
only runs when something has happened, and as far as anyone can tell, nothing has. `a.wake()` is
there to say that something did. In `main` it's connected to `renderer.Invalidate`, one of the few
functions that may be called from anywhere.

## Saving

Saving is the same thing the other way around. Whatever changes a habit sets `a.dirty`, and at the
end of each frame this has a look:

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

The habits are turned into bytes right here, before the goroutine starts, for the reason above:
once `data` exists, it's a copy, and the user can go on changing things. If they do while it's
being written, `dirty` is true again by the time that's done, and another round begins. Somebody
who presses very quickly causes only one write at a time, and the last one has everything.

Where it goes is decided in two functions, `read` and `write`. For most platforms they use a file:

```go
// Under another name first: a crash half way must not cost everything.
if err := os.WriteFile(name+".new", data, 0o600); err != nil {
	return err
}
return os.Rename(name+".new", name)
```

Why not simply write to the file? Because that begins by emptying it. If the battery dies in that
instant, the new version isn't there yet and the old one isn't there anymore. Renaming, on the other
hand, happens entirely or not at all.

## A browser that says no

A browser has no files, so `store_js.go` has a `read` and a `write` of its own, using
`localStorage`. That's a handful of lines, and it works. But some browsers refuse
`localStorage`, in private windows for example, and an app that forgets things is better than one
that doesn't start. Go turns a JavaScript exception into a panic, a panic can be recovered from, and
so that seemed to be taken care of.

To be sure, we told a browser to refuse, and got an empty page.

It turns out that Go only does this for exceptions thrown by a *call*. Here it's thrown earlier, by
merely looking at `localStorage`, and nothing on Go's side can catch that. So the property has to be
read by calling a function that reads properties:

```go
// storage returns localStorage. Some browsers refuse it, in private windows for
// instance, by throwing. Go makes a panic of that, which can be recovered from,
// but only if it happens in a Call: hence this detour.
func storage() js.Value {
	return js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
}
```

You're unlikely to need this particular detour. The part worth taking along is how it was found. The
code that handles failure is the only code in a program that you can write, read over, find
convincing, and never once have run.

Daybook keeps its habits now, though not the theme. Saving that too is a good exercise, mostly
because of a question it raises: what should happen when a new version of Daybook reads a file that
was written by an old one?

With this, a streak finally means something. Seven days in a row are seven actual days, and the
program was closed in between. That deserves more than a number.

---

[← 13. Platforms](13-platforms.md) · [Contents](README.md) · [15. A gem →](15-a-gem.md)
