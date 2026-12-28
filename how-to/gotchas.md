# All the gotchas

Every trap from the book, on one page. Each links to the chapter that explains it.

### [Hello, screen](01-hello.md)

- **Only call `EndScreen` if `BeginScreen` was `Active`.** That's why the `return`
  comes before the `defer`. It's the same for windows, dialogs, sheets and menus.
  For everything else, such as panels and views, always call the `End…`.

### [Your UI is a function](02-one-idea.md)

- **`Submitted` is true once, for one frame.** This flashes by too fast to see:
  
  ```go
  if ctx.Button("Hi").Submitted() {
  	ctx.Label("Hello!") // gone again by the next frame
  }
  ```
  
  Remember it instead: set `a.greeted = true`, and draw the label
  `if a.greeted`.

### [Remember things, name things](03-state-and-names.md)

- **Use a name that belongs to the thing, not its place.** With `PushID(i)`, delete
  the first row and every other row turns into its neighbor: a swipe or an
  animation jumps to the wrong one. An ID or a name stays put.
- **Keep `[]*habit`, not `[]habit`.** When a slice grows, Go may move everything in
  it. If a text field edits `&a.habits[2].name`, that address changes, and the
  field forgets it was being typed in. Pointers don't move.

### [Put things in their place](04-layout.md)

- **`-1-footer` isn't enough.** There's a gap between rows as well. Forget
  `ctx.Style.Spacing` and the footer hangs over the edge by a few points: just
  enough to annoy you.

### [Ask for something](05-forms.md)

- **Empty the draft when you *open* the form, not when you close it.** There are
  many ways to close one (Cancel, Escape, a swipe) and only one way in:
  
  ```go
  a.adding = true
  a.draft = draft{goal: 1}
  ```

### [Make it look good](06-views.md)

- **`Padding: 0` means "the usual", not "none".** For none, say `-1`. That's how
  the icon gets to use the whole circle.
- **Put the style back.** `ctx.Style` lasts until you change it again. A helper that
  makes text large must also make it small again, as `heading` does:
  
  ```go
  old := ctx.Style.Font
  ctx.Style.Font = renderer.Font{Size: 28, Weight: 700}
  ctx.Label(text)
  ctx.Style.Font = old
  ```

### [Lists that feel right](07-lists.md)

- **Never delete from a list while you're looping over it.** You'd skip the next
  one. Remember which, and do it after:
  
  ```go
  var gone *habit
  for _, h := range a.habits { … gone = h … }
  if gone != nil { … }
  ```
- **A mouse can't guess that a row swipes.** Always offer the same thing another
  way too. In chapter 8, Delete moves to a menu. In a terminal, microui shows the
  actions as buttons, all the time.

### [More than one screen](08-screens.md)

- **A screen can be drawn when it's no longer there.** While one slides over
  another, both are drawn. And somebody can open a link to a habit you've deleted.
  So look for it, and be ready not to find it:
  
  ```go
  if h == nil { // a link to one that is gone
  	ctx.NavBar("Nothing here", &a.nav)
  	return
  }
  ```
- **Dates aren't 24 hours long.** Twice a year, some are 23 or 25. Don't subtract
  hours to get to yesterday: count days, as `dayOf` does.

### [Themes](09-themes.md)

- **Text on a button is `ColorText`.** In a light theme that's dark, so a strong blue
  button would be unreadable. Use a pale one there. It's why `apply` has an `if dark`.
- **`ColorButtonHover` is more than hover.** Switches, sliders, progress bars and the
  selected tab use it too. Make it your accent, not something subtle.

### [Make it move](10-motion.md)

- **A tween starts where it's told to go.** The first time it's drawn there's nothing
  to come *from*, so it doesn't move. To have a bar grow as it appears, give it 0 in
  the first frame.
- **Something you place by hand still takes up room.** After `LayoutSetNext` and a
  view, the next row begins *below* that view. The confetti would push the tab bar
  off the screen. So draw such things last.

### [Draw your own](11-custom-views.md)

- **Make icons once.** `NewIcon` makes another one each time it's called. Use a
  variable outside of any function, never one inside `ui`.
- **Don't take `GetClipRect` for the box you're in.** It's the part that can be
  *seen*. In a window it happens to be the same. In a terminal it's half the screen,
  and your background goes everywhere. Get your cell from `LayoutNext`.

### [Every screen size](12-every-size.md)

- **Ask how wide it is, not what it is.** "Is it a phone?" is wrong for a phone on
  its side, a tablet with two apps, and a small window on a large screen.
- **Use `SafeArea`, not `Viewport`,** for what must be seen. A phone's notch and
  home bar take some of it, and so does the keyboard. `Viewport` is right for what
  may go under them: backgrounds, and confetti.

### [Every platform](13-every-platform.md)

- **`ctx.Focus() != 0` first.** Without it, typing "banana" into a field opens the
  "new habit" form at the first *n*.
- **A terminal doesn't tell you if it's dark.** `ctx.Dark()` is false there. Most
  terminals are dark, so this app assumes so.

### [Slow things, saved things](14-slow-things.md)

- **The goroutine must not touch the app.** `ui` may be reading `a.habits` at that
  very moment. Give it a copy (here, the bytes to write), and get the answer back
  through a channel.
- **Give the channel room for one:** `make(chan string, 1)`. Without it, the
  goroutine gets stuck if nobody is looking.
- **Write a new file, then rename it.** If the battery dies while you're writing over
  the old one, both are gone.
- **There may be nowhere to save.** `os.UserConfigDir` can fail, and a browser's
  private window may refuse. Return an error and carry on: an app that forgets is
  better than one that doesn't start.

### [A prize, in 3D](15-3d.md)

- **Turn by time, not by frame.** `angle += 1` is twice as fast on a screen that
  shows twice as many frames.
- **Make views and meshes once, and keep them.** Neither belongs in `ui`. This app
  has one view, and one mesh for each color.

### [Test it like a user](16-tests.md)

- **Move the mouse and draw two frames before you click.** One to find the window
  under it, one to find the control. Real people can't click faster than that, but
  tests can.

### [Ship it](17-ship.md)

- **Have your web server compress `main.wasm`.** It's the difference between 1.5 MB
  and 5.5. Many servers don't compress `.wasm` files until you tell them to.
- **Choose the `-id` once.** To a phone it *is* the app. Change it, and people have
  two of them, and the new one is empty.

---

[Contents](README.md)
