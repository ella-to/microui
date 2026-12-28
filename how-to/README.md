# Build an app with microui

![Tiny Wins, in a window and as large as a phone](assets/cover.png)

You're going to build **Tiny Wins**, an app for small daily habits. It starts as
two lines of text. It ends with themes, confetti, a 3D gem, and a version for
every screen you own.

One app, seventeen short chapters. Each picks up where the last one stopped.

## Contents

### 🌱 Beginner: get something working

| | | You'll make |
|---|---|---|
| 1 | [Hello, screen](01-hello.md) | two lines of text, in three places |
| 2 | [Your UI is a function](02-one-idea.md) | a button that fills hearts |
| 3 | [Remember things, name things](03-state-and-names.md) | a list of habits |
| 4 | [Put things in their place](04-layout.md) | a real layout |
| 5 | [Ask for something](05-forms.md) | a form |

### 🌿 Intermediate: make it an app

| | | You'll make |
|---|---|---|
| 6 | [Make it look good](06-views.md) | cards |
| 7 | [Lists that feel right](07-lists.md) | swipe, drag, rearrange |
| 8 | [More than one screen](08-screens.md) | tabs, details, sheets, dialogs |
| 9 | [Themes](09-themes.md) | five looks, light and dark |
| 10 | [Make it move](10-motion.md) | springs and confetti |

### 🌳 Advanced: make it yours

| | | You'll make |
|---|---|---|
| 11 | [Draw your own](11-custom-views.md) | a chart, a heat map, a new control |
| 12 | [Every screen size](12-every-size.md) | one column or three |
| 13 | [Every platform](13-every-platform.md) | terminal, window, web, phone |
| 14 | [Slow things, saved things](14-slow-things.md) | saving, and waiting politely |
| 15 | [A prize, in 3D](15-3d.md) | a gem that turns |
| 16 | [Test it like a user](16-tests.md) | tests that click |
| 17 | [Ship it](17-ship.md) | something to give to people |

In a hurry? [All the gotchas on one page](gotchas.md).

## Run any chapter

You need [Go 1.27](https://go.dev/dl/), and to know a little of it.

```sh
git clone https://github.com/ella-to/microui
cd microui
```

Every chapter is a program in [`code`](code). Pick how to look at it:

| Where | Command | Needs |
|---|---|---|
| Terminal | `go run ./how-to/code/ch06` | Go |
| Browser | `go run ./cmd/microui run web ./how-to/code/ch06` | Go |
| Window | `go run -tags desktop ./how-to/code/ch06` | Go on Windows; [a little more](../docs/desktop.md#what-you-need) on macOS and Linux |

**From chapter 6 on, use the browser or a window.** That's where the good looks
are. (The terminal gets its turn in chapter 13.)

## How to read it

Look at the picture, read the code, run it, then break it. Each chapter ends
with something to try, and that's where it sticks.

> [!WARNING]
> Boxes like this one are gotchas: things that would cost you an evening.

<sub>The pictures were made by running each chapter's code. The ones with a
phone's frame are windows as large as a phone's screen.</sub>
