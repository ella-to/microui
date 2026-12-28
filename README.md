# microui

Write your app once, in Go. Run it as an iPhone app, an Android app, a web page,
a window on macOS, Windows or Linux, or right in your terminal.

![A chat app on an iPhone, a to-do list on Android and a drag-and-drop board in a browser](docs/images/showcase.png)

There's no separate markup language and no project to set up in Xcode or
Android Studio. You write an ordinary Go function that describes what should be
on the screen, and microui takes care of the rest.

## A complete app

Here is a shopping list:

```go
package main

import (
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type item struct {
	name string
	got  bool
}

type app struct {
	items []*item
	draft string
}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("shopping").Active() {
		return
	}
	defer ctx.EndScreen()

	// A text field and a button, side by side.
	ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1)}, 0)
	ctx.TextField(&a.draft, microui.TextField{Hint: "What do you need?"})
	if ctx.Button("Add").Submitted() && a.draft != "" {
		a.items = append(a.items, &item{name: a.draft})
		a.draft = ""
	}

	// The list itself.
	ctx.LayoutRow([]int{-1}, 0)
	for _, it := range a.items {
		ctx.Checkbox(it.name, &it.got)
	}
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := renderer.Run(d, (&app{}).ui); err != nil {
		log.Fatal(err)
	}
}
```

The important part is the `ui` function. microui calls it every time the screen
needs updating, and whatever you draw is what people see. To show a button, call
`ctx.Button`. To find out if someone pressed it, look at what the call returned.
To hide it, put it in an `if`. You never have to keep the screen and your data
in step, because the screen is drawn from your data every time.

A slightly longer version of it, on an iPhone, on Android and in a browser:

![The same shopping list on an iPhone, on Android and in a browser](docs/images/shopping.png)

## Try it

You need [Go 1.27](https://go.dev/dl/) or newer. Put the program above in a file
called `main.go`, then:

```sh
go mod init shopping
go get ella.to/microui
go run .
```

That runs it in your terminal. Click around with the mouse, and press Ctrl-C
when you're done.

To run it somewhere else, use the `microui` command:

```sh
go run ella.to/microui/cmd/microui run web     .
go run ella.to/microui/cmd/microui run ios     .
go run ella.to/microui/cmd/microui run android .
go run ella.to/microui/cmd/microui run desktop .
```

For the web you need nothing but Go. For iOS you need a Mac with Xcode and a
simulator running. For Android you need the Android SDK and NDK, a Java
development kit, and a phone or emulator connected. For a window of its own on
your computer you need Xcode's command line tools on macOS, GTK 4 on Linux, and
nothing but Go on Windows. There's more about that in
[docs/desktop.md](docs/desktop.md).

## What you get

- **The things apps are made of.** Buttons, text fields, switches, sliders,
  lists, tabs, screens you can swipe back from, dialogs, bottom sheets, menus,
  images, icons, animation, and drag and drop.
- **Real phone behaviour.** Text fields, buttons and scrolling are the
  platform's own, so copy and paste, autocorrect, dictation and screen readers
  work the way people expect. Layouts move with the keyboard.
- **One look everywhere, or a native one.** Apps look the same on every platform
  unless you ask for the platform's own style.
- **Your graphics card, on a desktop.** Windows are drawn with Metal, Direct3D,
  Vulkan or OpenGL, and can show 3D models between the buttons.
- **Small and quick.** It has no dependencies beyond Go itself, and a phone or web
  app that isn't doing anything uses no processor time.

## Before you commit to it

microui is young. A few things worth knowing:

- It's at version 0.x, so some names may still change between releases.
- Apps need iOS 15 or Android 7, or anything newer.
- The `microui` command builds for the iOS *simulator*, and signs Android apps
  with a debug key. It doesn't prepare apps for the App Store or Google Play yet.
- On a desktop, microui draws the controls itself, so screen readers can't read
  them yet.
- The terminal shows a simpler version of your app: it's all there, but made of
  text, without pictures or sliding animations.

## Where to go next

**[Read the guide](GUIDE.md).** It starts by building the shopping list above, one
step at a time, and then answers questions like "how do I add a second screen?"

Or learn by taking something apart. Clone this repository, and run any of these:

```sh
go run ./cmd/microui run web ./examples/native/gallery
```

| Example | What it is |
|---|---|
| [`native/shopping`](examples/native/shopping) | The app from the guide |
| [`native/gallery`](examples/native/gallery) | A tour of everything microui can do |
| [`native/chat`](examples/native/chat) | A messaging app that moves with the keyboard |
| [`native/lists`](examples/native/lists) | Lists to rearrange, and rows to swipe |
| [`native/board`](examples/native/board) | Cards to drag between columns |
| [`native/photos`](examples/native/photos) | Pictures to pinch, drag and look at closer |
| [`native/cube`](examples/native/cube) | A 3D cube that turns, with a choice of graphics API |

There are also examples made for the terminal. Run these with
`go run ./examples/<name>`:

| Example | What it is |
|---|---|
| [`demo`](examples/demo) | Windows, sliders and trees |
| [`todo`](examples/todo) | A to-do list you can use from the keyboard |
| [`form`](examples/form) | A form that checks what you type |
| [`dashboard`](examples/dashboard) | Charts that update as they go |
| [`filebrowser`](examples/filebrowser) | A file browser |
| [`widgets`](examples/widgets) | Controls of your own, ready to copy |
| [`hokm`](examples/hokm) | A card game you can play |

If you want to go deeper:

- [Build an app, chapter by chapter](how-to/README.md): a short book with many pictures
- [Windows on macOS, Windows and Linux](docs/desktop.md), and 3D
- [How the terminal version works](docs/terminal.md)
- [Making microui draw somewhere new](docs/renderers.md), such as in a game
- [Upgrading from version 0.1](docs/upgrading.md)

## Thanks

microui began as a Go version of [rxi's microui](https://github.com/rxi/microui),
a lovely little C library, and still has its spirit. Both use the
[MIT license](LICENSE).
