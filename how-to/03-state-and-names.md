# 3. Remember things, name things

<img src="assets/03-habits.png" width="380" alt="Three habits, each with a minus and a plus button">

Two rules. Nearly every "why doesn't this work?" is one of them.

## Rule 1: remember it yourself

`ui` runs again and again, and a variable made inside is new every time.

```go aside
func (a *app) ui(ctx *microui.Context) {
	loud := false                 // a new one, 60 times a second
	ctx.Checkbox("Loud", &loud)   // can never stay on
```

So put what matters in your app:

```go
type habit struct {
	name       string
	done, goal int
}
```

```go
type app struct {
	habits []*habit
}
```

## Rule 2: twins need names

microui knows a button by what it says. Here are three rows of buttons that all
say the same:

```go
for _, h := range a.habits {
	ctx.PushID(h.name)
	ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1), microui.Fr(1)}, 0)
	ctx.Label(fmt.Sprintf("%s  %d/%d", h.name, h.done, h.goal))
	if ctx.Button("-").Submitted() && h.done > 0 {
		h.done--
	}
	if ctx.Button("+").Submitted() && h.done < h.goal {
		h.done++
	}
	ctx.PopID()
}
```

`PushID` says *"what follows belongs to this habit"*. Take it out and try: you
press <kbd>+</kbd>, and nothing happens. microui sees one button in three places.

| Known by | Which ones |
|---|---|
| its text | `Button`, `ListRow`, `Header`, anything with `Begin…("name")` |
| the address you give it | `Checkbox`, `Switch`, `Slider`, `TextField`, `Segments` |

The second kind never needs `PushID`.

> [!WARNING]
> **Use a name that belongs to the thing, not its place.** With `PushID(i)`, delete
> the first row and every other row turns into its neighbor: a swipe or an
> animation jumps to the wrong one. An ID or a name stays put.

> [!WARNING]
> **Keep `[]*habit`, not `[]habit`.** When a slice grows, Go may move everything in
> it. If a text field edits `&a.habits[2].name`, that address changes, and the
> field forgets it was being typed in. Pointers don't move.

## Try it

1. Delete the `PushID` line. Press a few buttons. Put it back.
2. Add a "Reset all" button. Does it need a `PushID`?
3. Give two habits the same name. What happens? (Chapter 8 gives them real IDs.)

---

[← 2. Your UI is a function](02-one-idea.md) · [Contents](README.md) · [4. Put things in their place →](04-layout.md)
