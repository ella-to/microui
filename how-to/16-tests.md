# 16. Test it like a user

Your UI is a function. So a test can call it, press things, and *read the screen*.

```go aside
u := newUser(t, 44, 50)      // somebody with a small terminal
u.types("n")                 // the shortcut for a new habit
u.click("What would you like to do?", 2)
u.types("Water the plants")
u.click("Add habit", 2)
u.mustSee("Water the plants")
```

No browser, no simulator, no waiting. All the tests of this chapter take less than
a second:

```sh
go test ./how-to/code/ch16
```

## Somebody to do the clicking

`NewHeadless` is a terminal that isn't there. Draw a frame, and get it as text:

```go
// look draws a frame, and returns what is on the screen.
func (u *user) look() string {
	u.ctx.InputViewport(u.w, u.h, microui.Insets{})
	u.ctx.Begin()
	u.app.ui(u.ctx)
	u.ctx.End()
	renderer.Draw(u.term, u.ctx, u.term.Background())
	return u.term.Text()
}
```

`click` finds a word on that screen and presses it. The whole
[`user`](code/ch16/main_test.go) is seventy lines. Take it with you.

## Three kinds worth having

**What people do.** Add a habit. Is it there, *and* was it saved?

**What's easy to get wrong.** No screen at all, just a table:

```go
{"", 0},
{"x", 1},
{"xxx", 3},
{"xx.", 2}, // today is not over
{"xx..", 0},
{"x.xx", 2},
```

**Every size there is.** It only checks that nothing breaks, and it finds a lot:

```go
// TestAnySize looks at every screen in many sizes. It checks only that nothing
// breaks: there is no wrong size.
func TestAnySize(t *testing.T) {
	for w := 1; w < 160; w += 13 {
		for h := 1; h < 60; h += 11 {
			u := newUser(t, w, h)
			for u.app.tab = range tabs {
				u.look()
			}
			u.app.nav.Push("/habit/water")
			u.look()
			u.app.nav.Push("/habit/of-somebody-else")
			u.look()
			u.app.adding = true
			u.look()
		}
	}
}
```

## Make room for tests

`newApp()` neither reads nor writes your files. Only `main` connects it to the real
world:

```go
a.keep = write
a.load()
```

A test puts something else there. Forget this, and running the tests overwrites
your own habits.

> [!WARNING]
> **Move the mouse and draw two frames before you click.** One to find the window
> under it, one to find the control. Real people can't click faster than that, but
> tests can.

> [!TIP]
> **When a test fails, print the screen.** `mustSee` does. You'll see what's wrong
> before you've read the message.

## Try it

1. Test that Escape closes the form.
2. Find a bug in your version from an earlier chapter. Write the test first.
3. Swipe actions are buttons in a terminal. Test *Reset*.

---

[← 15. A prize, in 3D](15-3d.md) · [Contents](README.md) · [17. Ship it →](17-ship.md)
