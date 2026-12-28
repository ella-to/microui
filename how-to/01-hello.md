# 1. Hello, screen

<img src="assets/01-hello.png" width="720" alt="The same two lines in a terminal and in a window">

Here's a whole app:

```go
func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("Tiny Wins")
	ctx.Text("Small things, done daily.")
}
```

- `BeginScreen` … `EndScreen`: a page that fills whatever it's on.
- `LayoutRow([]int{-1}, 0)`: one thing per row, as wide as possible.
- `Label` is one line. `Text` wraps.

And this starts it. Copy it once, forget it forever:

```go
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

## Run it three times

```sh
go run ./how-to/code/ch01                        # in your terminal
go run -tags desktop ./how-to/code/ch01          # in a window
go run ./cmd/microui run web ./how-to/code/ch01  # in your browser
```

Same code. You didn't choose a platform, and you won't have to until chapter 13.

Leave the terminal with <kbd>Ctrl</kbd>+<kbd>C</kbd>.

> [!WARNING]
> **Only call `EndScreen` if `BeginScreen` was `Active`.** That's why the `return`
> comes before the `defer`. It's the same for windows, dialogs, sheets and menus.
> For everything else, such as panels and views, always call the `End…`.

## Your own project

```sh
mkdir tinywins && cd tinywins
go mod init tinywins
go get ella.to/microui
```

Then paste the chapter's [`main.go`](code/ch01/main.go) in.

## Try it

1. Add a third line. Where does it go?
2. Make the window narrow. Which of the two lines wraps?
3. Change `-1` to `100`. Now try it in the terminal. Surprised? Chapter 4 explains.

---

[Contents](README.md) · [2. Your UI is a function →](02-one-idea.md)
