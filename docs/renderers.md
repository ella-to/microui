# Making microui draw somewhere new

microui already runs on iOS, Android, the web, desktops and in terminals. This page is for
taking it somewhere else: into a game, onto an e-ink display, into a PDF. If
you only want to build an app, you want [the guide](../GUIDE.md).

## How it fits together

microui itself never draws. It works out what should be where, and hands over a
list of simple instructions: fill this rectangle, write this text here, draw
this icon there. Whatever follows those instructions is called a **renderer**.

A renderer that can also listen to a mouse, a keyboard or a finger is called a
**driver**. A driver is what you pass to `renderer.Run`, which goes round and
round like this:

```go
for {
	if driver.Poll(ctx) {        // 1. feed platform input into ctx; quit?
		return
	}
	ctx.Begin()                  // 2. start a frame
	ui(ctx)                      // 3. your code: controls read input, emit commands
	ctx.End()                    // 4. resolve focus/scroll/z-order, finish the list
	renderer.Paint(driver, ctx, driver.Background()) // 5. commands → renderer → screen
	// 6. wait for the next tick, or wake early when input arrives
}
```

So there are two things you might write:

- **A renderer**, if you only need a picture. [`examples/svg`](../examples/svg)
  makes SVG files in about 100 lines.
- **A driver**, if people are going to use it.
  [`examples/wasm`](../examples/wasm) is one for a browser's `<canvas>`.

## Step 1: measure text

microui doesn't mind what you measure in, as long as you stick to it. Pixels
suit a screen, characters a terminal, and points a PDF.

```go
func (r *MyRenderer) TextWidth(font microui.Font, s string) int  { return r.font.Measure(s) }
func (r *MyRenderer) TextHeight(font microui.Font) int           { return r.font.LineHeight() }
```

`microui.Font` can be anything you like. Whatever an app puts in
`ctx.Style.Font` is what you get back here.

Remember the widths you've measured, in a map for example. Layout asks for them
constantly.

## Step 2: draw

These are the methods of a `Renderer`:

| Method | What it should do |
|---|---|
| `Clear(bg)` | Start a frame: fill everything with `bg`, reset the clip to the full surface. |
| `SetClip(rect)` | **Replace** the clip with `rect ∩ surface`. microui resets clipping by passing a huge rect (`0x1000000` wide). Don't nest; always replace. |
| `FillRect(rect, color)` | Fill. microui already clipped `rect`; still intersect with the surface. Blend `0 < A < 255` if you can (`A == 0` never reaches you via `Paint`). |
| `DrawText(font, str, pos, color)` | `pos` is the **top-left** of the text box (use a "top" baseline). Must honour the clip. |
| `DrawIcon(id, rect, color)` | Draw an icon in the middle of `rect`. `id.Path()` gives you its outline, and `id.Glyph()` a character that looks like it. |
| `Present()` | Flush or swap. For immediate canvases it can be a no-op. |
| `Size()` | Drawable area in your units. |

## Step 3: listen

This is what turns a renderer into a driver:

```go
func (d *MyDriver) Style() microui.Style      { return microui.DefaultStyle() } // pixel metrics
func (d *MyDriver) Background() microui.Color { return d.bg }

func (d *MyDriver) Poll(ctx *microui.Context) (quit bool) {
	for _, ev := range d.drainEvents() { // must not block
		switch ev.kind {
		case mouseMove:
			ctx.InputMouseMove(ev.x, ev.y)
		case mouseDown:
			ctx.InputMouseDown(ev.x, ev.y, microui.MouseLeft)
		case mouseUp:
			ctx.InputMouseUp(ev.x, ev.y, microui.MouseLeft)
		case wheel:
			ctx.InputScroll(0, ev.dy) // +y scrolls content down
		case text:
			ctx.InputText(ev.text)
		case key:
			ctx.InputKeyDown(mapKey(ev.key)) // see microui.Key
			ctx.InputKeyUp(mapKey(ev.key))   // for taps; real releases call it later
		case closeRequested:
			return true
		}
	}
	return false
}
```

