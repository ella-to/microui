# 8. More screens

**The situation:** Maya wants to see how she's doing: how many days in a row, and what's her best. For that,
the app has to remember every day, and it needs a second screen to show it.

## Step 1: remember each day

So far a habit has one number, `done`. Now it needs one number for each day. That's a map:

```go
type habit struct {
	id    string // never changes, even if the name does
	name  string
	icon  microui.Icon
	color microui.Color
	goal  int
	log   map[day]int // how often on each day
}
```

`day` is a small type of our own. It's the number of days since 1970, so it's just a counter:

```go
// day is a date: the number of days since 1970.
type day int
```

Today is 20,814, for example, and yesterday is 20,813. That makes it very easy to count days in a row, which
is called a *streak*. We start yesterday and go back until we find a day that wasn't finished:

```go
func (h *habit) streak(today day) int {
	n := 0
	if h.complete(today) {
		n = 1
	}
	for d := today - 1; h.complete(d); d-- {
		n++
	}
	return n
}
```

If today is already finished, it counts too. If not, that's fine: the day isn't over yet, so the streak isn't
broken.

So that you have something to look at, the app now starts with some habits that already have a few made-up days.

## Step 2: a second screen

<img src="assets/08-screens.gif" width="330" alt="Pressing a habit opens its screen, the arrow goes back">

When Maya presses a habit, we want to open a screen for it. Each screen gets a **path**, like a page on a
website. The list is `/`, and the habit "read" is `/habit/read`.

A `Router` remembers where you are. Add one to your app:

```go aside
nav microui.Router
```

Then `ctx.Route` calls your function with the current path, and you show the right screen:

```go
ctx.Route(&a.nav, func(path string) {
	if id, ok := strings.CutPrefix(path, "/habit/"); ok {
		a.detail(ctx, a.find(id))
		return
	}
	a.home(ctx)
})
```

To open a screen, use `Push`. To go back, use `Pop`:

```go aside
a.nav.Push("/habit/" + h.id)
a.nav.Pop()
```

![The list, the screen of a habit, and a dialog](assets/08-map.png)

You get the slide animation for free, and the back button of Android and of the browser works too.

## Step 3: a bar at the top, tabs at the bottom

Each screen has the same three parts:

```go
func (a *app) streaksTab(ctx *microui.Context) {
	ctx.NavBar("Streaks", nil)
	ctx.BeginBody("streaks", ctx.TabBarHeight())
	defer ctx.EndBody()

	for _, h := range a.habits {
		ctx.PushID(h.id)
		streak := fmt.Sprintf("%d days", h.streak(a.today))
		if ctx.ListRow(h.name, streak, h.icon, true).Submitted() {
			a.nav.Push("/habit/" + h.id)
		}
		ctx.PopID()
	}
}
```

- `NavBar` shows the title at the top, and a back arrow if there's something to go back to.
- `BeginBody` is the part in the middle that scrolls. You tell it how much room to leave for the tabs.
- `TabBar` shows the tabs at the bottom. The selected tab is a number in your app:

```go
ctx.TabBar(&a.tab,
	microui.Tab{Label: "Today", Icon: microui.IconCheck},
	microui.Tab{Label: "Streaks", Icon: microui.IconStar},
)
```

## Step 4: a menu, and "are you sure?"

On the screen of a habit there's a button with three dots. It opens a menu with Delete. Before we really
delete it, we ask:

```go
if ctx.BeginDialog("delete", &a.deleting).Active() {
	_, total := h.best()
	ctx.Text(fmt.Sprintf("Delete %q and its %d days?", h.name, total))
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
	if ctx.Button("Keep it").Submitted() {
		a.deleting = false
	}
	if ctx.Button("Delete it").Submitted() {
		a.deleting = false
		a.remove(h)
		a.nav.Pop()
		ctx.Toast(h.name + " deleted")
	}
	ctx.EndDialog()
}
```

The dialog is open while `a.deleting` is true. To open it, set it to true. To close it, set it to false. When
Maya presses Escape or next to the dialog, microui sets it to false for you.

Menus and sheets work the same way. (A sheet comes up from the bottom. The form for a new habit is a sheet
now.)

| Use | For |
|---|---|
| `BeginDialog` | a question that needs an answer |
| `BeginMenu` | a list of things to do |
| `BeginSheet` | a form, or something bigger |
| `ctx.Toast` | a short message |

## Step 5: when the habit doesn't exist

Try this in the browser: open a habit, delete it, and then press the *Forward* button of the browser. The browser
goes to `/habit/stretch` again, but that habit is gone. `a.find` returns `nil`, and without this check the app
crashes:

```go
if h == nil { // this habit doesn't exist anymore
	ctx.NavBar("Nothing here", &a.nav)
	return
}
```

The same can happen when somebody opens an old bookmark.

Here's the [finished code of this chapter](code/ch08).

## If something goes wrong

**The streak is wrong twice a year.** Maybe you subtract 24 hours to get to yesterday. When the clocks change, a day
has 23 or 25 hours. Count days, as we do here.

## Try it

Add a third tab called "About", with your name in it.

**Next:** Maya uses the app in bed, and outside in the sun. In the sun she can't read anything.

---

[← 7. Delete and sort](07-delete-and-sort.md) · [Contents](README.md) · [9. Dark, light and colors →](09-dark-and-light.md)
