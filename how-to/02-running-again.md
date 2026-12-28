# 2. A function that runs again

Suppose the first habit is drinking eight glasses of water. We want a button, a
count, and a row of hearts that fills up as the day goes on.

<img src="assets/02-hearts.gif" width="380" alt="Each press of the button fills one more heart">

In most toolkits you'd build this once. You create a button, a label and eight
icons, keep hold of all of them, and attach a function to the button that adds one to
a number, rewrites the label and swaps an icon. From then on the count exists twice,
in your program and on the screen, and it's your job to keep the two in agreement.
With one label that's trivial. In a real app it's where a good part of the bugs live.

Here's how Daybook fills a heart:

```go
for i := range goal {
	if i < a.glasses {
		ctx.Icon(microui.IconHeartSolid)
	} else {
		ctx.Icon(microui.IconHeart)
	}
}
```

There's something missing from this loop. It draws solid hearts and empty ones, but
nothing in it *changes* a heart from one to the other, and neither does anything else
in the program. The button doesn't know about the hearts at all:

```go
if ctx.Button("Drink a glass of water").Submitted() {
	a.glasses++
}
```

The heart fills because microui calls the whole `ui` function again. After a press,
`a.glasses` is one higher, the loop runs from the beginning, and this time it comes to
a solid heart where it came to an empty one before. We never described the change. We
described what the screen looks like when there are three glasses, and later what it
looks like when there are four.

So the number exists once. The screen can't disagree with it, because the screen is
worked out from it every time. The same goes for whole parts of the interface. This
message and its button appear at the eighth glass and are gone after a restart, and
nobody ever shows or hides them:

```go
if a.glasses >= goal {
	ctx.LayoutRow([]int{-1}, 0)
	ctx.LabelEx("That's all eight for today.", microui.OptAlignCenter)
	if ctx.Button("Start again").Submitted() {
		a.glasses = 0
	}
}
```

## The message nobody saw

There's a price, and you'll meet it within the hour. Say you want Daybook to
acknowledge each glass:

```go aside
if ctx.Button("Drink a glass of water").Submitted() {
	a.glasses++
	ctx.Label("Noted.")
}
```

Try it. The count goes up, and the label never appears.

It did appear, in fact, for one frame. `Submitted` is true only in the frame in which
the button was let go. In that frame the label is drawn. In the next, nothing was
pressed, the `if` is false, and there's no label. That's a small fraction of a second,
and nobody reads that fast.

The loop with the hearts works because it looks at `a.glasses`, which is still there
in the next frame. The message only looks at an event, which isn't. If something is to
stay on the screen, there must be something in your program that stays as well: set
`a.noted = true` in the button's `if`, and draw the label in an `if a.noted` of its
own. Every piece of an interface that lasts longer than a moment comes from a value
that you keep.

## What it costs

Running everything again for each change sounds wasteful, and it would be if every
heart were painted again. It isn't. On phones, on the web and in windows, microui
compares the new description to the last one and passes on only the differences, which
after a glass of water is a few words and one icon. While nobody touches the app, `ui`
isn't called at all. You can print a line in it and watch.

As an exercise, add a button that takes a glass back. It's one more `if`, and you'll
have to decide what it does at zero. Notice where that decision ends up, and that the
hearts needed no attention.

One habit in one integer is a start. A daybook holds several, so the next step is a
list, and the obvious way to write it contains a fault that's worth running into on
purpose.

---

[← 1. The smallest program](01-the-smallest-program.md) · [Contents](README.md) · [3. Which button is which →](03-identity.md)
