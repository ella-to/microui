# 8. More than one screen

<img src="assets/08-screens.gif" width="330" alt="Opening a habit, going back, a sheet pulled down, another tab">

Give each screen a **path**, as on the web. A `Router` remembers where you are.

![Today, a habit and a dialog, and what leads from one to the next](assets/08-map.png)

```go
ctx.Route(&a.nav, func(path string) {
	if id, ok := strings.CutPrefix(path, "/habit/"); ok {
		a.detail(ctx, a.find(id))
		return
	}
	a.home(ctx)
})
```

`a.nav.Push("/habit/read")` goes there, `a.nav.Pop()` comes back. For free, you
get the sliding, swiping back from the edge, Android's back button, and in a
browser an address that can be bookmarked.

## Bars and bodies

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

`NavBar` on top, `TabBar` below, and between them a `Body` that scrolls. Tell the
body how much to leave at the bottom.

## Over it all

Sheets, dialogs and menus are all the same: they're open while your `bool` is true.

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
		ctx.Toast(h.name + " is gone")
	}
	ctx.EndDialog()
}
```

| | For |
|---|---|
| `BeginSheet` | a small job: a form, some options |
| `BeginDialog` | a question that can't wait |
| `BeginMenu` | what can be done with *this* |
| `ctx.Toast("Added")` | a word in passing |

Escape, a press outside and the back button close them, by setting your `bool` to
false.

## Days

This chapter also teaches the app about dates. A day is just a number:

```go
// day is a date, as days since 1970: easy to count with.
type day int
```

So "yesterday" is `today - 1`, and a streak is a loop:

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

> [!WARNING]
> **A screen can be drawn when it's no longer there.** While one slides over
> another, both are drawn. And somebody can open a link to a habit you've deleted.
> So look for it, and be ready not to find it:
>
> ```go
> if h == nil { // a link to one that is gone
> 	ctx.NavBar("Nothing here", &a.nav)
> 	return
> }
> ```

> [!WARNING]
> **Dates aren't 24 hours long.** Twice a year, some are 23 or 25. Don't subtract
> hours to get to yesterday: count days, as `dayOf` does.

## Try it

1. Add an "/about" screen, and a way there.
2. Ask before *Reset today* as well. Or rather: should you?
3. Run it in a browser. Open a habit, and reload the page.

---

[← 7. Lists that feel right](07-lists.md) · [Contents](README.md) · [9. Themes →](09-themes.md)
