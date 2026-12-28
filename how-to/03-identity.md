# 3. Which button is which

Three habits, each with a count and two buttons. In Go that's a struct, a slice and a
loop:

```go
type habit struct {
	name       string
	done, goal int
}
```

```go aside
for _, h := range a.habits {
	ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1), microui.Fr(1)}, 0)
	ctx.Label(fmt.Sprintf("%s  %d/%d", h.name, h.done, h.goal))
	if ctx.Button("-").Submitted() && h.done > 0 {
		h.done--
	}
	if ctx.Button("+").Submitted() && h.done < h.goal {
		h.done++
	}
}
```

It looks exactly right.

<img src="assets/03-habits.png" width="380" alt="Three habits, each with a minus and a plus button">

Now press the <kbd>+</kbd> beside *Drink water*. In a terminal, nothing happens. The
wrong habit doesn't go up and no error is printed. The press just disappears.

## A case of mistaken identity

The previous chapter was proud of the fact that no button objects are kept. But a
press takes several frames: the mouse arrives over a button, the button goes down, and
some time later it's released. To recognize a press, microui has to know that the
button in this frame is the one from the frame before. With no object to point to, it
goes by the only thing it was given, which is the text.

We've just drawn three buttons called `+`. To microui that's one button, drawn three
times, in three places. The first says that the mouse is over it. An instant later the
second, with the same name, says that it isn't, and the third agrees. By the time you
press, the matter is settled: the mouse isn't over `+`.

The remedy is to say whose `+` it is.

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

`PushID` puts a name in front of every name that follows, until `PopID` takes it away
again. The buttons are now *Drink water's plus* and *Read's plus*, and each gets its
presses.

Not every control goes by its text. Those that edit a value, such as checkboxes,
sliders and text fields, are given the address of that value, and since no two values
share an address, that's what they're known by. This is convenient, and has a
consequence that explains one line of our program:

```go
type app struct {
	habits []*habit
}
```

Why `[]*habit`, and not the simpler `[]habit`? When a slice outgrows its memory, Go
moves its contents somewhere larger. Every habit would have a new address. A text field
that was editing a habit's name, right then, would become a different text field in the
middle of a word, and the keyboard would close. With pointers, only the pointers move.

## A name that lasts

It's tempting to write `ctx.PushID(i)`, with the row's number, and for a list that
never changes it's fine. Think ahead to deleting a habit, though. If *Drink water*
goes, *Read* moves up and inherits the number 0, along with everything microui
remembers about number 0: a half-finished swipe, an animation on its way out. The
number belonged to the place. What you want is a name that belongs to the habit.

We're using what the habit is called, which is better, but not good enough for long.
Try giving two of them the same name and see what you get. Chapter 8 will give each an
identity that nobody can type.

Daybook now does its job, in the sense that all its numbers are right. The minus and
plus are as wide as a hand, and nothing lines up with anything. It's time to decide
where things go.

---

[← 2. A function that runs again](02-running-again.md) · [Contents](README.md) · [4. Layout →](04-layout.md)
