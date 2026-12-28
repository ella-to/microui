# 1. The smallest program

Daybook will one day answer a single question every morning: what's left to do
today? Before it can answer anything it has to appear, so that's all we'll ask of it
in this chapter.

![The same two lines in a terminal and in a window](assets/01-hello.png)

This function is the entire user interface:

```go
func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("Daybook")
	ctx.Text("Nothing written down yet.")
}
```

A *screen* fills whatever the program has been given: all of a phone, a browser's
page, a window, a terminal. Inside it, `LayoutRow` says how things will be arranged.
Here that's one column as wide as possible, and chapter 4 is about what else it can
say. `Label` writes one line. `Text` does too, but wraps when it runs out of room.

The `return` near the top looks like an odd thing to need. `BeginScreen` tells you
whether the screen is really there, and if it isn't, there's nothing to describe and
nothing to end. Call `EndScreen` anyway and microui panics with `clip stack
underflow`, a message that doesn't exactly point at the cause. Dialogs, sheets and
menus, which are absent most of the time, follow the same pattern, so it's worth
getting used to it while it's still easy.

The rest of the program finds something to draw with and hands it the function:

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

Run it in your terminal, and leave it again with <kbd>Ctrl</kbd>+<kbd>C</kbd>. Then
run the same file twice more:

```sh
go run ./how-to/code/ch01
go run ./cmd/microui run web ./how-to/code/ch01
go run -tags desktop ./how-to/code/ch01
```

The first draws with characters. The second opens a web page, and if you inspect it
you'll find ordinary elements with your text in them. The third opens a window whose
every pixel was drawn by your graphics card. Look through the program again for the
line that decides this. There isn't one.

What makes it possible is that `ui` doesn't draw. It leaves behind a description (a
label here, some text there) and a *renderer* turns that into whatever the platform
understands. Go picks the renderer when it builds the program. Our function never
finds out which one it was, and for most of this book we won't either.

To begin a project of your own, outside of this repository:

```sh
mkdir daybook && cd daybook
go mod init daybook
go get ella.to/microui
```

and copy [`main.go`](code/ch01/main.go) into it.

Daybook now says that nothing has been written down yet, which is accurate, and will
remain so for as long as there's no way to write anything. We need a button. In most
toolkits a button is where an interface starts to become complicated. It's worth
seeing what happens to that complication here.

---

[Contents](README.md) · [2. A function that runs again →](02-running-again.md)
