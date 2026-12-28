# 17. Ship it

One command, five kinds of app:

```sh
go run ella.to/microui/cmd/microui build web     -name "Tiny Wins" .
go run ella.to/microui/cmd/microui build ios     -name "Tiny Wins" -id com.example.tinywins .
go run ella.to/microui/cmd/microui build android -name "Tiny Wins" -id com.example.tinywins .
go run ella.to/microui/cmd/microui build desktop -name "Tiny Wins" .
go build .   # the terminal
```

`run` instead of `build` starts it right away. It all ends up in `build/`.

| | You get | You need |
|---|---|---|
| web | a folder for any web server | Go |
| ios | an app for the simulator | a Mac with Xcode |
| android | an app for a phone or emulator | the Android SDK and NDK, and a JDK |
| desktop, macOS | an `.app` | Xcode's command line tools |
| desktop, Windows | an `.exe` | Go, on any system |
| desktop, Linux | a program | GTK 4 |
| terminal | a program | Go, on any system |

## How large is it?

The finished app, as measured while writing this:

| | |
|---|---|
| Terminal | 3.3 MB |
| Linux window | 7.4 MB |
| Windows window | 8.4 MB |
| Web | 5.5 MB, or **1.5 MB** compressed |

> [!WARNING]
> **Have your web server compress `main.wasm`.** It's the difference between 1.5 MB
> and 5.5. Many servers don't compress `.wasm` files until you tell them to.

> [!WARNING]
> **Choose the `-id` once.** To a phone it *is* the app. Change it, and people have
> two of them, and the new one is empty.

## Before you let it out

- [ ] Light and dark
- [ ] Large text
- [ ] 320 wide, and as wide as your screen
- [ ] Only the keyboard
- [ ] With a screen reader, on a phone or the web. (In a desktop window it can't read
      microui's controls yet.)
- [ ] No habits, one habit, a hundred
- [ ] Close it while it's saving

## You're done

Look at what you've got. It began as two lines of text.

What now?

- **Make it yours.** The finished app is in [`code/ch16`](code/ch16). Reminders?
  Friends? A gem for a whole year?
- **Look something up** in [the guide](../GUIDE.md), or run
  `go doc -all ella.to/microui`.
- **Read how others do it**: a [chat](../examples/native/chat), a
  [board](../examples/native/board), [photos](../examples/native/photos), and
  [more](../examples).
- **All the gotchas** [on one page](gotchas.md), for the evening you need them.

Now go and make something small. Daily.

---

[← 16. Test it like a user](16-tests.md) · [Contents](README.md)