**Batch input per frame.** microui sees keys and buttons as per-frame
bitmasks, so two presses of Backspace in one frame collapse into one, and
"Backspace then x" gets applied as "x then Backspace". Robust drivers apply
**at most one discrete event (key, button, text run) per frame**, leave the
rest queued, and wake `Run` (via `Waker`) to process them on the next frame
right away. Motion and wheel can coalesce. Both the terminal and canvas
drivers do this. Copy their approach.

Hold modifiers with real down/up events if your platform reports them
(shift-click on a slider types an exact value). Otherwise synthesize them
around the key the way the terminal does.

## Step 4: run it

```go
d := NewMyDriver()
if err := renderer.Run(d, app.ui, renderer.WithFPS(60)); err != nil { ... }
```

## If you use a game engine

Most 2D engines map one to one:

| microui | typical engine call |
|---------|---------------------|
| `Clear` | clear the framebuffer, reset the scissor |
| `SetClip` | set the scissor rect (flush the batch first) |
| `FillRect` | push a solid quad (alpha blending on) |
| `DrawText` | draw a glyph-atlas string at pos with a top-left origin |
| `DrawIcon` | draw a sprite from an icon atlas |
| `Present` | flush batches, swap buffers |

If the engine owns the main loop (`Update`/`Draw` callbacks), don't call
`renderer.Run`. Call `Poll`/`Begin`/`ui`/`End` in `Update` and `Paint` in
`Draw`.

## Without renderer.Run

You can also skip `Run` and drive frames yourself, e.g. from
`requestAnimationFrame` in a browser or from a game engine's update loop:

```go
renderer.Connect(ctx, r) // once: wire text metrics into the layout engine
// every frame:
feedInput(ctx)
ctx.Begin(); ui(ctx); ctx.End()
renderer.Paint(r, ctx, bg)
```

## Things a driver can also do

A driver may have any of these extra methods, and microui will use them:

| Interface | What it lets a driver do |
|---|---|
| `Waker` | Wake `Run` up as soon as there's input, rather than at the next frame |
| `Invalidator` | Redraw when asked to, from any goroutine |
| `Errer` | Say why it stopped |
| `SafeAreaer` | Report notches and system bars |
| `Clipboarder` | Copy text to the clipboard |
| `NativeRenderer` | Show some controls as real platform widgets, rather than drawing them |

## How the iOS, Android and web renderer works

**When frames run.** Not at a fixed rate, but at the display's refresh rate
while something changes, and not at all otherwise. After changing state from a
goroutine, call `renderer.Invalidate(d)`. Animations continue by themselves as
long as each frame differs from the last; call `ctx.RequestFrame()` for one
that can pause.

**Cost.** Each frame is diffed against the last, and only the difference
crosses into native code, as one batch. A frame that changes nothing makes no
native call. Containers only realize what is within a screenful of being
visible, so a list of thousands of rows holds a few dozen views.

**Where it lives.** Everything is in `renderer`, by file name: `terminal*.go`
is the terminal, `native.go` is common to the native platforms, and
`native_<platform>.go` picks a host from `renderer/internal`:

| package | what |
|---------|------|
| `internal/host` | the interface a platform implements |
| `internal/scene` | diffs frames and encodes the changes (no platform code) |
| `internal/ios` | Objective-C and cgo |
| `internal/android` | Java, C (JNI) and cgo |
| `internal/web` | JavaScript and `syscall/js` |
| `internal/desk` | what desktops share, with `gtk`, `win` and `mac` below it: see [desktop.md](desktop.md) |

## Keeping it fast

Building a typical frame takes a few microseconds, so drawing is usually where
the time goes. Measure text once and remember the answer, because layout asks
for it constantly. To see how you're doing:

```sh
go test -run '^$' -bench . -benchmem ./ ./renderer/...
```
