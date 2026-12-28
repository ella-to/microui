# 5. Taking input

A new habit needs a name, an icon and a number of times a day. While somebody is making
up their mind about these, they're a habit that doesn't exist yet, so they get a place
of their own:

```go
// draft is a habit that is being made up.
type draft struct {
	name string
	icon int // which of icons
	goal int
}
```

<img src="assets/05-form.gif" width="380" alt="Filling in the form, and the new habit appearing in the list">

The field for the name is given the address of `f.name`:

```go
entered := ctx.TextField(&f.name, microui.TextField{
	Hint:   "What would you like to do?",
	MaxLen: 24,
	Return: microui.ReturnDone,
}).Submitted()
```

There's no moment at which you fetch the text out of the field. As people type, your
string changes. If you change the string, the field shows it. The slider below works the
same way, and because it's given an `int`, it stops at whole numbers without being told
to.

`Return: ReturnDone` is for phones, which can label that key on their keyboard. The field
can also ask for the keyboard that has an @ on it, or offer to fill in an address the
phone knows. None of this does anything in a terminal, and none of it does any harm.

## A control that isn't there

microui has no icon picker. If you go looking for one you may feel let down for a
moment, and then notice that you already know how to make it:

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

It's eight buttons in a loop. The one that's selected keeps its frame, and the others go
without. `LayoutGrid` puts as many next to each other as will fit, and carries on below.
The buttons have icons in place of text, and icons can repeat, so each has the `PushID`
of the last chapter.

Most controls you'll miss turn out to be a loop and an `if`.

## Letting people make mistakes

A habit without a name shouldn't be added. There are two ways to try, though: pressing
the button, and pressing Return in the field. It's easy to guard the first and forget
the second.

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

`OptNoInteract` turns the button grey, which takes care of the mouse. The `name != ""`
at the end takes care of Return.

There's a subtler mistake to make here, and it's ours. Open the form, type *Water*, change
your mind, and cancel. Later, open it again. If the draft was only cleared after a habit
was added, there's *Water*, waiting for you.

You could clear it on Cancel as well. But a form can also be left with Escape, and in
chapter 8 it'll be a sheet that can be swiped away, and each of these would have to
remember to tidy up. There are many ways out of a form and only one way in. So that's
where the draft is replaced with an empty one, in the button that opens it:

```go aside
a.adding = true
a.draft = draft{goal: 1}
```

If you'd like to take this further, tell people *why* Add is grey, in a line below the
field. Then think about when that line should appear. Greeting somebody with an error
about a field they haven't reached yet is a common way to get it wrong.

Daybook can now be used by somebody who can't program. It couldn't be shown to them
with a straight face: it's text and blue squares on black. The data is fine, and so is the
layout. What's missing is everything that makes it look as if somebody cared.

---

[← 4. Layout](04-layout.md) · [Contents](README.md) · [6. Views →](06-views.md)
