# 2. Your UI is a function

<img src="assets/02-hearts.gif" width="380" alt="A button that fills one heart with each press">

This is the one idea in microui. Once you have it, the rest is details.

**microui calls your `ui` function again and again.** Each time, you describe the
whole screen as it should look *now*. Nothing is left over from last time.

So how does a heart fill up? Nobody fills it:

```go
for i := range goal {
	if i < a.glasses {
		ctx.Icon(microui.IconHeartSolid)
	} else {
		ctx.Icon(microui.IconHeart)
	}
}
```

Next time around `a.glasses` is one more, so one more heart is solid.

| You want to… | So you… |
|---|---|
| show something | call its function |
| hide it | don't |
| change it | call it with something else |
| show eight | use a loop |
| know if it was pressed | look at what it returned |

## A button is an `if`

```go
if ctx.Button("Drink a glass of water").Submitted() {
	a.glasses++
}
```

One line draws it *and* tells you it was pressed. No callback, no listener.

## Things that come and go are an `if` too

```go
if a.glasses >= goal {
	ctx.LayoutRow([]int{-1}, 0)
	ctx.LabelEx("That's your tiny win for today!", microui.OptAlignCenter)
	if ctx.Button("Start again").Submitted() {
		a.glasses = 0
	}
}
```

At eight glasses, a message and a button appear. Press it, and they're gone,
because next time the `if` is false.

## Isn't that slow?

No. On phones, on the web and in windows, `ui` runs only when something happens.
Leave the app alone and it does *nothing*. When something does change, microui
works out what's different and updates just that.

> [!WARNING]
> **`Submitted` is true once, for one frame.** This flashes by too fast to see:
>
> ```go
> if ctx.Button("Hi").Submitted() {
> 	ctx.Label("Hello!") // gone again by the next frame
> }
> ```
>
> Remember it instead: set `a.greeted = true`, and draw the label
> `if a.greeted`.

## Try it

1. Add a button that takes a glass back. (What should happen at 0?)
2. Show `IconStarSolid` when it's more than half full.
3. Drink in two sizes: small counts 1, large counts 2.

---

[← 1. Hello, screen](01-hello.md) · [Contents](README.md) · [3. Remember things, name things →](03-state-and-names.md)
