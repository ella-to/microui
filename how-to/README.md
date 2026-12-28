# Daybook

*Building an app with microui, from its first line of text to its release*

![Daybook in a window and at the size of a phone](assets/cover.png)

A daybook was the ledger that lay open on a shop's counter. Whatever happened was
written into it as the day went on, in the order it happened, and only later sorted
into the proper accounts. This book builds one for habits: eight glasses of water,
a few pages of reading, a call you keep putting off.

It begins as a program that prints two lines in a terminal. Seventeen chapters
later it runs in that terminal, in a window and in a browser, and can be built for a
phone. It has themes and animation, controls that nobody but you has, and a memory. What it never
gets is a second user interface. There's one function that describes the screen, and
every platform is given the same one.

That sounds as if it can't quite work, and it's right to be suspicious. The first
half of the book shows why it does. The second half goes looking for the places
where it doesn't. Confetti that flies in a perfect spiral, a list whose names vanish
in a narrow terminal, and an app that seems to save and doesn't: all three happened
while Daybook was being written, and each taught more than the version that worked
the first time. You'll meet them where they occurred, with pictures.

## The chapters

**The idea.** A few dozen lines, and everything that follows rests on them.

1. [The smallest program](01-the-smallest-program.md)
2. [A function that runs again](02-running-again.md)
3. [Which button is which](03-identity.md)
4. [Layout](04-layout.md)
5. [Taking input](05-input.md)

**The app.** Daybook becomes something you'd be willing to show.

6. [Views](06-views.md)
7. [Lists](07-lists.md)
8. [Navigation](08-navigation.md)
9. [Themes](09-themes.md)
10. [Motion](10-motion.md)

**The world.** Other screens, other platforms, slow disks, and people who aren't you.

11. [Controls of your own](11-controls.md)
12. [Screen sizes](12-screen-sizes.md)
13. [Platforms](13-platforms.md)
14. [Saving and waiting](14-saving.md)
15. [A gem](15-a-gem.md)
16. [Testing](16-testing.md)
17. [Release](17-release.md)

If you're here because something is broken, [Symptoms and causes](gotchas.md) lists
every trap in the book by what it looks like from the outside.

## Following along

You'll need [Go 1.27](https://go.dev/dl/) and enough Go to read a loop and a struct.
You don't need to have written a user interface before.

```sh
git clone https://github.com/ella-to/microui
cd microui
```

The [`code`](code) folder has the whole program as it stands at the end of each
chapter, so you can start anywhere. There are three ways to look at one:

```sh
go run ./how-to/code/ch06                        # in the terminal
go run ./cmd/microui run web ./how-to/code/ch06  # in a browser
go run -tags desktop ./how-to/code/ch06          # in a window
```

The first two need nothing but Go. A window needs nothing more on Windows, and
[a little setup](../docs/desktop.md#what-you-need) on macOS and Linux. The early
chapters are at home in a terminal. From chapter 6 on, use a browser or a window,
until chapter 13 returns to the terminal and finds out what we did to it.

The pictures were recorded from this code. Those with a phone's outline show a window
of that size, not a phone.
