# The microui guide

This guide has two halves. The first builds a small app with you, from an empty
file to something running on a phone. It takes about twenty minutes. The second
answers questions you'll have once you start on an app of your own, and you can
read it in any order.

You should know a little Go. You don't need to have built an app before.

Want to go further, with themes, animation, controls of your own and every
screen size? [Build an app with microui](how-to/README.md) does all that in
seventeen short chapters.

**Build a shopping list**

1. [Put something on the screen](#1-put-something-on-the-screen)
2. [The one idea behind it all](#2-the-one-idea-behind-it-all)
3. [Let people type](#3-let-people-type)
4. [Show a list](#4-show-a-list)
5. [Put it on your phone](#5-put-it-on-your-phone)
6. [Two rules that will save you an afternoon](#6-two-rules-that-will-save-you-an-afternoon)

**How do I…**

- [arrange things on the screen?](#arrange-things-on-the-screen)
- [find the right control?](#find-the-right-control)
- [get the most out of text fields?](#get-the-most-out-of-text-fields)
- [make a list that scrolls?](#make-a-list-that-scrolls)
- [swipe, drag and rearrange?](#swipe-drag-and-rearrange)
- [have more than one screen?](#have-more-than-one-screen)
- [show a dialog, a menu or a message?](#show-a-dialog-a-menu-or-a-message)
- [add pictures and icons?](#add-pictures-and-icons)
- [change how it looks?](#change-how-it-looks)
- [make things move?](#make-things-move)
- [get along with the phone's keyboard?](#get-along-with-the-phones-keyboard)
- [do something slow without freezing?](#do-something-slow-without-freezing)
- [use keys and shortcuts?](#use-keys-and-shortcuts)
- [make windows, as on a desktop?](#make-windows-as-on-a-desktop)
- [make a control of my own?](#make-a-control-of-my-own)
- [make it work for everyone?](#make-it-work-for-everyone)
- [test it?](#test-it)

**[When something goes wrong](#when-something-goes-wrong)**

---

# Build a shopping list

## 1. Put something on the screen

You need [Go 1.27](https://go.dev/dl/) or newer. Make a new folder, and in it:

```sh
go mod init shopping
go get ella.to/microui
```

Now put this in a file called `main.go`:

```go
package main

import (
	"log"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type app struct{}

func (a *app) ui(ctx *microui.Context) {
	if !ctx.BeginScreen("shopping").Active() {
		return
	}
	defer ctx.EndScreen()

	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("Shopping list")
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	a := &app{}
	if err := renderer.Run(d, a.ui); err != nil {
		log.Fatal(err)
	}
}
```

Run it:

```sh
go run .
```

Your terminal clears, and there's your app: two words in the corner. Press
Ctrl-C to leave. (We'll get to the phone in step 5. The terminal is the quickest
place to try things, and it's the same code either way.)

`main` is the same in every microui app, so you can forget about it now. The rest
of this guide is about `ui`. So far it does three things:

- `BeginScreen` starts a page that fills the screen. `EndScreen` finishes it.
- `LayoutRow` says how the next things should be arranged. `[]int{-1}` means
  "one thing per row, as wide as possible", and the `0` means "the usual
  height".
- `Label` writes some text.

## 2. The one idea behind it all

If you've used other UI toolkits, you may expect to *create* a label, hold on to
it, and change it later. microui doesn't work like that.

Instead, microui calls your `ui` function **again and again**: whenever
something happens, up to dozens of times a second. Each time, you describe the
whole screen as it should be right now. Nothing is left over from last time.

That sounds wasteful, but it's quick, and it makes life much simpler:

| You want to… | So you… |
|---|---|
| show something | call its function |
| hide it | don't call it |
| change it | call it with something different |
| show ten of them | call it in a loop |
| know if it was pressed | look at what the call returned |

Here is that last one. This draws a button, *and* tells you if it was pressed:

```go
if ctx.Button("Say hello").Submitted() {
	a.greeting = "Hello!"
}
ctx.Label(a.greeting)
```

Notice what isn't there. There's no code to update the label when the greeting
changes. The next time `ui` runs, it simply draws whatever the greeting is by
then.

This style is called *immediate mode*, if you'd like to read more about it
elsewhere.

## 3. Let people type

Our list needs somewhere to type, and a button to press. Give the app some
things to remember:

```go
type item struct {
	name string
	got  bool
}

type app struct {
	items []*item
	draft string // what is being typed
}
```

Then add this at the end of `ui`:

```go
// A field and a button, side by side.
ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1)}, 0)
ctx.TextField(&a.draft, microui.TextField{Hint: "What do you need?"})
if ctx.Button("Add").Submitted() && a.draft != "" {
	a.items = append(a.items, &item{name: a.draft})
	a.draft = ""
}
```

`Fr` is short for *fraction*. This row has two cells, and shares its width
between them: three parts for the field, one for the button.

The field is given `&a.draft`, the *address* of a string. As someone types, your
string changes. It works the other way too: we empty the field just by emptying
the string.

It would be nice if Return added things as well. A text field's result is
`Submitted` when someone presses Return, so we can treat that just like the
button:

```go
ctx.LayoutRow([]int{microui.Fr(3), microui.Fr(1)}, 0)
entered := ctx.TextField(&a.draft, microui.TextField{Hint: "What do you need?"}).Submitted()
field := ctx.LastID()
if (ctx.Button("Add").Submitted() || entered) && a.draft != "" {
	a.items = append(a.items, &item{name: a.draft})
	a.draft = ""
	ctx.SetFocus(field) // ready for the next one
}
```

`LastID` is how microui refers to the thing it just drew. We use it to put the
cursor back in the field, so you can keep adding things without reaching for it
every time.

## 4. Show a list

This is the easy part. It's a loop:

```go
ctx.LayoutRow([]int{-1}, 0)
left := 0
for _, it := range a.items {
	ctx.Checkbox(it.name, &it.got)
	if !it.got {
		left++
	}
}
ctx.Label(fmt.Sprintf("%d to get", left))
```

Like the text field, a checkbox is given the address of what it changes. Press
it, and `it.got` flips.

Finally, a button to tidy up, which only appears when there's something to
tidy:

```go
if left < len(a.items) && ctx.Button("Remove what I've got").Submitted() {
	a.items = slices.DeleteFunc(a.items, func(it *item) bool { return it.got })
}
```

You'll need to add `"fmt"` and `"slices"` to the imports. Run it, and you have a
working app. If yours doesn't behave, compare it with the finished one in
[`examples/native/shopping`](examples/native/shopping/main.go).

## 5. Put it on your phone

The app you just wrote already works on phones and in browsers. You don't have
to change anything.

**In a browser:**

```sh
go run ella.to/microui/cmd/microui run web .
```

Then open the address it shows you. To put it on a website of your own, use
`build` rather than `run`, and copy what it makes in `build/web` to your
server. Have the server compress `main.wasm`, with gzip or Brotli: it becomes
less than a third of the size.

**On an iPhone:** you need a Mac with Xcode. Start a simulator (open Xcode's
*Simulator* app), and then:

```sh
go run ella.to/microui/cmd/microui run ios .
```

**On Android:** you need the Android SDK and NDK, which come with Android Studio,
and a Java development kit. Connect a phone or start an emulator, and then:

```sh
go run ella.to/microui/cmd/microui run android .
```

**In a window on your computer:**

```sh
go run ella.to/microui/cmd/microui run desktop .
```

On Windows that needs nothing more. On macOS and Linux it takes
[a little setup](docs/desktop.md#what-you-need).

![The shopping list on an iPhone, on Android and in a browser](docs/images/shopping.png)

To choose the name under the icon, add `-name Shopping` just before the dot. To
see what your app prints on a phone, add `-logs` in the same place.

## 6. Two rules that will save you an afternoon

Nearly every "why doesn't this work?" in microui comes down to one of these.

### Keep your data somewhere that lasts

`ui` runs over and over, and a variable made inside it is brand new each time.
So this checkbox can never stay ticked:

```go
func (a *app) settings(ctx *microui.Context) {
	var loud bool // a new one every time, and always false
	ctx.Checkbox("Loud", &loud)
}
```

Keep it in your app's struct instead, and pass `&a.loud`.

### Give twins different names

microui tells buttons apart by what they say. Two buttons that both say "Delete"
look like the same button. When that happens, usually in a loop, wrap each one
in `PushID` and `PopID`:

```go
for i, it := range a.items {
	ctx.PushID(i)
	ctx.Label(it.name)
	if ctx.Button("Delete").Submitted() {
		remove = i
	}
	ctx.PopID()
}
```

If your items have an ID or a name of their own, use that rather than `i`, so
things stay put when the list changes order.

Things that edit a value, such as checkboxes and text fields, don't have this
problem, because microui tells them apart by the value they edit.

That's everything you need to know to get going. The rest is here for when you
want it.

---

# How do I…

## Arrange things on the screen

You don't give things positions. You describe a **row**, and everything you draw
goes into the next free cell. When the row is full, another just like it
begins.

```go
ctx.LayoutRow([]int{100, -1}, 0) // two cells: one 100 wide, one for the rest
ctx.Label("Name")
ctx.Textbox(&a.name)
ctx.Label("Email") // the row is full, so this starts another
ctx.Textbox(&a.email)
```

The list of numbers is how wide each cell is, and the last number is how tall
the row is:

| Number | What it means |
|---|---|
| `100` | Exactly 100 |
| `microui.Fr(1)` | A share of whatever space is left over |
| `0` | The usual size |
| `-1` | All the way to the edge |
| `-50` | Almost to the edge, stopping 49 short of it |

A height of `-50` is handy for leaving room at the bottom of a screen, for a
toolbar perhaps.

How big is 100? On a phone, a bit more than half an inch. (It's 100 of what
designers call points, dp or CSS pixels.) In a terminal it's 100 *characters*,
which is wider than most windows! If you want your app to look right in both, use
`Fr`.

**Side by side.** To put a stack of things next to another, make each stack a
column:

```go
ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(2)}, -1)

ctx.LayoutBeginColumn()
ctx.LayoutRow([]int{-1}, 0)
ctx.Button("Inbox")
ctx.Button("Sent")
ctx.LayoutEndColumn()

ctx.LayoutBeginColumn()
ctx.Text(a.letter)
ctx.LayoutEndColumn()
```

**A grid.** `ctx.LayoutGrid(150, 150)` fits as many cells as there's room for,
so a wide screen gets more columns than a narrow one.

**In the middle.** `ctx.LayoutCenter(200, 50)` centers the next thing.

**A box around things.** `BeginCard` and `EndCard` draw a card. For anything
fancier there's `BeginView`, a box that can have colors, rounded corners and
shadows, and be pressed like a button:

```go
ctx.LayoutRow([]int{-1}, 1)
res := ctx.BeginView("offer", microui.View{
	Fill:      microui.Hex(0x1f6f4a),
	Radius:    16,
	Pressable: true,
})
ctx.Text("Half price today!")
ctx.EndView()
if res.Submitted() {
	a.nav.Push("/offers")
}
```

Views grow to fit what's in them, which is why a height of `1` is fine here.

**Anywhere at all.** When rows won't do, take a cell with `r := ctx.LayoutNext()`
and draw in it yourself. See [making your own
control](#make-a-control-of-my-own).

## Find the right control

| To… | Use |
|---|---|
| show a line of text | `ctx.Label("Hello")` |
| show a paragraph | `ctx.Text(story)` |
| let people do something | `ctx.Button("Save")` |
| …that takes a while | `ctx.ButtonLoading("Save", a.saving)` |
| turn something on or off | `ctx.Switch("Wi-Fi", &a.wifi)` or `ctx.Checkbox("Done", &a.done)` |
| choose one of two or three | `ctx.Segments(&a.size, "Small", "Large")` |
| choose one of several | `ctx.Radio("Red", &a.color, red)`, once for each |
| choose one of many | `ctx.Select(&a.country, countries...)` |
| pick a number by sliding | `ctx.Slider(&a.volume, 0, 100)` |
| pick a number by dragging | `ctx.Number(&a.age, 1)` |
| pick a date | `ctx.DatePicker(&a.birthday)` |
| type a little | `ctx.TextField(&a.name, microui.TextField{})` |
| type a lot | `ctx.Textarea(&a.notes)` |
| show how far along something is | `ctx.Progress(0.4)`, from 0 to 1 |
| show that something's happening | `ctx.Spinner()` |
| show a row that leads somewhere | `ctx.ListRow("Settings", "", microui.IconSettings, true)` |
| separate things | `ctx.Divider()` |
| fold things away | `ctx.Header("Advanced")` |

Each one returns a result that tells you what just happened:

- `.Submitted()` – it was pressed, or someone pressed Return in it
- `.Changed()` – the value it edits was changed
- `.Active()` – it's open (for screens, dialogs, menus, and things that fold)

```go
if ctx.Slider(&a.volume, 0, 100).Changed() {
	a.setVolume(a.volume)
}
if ctx.Header("Advanced").Active() {
	ctx.Switch("Expert mode", &a.expert)
}
```

Sliders and number fields work with any kind of number: `int`, `float64` and so
on. Hold Shift and click one to type an exact value.

## Get the most out of text fields

A `TextField` can be told what it's for, and phones will help out: with the
right keyboard, and by offering to fill it in.

```go
ctx.TextField(&a.email, microui.TextField{
	Hint:     "you@example.com",
	Keyboard: microui.KeyboardEmail,
	Autofill: microui.AutofillEmail,
	Return:   microui.ReturnNext, // what the Return key says
	MaxLen:   100,
})
```

Copy, paste, selection and undo work by themselves on phones and in browsers,
because it's the platform's own text field you're using.

**A password:** `ctx.TextboxPassword(&a.password)`

**Several lines:** give the row a height, and set `Multiline`:

```go
ctx.LayoutRow([]int{-1}, 120)
ctx.TextField(&a.notes, microui.TextField{Multiline: true, Hint: "Notes"})
```

**Move to the next field on Return:**

```go
next := ctx.Textbox(&a.first).Submitted()
ctx.Textbox(&a.last)
if next {
	ctx.SetFocus(ctx.LastID())
}
```

**Tidy up as people type.** Just change the string:

```go
if ctx.Textbox(&a.code).Changed() {
	a.code = strings.ToUpper(a.code)
}
```

**A copy button:** `ctx.Copy(a.code)` puts text on the clipboard.

## Make a list that scrolls

A screen scrolls by itself when there's too much to fit. If you have bars at the
top or bottom of it, put what scrolls between them in a *body*; see [more than
one screen](#have-more-than-one-screen).

For a really long list, use `Rows`. It skips whatever is out of sight, so a
million rows are as quick as ten:

```go
for i := range ctx.Rows(len(a.people), 0) {
	ctx.PushID(i)
	ctx.ListRow(a.people[i], "", microui.IconUser, true)
	ctx.PopID()
}
```

To make only part of a screen scroll, put it in a panel:

```go
ctx.LayoutRow([]int{-1}, 200)
ctx.BeginPanel("log")
ctx.LayoutRow([]int{-1}, 0)
for _, line := range a.log {
	ctx.Label(line)
}
ctx.EndPanel()
```

**Stay at the bottom**, as a chat does, with
`ctx.BeginPanelEx("chat", microui.OptStickBottom)`. New lines scroll into view,
unless someone has scrolled up to read something older.

**Pull down to refresh:**

```go
if ctx.BeginRefresh("news", 0, a.loading).Submitted() {
	a.startLoading()
}
for _, headline := range a.news {
	ctx.Text(headline)
}
ctx.EndRefresh()
```

## Swipe, drag and rearrange

**Let people rearrange a list** by dragging. microui reorders your slice for
you:

```go
key := func(t *task) string { return t.id } // how to tell them apart
row := func(i int, t *task) { ctx.Checkbox(t.title, &t.done) }

if ctx.Reorder(&a.tasks, 0, key, row).Changed() {
	a.save()
}
```

**Show actions when a row is swiped.** Swiping a little shows them. Swiping all
the way does the first one:

```go
ctx.LayoutRow([]int{-1}, 64)
res, action := ctx.BeginSwipeRow(m.id,
	[]microui.SwipeAction{{Label: "Read", Icon: microui.IconMail}},    // swiping right
	[]microui.SwipeAction{{Label: "Delete", Icon: microui.IconTrash}}, // swiping left
)
ctx.Label(m.subject)
ctx.EndSwipeRow()

switch {
case action == "Delete":
	a.delete(m)
case action == "Read":
	m.read = true
case res.Submitted(): // the row itself was pressed
	a.open(m)
}
```

**Drag and drop.** Give a view `Drag`, and it can be picked up. Then say where it
may be put down:

```go
ctx.BeginView(c.id, microui.View{Drag: microui.DragHold, DragData: c})
ctx.Label(c.title)
ctx.EndView()

bin := ctx.LayoutNext()
if ctx.DragOver(bin) {
	ctx.DrawRect(bin, microui.Hex(0xe5484d)) // glow red
}
if dropped, ok := ctx.DropOn(bin); ok {
	a.remove(dropped.(*card))
}
```

For whole apps that do this, see [`lists`](examples/native/lists/main.go) and
[`board`](examples/native/board/main.go).

## Have more than one screen

Give each screen a path, as if it were a web page, and let a `Router` keep track
of which one you're on:

```go
type app struct {
	nav microui.Router
}

func (a *app) ui(ctx *microui.Context) {
	ctx.Route(&a.nav, func(path string) {
		switch path {
		case "/settings":
			ctx.NavBar("Settings", &a.nav) // passing the router adds a back button
			ctx.BeginBody("settings", 0)
			ctx.Text("Nothing to set yet.")
			ctx.EndBody()

		default:
			ctx.NavBar("Home", nil)
			ctx.BeginBody("home", 0)
			if ctx.ListRow("Settings", "", microui.IconSettings, true).Submitted() {
				a.nav.Push("/settings")
			}
			ctx.EndBody()
		}
	})
}
```

`Push` goes to a screen, and `Pop` comes back. New screens slide in. Swiping from
the left edge goes back, and so does Android's back button. In a browser, the
address changes and the back button works.

With `Route` you don't need `BeginScreen`. `BeginBody` takes its place, as the
part that scrolls.

**Tabs at the bottom** need a little room, so tell the body how much to leave:

```go
ctx.BeginBody("home", ctx.TabBarHeight())
ctx.Text("…")
ctx.EndBody()

ctx.TabBar(&a.tab,
	microui.Tab{Label: "Home", Icon: microui.IconHome},
	microui.Tab{Label: "Profile", Icon: microui.IconUser},
)
```

## Show a dialog, a menu or a message

Dialogs, sheets and menus all work the same way. You keep a `bool`, and they're
open while it's true:

```go
if ctx.Button("Delete").Submitted() {
	a.deleting = true
}

if ctx.BeginDialog("delete", &a.deleting).Active() {
	ctx.Text("Delete everything?")
	ctx.LayoutRow([]int{microui.Fr(1), microui.Fr(1)}, 0)
	if ctx.Button("Keep it").Submitted() {
		a.deleting = false
	}
	if ctx.Button("Delete it").Submitted() {
		a.deleteAll()
		a.deleting = false
	}
	ctx.EndDialog()
}
```

Pressing outside, going back or pressing Escape closes it, by setting your `bool`
to false.

**A sheet** that slides up from the bottom is the same, with `BeginSheet` and
`EndSheet`.

**A menu** also needs to know what to open next to. `ctx.LastRect` is whatever
you drew last, so ask for it right after the button:

```go
if ctx.ButtonEx("", microui.IconMore, 0).Submitted() {
	a.menu = true
}
if ctx.BeginMenu("more", &a.menu, ctx.LastRect).Active() {
	if ctx.MenuItem("Rename", microui.IconEdit).Submitted() {
		a.rename()
	}
	ctx.EndMenu()
}
```

**A quick message** that goes away by itself: `ctx.Toast("Saved")`

## Add pictures and icons

Load a picture once, and keep it. Then draw it as often as you like:

```go
a.logo, err = microui.NewImage(pngBytes) // once, at the start
```

```go
ctx.LayoutRow([]int{-1}, 200)
ctx.Image(a.logo, microui.Picture{Radius: 12, Label: "Our logo"})
```

`NewImage` takes the contents of a PNG, JPEG or GIF file. For a picture on the
internet, use `microui.ImageURL("https://…")`, which loads it when it's needed.

**A picture to look at closer** only needs to be told so:

```go
if ctx.Image(a.photo, microui.Picture{Zoom: true, Label: "The beach"}).Submitted() {
	a.bare = !a.bare // tapped once: show or hide what is around it
}
```

People can then pinch it, tap or click it twice, and drag it about; with a mouse,
the wheel zooms while Ctrl is held. The platform does all of that by itself. Until
the picture is zoomed, drags go to whatever it is in: a list still scrolls, and a
view can be swiped. In a terminal, `Zoom` does nothing.

It's best with the whole screen to itself, which is what `BeginFullScreen` is for.
It works like a dialog, and a swipe down closes it too:

```go
if ctx.BeginFullScreen("photo", &a.open, microui.Hex(0x000000)).Active() {
	ctx.LayoutSetNext(ctx.Viewport(), false)
	ctx.Image(a.photo, microui.Picture{Zoom: true, Label: "The beach"})
	ctx.EndFullScreen()
}
```

[`photos`](examples/native/photos/main.go) is a small app that does this, with a
bar over the picture.

There are more than forty icons built in, all called `microui.Icon…`. Use them by
themselves or in buttons:

```go
ctx.Icon(microui.IconHeart)
ctx.ButtonEx("Share", microui.IconShare, microui.OptAlignCenter)
```

You can draw your own with `microui.NewIcon`.

## Change how it looks

Everything microui draws gets its looks from `ctx.Style`. Change it when your app
starts:

```go
renderer.Run(d, a.ui, renderer.WithSetup(func(ctx *microui.Context) {
	ctx.Style.Radius = 4
	ctx.Style.Colors[microui.ColorButton] = microui.Hex(0xe5484d)
	ctx.Style.Colors[microui.ColorButtonHover] = microui.Hex(0xec5d62)
	ctx.Style.Colors[microui.ColorButtonFocus] = microui.Hex(0xf2777b)
}))
```

Or change it for just one thing, and change it back:

```go
old := ctx.Style.Colors[microui.ColorText]
ctx.Style.Colors[microui.ColorText] = microui.Hex(0xe5484d)
ctx.Label("That doesn't look like an email address")
ctx.Style.Colors[microui.ColorText] = old
```

**Bigger text.** Fonts work everywhere but in a terminal:

```go
ctx.Style.Font = renderer.Font{Size: 28, Weight: 700}
ctx.Label("Good morning")
ctx.Style.Font = nil // back to the usual one
```

Your own font files work too; see `RegisterFont`.

**Light and dark.** To follow what people have chosen on their phone:

```go
if n, ok := d.(*renderer.Native); ok { // not in a terminal
	*ctx.Style, n.BG = renderer.NativeTheme(ctx.Dark())
}
```

Do this at the start of `ui`, where `d` is what `renderer.New` gave you. It
replaces the whole style, so make any changes of your own after it.

**The platform's own look.** If you'd rather have iPhone buttons on iPhones and
Android buttons on Android: `ctx.Style.Look = microui.LookPlatform`

## Make things move

Put things in a view, and tell the view how to arrive and leave:

```go
if a.showTip {
	ctx.LayoutRow([]int{-1}, 1)
	ctx.BeginView("tip", microui.View{
		Fill: ctx.Style.Colors[microui.ColorBase],
		Motion: microui.Motion{
			Enter:  microui.Fade | microui.Zoom,
			Exit:   microui.Fade,
			Change: true, // glide when it moves or changes size
		},
	})
	ctx.Text("Swipe left to delete something.")
	ctx.EndView()
}
```

There's nothing to start or stop. When you begin drawing the view, it arrives.
When you stop, it leaves. When you draw it somewhere else, it glides there.

To animate a number, for something you draw yourself, use `Tween`. It gives you a
value that follows another one smoothly:

```go
width := ctx.Tween("bar", a.target, 200*time.Millisecond)
```

People who have asked their phone for less motion get less, without you doing
anything.

## Get along with the phone's keyboard

You may not need to do anything. When the keyboard comes up, your screen shrinks
to fit above it, and moves along with it. If people drag a list down over the
keyboard, the keyboard follows their finger. (On Android that needs version 11 or
newer, and a browser's keyboard can't be dragged.)

So a chat is just a list that sticks to the bottom, above a text field. Tapping
elsewhere normally puts the keyboard away, which is annoying when you're sending
several messages in a row. For that there's `KeepKeyboard`:

```go
ctx.KeepKeyboard = true // only dragging puts it away

fieldHeight := ctx.Style.Size.Y + 2*ctx.Style.Padding
ctx.LayoutRow([]int{-1}, -1-fieldHeight-ctx.Style.Spacing) // leave room below
ctx.BeginPanelEx("messages", microui.OptNoFrame|microui.OptStickBottom)
for _, m := range a.messages {
	ctx.Text(m)
}
ctx.EndPanel()

ctx.LayoutRow([]int{-1}, fieldHeight)
ctx.TextField(&a.draft, microui.TextField{Hint: "Message", Return: microui.ReturnSend})
```

[`examples/native/chat`](examples/native/chat/main.go) is the whole thing.

If you want to take charge, you can find out what's going on:

| This… | tells you |
|---|---|
| `ctx.Keyboard()` | how tall the keyboard is right now |
| `ctx.Visible()` | which part of the screen it leaves uncovered |
| `ctx.SafeArea()` | the same, also keeping clear of notches and system bars |
| `ctx.Viewport()` | how big the whole screen is |
| `ctx.Corners()` | how round the corners of the screen are |
| `ctx.ViewRect("tip")` | where one of your views is |

And if you'd rather the keyboard *cover* your app than shrink it, set
`ctx.KeyboardOver = true`. You can still have one part move out of its way, by
putting that part between `BeginKeyboardAware` and `EndKeyboardAware`.

## Do something slow without freezing

While `ui` is running, nothing else on the screen can happen. So never wait for
anything in it. Start a goroutine, and have it send back what it finds:

```go
type app struct {
	loading bool
	news    []string
	arrived chan []string
	wake    func()
}

func (a *app) load() {
	a.loading = true
	go func() {
		news := download() // this can take as long as it likes
		a.arrived <- news
		a.wake()
	}()
}

func (a *app) ui(ctx *microui.Context) {
	select {
	case a.news = <-a.arrived:
		a.loading = false
	default: // nothing yet, so carry on
	}

	if ctx.ButtonLoading("Refresh", a.loading).Submitted() {
		a.load()
	}
	for _, headline := range a.news {
		ctx.Text(headline)
	}
}
```

And set those two up in `main`:

```go
a.arrived = make(chan []string, 1)
a.wake = func() { renderer.Invalidate(d) }
```

`Invalidate` asks for the screen to be drawn again. A phone app that isn't doing
anything doesn't run at all, so without it you wouldn't see the news until someone
touched the screen.

Don't let the goroutine change `a.news` itself. `ui` may be reading it at that
very moment. Sending it through a channel, as above, keeps them out of each
other's way.

**Quitting.** To let a button close a terminal app, give `Run` a context and
cancel it:

```go
running, quit := context.WithCancel(context.Background())
a.quit = quit // for a button to call
err := renderer.Run(d, a.ui, renderer.WithContext(running))
```

## Use keys and shortcuts

`ctx.KeyPressed()` tells you which keys have just been pressed. Check that nobody
is typing in a text field first, or your shortcuts will go off while they do:

```go
if ctx.Focus() == 0 { // nothing is being edited
	keys := ctx.KeyPressed()
	if keys&microui.KeyDown != 0 {
		a.selected++
	}
	if keys&microui.KeyUp != 0 {
		a.selected--
	}
}
```

(`&` because several keys can be pressed at once.)

To move between fields with Tab, see [`examples/form`](examples/form/main.go).

## Make windows, as on a desktop

In a terminal it can be nice to have windows that people can move about and
resize:

```go
if ctx.BeginWindow("Hello", microui.Rect{X: 2, Y: 1, W: 44, H: 14}).Active() {
	ctx.LayoutRow([]int{-1}, 0)
	ctx.Label("Drag me around by my title.")
	ctx.EndWindow()
}
```

The rectangle is where it starts out. After that it's up to whoever moves it. To
move it yourself, change `ctx.GetContainer("Hello").Rect`.

Trees suit terminals too:

```go
if ctx.BeginTreenode("Documents").Active() {
	ctx.Label("letter.txt")
	ctx.EndTreenode()
}
```

In a terminal everything is measured in characters. Give rows a height of `1` to
fit more on the screen. There's more about terminals in
[docs/terminal.md](docs/terminal.md).

## Make a control of my own

Often you don't need to. A function that draws a few things together is a
perfectly good control, and so is a [view](#arrange-things-on-the-screen) that
can be pressed.

When you do want to draw it all yourself, every control follows the same five
steps. Here's an on/off button:

```go
func Toggle(ctx *microui.Context, label string, on *bool) microui.Result {
	id := ctx.GetID(label)      // 1. give it a name
	r := ctx.LayoutNext()       // 2. find out where it goes
	ctx.UpdateControl(id, r, 0) // 3. let microui see if the mouse is on it

	var res microui.Result // 4. see if it was pressed
	if ctx.MousePressed()&microui.MouseLeft != 0 && ctx.Focus() == id {
		*on = !*on
		res |= microui.ResChange
	}

	text := "OFF  " + label // 5. draw it
	if *on {
		text = "ON   " + label
	}
	ctx.DrawControlFrame(id, r, microui.ColorButton, 0)
	ctx.DrawControlText(text, r, microui.ColorText, 0)
	return res
}
```

Use it just like one of microui's own: `Toggle(ctx, "Music", &a.music)`

If it only shows something, it's even simpler:

```go
func Bar(ctx *microui.Context, full float64) {
	r := ctx.LayoutNext()
	ctx.DrawRect(r, ctx.Style.Colors[microui.ColorBase])
	r.W = int(float64(r.W) * full)
	ctx.DrawRect(r, microui.Hex(0x30a46c))
}
```

You can draw with `DrawRect`, `DrawBox`, `DrawText` and `DrawIcon`.
[`examples/widgets`](examples/widgets/main.go) has several controls that are
ready to copy.

## Make it work for everyone

Most of it is done for you. Buttons, fields and switches tell screen readers what
they are, and text grows for people who have asked for bigger text.

There are two things microui can't guess:

- **What a picture shows.** Set its `Label`.
- **What a view is for**, when you've built a control out of one. Set its `Label`
  and `Role`:

```go
ctx.BeginView("play", microui.View{
	Pressable: true,
	Role:      microui.RoleButton,
	Label:     "Play the song",
})
```

## Test it

A test can run your app in a pretend terminal, and read what's on the screen:

```go
func TestHome(t *testing.T) {
	term := renderer.NewHeadless(80, 24)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	style := term.Style()
	ctx.Style = &style
	a := &app{}

	frame := func() string {
		ctx.InputViewport(80, 24, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
		renderer.Draw(term, ctx, term.Background())
		return term.Text()
	}

	if screen := frame(); !strings.Contains(screen, "Shopping list") {
		t.Errorf("it isn't there:\n%s", screen)
	}
}
```

You can press things and type, too. Before a press, move the mouse there and draw
two frames, so that microui notices what's under it:

```go
ctx.InputMouseMove(5, 4)
frame()
frame()
ctx.InputMouseDown(5, 4, microui.MouseLeft)
frame()
ctx.InputMouseUp(5, 4, microui.MouseLeft)

ctx.InputText("Bread")
frame()
```

The [shopping list's test](examples/native/shopping/main_test.go) does all of
this.

---

# When something goes wrong

**My checkbox won't stay ticked, or my slider jumps about.** Its value is being
made anew every time `ui` runs. See [the first
rule](#keep-your-data-somewhere-that-lasts).

**I pressed one button, and a different one reacted.** They have the same name.
See [the second rule](#give-twins-different-names).

**It says "unbalanced stack" and stops.** Something was begun and never ended, or
the other way round. For windows, screens, dialogs, sheets, menus and tree nodes,
only call `End…` if the result of `Begin…` was `Active`. For everything else
(panels, views, bodies, cards and swiped rows), always call it.

**My app doesn't update until I touch the screen.** Something changed in the
background, and microui doesn't know. Call `renderer.Invalidate`, as in [doing
something slow](#do-something-slow-without-freezing).

**The whole app freezes.** Something in `ui` is waiting. Move it [to a
goroutine](#do-something-slow-without-freezing).

**Everything's far too wide in the terminal.** Widths there are in characters. Use
`microui.Fr` rather than numbers.

**I told a window to be somewhere else, and it ignored me.** The rectangle you give
it is only where it starts. Change `ctx.GetContainer("its title").Rect`.

**Things misbehave after I remove something in a loop.** Removing from a list while
you're going through it skips things. Remember which one to remove, and do it
after the loop.

**The colors or emoji look odd in my terminal.** See
[docs/terminal.md](docs/terminal.md#when-something-looks-wrong).

**Is there a list of every function?** Yes. Run `go doc -all ella.to/microui`, and
`go doc -all ella.to/microui/renderer` for the parts that start an app.
