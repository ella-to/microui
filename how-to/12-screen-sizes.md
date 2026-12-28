# 12. Screen sizes

Here's what we have so far, in a window as wide as a laptop's screen.

![The phone's layout, stretched over a wide window](assets/12-stretched.png)

Every rule from chapter 4 has been followed and nothing is broken. It's only useless. To see if
the plus on the right belongs to *Read*, your eyes have to travel across the whole room. A
layout that stretches isn't the same as one that makes use of the space.

What a large screen offers is room for things that a phone has to show one after the other: the
list and the habit you picked from it, side by side, with the tabs beside them.

![A window being made narrow and wide again](assets/12-resize.gif)

(The gem is still to come, in chapter 15.)

## How wide is wide?

Everything depends on one function, so it had better be right. The first attempt measured in
buttons, `15*unit(ctx)`, for no better reason than that `unit` had served so well. In a window
that's 720 points, and it looked fine. In a terminal it's 45 characters. This is Daybook in a
terminal of 46:

```text
                  Today  ≡+
Daybook

✓   Today         ■ Rese+

■   Streaks
                  ■ Res ✓

*   Settings
                             Pick a habit
                  ☼ Rese+
```

Three columns, neatly arranged, and the names of the habits are gone. There was room for all
the buttons. Nobody had asked if there was room for the words.

Columns are for reading, so they have to be measured in letters:

```go
// wide reports whether there is room for things side by side. Columns are read,
// so it takes room for words, and not only for buttons.
func wide(ctx *microui.Context) bool {
	return ctx.SafeArea().W >= 5*unit(ctx)+72*ctx.TextWidth(ctx.Style.Font, "n")
}
```

That's a sidebar and 72 letters: about 940 points in a window, and 87 characters in a terminal.
It has a pleasant side effect. For somebody who has set their text to be larger, the letters are
wider, and Daybook goes back to one column earlier, which is just what they need.

It's worth noticing what the function doesn't ask, which is whether this is a phone. A phone on
its side may be wide. A tablet may be showing two apps, and be narrow. A window is whatever its
owner has made of it a moment ago. The question gets a new answer in every frame, and in the
frame after the window has been pulled wide enough, there are three columns.

## The same pieces

```go
ctx.LayoutRow([]int{5 * u, microui.Fr(1), microui.Fr(1)}, -1)
```

Into these go the sidebar, `a.page` and `a.detail`. The last two are the functions the phone has
been using all along. They never said how wide they were, only that they fill what they're
given, and now they're given a column.

What does change is the meaning of picking a habit. On a phone, its page covers the list. Here it
appears next to it. It would be natural to keep a `selected` habit for the wide layout, and then
you'd have two records of the same thing and would need to translate each time the window crosses
the line. But there's already something that says which habit is being looked at, and that's the
path.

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

A phone shows the path by going there, a wide window by filling its third column. If you make the
window narrow with *Read* open, you're on the page for *Read*. We didn't write that. It's what's
left when there's only one record.

## Edges

On a phone, parts of the screen are taken: the corners are round, there's a notch, a bar for the
thumb, and now and then a keyboard. `ctx.SafeArea()` is what remains, and everything that has to
be seen or touched belongs in there. Screens and bars see to this themselves. `ctx.Viewport()` is
all of it, and it's what the confetti uses, since nobody minds if a piece passes behind the notch.

And then there's the text.

![The usual size of text, and a larger one](assets/12-text.png)

On the right is the same phone, belonging to somebody who has asked for larger text, as a great
many people have. There's no code for it in Daybook. It works because no height was ever a number
that somebody liked, but always so many lines of text. If you want to see how far that carries,
change the `16` in [`theme.go`](code/ch12/theme.go) to 28 and look for the first thing that gives
way.

An intermediate size is missing: a tablet held upright has room for two columns, but not for the
sidebar. It makes a good exercise. Before you write it, decide where the tabs should go.

The narrow terminal in this chapter was a visit. It's time to go back there properly, since
everything since chapter 6 was made with a window in mind.

---

[← 11. Controls of your own](11-controls.md) · [Contents](README.md) · [13. Platforms →](13-platforms.md)
