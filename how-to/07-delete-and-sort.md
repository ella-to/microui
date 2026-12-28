# 7. Delete and sort

**The situation:** Maya added "Raed" instead of "Read". She wants to delete it. She also wants "Water the
plants" at the top, because she does that first in the morning.

## Step 1: swipe to delete

On a phone, people push a row to the side to see what they can do with it. Let's add that.

<img src="assets/07-swipe.gif" width="330" alt="Pushing a row to the left shows Delete, to the right shows Reset">

```go
_, action := ctx.BeginSwipeRow(h.id,
	[]microui.SwipeAction{{Label: "Reset", Icon: microui.IconRefresh, Fill: h.color}},
	[]microui.SwipeAction{{Label: "Delete", Icon: microui.IconTrash, Fill: red}},
)
card(ctx, h)
ctx.EndSwipeRow()
```

(The habits have an `id` now. Two habits may have the same name, but never the same ID.)

`BeginSwipeRow` works like a view, but you give it two lists of actions. The first list is on the left
side, the second on the right side. It returns the label of the action that was pressed, so then you
check which one it was:

```go
switch action {
case "Reset":
	h.done = 0
case "Delete":
	gone = h
}
```

## Step 2: delete it from the list

Why do we write `gone = h`, and not delete it right there? Because we're still inside the loop. If you
delete something from a list while you go through it, the loop doesn't know about it, and the program
crashes.

So we only remember which one to delete, and do it after the loop:

```go
if gone != nil { // after the loop
	a.habits = slices.DeleteFunc(a.habits, func(h *habit) bool { return h == gone })
	ctx.Toast(gone.name + " deleted")
}
```

`ctx.Toast` shows a short message at the bottom for a few seconds.

## Step 3: change the order

<img src="assets/07-reorder.gif" width="330" alt="Dragging rows up and down">

The button with the three lines turns on a second mode, where you can drag the rows:

```go
// rearrange shows the habits as rows that can be dragged.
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

You give `Reorder` your list, and it changes the order for you while Maya drags. The other rows make room.
`key` tells microui how to recognize a habit when it's in a new place, so give it the ID.

## Step 4: an empty list

What does Maya see if she deletes everything? An empty screen, and she may think the app is broken. So we
tell her what to do:

```go
func empty(ctx *microui.Context) {
	ctx.LayoutRow([]int{-1}, 2*unit(ctx))
	ctx.Icon(microui.IconSun)
	ctx.LayoutRow([]int{-1}, 0)
	ctx.LabelEx("No habits yet. Add the first one with +.", microui.OptAlignCenter)
}
```

It's easy to forget this one, because when you test the app, you always have habits in it.

Here's the [finished code of this chapter](code/ch07).

## If you have a very long list

Our loop shows every habit, also those you can't see. For ten habits that's fine. For ten thousand it's
slow. Then use `ctx.Rows`, which only gives you the rows that are on the screen:

```go aside
for i := range ctx.Rows(len(items), 0) {
	ctx.PushID(i)
	ctx.ListRow(items[i], "", 0, false)
	ctx.PopID()
}
```

All rows need to have the same height for this.

## If something goes wrong

**The program crashes when you delete.** You deleted inside the loop. Do it after the loop.

**People don't find the delete button.** On a computer, nobody knows that they can swipe a row. In the next
chapter we'll also put Delete into a menu.

## Try it

Add a button that brings back the habit that was deleted last.

**Next:** Maya asks: "How many days in a row have I watered my plants?" The app doesn't know, because it
only knows today.

---

[← 6. Make it look good](06-cards.md) · [Contents](README.md) · [8. More screens →](08-more-screens.md)
