# 17. Release

Every platform has its own idea of what an app is. For macOS it's a folder with a particular structure,
for Android an archive with a signature, for the web a few files that have to be loaded in the right order.
None of this is interesting, so there's a command for it:

```sh
go run ella.to/microui/cmd/microui build web     -name Daybook .
go run ella.to/microui/cmd/microui build desktop -name Daybook .
go run ella.to/microui/cmd/microui build ios     -name Daybook -id com.example.daybook .
go run ella.to/microui/cmd/microui build android -name Daybook -id com.example.daybook .
```

With `run` in place of `build` it starts the result as well. For the terminal, `go build` is all you need.

| | What you get | What it takes |
|---|---|---|
| web | a folder for any web server | Go |
| desktop, on macOS | an `.app` | Xcode's command line tools |
| desktop, for Windows | an `.exe` | Go, on any system |
| desktop, on Linux | a program | GTK 4 |
| ios | an app for the simulator | a Mac with Xcode |
| android | an app for a phone or an emulator | the Android SDK and NDK, and a JDK |

The `-id` is what a phone knows your app by, and it's the same story as with the buttons in chapter 3: the
name on the outside may change, the identity mustn't. Release a second version under another one, and
people have two Daybooks, of which the new one is empty.

## What it weighs

As measured for the finished app:

| | |
|---|---|
| Terminal | 3.3 MB |
| Linux, in a window | 7.4 MB |
| Windows, in a window | 8.4 MB |
| Web | 5.5 MB, or 1.5 MB compressed |

The last line is the one to act on. Many web servers compress text and images by default and leave
`main.wasm` alone, because they don't recognize it. That's four megabytes on somebody's phone, on a train,
for a setting that takes a minute to change.

## Before anybody else sees it

You've been looking at Daybook for seventeen chapters and can no longer see it. This list is for that
problem. Each item is something this book has stumbled over, or came close to.

- [ ] In light and in dark, and with much larger text than you like (9, 12)
- [ ] At 320 points wide, and as wide as your screen goes (12)
- [ ] In the terminal, with your hands off the mouse (13)
- [ ] With a screen reader, on a phone or in a browser (6). In a desktop window, it can't read microui's
      controls yet.
- [ ] With no habits, with one, and with a hundred (7)
- [ ] Closed, and opened again (16)

## The daybook

If you still have the program from chapter 1, put it next to [this one](code/ch16/main.go). One prints two
lines. The other has themes, streaks, months of days in squares and a gem, and runs almost anywhere. Both have
the same function at their center, `ui(ctx)`, called with the same single argument and returning nothing,
and it still does only one thing: it says what the screen looks like now.

That was the idea in chapter 2, and we never had to add a second one. Everything after it was about what to
say.

From here on it's your app. The finished code is in [`code/ch16`](code/ch16), and it's yours to take apart.
[The guide](../GUIDE.md) covers each control in more depth than there was room for here, and the
[examples](../examples) include a chat, a board with cards to drag, and a photo viewer. When something
behaves strangely some evening, [Symptoms and causes](gotchas.md) is where to begin.

The daybook is open, and there's nothing written on today's page yet.

---

[← 16. Testing](16-testing.md) · [Contents](README.md)
