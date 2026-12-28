# Learn microui by building a habit app

![The finished app, on a computer and on a small screen](assets/cover.png)

You want to drink more water. So you make a very small app: one button and a number.

It works, so you want more. You add reading and stretching. Then your friend Maya sees
it and wants it too. She wants to add her own habits, use it at night, open it on her
laptop, and not lose her data. Each time somebody needs something, you add it, and you
learn one new part of microui.

We start with 30 lines of code. At the end you have a real app that runs on computers,
in the browser and in the terminal, and can be built for phones.

## What you'll build, chapter by chapter

### Part 1: a small app that works

| | What you need | What you learn |
|---|---|---|
| [1](01-first-screen.md) | Show something on the screen | screens, labels, how to run it |
| [2](02-count-glasses.md) | Count glasses of water | buttons, keeping a value, loops |
| [3](03-more-habits.md) | Track reading and stretching too | lists, `PushID` |
| [4](04-tidy-layout.md) | Make it tidy | rows, columns, sizes |
| [5](05-add-a-habit.md) | Let Maya add her own habits | text fields, sliders, forms |

### Part 2: an app people like to use

| | What you need | What you learn |
|---|---|---|
| [6](06-cards.md) | Make it look good | views, colors, your own components |
| [7](07-delete-and-sort.md) | Delete a habit, change the order | swipe, drag and drop |
| [8](08-more-screens.md) | See one habit and its streak | screens, tabs, menus, dialogs |
| [9](09-dark-and-light.md) | Use it at night and in the sun | themes, fonts |
| [10](10-animation.md) | Make finishing feel good | animation, confetti |

### Part 3: an app for everybody

| | What you need | What you learn |
|---|---|---|
| [11](11-draw-your-own.md) | See the last months | charts, your own controls and icons |
| [12](12-big-screens.md) | Use it on a laptop | different screen sizes |
| [13](13-other-platforms.md) | Use it in a terminal | platforms, keyboard shortcuts |
| [14](14-save.md) | Keep the data | saving, slow work in the background |
| [15](15-3d-prize.md) | A prize for 7 days in a row | 3D |
| [16](16-tests.md) | Change the code without breaking it | tests |
| [17](17-share.md) | Send it to people | building for each platform |

Something not working? Look it up in [Common problems](common-problems.md).

## Before you start

You need [Go 1.27](https://go.dev/dl/). You should know the basics of Go: functions,
structs, slices and loops. You don't need to have made an app before.

Get the code:

```sh
git clone https://github.com/ella-to/microui
cd microui
```

The code of every chapter is in the [`code`](code) folder, and you can run all of it.
There are three ways:

```sh
go run ./how-to/code/ch02                        # in your terminal
go run ./cmd/microui run web ./how-to/code/ch02  # in your browser
go run -tags desktop ./how-to/code/ch02          # in a window
```

For the terminal and the browser you only need Go. The window needs nothing more on
Windows. On macOS and Linux, [install this first](../docs/desktop.md#what-you-need).

**Which one should you use?** For chapters 1 to 5, any of them. From chapter 6, use the
browser or the window, because that's where colors and round corners look right.

The pictures in this book come from the code in this folder. The ones with a round
frame are windows about the size of a phone.
