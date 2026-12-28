# 16. Testing

While this book was being written, Daybook had a bug that nobody could see. Everything looked right.
Habits could be added, counts went up, `a.dirty` was set, the bytes were put together, the goroutine ran,
and there was no error. Then the page was reloaded, and everything was as it had been before.

In `main`, one line was missing, the one that says what to save *with*. In its place was a stand-in that
accepts everything and does nothing, put there so that tests wouldn't write to the real file. The tests
passed.

There are two lessons in this, and the chapter is about the first: how to have tests that would notice most
things. The second is that you should also close the program and open it again.

## Reading the screen

User interfaces have a reputation for being hard to test. You need a browser, or a simulator, and
something that finds buttons by names that change. Daybook is a function that describes a screen, and one
of the things that can show it is a terminal. A terminal is text, and tests are good at text.

`renderer.NewHeadless` makes a terminal that only exists in memory. This is what's on it after
<kbd>n</kbd> was pressed, exactly as a test gets to see it:

```text
New habit

What would you like to do?           Idea?

■   ■   ♡   ☼   ☾   ☏   o   ⌂   ■

♥   ♥   ♥   ♥   ♥

1 a day                     1

                Add habit
```

A test finds words on that screen and presses them, as a person would:

```go aside
u := newUser(t, 44, 50)
u.types("n")
u.click("What would you like to do?", 2)
u.types("Water the plants")
u.click("Add habit", 2)
u.mustSee("Water the plants")
```

It doesn't know what the button is called in the code, or that it's a button. You can rewrite the form
completely, and this will go on passing for as long as somebody could still add a habit.

`newUser` and the rest are [ours](code/ch16/main_test.go), about seventy lines, and you're welcome to
them. At their core is one function that draws a frame and returns it:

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

`click` moves the mouse there and then draws *two* frames before it presses. In the first, microui finds
out which window the mouse is over, in the second which control. People are far too slow to notice. A test
isn't, and one that leaves this out misses a perfectly good button and blames the app.

## What to test

Something like the above, for each thing that people come to do. When it fails, print the whole screen, as
`mustSee` does. More often than not you'll see what's wrong before you've read what was expected.

Where the logic is fiddly, leave the screen out of it. A streak has exactly the kind of edges that get
broken by accident, and a table shows them at a glance:

```go
for _, c := range []struct {
	days string // the last is today; x is complete
	want int
}{
	{"", 0},
	{"x", 1},
	{"xxx", 3},
	{"xx.", 2}, // today is not over
	{"xx..", 0},
	{"x.xx", 2},
} {
```

And then a test that knows nothing at all about Daybook, and is worth more than it looks:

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

It opens every screen at nearly eighty sizes, down to a single character, and is satisfied if nothing
crashes. It takes no effort to write and none to maintain, and it'll be the one that catches you
dividing by the width of something that isn't there. It has a blind spot, though: it walked straight
past the layout in chapter 12 whose names had vanished, because that didn't crash. That one was found by
printing the screen and looking at it.

## A place to put the stand-in

None of this would be possible if the app read its file by itself. Tests would start with whatever was on
your computer, and end by overwriting it. So `newApp` knows nothing about files, and `main` connects the
two:

```go
a.keep = write
a.load()
```

The first of these is the line that was missing. A test can put something else there, and look at what
would have been written. What no test in this file can check is `main`, and that's where the bug was, which
is why it's kept so short.

Try breaking Daybook on purpose, in a way you think is likely, and see if a test notices. If none does, you
know which one to write.

There's one thing left. All of this is still on your machine.

---

[← 15. A gem](15-a-gem.md) · [Contents](README.md) · [17. Release →](17-release.md)
