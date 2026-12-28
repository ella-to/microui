# 3. More than one habit

**The situation:** after a week, you drink enough water. Now you also want to read a
little and stretch every day. The app needs more than one habit.

## Step 1: the simple way

You already know how to do this. Use three numbers, three labels and three buttons:

```go
type app struct {
	water, read, stretch int
}
```

<img src="assets/03-step1.png" width="300" alt="Three labels and three buttons">

It works. But look at the code: the same three or four lines, three times.

```go aside
ctx.Label(fmt.Sprintf("Read: %d", a.read))
if ctx.Button("I read a bit").Submitted() {
	a.read++
}
```

For ten habits you'd have to write it ten times. Also, a user could never add a new one.

## Step 2: use a list

Every habit has the same things: a name, how often you did it today, and how often you want
to do it. So we make a type for it, and keep a list of them:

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

```go
func newApp() *app {
	return &app{habits: []*habit{
		{name: "Drink water", goal: 8},
		{name: "Read", goal: 1},
		{name: "Stretch", goal: 2},
	}}
}
```

Now we show them with one loop:

```go
for _, h := range a.habits {
	ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1)}, 0)
	ctx.Label(fmt.Sprintf("%s  %d/%d", h.name, h.done, h.goal))
	if ctx.Button("+").Submitted() {
		h.done++
	}
}
```

<img src="assets/03-step2.png" width="330" alt="Three habits, each with a plus button">

Much shorter, and it works for any number of habits. Run it in the terminal and press the
first <kbd>+</kbd>:

```sh
go run ./how-to/code/ch03/step2
```

Nothing happens!

### Why doesn't the button work?

microui needs to know which button you pressed. It tells buttons apart **by their text**.
In step 1, every button had a different text, so that was easy. Now there are three buttons,
and all of them say `+`. microui thinks they're all the same button, and your press gets lost.

## Step 3: tell the buttons apart

We need to say which habit each button belongs to. That's what `PushID` is for:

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

Everything between `PushID` and `PopID` belongs to that habit. Now there's a `+` for "Drink
water" and a different `+` for "Read", and both work. We also added a `-` button, for mistakes.

<img src="assets/03-habits.png" width="330" alt="Each habit now has a minus and a plus button">

**Remember this one.** Each time you show things in a loop, put `PushID` at the start and
`PopID` at the end.

Here's the [finished code of this chapter](code/ch03/main.go).

## Good to know

**Give `PushID` something that belongs to the item,** like its name or an ID. You can also
give it the number `i` from the loop, but then there's a problem when you delete the first
item: the second one becomes number 0, and microui mixes them up.

**Checkboxes, sliders and text fields don't need it.** You give them a pointer to your data,
like `&a.name`, and microui tells them apart by that.

**Why `[]*habit` and not `[]habit`?** Because of those pointers. When you add an item to a
slice, Go sometimes has to move all items to a new place in memory. The pointers would then
be different, and a text field would stop working while somebody types. With `[]*habit`, the
habits stay where they are.

## Try it

Add a fourth habit to `newApp`. You only need one line.

**Next:** all the numbers are right, but the buttons are too wide and it looks messy. Let's
tidy it up.

---

[← 2. Count glasses of water](02-count-glasses.md) · [Contents](README.md) · [4. Make it tidy →](04-tidy-layout.md)
