# 7. Lists

Nobody has to be told that a row on a phone can be pushed aside. They try it, and either
there's something behind it or there isn't.

<img src="assets/07-swipe.gif" width="360" alt="Pushing a row aside to reveal Reset and Delete"> <img src="assets/07-reorder.gif" width="360" alt="Dragging rows into another order">

A row that can be swiped is a view with two lists of actions, one for each side:

```go
_, action := ctx.BeginSwipeRow(h.id,
	[]microui.SwipeAction{{Label: "Reset", Icon: microui.IconRefresh, Fill: h.color}},
	[]microui.SwipeAction{{Label: "Delete", Icon: microui.IconTrash, Fill: red}},
)
card(ctx, h)
ctx.EndSwipeRow()
```

Pushing it a little shows what's there. Pushing it far does the first of them right away.
What you get back is the label of the action that was chosen, or an empty string, which is
what it'll be in nearly every frame.

A mouse gives no hint that a row can be swiped, and a terminal can't do it at all, so
there microui shows the actions as buttons beside the row. In a window it's up to you to
offer another way, and in the next chapter *Delete* moves into a menu for this reason.

## Deleting

You'd expect this to be simple:

```go aside
for _, h := range a.habits {
	// ...
	if action == "Delete" {
		a.habits = slices.DeleteFunc(a.habits, func(o *habit) bool { return o == h })
	}
}
```

Delete the last habit and all is well. Delete the first and the program crashes, with a nil
pointer, a few lines further up, on a habit that has nothing wrong with it.

The loop decided how many habits there are before it started. `DeleteFunc` closes the gap
by moving the others forward, and clears the place at the end that's no longer used. The
loop knows nothing about this. It carries on to the original end and finds the cleared
place, and `h` is nil. In a function that both draws and changes the list this is easy to
walk into, and just as easy to avoid: remember which one has to go, and delete it when the
loop is over.

```go
if gone != nil { // now that the loop is over
	a.habits = slices.DeleteFunc(a.habits, func(h *habit) bool { return h == gone })
	ctx.Toast(gone.name + " deleted")
}
```

## Rearranging

```go
// rearrange is the habits as rows to drag about.
func (a *app) rearrange(ctx *microui.Context) {
	key := func(h **habit) string { return (*h).id }
	moved := ctx.Reorder(&a.habits, 0, key, func(_ int, h **habit) {
		ctx.Label((*h).name)
	})
	if moved.Changed() {
		ctx.Toast("Order changed")
	}
}
```

`Reorder` is given the address of our slice and moves its elements around *while* they're
being dragged, so by the time somebody lets go, there's nothing left to do. The rows you're
not holding make room, and glide to where they now belong.

They can only do that if microui can tell which row is which after they've changed places.
That's what `key` is for, and it's the question of chapter 3 again. If it returned the row's
number, every row would keep its number forever, and nothing would ever appear to move.

## The two ends of the scale

Daybook won't have many habits, but the same person might one day scroll through years of
entries. The loop we have would lay out every one of them in every frame, including the
99.9% that are out of sight. `Rows` hands out only the numbers of those that can be seen:

```go aside
for i := range ctx.Rows(len(entries), 0) {
	ctx.PushID(i)
	ctx.ListRow(entries[i], "", 0, false)
	ctx.PopID()
}
```

A million rows are then as quick as ten. The condition is that they're all equally high,
because that's how it works out which ones you're looking at.

And at the other end there's the list with nothing in it. It's easily forgotten, since
you'll never see it: your copy has had test data in it from the first day. For everybody
else it's the first thing Daybook ever shows them. A blank screen looks like a failure, so
say what's going on, and what to do about it:

```go
func empty(ctx *microui.Context) {
	ctx.LayoutRow([]int{-1}, 2*unit(ctx))
	ctx.Icon(microui.IconSun)
	ctx.LayoutRow([]int{-1}, 0)
	ctx.LabelEx("No habits yet. Add the first one with +.", microui.OptAlignCenter)
}
```

If you'd like an exercise with some depth to it, offer to undo a deletion. Keep the habit in
`gone` for a few seconds, together with its position, and show a button. You'll find that
what's hard is deciding when the offer ends.

We now have a list that behaves. There's still only one screen, and only one day: when
midnight comes, yesterday's water counts for today. A daybook without days is missing
something, so that has to come first.

---

[← 6. Views](06-views.md) · [Contents](README.md) · [8. Navigation →](08-navigation.md)
