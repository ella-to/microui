# 17. Give it to people

**The situation:** Maya told her friends about the app, and they want it too. They don't have Go, and they don't want to type commands.
They need something they can open.

## Step 1: build it

There's one command for all platforms. Run it in the folder of your app:

```sh
go run ella.to/microui/cmd/microui build web     -name "My Habits" .
go run ella.to/microui/cmd/microui build desktop -name "My Habits" .
go run ella.to/microui/cmd/microui build ios     -name "My Habits" -id com.example.habits .
go run ella.to/microui/cmd/microui build android -name "My Habits" -id com.example.habits .
```

If you write `run` instead of `build`, it also starts the app. For the terminal, a normal `go build` is enough.

| Command | You get | You need |
|---|---|---|
| `web` | a folder that you upload to a web server | only Go |
| `desktop` for Windows | an `.exe` | only Go |
| `desktop` for macOS | an `.app` | a Mac with Xcode's command line tools |
| `desktop` for Linux | a program | GTK 4 |
| `ios` | an app for the simulator | a Mac with Xcode |
| `android` | an app for a phone | the Android SDK and NDK, and a JDK |

The browser is the easiest way to start. You upload one folder, and send people a link.

**Choose the `-id` once, and never change it.** A phone uses it to recognize your app. With a new ID, your next version is a different app,
and people start again with no habits.

## Step 2: check the size

These are the sizes of our finished app:

| | Size |
|---|---|
| Terminal | 3.3 MB |
| Window, Linux | 7.4 MB |
| Window, Windows | 8.4 MB |
| Browser | 5.5 MB, or 1.5 MB compressed |

For the browser, make sure that your web server compresses `main.wasm`. Many don't do it by themselves. Then your app loads with 1.5 MB
instead of 5.5 MB, which people notice on a slow connection.

## Step 3: check it once more

Before you send it to anybody, go through this list:

- [ ] Use it in light and in dark mode ([chapter 9](09-dark-and-light.md))
- [ ] Make the text much larger ([chapter 12](12-big-screens.md))
- [ ] Make the window very narrow and very wide ([chapter 12](12-big-screens.md))
- [ ] Use it without a mouse ([chapter 13](13-other-platforms.md))
- [ ] Use it with a screen reader, on a phone or in the browser ([chapter 6](06-cards.md)). In a window on a computer, screen readers can't
      read microui apps yet.
- [ ] Look at it with no habits, and with a hundred ([chapter 7](07-delete-and-sort.md))
- [ ] Close it and open it again ([chapter 14](14-save.md))

## What you've built

You started with a button and a number. Now you have an app with lists, forms, themes, animations, charts, 3D and tests, and it runs on
computers, in the browser and in the terminal.

And it still works as it did in chapter 2: you change your data, `ui` runs again, and the screen shows it.

## What to do next

- Take the [finished code](code/ch16) and turn it into your own app.
- Look something up in the [guide](../GUIDE.md). It explains every control.
- Look at the [examples](../examples). There's a chat, a photo viewer and a board with cards.
- If something doesn't work, look at the [common problems](common-problems.md).

---

[← 16. Tests](16-tests.md) · [Contents](README.md)
