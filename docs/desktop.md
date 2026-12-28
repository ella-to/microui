# Windows on macOS, Windows and Linux

On a computer, `go run .` runs your app in the terminal. Build it with the tag
`desktop`, and the same app opens in a window:

```sh
go run -tags desktop .
```

Or have the `microui` command do it. That way you get an `.app` on macOS, and a
program without a console window beside it on Windows:

```sh
go run ella.to/microui/cmd/microui run desktop .
go run ella.to/microui/cmd/microui build desktop -o out .
```

## What you need

| | To build | To run |
|---|---|---|
| **macOS** | Xcode's command line tools: `xcode-select --install` | macOS 13 |
| **Windows** | Only Go | Windows 10 |
| **Linux** | GTK 4, and a C compiler | GTK 4, on Wayland or X11 |

For Linux, that's `sudo apt install libgtk-4-dev` on Debian and Ubuntu,
`sudo dnf install gtk4-devel` on Fedora, and `sudo pacman -S gtk4` on Arch.

You can build for Windows on any of them:

```sh
GOOS=windows GOARCH=amd64 go run ella.to/microui/cmd/microui build desktop .
```

## The window

`renderer.New` opens one that is 960 by 720. To say what it's like, use
`renderer.NewWindow` instead:

```go
d, err := renderer.NewWindow(renderer.Window{
	Title:    "Shopping",
	Width:    420,
	Height:   760,
	MinWidth: 320,
})
```

Run it on the main goroutine, as systems insist on. There can be one window at
a time.

## Which graphics API draws it

| | By default | Also |
|---|---|---|
| **macOS** | Metal | OpenGL, Software |
| **Windows** | Direct3D 11 | OpenGL, Vulkan, Software |
| **Linux** | OpenGL | Vulkan, Software |

They all make the same picture. *Software* uses no graphics card at all. If one
doesn't work on somebody's computer, microui moves on to the next.

To choose, set `Graphics` in `renderer.Window`, or set `MICROUI_GRAPHICS` when
you start any microui program:

```sh
MICROUI_GRAPHICS=vulkan go run -tags desktop .
```

You can also change it while the program runs:

```go
if n, ok := d.(*renderer.Native); ok { // not in a terminal
	fmt.Println(n.Graphics(), "of", n.GraphicsChoices())
	err := n.SetGraphics(renderer.Vulkan)
}
```

## 3D

![A cube below a button, drawn by the graphics card, and beside it the same made of characters](images/cube.png)

A `View3D` is a control like any other, which shows 3D models:

```go
view := renderer.NewView3D() // once
cube := renderer.Cube([6]microui.Color{red, orange, green, cyan, blue, purple})

// and in your ui function:
ctx.Button("Stop")
view.Models = []renderer.Model{{
	Mesh: cube,
	At:   renderer.Transform{}.Turn(renderer.Vec3{0, 1, 0}, angle),
}}
ctx.LayoutRow([]int{-1}, 300)
view.Show(ctx)
```

For models of your own there's `renderer.NewMesh`. [The
example](../examples/native/cube) turns a cube below a button, and lets you
change the graphics API while it does:

```sh
go run -tags desktop ./examples/native/cube
```

### Made of characters

Set `view.ASCII = true`, and the models are made of text. It works as a shader
does: for each character there's room for, microui works out how bright what's
behind it is, and picks one of `.:-=+*#%@` that looks as bright.

In a terminal that's how a `View3D` always looks, and on phones and the web as
well, for now. So this works too:

```sh
go run ./examples/native/cube
```

## What to expect

- **Keyboard and mouse** work as they do elsewhere on that system: Command on
  macOS and Control on the others, double-click to select a word, a menu on
  right-click, Tab between controls.
- **Typing** goes through the system's input methods, so Chinese, Japanese and
  accents work, as do languages that go from right to left.
- **Dark mode, accent colors and reduced motion** follow the system's settings.
- **Screen readers can't read it yet.** microui draws the controls itself on a
  desktop, unlike on phones and the web.
- **`microui.LookPlatform`** gives controls the shape and colors of the
  system's, but they aren't the system's own.
- **Vulkan's and Software's** pictures go to the window by way of memory. For a
  large window that never rests, the default is quicker.

## How it works

Each system has a thin layer that opens a window, reports input, and measures
and draws text. Everything else is shared:

| package in `renderer/internal` | what |
|---|---|
| `desk` | the controls, text editing, scrolling, animation and popups |
| `gpu` | what a picture is made of, and the software that draws it without a graphics card |
| `gpu/opengl`, `gpu/vulkan` | the same with OpenGL and Vulkan |
| `gtk` | Linux: GTK 4 and Pango |
| `win` | Windows: Win32, Direct3D 11 and DirectWrite, without cgo |
| `mac` | macOS: AppKit, Metal and Core Text |

`desk` can be tested without a window (`go test ./renderer`). Each graphics API
is tested by comparing its picture with the software's, pixel by pixel. And
`renderer/internal/smoke` opens a real window, and tries each API in it:

```sh
go test -tags desktop ./renderer/...
```
