# 7. Lists that feel right

<img src="assets/07-swipe.gif" width="360" alt="Swiping rows to show Reset and Delete"> <img src="assets/07-reorder.gif" width="360" alt="Dragging rows into another order">

People don't read lists, they *handle* them. Here's how to let them.

## Swipe

```go
_, action := ctx.BeginSwipeRow(h.id,
	[]microui.SwipeAction{{Label: "Reset", Icon: microui.IconRefresh, Fill: h.color}},
	[]microui.SwipeAction{{Label: "Delete", Icon: microui.IconTrash, Fill: red}},
)
card(ctx, h)
ctx.EndSwipeRow()
```

First what's on the left, then what's on the right. A short swipe shows the
actions, a long one does the first of them. You get back its label, or `""`.

## Drag

```go
// rearrange is the habits as rows to drag about.
func (a *app) rearrange(ctx *microui.Context) {
	key := func(h **habit) string { return (*h).id }
	moved := ctx.Reorder(&a.habits, 0, key, func(_ int, h **habit) {
		ctx.Label((*h).name)
	})
	if moved.Changed() {
		ctx.Toast("Looks better already")
	}
}
```

`Reorder` moves things around in *your* slice while they're being dragged. All
that's left to do is save it.

`key` says how to recognize an item wherever it goes. That's rule 2 from chapter 3
again.

## A million rows

```go aside
for i := range ctx.Rows(len(a.log), 0) {
	ctx.PushID(i)
	ctx.ListRow(a.log[i], "", 0, false)
	ctx.PopID()
}
```

`Rows` skips what's out of sight. A million are as quick as ten, as long as they're
all equally tall.

## Nothing at all

```go
case len(a.habits) == 0:
	empty(ctx)
```

An empty list is the *first* thing a new user sees. Say something nice, and what to
do next.

> [!WARNING]
> **Never delete from a list while you're looping over it.** You'd skip the next
> one. Remember which, and do it after:
>
> ```go
> var gone *habit
> for _, h := range a.habits { … gone = h … }
> if gone != nil { … }
> ```

> [!WARNING]
> **A mouse can't guess that a row swipes.** Always offer the same thing another
> way too. In chapter 8, Delete moves to a menu. In a terminal, microui shows the
> actions as buttons, all the time.

## Try it

1. Add a third action, "Skip". Which side feels right?
2. Offer *undo*: keep `gone` around for a while, with a button to bring it back.
3. Make 100,000 habits, with and without `Rows`.

---

[← 6. Make it look good](06-views.md) · [Contents](README.md) · [8. More than one screen →](08-screens.md)
