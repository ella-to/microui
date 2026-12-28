# 1. Show something on the screen

**The situation:** you keep forgetting to drink water. You decide to make a small app
that helps. Before it can count anything, it has to show something on the screen.

![Two lines of text, in a terminal and in a window](assets/01-hello.png)

## The whole program

This is all of it. Read it once, then we'll go through it.

```go
// Chapter 1: show something on the screen.
package main

import (
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct{}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("My Habits")
	ctx.Text("Drink more water.")
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	a := &app{}
	if err := renderer.Run(d, a.ui); err != nil {
		log.Fatal(err)
	}
}
```

## What each part does

**`app`** is where the app will keep its data. There's no data yet, so it's empty.

**`ui`** describes what's on the screen. Let's look at it line by line:

- `ctx.BeginScreen("today")` starts a screen that fills the whole window. The name is
  yours to choose.
- `.Active()` tells you if the screen is showing. If it isn't, we `return`.
- `defer ctx.EndScreen()` ends the screen when the function is done. Everything you
  begin, you also have to end.
- `ctx.LayoutRow([]int{-1}, 0)` says how to arrange things: one thing in each row, as
  wide as the screen. Chapter 4 explains the numbers.
- `ctx.Label` shows one line of text. `ctx.Text` also shows text, but continues on the
  next line if it's too long.

**`main`** starts the app. `renderer.New()` opens the terminal, the window or the page.
`renderer.Run` then shows what `ui` describes. You'll use the same `main` for a long
time, so you don't need to think about it now.

## Run it

```sh
go run ./how-to/code/ch01
```

You see two lines of text in your terminal. Press <kbd>Ctrl</kbd>+<kbd>C</kbd> to stop.

Now run the same program in your browser:

```sh
go run ./cmd/microui run web ./how-to/code/ch01
```

And in a window:

```sh
go run -tags desktop ./how-to/code/ch01
```

It's the same code each time. You write `ui` once, and microui shows it in the way that
fits the place where it runs.

## If something goes wrong

**The program stops with `clip stack underflow`.** You called `EndScreen` although the
screen wasn't active. Check that the `if ... return` comes before the
`defer ctx.EndScreen()`.

## Try it

Add a third line of text. Then change `"Drink more water."` to a very long sentence and
make the window narrow. `Text` continues on the next line. Change it to `Label` and see
the difference.

## Your own project

When you want to start your own app in its own folder:

```sh
mkdir myhabits
cd myhabits
go mod init myhabits
go get ella.to/microui
```

Then copy [`main.go`](code/ch01/main.go) into that folder and run `go run .`

**Next:** the app shows text, but you can't do anything with it. We'll add a button.

---

[Contents](README.md) · [2. Count glasses of water →](02-count-glasses.md)
