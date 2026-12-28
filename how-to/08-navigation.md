# 8. Navigation

For each habit we've been keeping how often it was done. What we need to know is how often
it was done *on a given day*, so the count becomes a map from days to counts. That leaves
the question of what a day is.

`time.Time` looks like the natural answer, and it's a trap. It's a point in time, and a
habit isn't done at a point in time but on a date. You'd be forever rounding, and getting
to yesterday by subtracting 24 hours, which goes wrong twice a year in any place that
changes its clocks. Daybook counts days instead:

```go
// day is a date, as days since 1970: easy to count with.
type day int
```

```go
func dayOf(t time.Time) day {
	y, m, d := t.Date()
	return day(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / (24 * 60 * 60))
}
```

Yesterday is `today - 1`, always. A streak is a loop that walks backwards until it finds a
gap:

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

Today gets special treatment in there. At nine in the morning nobody has had eight glasses
of water, and being told that your streak is zero would be both discouraging and wrong. The
day isn't over. If today is complete it counts, and if it isn't, we don't mention it.

## Places

<img src="assets/08-screens.gif" width="330" alt="Opening a habit, going back, pulling down a sheet, and another tab">

There's more to show now than fits on one screen: the streaks, each habit with its past, a
form that shouldn't take over everything. We need places, and a way to go from one to the
next.

![From the list to a habit, and from there to a dialog](assets/08-map.png)

microui calls a place by a path, as the web does.

```go
ctx.Route(&a.nav, func(path string) {
	if id, ok := strings.CutPrefix(path, "/habit/"); ok {
		a.detail(ctx, a.find(id))
		return
	}
	a.home(ctx)
})
```

`a.nav.Push("/habit/read")` goes there and `a.nav.Pop()` comes back. The path is only a
string, which may seem primitive next to a stack of screen objects, until you see what
follows from it. In a browser it becomes the address, so a habit can be bookmarked and
the back button works. On Android the system's own back gesture works too. And nobody has to
keep a screen in memory in order to return to it, since it can be described again from its
path.

At the top of each place is a `NavBar`, at the bottom of the main one a `TabBar`, and
between them a body that scrolls:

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

## The habit that wasn't there

Suppose you've run Daybook in a browser and deleted *Stretch* from its own page. The habit is
removed, `Pop` goes back to the list, and all is well. Now press the browser's *Forward* button.

The browser remembers where you were, and takes you to `/habit/stretch`. The page looks up its
habit, finds none, asks that nothing for its name, and Daybook dies. We never wrote a way to get
there. It comes with having addresses: people bookmark them, send them to each other, and go back
to them long after whatever was there has gone. When a screen is found by name, *not found* is an
ordinary answer, and there has to be something to show for it.

```go
if h == nil { // a link to one that is gone
	ctx.NavBar("Nothing here", &a.nav)
	return
}
```

## Things on top

The form from chapter 5 is a sheet now, *Delete* sits in a menu, and it's a dialog that asks
if you're sure. They look different, and work the same: each is open for as long as a `bool`
of yours is true.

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

Pressing outside, the Escape key and the back button all close it, by setting that `bool` to
false. You find out in the way you find out everything else, by looking at the value the next
time around. This is also why it paid to clear the form's draft on the way in.

As an exercise, run it in a browser, open a habit, and reload the page. Then consider what
would have to be true for the *tab* to survive a reload too, and whether it should.

By now Daybook is something you might use every day, and people who use an app every day do
so in bed at night, and at noon in the sun. At noon, white text on black isn't a matter of
taste.

---

[← 7. Lists](07-lists.md) · [Contents](README.md) · [9. Themes →](09-themes.md)
