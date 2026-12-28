# Symptoms and causes

When something is wrong you know what it looks like, and not what it's called. So this is
sorted by what you see. The number leads to the chapter where it's explained.

### Nothing happens

| What you see | What's behind it | |
|---|---|---|
| A button in a list ignores every press | Others have the same text, so microui takes them for one. Put a `PushID` around each row | [3](03-identity.md) |
| Text appears for an instant, or not at all | It's drawn inside `if ….Submitted()`, which is true for one frame. Keep a value and look at that | [2](02-running-again.md) |
| A checkbox springs back | Its variable is made inside `ui`, so it's a new one each time | [2](02-running-again.md) |
| A result only shows up once the mouse moves | A goroutine changed something without telling anybody. Call `renderer.Invalidate` | [14](14-saving.md) |
| A number doesn't count up the first time | A `Tween` has nothing to come from when it's first drawn | [10](10-motion.md) |
| A test clicks and misses | Draw two frames between moving the mouse and pressing it | [16](16-testing.md) |

### It crashes

| What you see | What's behind it | |
|---|---|---|
| `clip stack underflow` | An `End…` was called although `Begin…` wasn't `Active` | [1](01-the-smallest-program.md) |
| A nil pointer in a list, after deleting | The list was changed while looping over it | [7](07-lists.md) |
| A nil pointer after *Forward* in a browser, or from a bookmark | The address outlived what it pointed to | [8](08-navigation.md) |
| An empty page in some browsers | `localStorage` was refused, and that can't be recovered from unless it's read by a call | [14](14-saving.md) |

### It's in the wrong place

| What you see | What's behind it | |
|---|---|---|
| Empty in a terminal, fine in a window | Sizes in points. A terminal counts characters | [4](04-layout.md) |
| The bar at the bottom hangs over the edge | The gap between rows, `ctx.Style.Spacing`, was forgotten | [4](04-layout.md) |
| Content is pushed down or cut off | A view placed with `LayoutSetNext` still takes up room | [10](10-motion.md) |
| A background covers far more than it should | `GetClipRect` is what can be seen, not the box you're in | [13](13-platforms.md) |
| Columns fit, but the words are gone | Width was measured in buttons. Measure it in letters | [12](12-screen-sizes.md) |
| Content is hidden behind a phone's notch | `Viewport` was used where `SafeArea` was meant | [12](12-screen-sizes.md) |

### It looks wrong

| What you see | What's behind it | |
|---|---|---|
| All text after a certain point is large | A helper changed `ctx.Style` and didn't change it back | [6](06-views.md) |
| An icon is tiny in the middle of its view | `Padding: 0` means the usual. For none it's `-1` | [6](06-views.md) |
| Buttons are hard to read in the light theme | Their text is `ColorText`, which is dark there | [9](09-themes.md) |
| Some corners don't follow the theme | A radius was written as a number | [9](09-themes.md) |
| A solid looks soft | Triangles share corners, and light flows around the edge | [15](15-a-gem.md) |
| It turns faster on another computer | The angle grows with each frame, and not with time | [15](15-a-gem.md) |

### It forgets, or remembers too much

| What you see | What's behind it | |
|---|---|---|
| A field loses the keyboard in the middle of a word | Its string moved, because the slice around it grew. Keep pointers | [3](03-identity.md) |
| After a deletion, another row is half swiped | Rows are known by their number. Use something that belongs to the item | [3](03-identity.md) |
| A form opens with what was cancelled last time | Clear it when it opens. There are too many ways to close it | [5](05-input.md) |
| Typing in a field sets off shortcuts | Check that `ctx.Focus()` is 0 first | [13](13-platforms.md) |
| Everything is gone after a restart, and there's no error | Check what `main` connects. Tests can't | [16](16-testing.md) |

---

[Contents](README.md)
