# 5. Ask for something

<img src="assets/05-form.gif" width="380" alt="Filling in the form for a new habit">

Text, a choice of icon, a number, two buttons. All of it edits one struct:

```go
// draft is a habit that is being made up.
type draft struct {
	name string
	icon int // which of icons
	goal int
}
```

## Text

```go
entered := ctx.TextField(&f.name, microui.TextField{
	Hint:   "What would you like to do?",
	MaxLen: 24,
	Return: microui.ReturnDone,
}).Submitted()
```

You hand it the *address* of a string. People type, your string changes. Change
the string yourself, and the field follows. `Submitted` means they pressed Return.

`Return: ReturnDone` is what a phone writes on that key. There's more it can use:
`Keyboard: microui.KeyboardEmail`, `Autofill: microui.AutofillName`.

## One of many

There's no icon picker in microui, so make one. It's a loop:

```go
ctx.LayoutGrid(unit(ctx), unit(ctx))
for i, icon := range icons {
	ctx.PushID(i)
	opt := microui.OptNoFrame
	if i == f.icon {
		opt = 0
	}
	if ctx.ButtonEx("", icon, opt).Submitted() {
		f.icon = i
	}
	ctx.PopID()
}
```

`LayoutGrid` fits as many in a row as there's room for. The chosen one keeps its
frame, the others go without.

## A number

```go
ctx.Slider(&f.goal, 1, 10)
```

`goal` is an `int`, so it stops at whole numbers. Give it a `float64`, and it
doesn't.

## Not yet

No name, no button:

```go
name := strings.TrimSpace(f.name)
ready := microui.OptAlignCenter
if name == "" {
	ready |= microui.OptNoInteract
}
```

```go
if ctx.ButtonEx("Add", 0, ready).Submitted() || entered && name != "" {
	a.habits = append(a.habits, &habit{name: name, icon: icons[f.icon], goal: f.goal})
	a.adding = false
}
```

`OptNoInteract` greys it out. Check in the `if` as well: Return gets there without
the button.

> [!WARNING]
> **Empty the draft when you *open* the form, not when you close it.** There are
> many ways to close one (Cancel, Escape, a swipe) and only one way in:
>
> ```go
> a.adding = true
> a.draft = draft{goal: 1}
> ```

## Try it

1. Say *why* Add is grey, under the field.
2. Put the cursor in the field right away: `ctx.SetFocus(ctx.LastID())`, but only
   the first time. (How do you know it's the first time?)
3. Let people edit a habit with the same form.

---

[← 4. Put things in their place](04-layout.md) · [Contents](README.md) · [6. Make it look good →](06-views.md)
