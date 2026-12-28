# Common problems

Find what you see on the left. The number is the chapter that explains it.

### Nothing happens

| What you see | How to fix it | |
|---|---|---|
| A button in a list doesn't work | Put `ctx.PushID` and `ctx.PopID` around each item | [3](03-more-habits.md) |
| A message is gone at once, or never appears | Don't show it inside `if ….Submitted()`. Save it in `app`, and check that | [2](02-count-glasses.md) |
| A number or a checkbox always goes back | Your variable is inside `ui`. Move it into `app` | [2](02-count-glasses.md) |
| A result only appears when you move the mouse | Call `renderer.Invalidate` at the end of your goroutine | [14](14-save.md) |
| A number doesn't count up the first time | That's normal. `Tween` needs an old number to start from | [10](10-animation.md) |
| Nothing is saved | Check that `main` connects the app with the file | [14](14-save.md) |
| A test can't click a button | Run `ui` two times after moving the mouse | [16](16-tests.md) |

### The app crashes

| What you see | How to fix it | |
|---|---|---|
| `clip stack underflow` | You called `End…` although `Begin…` wasn't `Active()`. Return before the `defer` | [1](01-first-screen.md) |
| A nil pointer after deleting something | Don't delete inside the loop. Do it afterwards | [7](07-delete-and-sort.md) |
| A nil pointer after pressing *Forward* in the browser | Check if the item still exists | [8](08-more-screens.md) |
| An empty page in a private window | The browser doesn't allow `localStorage`. Read it as in `store_js.go` | [14](14-save.md) |

### Something is in the wrong place

| What you see | How to fix it | |
|---|---|---|
| Fine in a window, empty in a terminal | Don't use fixed sizes like `48`. Use `unit(ctx)` | [4](04-tidy-layout.md) |
| The bar at the bottom is cut off | Leave room for `ctx.Style.Spacing` too | [4](04-tidy-layout.md) |
| There are columns, but the names are missing | Measure the width in letters, not in buttons | [12](12-big-screens.md) |
| Something is behind the camera of a phone | Use `ctx.SafeArea()`, not `ctx.Viewport()` | [12](12-big-screens.md) |
| Other things move when you place a view yourself | Show that view last | [10](10-animation.md) |
| A background is much too big | Use the rectangle from `ctx.LayoutNext()`, not `ctx.GetClipRect()` | [11](11-draw-your-own.md) |

### It looks wrong

| What you see | How to fix it | |
|---|---|---|
| All text after a title is big | Change the font back after the title | [6](06-cards.md) |
| An icon is very small | Use `Padding: -1`. `0` means the normal padding | [6](06-cards.md) |
| Buttons are hard to read in the light theme | Mix the button color with white | [9](09-dark-and-light.md) |
| Some corners don't change with the theme | Use `ctx.Style.Radius`, not a number | [9](09-dark-and-light.md) |
| A 3D shape looks soft | Give each triangle its own points | [15](15-3d-prize.md) |
| A 3D shape turns faster on another computer | Calculate the angle from the time | [15](15-3d-prize.md) |

### Typing and forms

| What you see | How to fix it | |
|---|---|---|
| A text field stops working while you type | Use `[]*habit`, not `[]habit` | [3](03-more-habits.md) |
| A form still has the text from last time | Empty it when you open it | [5](05-add-a-habit.md) |
| Typing a name starts shortcuts | Check that `ctx.Focus()` is 0 first | [13](13-other-platforms.md) |

---

[Contents](README.md)
