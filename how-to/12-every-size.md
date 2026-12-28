# 12. Every screen size

![Pulling a window from wide to narrow and back](assets/12-resize.gif)

One question decides it all:

```go
// wide reports whether there is room for things side by side: 15 buttons' worth,
// which is 720 in a window and 45 characters in a terminal.
func wide(ctx *microui.Context) bool {
	return ctx.SafeArea().W >= 15*unit(ctx)
}
```

Is there room? Then it's three columns. If not, one at a time. It's asked every
frame, so turning a tablet or pulling at a window just works.

```go
if wide(ctx) {
	a.columns(ctx)
} else {
	ctx.Route(&a.nav, func(path string) {
		if strings.HasPrefix(path, "/habit/") {
			a.detail(ctx, a.at(path), &a.nav)
			return
		}
		a.home(ctx)
	})
}
```

## The same pieces, elsewhere

```go
ctx.LayoutRow([]int{5 * u, microui.Fr(4), microui.Fr(5)}, -1)
```

`a.page` and `a.detail` are what the phone shows too. They fill whatever they're
in: the whole screen, or a column. Only the frame around them is new.

## Where am I? The path knows

On a phone, a habit covers the list. On a wide screen, it sits beside it. Both
times it's the habit in the path:

```go
// open shows h: over the list on a phone, and beside it where there is room.
func (a *app) open(ctx *microui.Context, h *habit) {
	path := "/habit/" + h.id
	if wide(ctx) && a.nav.Depth() > 0 {
		a.nav.Replace(path) // there is no going back from one to the other
	} else {
		a.nav.Push(path)
	}
}
```

So make the window narrow, and the habit you're looking at stays. No code does
that. It's just never been stored twice.

## Large text

![The usual text, and larger](assets/12-text.png)

Many people ask for larger text. It arrives by itself. Your part is to not get in
its way:

- heights from `TextHeight` and the style, not from your head
- `Fr`, not fixed widths
- try it: change `Size: 16` in [`theme.go`](code/ch12/theme.go) to 24

> [!WARNING]
> **Ask how wide it is, not what it is.** "Is it a phone?" is wrong for a phone on
> its side, a tablet with two apps, and a small window on a large screen.

> [!WARNING]
> **Use `SafeArea`, not `Viewport`,** for what must be seen. A phone's notch and
> home bar take some of it, and so does the keyboard. `Viewport` is right for what
> may go under them: backgrounds, and confetti.

## Try it

1. Between the two, show two columns: no sidebar, but the habit beside the list.
2. On a *very* wide screen, stop the detail from growing forever.
3. Make the window 200 wide. What breaks first?

---

[← 11. Draw your own](11-custom-views.md) · [Contents](README.md) · [13. Every platform →](13-every-platform.md)
