# 2. Count glasses of water

**The situation:** you want to drink 8 glasses of water a day. Each time you finish a
glass, you press a button, and the app shows how many you've had.

We'll build it in three small steps.

## Step 1: a button and a number

<img src="assets/02-step1.png" width="330" alt="A button, and below it: 2 glasses">

First, the app has to remember the number. That goes into `app`:

```go
type app struct {
	glasses int
}
```

Then we add a button, and a label that shows the number:

```go
func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("today").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("My Habits")

	if ctx.Button("Drink a glass of water").Submitted() {
		a.glasses++
	}
	ctx.Label(fmt.Sprintf("%d glasses", a.glasses))
}
```

`ctx.Button` shows a button. `.Submitted()` is true when the button was just pressed. So
these three lines say: *show a button, and if it was pressed, add one.*

```go
if ctx.Button("Drink a glass of water").Submitted() {
	a.glasses++
}
```

Run it and press the button a few times:

```sh
go run ./how-to/code/ch02/step1
```

### Why does the number on the screen change?

We never told the label to change. We only did `a.glasses++`.

This is the most important thing to know about microui: **it calls your `ui` function
again each time something happens,** like a press or a key. It starts at the top and describes the whole screen again. This
time `a.glasses` is 2, so the label says "2 glasses".

So you never update the screen yourself. You change your data, and the screen follows.

## Step 2: hearts

A number is fine, but it's nicer to see how much is left. Let's show 8 hearts, and fill
one for each glass.

<img src="assets/02-step2.png" width="330" alt="Three full hearts and five empty ones">

```go
fr := microui.Fr(1)
ctx.LayoutRow([]int{fr, fr, fr, fr, fr, fr, fr, fr}, 0)
for i := range goal {
	if i < a.glasses {
		ctx.Icon(microui.IconHeartSolid)
	} else {
		ctx.Icon(microui.IconHeart)
	}
}
```

The `LayoutRow` makes a row with 8 places of the same size. (`Fr(1)` means "one equal
part".) Then we loop 8 times. If you've had 3 glasses, the first 3 hearts are full and the
rest are empty.

It's a normal `for` and a normal `if`. When `a.glasses` becomes 4, `ui` runs again, and
now 4 hearts are full.

## Step 3: say when it's done

After 8 glasses, we want to show a message and a button to start again.

<img src="assets/02-hearts.gif" width="330" alt="All eight hearts fill up, then a message appears">

```go
if a.glasses >= goal {
	ctx.LayoutRow([]int{-1}, 0)
	ctx.LabelEx("That's all eight for today.", microui.OptAlignCenter)
	if ctx.Button("Start again").Submitted() {
		a.glasses = 0
	}
}
```

Before 8 glasses, the `if` is false, so the message isn't there. After 8 glasses, it is.
Press "Start again" and `a.glasses` becomes 0, so the message is gone. To show or hide
something, you use an `if`.

Here's the [finished code of this chapter](code/ch02/main.go).

## If something goes wrong

**The number always stays at 0.** Maybe you keep it in a variable inside `ui`:

```go aside
func (a *app) ui(ctx *microui.Context) {
	glasses := 0 // wrong: this is a new variable every time ui runs
```

`ui` runs again and again, so it starts at 0 every time. Data that should stay has to be
in `app`.

**A message appears and is gone at once.** Maybe you show it inside the button's `if`:

```go aside
if ctx.Button("Drink a glass of water").Submitted() {
	a.glasses++
	ctx.Label("Well done!") // wrong: you'll never see this
}
```

`Submitted` is true only once, right after the press. The next time `ui` runs it's false,
and the label isn't shown. Save it in `app` instead, for example `a.showMessage = true`,
and show the label with `if a.showMessage`.

## Try it

Add a second button that takes one glass away, for when you pressed by mistake. Make sure
the number can't go below 0.

**Next:** water is going well. Now you also want to read and stretch every day.

---

[← 1. Show something on the screen](01-first-screen.md) · [Contents](README.md) · [3. More than one habit →](03-more-habits.md)
