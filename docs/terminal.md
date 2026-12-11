# The terminal version, in detail

Most people never need this page. It's for when something looks wrong in a
particular terminal, or you want to change how microui uses yours. If you're
just getting started, read [the guide](../GUIDE.md) instead.

## When something looks wrong

| What you see | What to do |
|---------|-----|
| colors look banded | your terminal only got 256 colors: `export COLORTERM=truecolor` if it supports more |
| mouse doesn't work in tmux | `set -g mouse on` |
| can't select text to copy | hold Shift (most terminals), or `WithMouse(false)` |
| emoji misaligned | the terminal's own width table disagrees; prefer symbols from the narrow ranges, or plain text |
| screen garbled after another program printed | Ctrl-L, or `term.Redraw()` |

## Settings

`renderer.NewTerminal` takes a few options. These are the defaults:

```go
term, err := renderer.NewTerminal(
	renderer.WithColorMode(renderer.ColorAuto), // or ColorTrue, Color256, Color16
	renderer.WithMouse(true),                   // false keeps native text selection
	renderer.WithSuspend(true),                 // Ctrl-Z suspends to the shell (Unix)
)
```

## How big things are

One character cell is one unit. Text is the terminal's font; wide
runes (CJK, most emoji) take two cells and `TextWidth` accounts for that, so
alignment holds. `renderer.StringWidth(s)` gives you the same measure for
your own centering.

In a terminal, then, a window 40 wide is 40 characters wide. The ordinary
control is three rows tall: a row of text with an empty one above and below.
Give a row a height of 1 to pack things tighter.

## How it draws

* Double-buffered: each frame writes **only the cells that changed**, so an
  idle UI writes nothing.
* The frame is built in one reused buffer and written with a single `write`,
  wrapped in a synchronized update (`CSI ? 2026`) so supporting terminals swap
  it in atomically: no tearing or flicker.
* Autowrap is disabled, the cursor is hidden, and the alternate screen keeps
  your scrollback intact.
* Translucent fills blend over the cells beneath, dimming their glyphs too
  (modal backdrops).

## Colors

`ColorAuto` picks truecolor when `COLORTERM=truecolor|24bit`,
for known truecolor terminals (`TERM` of kitty, ghostty, wezterm, alacritty,
foot, `*-direct`; `TERM_PROGRAM` of iTerm, WezTerm, VS Code, ghostty;
Windows Terminal), 16 colors for `TERM=linux|vt100|ansi`, and 256 colors
otherwise. Force a mode with `WithColorMode` or by exporting
`COLORTERM=truecolor`. Inside tmux, enable truecolor with
`set -as terminal-features ",*:RGB"`.

## Mouse and keyboard

| what | how it arrives |
|------|----------------|
| Mouse move, press/release (left/middle/right), wheel (vertical and horizontal) | SGR mouse reporting (`1003` + `1006`) |
| Shift/Alt/Ctrl + click | modifiers held in `KeyDown` for that frame |
| Arrows, Home/End, PgUp/PgDn, Delete, Tab, Shift-Tab, Enter, Backspace | CSI, SS3 and CSI-u encodings, with xterm modifiers (Shift/Ctrl+arrows) |
| Esc | reported after a 40 ms quiet period, so it's never confused with an escape sequence |
| Ctrl-A, Ctrl-X | `KeySelectAll`, `KeyCut` |
| Paste | bracketed paste, delivered as text (a single-line field makes spaces of newlines) |
| Ctrl-C | quit, or `KeyCopy` while a text field has text selected (the clipboard is set with OSC 52) · **Ctrl-L** full redraw · **Ctrl-Z** suspend (Unix); all three pass through under `SetRawInput` |

Input is fed one coherent batch per frame, so fast typing, held
Backspace and pastes are never lost or reordered.

### Handing the keyboard to another program

To host something that reads the terminal's
own byte stream (an embedded shell on a pty, an editor), hand the keyboard to
it with `term.SetRawInput(fn)`: every keyboard byte (Ctrl-C, Ctrl-Z, Esc and
bracketed pastes included) goes to `fn` untouched instead of to microui, while
mouse reports keep driving the UI, so a click elsewhere can take the keyboard
back with `term.SetRawInput(nil)`. While it is on, the kitty keyboard protocol
is suspended, so the bytes use the legacy encoding programs expect. Call it
from the UI builder; `fn` runs on the frame loop and must not keep the slice.

```go
if termFocused {
	term.SetRawInput(func(b []byte) { pty.Write(b) })
} else {
	term.SetRawInput(nil)
}
```

## Starting and stopping

Resizes (SIGWINCH on Unix, polled on Windows) trigger a full
repaint. SIGINT, SIGTERM and SIGHUP make `Poll` report quit, so `Run` returns
normally and your defers run. `Close` restores everything (raw mode, mouse,
paste mode, cursor, autowrap, alternate screen), and `Run` calls it even if
your UI panics.

## Which systems it runs on

* *Unix* (macOS, Linux, BSDs): raw mode via `stty(1)`. No cgo.
* *Windows 10 1809+* / Windows Terminal: console VT modes via kernel32. No cgo.
* *Elsewhere* (js/wasm, wasip1, plan9): `NewTerminal` returns the headless
  renderer.

## Without a terminal

When stdin or stdout is not a terminal (piped, CI), or with
`renderer.NewHeadless(w, h)`, the terminal paints into memory, `Present`
prints one plain-text frame, and `Poll` quits after it. `term.Text()`
snapshots the surface any time.
