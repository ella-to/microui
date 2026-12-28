# 5. Add your own habits

**The situation:** Maya wants to use your app. She doesn't want to stretch, she wants to water her
plants. She can't change the code, so the app has to let her add a habit.

## Step 1: a text field

Let's start small, with only a text field, a button and a list.

<img src="assets/05-step1.png" width="330" alt="A text field with an Add button, and a list below">

The app needs to remember what she's typing, so there's a `name` in `app`:

```go
type app struct {
	habits []string
	name   string // what is in the text field
}
```

```go
ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1)}, 0)
ctx.TextField(&a.name, microui.TextField{Hint: "New habit"})
if ctx.Button("Add").Submitted() && a.name != "" {
	a.habits = append(a.habits, a.name)
	a.name = ""
}
```

Look at `&a.name`. You give the text field a pointer to your string. When Maya types, `a.name` changes.
And when you change `a.name`, the field changes too. That's why `a.name = ""` empties the field after
she presses Add.

`Hint` is the grey text you see when the field is empty.

```sh
go run ./how-to/code/ch05/step1
```

## Step 2: a form

A habit is more than a name. It also has an icon, and a number of times per day. That's too much for one
line, so the plus button at the top will open a form.

<img src="assets/05-form.gif" width="360" alt="Filling in the form: a name, an icon, a number, and then Add">

While Maya fills in the form, we need a place for her answers. It isn't a habit yet, so we call it a
`draft`:

```go
// draft holds what is typed into the form.
type draft struct {
	name string
	icon int // index in icons
	goal int
}
```

And `app` gets two new fields:

```go
type app struct {
	habits []*habit
	draft  draft
	adding bool // the form is open
}
```

The plus button opens the form. When `a.adding` is true, we show the form instead of the list:

```go
if ctx.ButtonEx("", microui.IconPlus, 0).Submitted() {
	a.adding = true
	a.draft = draft{goal: 1}
}
```

```go
if a.adding {
	a.form(ctx)
	return
}
```

## Step 3: what's in the form

**The name.** The same as in step 1, with two more settings. `MaxLen` stops her after 24 letters.
`ReturnDone` puts "Done" on the return key of a phone's keyboard.

```go
entered := ctx.TextField(&f.name, microui.TextField{
	Hint:   "What would you like to do?",
	MaxLen: 24,
	Return: microui.ReturnDone,
}).Submitted()
```

`Submitted` is true when she presses Return in the field. We'll need that at the end.

**The icon.** microui doesn't have an icon picker, but you can make one with what you know: a loop with
buttons.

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

`LayoutGrid` puts as many buttons next to each other as there's room for, then starts a new row. The
icon that's chosen gets a normal button. The others get `OptNoFrame`, which is a button without a
background. And because this is a loop, there's a `PushID`.

**How often.** A slider, from 1 to 10:

```go
ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(2)}, 0)
ctx.Label(fmt.Sprintf("%d a day", f.goal))
ctx.Slider(&f.goal, 1, 10)
```

## Step 4: add it, but only with a name

A habit without a name makes no sense. So the Add button is grey until there's a name:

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

`OptNoInteract` makes the button grey, and it can't be pressed. But Maya can also press Return in the
text field. That's why the `if` checks `name != ""` again.

Here's the [finished code of this chapter](code/ch05/main.go).

## If something goes wrong

**The form still shows the text from last time.** Maya types "Water", then presses Cancel. When she opens
the form again, "Water" is still there. To fix it, start with an empty draft each time you *open* the
form:

```go aside
a.adding = true
a.draft = draft{goal: 1}
```

You could also empty it when the form closes. But a form can close in many ways (Add, Cancel, later also
Escape), and it's easy to forget one. It only opens in one place.

## Try it

When the name is empty, show a small text that says why the Add button is grey.

**Next:** Maya can add her plants now. But she says it looks like an app from a programmer. She's right.

---

[← 4. Make it tidy](04-tidy-layout.md) · [Contents](README.md) · [6. Make it look good →](06-cards.md)
