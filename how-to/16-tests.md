# 16. Tests

**The situation:** you change something in the form. It looks fine. A day later, Maya writes that she can't add habits anymore.

To find this before Maya does, you could try everything by hand after each change. Or you write tests that do it for you.

## Step 1: an app without a window

`renderer.NewHeadless` is a terminal that only exists in memory. The app runs in it, and the test can read what's on the screen. This
is the form, as a test sees it:

```text
New habit

What would you like to do?           Idea?

■   ■   ♡   ☼   ☾   ☏   o   ⌂   ■

♥   ♥   ♥   ♥   ♥

1 a day                     1

                Add habit
```

It's only text. So a test can look for words in it, and press them.

## Step 2: do what Maya does

This test adds a habit in the same way as Maya:

```go aside
u := newUser(t, 44, 50)
u.types("n")
u.click("What would you like to do?", 2)
u.types("Water the plants")
u.click("Add habit", 2)
u.mustSee("Water the plants")
```

`newUser` starts the app in a terminal that is 44 letters wide and 50 lines high. The `2` means: click two letters to the
right of where the text starts.

The test says: press `n`, click the text field, type a name, click "Add habit", and then "Water the plants" must be on the screen. If you
break the form, this test fails.

`newUser`, `click` and `mustSee` aren't part of microui. We wrote them for this app, and you can
[copy them](code/ch16/main_test.go). They all use this function, which runs `ui` once and returns the screen as text:

```go
// look runs ui once, and returns what is on the screen.
func (u *user) look() string {
	u.ctx.InputViewport(u.w, u.h, microui.Insets{})
	u.ctx.Begin()
	u.app.ui(u.ctx)
	u.ctx.End()
	renderer.Draw(u.term, u.ctx, u.term.Background())
	return u.term.Text()
}
```

## Step 3: test the calculations

For a calculation like the streak you don't need a screen. Make a list of cases, and check each one:

```go
for _, c := range []struct {
	days string // the last is today; x is complete
	want int
}{
	{"", 0},
	{"x", 1},
	{"xxx", 3},
	{"xx.", 2}, // today isn't over yet
	{"xx..", 0},
	{"x.xx", 2},
} {
```

## Step 4: try every size

This test opens every screen in many sizes, also very small ones, and only checks that nothing crashes:

```go
// TestAnySize opens every screen in many sizes, and checks that nothing crashes.
func TestAnySize(t *testing.T) {
	for w := 1; w < 160; w += 13 {
		for h := 1; h < 60; h += 11 {
			u := newUser(t, w, h)
			for u.app.tab = range tabs {
				u.look()
			}
			u.app.nav.Push("/habit/water")
			u.look()
			u.app.nav.Push("/habit/gone")
			u.look()
			u.app.adding = true
			u.look()
		}
	}
}
```

It's short, and it finds mistakes that you'd never think of, like dividing by a width that is 0.

## Step 5: run them

```sh
go test ./how-to/code/ch16
```

It takes a few seconds. Do it before you give a new version to anybody.

## If something goes wrong

**A test clicks a button and nothing happens.** After moving the mouse, run `ui` two times before you press. microui needs that to notice
what's under the mouse. A real person is so slow that it's never a problem.

**All tests pass, but the app doesn't save.** That happened to us while we wrote this book. The tests don't write to a real file, or they
would overwrite *your* habits. So `main` connects the app with the file, and tests don't run `main`:

```go
a.keep = write
a.load()
```

We had forgotten the first line. So once in a while, close the app yourself, open it again, and look if everything is still there.

## Try it

Break the app on purpose, for example by deleting a line in the form. Does a test fail? If not, write one that does.

**Next:** it works, and you have tests. Time to give it to more people.

---

[← 15. A prize in 3D](15-3d-prize.md) · [Contents](README.md) · [17. Give it to people →](17-share.md)
