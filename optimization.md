# Optimization backlog

A list of performance work found by profiling and reading microui at commit
`2a1f866` (v0.5.1). Nothing here has been implemented. Each item is written so
that someone who has not seen the investigation can pick it up.

## Status

| Item | Result | Before | After |
|---|---|---|---|
| C1 | Done | `TextLong` 48.6 µs, `Frame` 6.13 µs | 3.72 µs (−92%), 3.90 µs (−36%) |
| C2, part 1 | Done | `ListRowsOffscreen` 116 µs, `ChoicesOffscreen` 74.6 µs | 44.2 µs (−62%), 20.6 µs (−72%) |
| C2, part 2 | Done | `VisibleControls` 5.52 µs | 4.93 µs (−11%) |
| C3, benchmark | Fixed | `BenchmarkChat` measured the test's own `Text` call | |
| C3, step 1 | Done | `MeasureText` 28.4 µs, `Chat` 42.4 µs | 18.8 µs (−34%), 33.6 µs (−21%) |
| C3, step 2 | **NO** | New `Rows` for rows of differing heights would change the public API | |
| C4 | **NO** | `Command` and `Commands()` are public; making them cheaper changes their types or field order | |
| S1, step 2 | Done | `Scroll` 29.8 µs | 19.2 µs (−36%); `Idle` unchanged; batches byte-for-byte the same |
| S1, step 1 | Done (start only) | `Appear` 16.1 µs | 10.9 µs (−32%); trimming the end would change which views match |
| S1, extra | Done | `Idle` 8.00 µs, `Scroll` 19.4 µs, `Appear` 10.8 µs | 6.75 µs (−16%), 17.8 µs (−8%), 9.48 µs (−12%): compare a whole node before field by field |
| S1, step 3 | Done | `Idle` 6.75 µs, `Scroll` 17.8 µs, `Appear` 9.48 µs, `Views` 7.45 µs | 5.37 µs (−20%), 16.1 µs (−9%), 7.98 µs (−16%), 6.24 µs (−16%) |
| S2 | Done, differently | `NativeText` 9.62 µs | 6.15 µs (−36%); new strings every frame: −19%. The width cannot ride in the command without changing public `Command` values, so the second lookup was made cheap instead |
| X1 | Done | `ScrollNewRows` 12.4 µs | 7.68 µs (−38%) |
| W7, part 1 | Done | `basic` 3.86 MB (1.08 MB gzipped) | 3.44 MB (−11%), 0.97 MB gzipped (−10%). Programs that use `image.Decode` must now import the formats themselves |
| W7, part 2 | **NO** | `reflect` stays linked in anyway: the core needs `fmt`, which imports it | |
| W7, part 3 | **NO** for the server | Compressing on localhost saves no time. The guide now says to compress on a real server (3.44 MB → 0.97 MB) | |
| W4 | Done | A call by name: 2.14 µs (in Node) | 1.89 µs (−11%) for `textWidth` and `apply` |
| W5 | **NO** | Not reading an event's text: 902 µs per 100 events | 866 µs (−4%): too small, and the runs overlap |
| W1 | Done | Creating 400 views with text, none pressable: 4.0–4.4 ms in Chrome | 3.7–3.8 ms (about −10%, lower in every round). The non-passive `touchmove` is now only on draggable views, so touches elsewhere no longer delay scrolling (not measurable here) |
| W3 | **NO** | Creating 400 views with a motion: 3.6–4.0 ms | 3.6–4.1 ms: no difference |
| X4 | **NO** | Changing the color and place of 400 views: 0.7–0.8 ms in Chrome | 0.7 ms: no difference |
| W2 | **NO** | Moving 400 animated views cost 1.4–2.8 ms of layout in all, in Chrome | Not worth the change; headless Chrome runs too few animation frames to show more |
| X2 | **NO** | Drawing only on input in a terminal needs a new `RunOption`: public API | |
| X5 | **NO** | A box command needs a new method on renderers: public API | |
| C5 | **NO** | The covered screen costs about 12 µs of a 14 µs frame here, perhaps 50 µs on a phone | Avoiding it means showing stale content during a back swipe, or new events from every platform |
| A1 | **NO** | Android emulator, layout time over a run: chat 134 ms, long list 68 ms, rearranging 25 ms | 144 ms, 74 ms, 25 ms: no gain |
| A3 | **NO** | Draw time: long list 175 ms, chat 76 ms | 163 ms, 80 ms: within the noise |
| A2 | **NO** | Flipping switches: 39 ms of frame work; long list 488 ms | 36 ms, 495 ms: within the noise |
| H1 | **NO** | Flinging the long list, all of Go and the host's work averages about 1 ms of a 16.7 ms frame on the emulator | View creation is part of that: too little to win back with a pool |
| I1 | **NO** | iOS simulator, time applying batches: long list 1360 ms, switches 39.0 ms, chat 243 ms | 1320 ms, 38.4 ms, 249 ms: within the noise |
| I2 | **NO** | Long list 1482 ms, switches 37.0 ms, chat 254 ms | 1477 ms, 36.3 ms, 247 ms: within the noise |
| W6 | **NO** | Knowing whether a frame looked at the mouse would need a new public method | |
| X3 | Done | Converting five strings to UTF-16: 342 ns, 432 B | 201 ns (−41%), 258 B (−40%); text on the emulator is laid out exactly as before |

## Read this first

**The Go side is already fast.** A whole frame of a busy UI builds in 6 µs, an
idle terminal frame costs 17 µs, and an idle native frame sends nothing to the
platform. No item below fixes something that is slow today at ordinary sizes.
The wins are in three places:

1. **Work that grows with all the content, not with what is on screen**
   (items C1 to C5). These are measured, and matter for long text and long
   lists.
2. **The platform hosts** (items A1 to A3, I1 to I2, W1 to W6, H1). These were
   found by reading the code. **None of them has been measured**, because that
   needs a device and a platform profiler. Measure before changing anything.
3. **Download size on the web** (item W7). Measured.

Each item says how sure it is:

| Label | Meaning |
|---|---|
| **Measured** | A benchmark or profile on this commit shows the cost. |
| **Read** | Found by reading the code. The cost is a reasoned guess. |

### Rules for whoever does the work

- One item per branch, in small commits. Do not mix items.
- Add or extend a benchmark **before** the change, and put before and after
  numbers in the commit message. If the number does not move, drop the change.
- Keep every existing test passing: `go vet ./... && go test ./...`, and
  `GOOS=js GOARCH=wasm go vet ./renderer ./examples/native/...`.
- Do not change the public API unless the item says so. Items that need an API
  decision are marked **Needs a decision**: ask the owner first.
- Host changes (Java, Objective-C, JavaScript) must be checked on a simulator,
  an emulator and a browser created for the purpose, not only compiled.
- The event numbers in `renderer/internal/host` and the wire format in
  `renderer/internal/scene/scene.go` are shared by all three hosts. A change to
  either must be made in all of them at once.

## Baseline

Apple M2 Pro, Go 1.27.4, darwin/arm64.

```sh
go test -run '^$' -bench . -benchmem . ./renderer/... ./examples/native/chat
```

| Benchmark | Time | Allocations | What it is |
|---|---|---|---|
| `BenchmarkFrame` (core) | 6.1 µs | 0 | two windows, 177 commands |
| `BenchmarkMillionRows` (core) | 6.1 µs | 0 | `Rows` over a million rows |
| `BenchmarkNativeFrame` (renderer) | 27.3 µs | 0 | 1000 label and button rows, not virtualized, nothing changing |
| `BenchmarkPresentIdle` (terminal) | 17.4 µs | 0 in the renderer | 200 by 60 cells, nothing changing |
| `BenchmarkPresentFullRepaint` (terminal) | 21.1 µs | 0 in the renderer | every button label changing |
| `BenchmarkIdle` (scene) | 8.0 µs | 0 | 201 nodes, nothing changing |
| `BenchmarkScroll` (scene) | 30.0 µs | 0 | 201 nodes, rows scrolling by |
| `BenchmarkChat` (example) | 54.0 µs | 7 (2.7 kB) | 1000 messages |

The 60 allocations the terminal benchmarks report come from the benchmark's own
`"btn " + strconv.Itoa(...)`, not from the renderer.

A phone is roughly 3 to 5 times slower than this machine, and Go compiled to
WebAssembly roughly 5 to 10 times. A frame has 8.3 ms at 120 Hz.

To profile any of them:

```sh
go test -run '^$' -bench 'BenchmarkFrame$' -cpuprofile /tmp/cpu.prof -o /tmp/core.test .
go tool pprof -top /tmp/core.test /tmp/cpu.prof
```

## Order to do them in

| Order | Item | Sure? | Expected gain | Effort |
|---|---|---|---|---|
| 1 | [C1](#c1-cache-how-text-wraps) Cache how text wraps | Measured | Long text: 47 µs to about 1 µs a frame | Medium |
| 2 | [W1](#w1-every-view-gets-touch-listeners) Web: listeners on every view | Read | Faster view creation, scrolling starts sooner | Medium |
| 3 | [A1](#a1-moving-a-view-asks-for-a-whole-layout-pass) Android: layout pass per move | Read | Likely the largest Android win | Medium |
| 4 | [W7](#w7-download-size) Web: download size | Measured | 3.8 MB to perhaps 3.2 MB, and 1.1 MB over the wire | Small to medium |
| 5 | [C2](#c2-skip-controls-that-are-out-of-sight-early) Skip off-screen controls early | Measured | 120 ns to about 30 ns per off-screen row | Small |
| 6 | [C3](#c3-lists-with-rows-of-different-heights) Lists with rows of different heights | Measured | Chat frame no longer grows with message count | Medium, **needs a decision** |
| 7 | [C5](#c5-the-screen-underneath-is-rebuilt-every-frame) Screen underneath rebuilt every frame | Read | About half the frame on pushed screens | Large, **needs a decision** |
| 8 | [S1](#s1-matching-views-when-rows-scroll-by) Differ: matching on scroll | Measured | Scroll frame 30 µs to 10–15 µs | Medium |
| 9 | [H1](#h1-reuse-views-instead-of-making-new-ones) Hosts: reuse views | Read | Unknown: measure first | Large |
| 10 | Everything under [Small things](#small-things) | Mixed | Small | Small each |

---

## Core (`package microui`)

### C1. Cache how text wraps

**Measured.** `controls.go:131` `Text`, `controls.go:160` `wrapLine`.

`Text` measures every word of the whole string on every frame, including the
lines scrolled out of sight, because it needs the line count to know how tall
the paragraph is.

- In `BenchmarkFrame`, `wrapLine` is 47% of the frame (40 short lines).
- A 2000-word paragraph, almost all of it out of sight, costs **13 µs** a frame
  when measuring a word is free, and **47.5 µs** when it is a map lookup keyed
  by string, which is what `renderer.Native.TextWidth` does
  (`renderer/native.go:188`).

To reproduce, add this to a `_test.go` file in the root package:

```go
func BenchmarkTextLong(b *testing.B) {
	c := layoutCtx()
	type key struct {
		font int32
		s    string
	}
	widths := map[key]int{}
	c.TextWidth = func(_ Font, s string) int { // as renderer.Native measures
		k := key{1, s}
		if w, ok := widths[k]; ok {
			return w
		}
		widths[k] = 10 * len(s)
		return 10 * len(s)
	}
	var sb strings.Builder
	for i := range 2000 {
		sb.WriteString("word" + strconv.Itoa(i%50))
		if i%12 == 11 {
			sb.WriteByte('\n')
		} else {
			sb.WriteByte(' ')
		}
	}
	text := sb.String()
	b.ReportAllocs()
	for b.Loop() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, -1)
			c.Text(text)
		})
	}
}
```

**Change.** Remember where the lines break, keyed by what the answer depends
on: the text, the width, the font, the text scale and the width of a space.
`keyboard.go` already has `textKey` for this. On a hit, `Text` should:

1. advance the layout past the lines above the clip rectangle in one step,
2. emit text commands only for the lines that intersect it,
3. advance past the rest in one step.

The result must be identical to today's, command for command. `MeasureText`
(`keyboard.go:106`) answers a subset of the same question, so its `sizes` map
can be folded into the new cache rather than kept beside it. `wrapText` in
`textarea.go:16` re-wraps a drawn text area every frame and can use the same
cache (it has slightly different rules: check before sharing).

Bound the cache the way `renderer.Native.widths` is bounded
(`renderer/native.go:188`): two generations, so a full cache never makes one
frame measure everything again.

**Watch out for.** `Style.Spacing` and `Style.LineSpacing` affect where rows go
but not where lines break, so they do not belong in the key. A changed
`TextWidth` function (a font registered late, see `forgetFonts` in
`renderer/native.go`) must empty the cache: give `Context` a way to be told.

**Done when.** `BenchmarkTextLong` is under 3 µs with 0 allocations, and
`BenchmarkFrame` is no slower.

### C2. Skip controls that are out of sight early

**Measured.** `view.go:245` `beginView`, `view.go:314` `placeView`,
`components.go:263` `ListRow`, `components.go:53` `toggle`,
`widget.go:224` `pushWidget`.

A control made of views does all its work before finding out it is not visible.
`beginView` builds a 448-byte `Widget`, which `pushWidget` copies twice (once as
an argument, once into the slice), pushes a 280-byte `layout`, and reads and
writes the `views` map. `placeView` then throws the commands away if the view
turned out to be off screen (`view.go:325`).

- An off-screen `ListRow` costs **120 ns**: 48 µs for 400 rows, 120 µs for 1000.
- An off-screen `Label` plus `Button`, which do check first, cost 27 ns together.

```go
func BenchmarkListRowsOffscreen(b *testing.B) {
	c := viewCtx()
	b.ReportAllocs()
	for b.Loop() {
		screen(c, func() {
			c.LayoutRow([]int{-1}, 40)
			for i := range 1000 {
				c.PushID(i)
				c.ListRow("Row", "detail", 0, true)
				c.PopID()
			}
		})
	}
}
```

**Change.** Two parts, separately:

1. For controls whose rectangle is known before anything is drawn (`ListRow`,
   `Switch`, `viewCheckbox`, `Radio`, `Segments`, `Progress`, `part`), check
   `checkClipRect(r, c.GetClipRect()) == clipAll` first and return. Input must
   still be consumed: `takeAction` and the gesture loop in `viewInput`
   (`view.go:268`) have to run, or a tap delivered in the same frame as a
   scroll is lost. A view being dragged (`c.drag`) must never be skipped.
   Keep `c.views[id]` up to date, since `ViewRect` and `evictOldest` read it.
2. Have `pushWidget` fill the widget in place: append a zero `Widget`, then set
   fields through the pointer, or take a `*Widget`.

Views opened with `BeginView` cannot be skipped this way, because their height
is not known until `EndView`.

**Done when.** The benchmark above is under 40 µs, and every test in
`view_test.go`, `components_test.go` and `drag_test.go` passes.

### C3. Lists with rows of different heights

**Measured. Needs a decision** (new API).
`components.go:307` `Rows`, `examples/native/chat/main.go` `bubble`.

`Rows` skips what is out of sight, but only when every row is the same height.
A list like a chat has to visit every item every frame to find out where the
visible ones are. The chat example does this by hand: it calls `MeasureText` on
all 1000 messages each frame.

- `MeasureText` is 40% of `BenchmarkChat`: about 21 µs of 54 µs, growing with
  the number of messages.
- 1000 cached `MeasureText` calls cost 27.7 µs, or 27 ns each. Nearly all of it
  is hashing the message text for the map key (`keyboard.go:112`).

**Change, in two steps.**

1. *No API change.* Make the cache lookup cheap. Before the map keyed by
   content, try a small one keyed by the string's address and length
   (`unsafe.StringData`), plus width, font, scale and gap. This is safe only
   while the cache also holds the string itself, so that its memory cannot be
   reused for other text. Expect 27 ns to fall under 10 ns.
2. *New API.* Something like

   ```go
   for i := range ctx.RowsFunc(len(msgs), func(i int) int { return heightOf(i) }) { ... }
   ```

   which keeps the running total of heights per list between frames, finds the
   first visible row by binary search, and only asks for heights it has not
   seen. It needs a rule for when a row's height changes (width, text scale, an
   edited message). Agree the shape with the owner before writing it.

**Also fix the benchmark.** `BenchmarkChat` calls `term.Text()` every iteration
(`examples/native/chat/main_test.go:27`), which is where its 2.7 kB of
allocation comes from. Give the benchmark a frame function that does not render
to text. And `bubble` allocates with `ctx.PushID(strconv.Itoa(i))`
(`examples/native/chat/main.go:149`): `ctx.PushID(i)` does the same for free.

### C4. Shrink what is copied per command

**Measured, small.** `command.go:42` `Command`, `command.go:69` `Commands`.

`Command` is 104 bytes, and `Commands` yields each one by value through an
iterator function. Walking 177 commands costs 816 ns that way and 299 ns with a
plain loop over pointers: 4.6 ns against 1.7 ns each. That is about 3% of an
idle terminal frame.

**Change.** Either make the struct smaller without changing what callers see
(`Type` is an `int` but fits in a byte; `Pos` is only used by text and `Rect`
only by the others), or leave it and accept the cost. `Rect`, `Pos`, `Icon` and
`Type` are public, so check what a change breaks. Low priority.

### C5. The screen underneath is rebuilt every frame

**Read. Needs a decision.** `router.go:104`.

With native widgets, `Route` calls `page` for the top screen **and the one
under it** on every frame, so that swiping back has something to reveal. The
covered screen's whole UI function runs, its commands are diffed, and all its
native views stay alive, for as long as the user is on the pushed screen.

Not measured. To measure: a benchmark that builds the gallery example on its
home screen and again on a pushed screen, with a native context.

**Options.**

- Build the covered screen only while it can be seen: during the push
  animation, and from the moment a back swipe starts. The hosts would have to
  report the start of the swipe (they report `Pull` for swiped rows already),
  and the first frame of the swipe would have to create the views.
- Keep the views, but skip the work: do not call `page` for the covered screen,
  and have the differ carry last frame's nodes for that subtree forward
  unchanged. This needs a "keep this subtree" notion in
  `renderer/internal/scene`, and a rule for when the covered screen must be
  refreshed (when it is about to be revealed).

The second is more work and more useful, since the same mechanism would let any
unchanged part of a UI be skipped. Discuss before starting.

---

## The differ (`renderer/internal/scene`)

### S1. Matching views when rows scroll by

**Measured.** `scene.go:531` `rematch`, `scene.go:648` `index`,
`scene.go:523` `matchKey`, `scene.go:43` `node`.

When the set of views changes, `rematch` runs. It is 84% of `BenchmarkScroll`
(30 µs for 201 nodes, against 8 µs when nothing changes). The time is map work:
`index` fills a `map[matchKey]int32` twice per frame, and `matchKey` contains a
string, so every node's text is hashed and compared.

**Changes, in order of value.**

1. *Trim what did not change.* When rows scroll, most nodes at the start and
   end of the frame are the same as last frame's. Walk forward from the start
   and back from the end while kind, id, text and the parent's slot agree,
   claim those directly, and run the map passes only on the middle. Take care
   that a node's `parent` is an index into its own frame, so compare parents by
   slot (`slotOf`).
2. *Do not hash strings in the map.* Give each node a 64-bit key computed once
   (parent slot, kind, id, and a hash of the text), and match in an
   open-addressed table held in a reused slice, confirming equality on a hit.
3. *Make `node` smaller.* It is 280 bytes, and every text and rectangle carries
   fields only views and text fields use (`pose`, `motion`, `image`, `touch`,
   `accent`, `hint`, `traits`, `shadow`). Moving those to a side table indexed
   from the node makes `add`, `sameShape` and `update` touch less memory.

**Done when.** `BenchmarkScroll` is under 15 µs, `BenchmarkIdle` is no slower,
and the batches produced are byte-for-byte the same as before for every test in
`scene_test.go`. Add a test that compares old and new output on randomly
generated pairs of frames while both implementations exist.

### S2. Text is measured twice a frame

**Read, small.** `renderer/native.go:227` `DrawText`, `renderer/renderer.go:189`
`Draw`, `command.go` `drawTextClipped`.

The core measures a string to place it, and then `Native.DrawText` looks the
same string up again to give the node a size: a second hash of the text for
every visible string, every frame. `drawTextClipped` already has the width and
height in hand, and a text command does not use its `Rect.W` and `Rect.H`.

**Change.** Store the measured size in the text command, and have `Draw` pass
it to `Native` directly, the way it already special-cases `*Terminal`.

---

## Android host

All **Read**. Check each with Perfetto, or
`adb shell dumpsys gfxinfo <package> framestats`, before and after.

### A1. Moving a view asks for a whole layout pass

`Views.java:146` `place`, `Views.java:201` `Group.onMeasure`.

Every view whose frame changes calls `requestLayout()`, whether it was resized
or only moved. That marks every ancestor up to the root, and on the next
traversal each marked `Group` measures **all** its children, not only the one
that moved. One moved row in a list of 200 measures 200 views.

`Place.read` already returns whether the size changed, and nothing uses it.

**Change.** When only the position changed, move the view directly
(`offsetLeftAndRight`, `offsetTopAndBottom`, or `layout(l, t, r, b)` with its
existing size) and do not request a layout. Request one only when the size
changed. Views are positioned absolutely, so nothing else depends on a sibling
moving.

**Watch out for.** Views with a pending animation in `Pane` use
`movedX`/`movedY` computed from the old and new place: keep that working. Check
the scroller's content size still updates (`Views.java:427`).

### A2. A new background object on every change of look

`Views.java:1582` `background`, called at `Views.java:1559`.

Each change to a view's fill, radius or border makes a new `GradientDrawable`.
During an animated color change that is one per frame per view.

**Change.** Keep the drawable and change its color, radius and stroke.

### A3. Every line of text has its own paint

`Views.java:576`.

Each `Text` view copies its font's `Paint`. A `Paint` is a native object, so a
screen of 300 strings holds 300 of them.

**Change.** Draw with the font's shared paint, setting the color in `onDraw`.
Everything runs on the UI thread, so sharing is safe.

---

## iOS host

All **Read**. Check with Instruments (Time Profiler) on a simulator.

### I1. Nine type checks for every property update

`host_ios.m:1206` `props`.

`props` starts with eight `isKindOfClass:` calls and a `conformsToProtocol:`,
for every view updated. `conformsToProtocol:` is the slow one: it walks the
class's protocol lists.

**Change.** Record the kind on the view when it is created (`create`,
`host_ios.m:1147`) and switch on it.

### I2. A new color object for every color property

`host_ios.m:74` `color`.

**Change.** Keep the last few colors made. A UI uses a handful.

---

## Web host

All **Read** unless marked. Check with the Performance panel in Chrome, on a
phone or with CPU throttling on.

### W1. Every view gets touch listeners

`host.js:235`, `host.js:423` `touchable`, `host.js:496`.

Every `VIEW` element gets five event listeners and about fifteen closures when
it is created, whether or not it can be pressed, swiped or dragged. That
includes the pieces controls are built from: a switch's track and knob, a
checkbox's box, a card.

One of them is a `touchmove` listener registered as not passive. The browser
must wait for a non-passive listener before it starts scrolling, so every touch
that begins on any view delays the start of scrolling until JavaScript has run.

**Change.** Either attach the listeners only when a view first becomes
pressable, long-pressable, swipeable or draggable (`setView`, `host.js:391`),
or handle the events once at the root and find the view from the event target.
Register the `touchmove` listener only for views that can be dragged.

**Done when.** Lighthouse no longer reports "Does not use passive listeners to
improve scrolling performance", and presses, swipes, swiped rows, drag and drop
and rearranging still work in `examples/native/lists` and `board`.

### W2. Animated moves change layout properties

`host.js:385` `setMotion`.

A view with `Motion.Change` gets CSS transitions on `left`, `top`, `width` and
`height`. Animating those makes the browser lay out and paint on every frame of
the animation, on the main thread. `transform` and `opacity` are animated by
the compositor instead.

**Change.** For a change of position only, set the new `left`/`top` at once and
animate a `transform` from the old place to zero. Size changes can stay as they
are. A view's pose already uses `transform` (`transform`, `host.js:345`), so the two have to
be combined.

### W3. A linear search per new view

`host.js:773`. `entering.includes(v)` runs for every view with a motion, against
a list of every view created in the batch. Use a flag on the view.

### W4. Calls into JavaScript look the function up by name

`web_js.go:63` (`textWidth`), `web_js.go:72` (`apply`).

`w.js.Call("apply", ...)` finds the property by name on every call. Get each
function once with `w.js.Get(...)` and call it with `Invoke`.

### W5. Every event decodes a string

`web_js.go:119`.

`a[8].String()` crosses into JavaScript twice, for every event, including each
pointer move. Only `Edit` and `URL` carry text.

**Change.** Read the string only for those kinds.

### W6. Moving the mouse runs frames

`host.js:848`, `renderer/native.go:521`, `renderer/native.go:578` `tick`.

On a desktop browser, every pointer move with no button down is sent to Go,
which runs a frame, and then one more to confirm nothing changed. Hover only
matters for controls that are drawn, and with native widgets few are.

**Change.** Worth doing only if a profile shows it. One way: have the frame
report whether anything asked about the mouse position, and stop sending moves
until a button goes down if nothing did.

### W7. Download size

**Measured.** `image.go:7`, `context.go:449`, `cmd/microui/web.go:31` and `:49`.

`examples/native/basic` builds to **3.83 MB** of WebAssembly, 1.08 MB gzipped.
A Go program that only prints a line is 1.87 MB. So microui and what it imports
add about 2 MB.

```sh
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o /tmp/basic.wasm ./examples/native/basic
```

**Changes.**

1. `image.go` imports the GIF, JPEG and PNG decoders into every program, only
   to read an image's width and height (`image.DecodeConfig`). The size is in
   the first few bytes of each format. Read it by hand and drop the three
   imports. Measure what that saves before going further.
2. `hashKeyReflect` (`context.go:449`) is the core's only use of `reflect`.
   See whether it can go, and whether the binary shrinks when it does (other
   packages may pull `reflect` in anyway, through `fmt`).
3. The development server (`cmd/microui/web.go`) sends the file uncompressed.
   Compress it, and say in `GUIDE.md` that a real server should too.

Find what else is large with `go tool nm -size -sort size` on a build without
`-s -w`.

---

## All hosts

### H1. Reuse views instead of making new ones

**Read. Measure first.** `scene.go:531` `rematch`; `create` in each host.

When a list scrolls, rows that leave are removed and rows that arrive are
created. The differ already reuses text, rectangles and icons for other
content (pass 2 of `rematch`), but anything with an identity is always made
new: every `ListRow`, button, switch and checkbox.

Making a platform view costs far more than anything on the Go side. Scrolling
fast can create dozens a frame.

**First, measure** how long view creation takes during a fast scroll of
`examples/native/gallery`'s long list, on each platform. If it is a small part
of the frame, stop.

**If it is not,** keep a small pool of removed views per kind in each host, and
take from it on create. A reused view must be indistinguishable from a new one:
no leftover press state, animation, transform, gesture in progress, focus,
accessibility state or listeners bound to the old slot. Text fields should not
be pooled.

---

## Small things

| | Where | What | Sure? |
|---|---|---|---|
| X1 | `view.go:319`, `context.go:619` | Once `views` holds 512 entries, every view not seen before scans the whole map to evict one. Scrolling through new rows does this once per row. Sweep out old entries once a frame, or every so many frames, instead. | Read |
| X2 | `renderer/renderer.go:319` | In a terminal, `Run` builds 30 frames a second even when nothing happens: little processor time (17 µs each) but 30 wake-ups a second. An option to draw only on input, `Invalidate`, and `RequestFrame` would let an idle app sleep. Apps that animate from `time.Now()` rely on the steady rate, so it cannot be the default. **Needs a decision.** | Read |
| X3 | `android_android.go:59` | `chars` allocates twice per string to make UTF-16. Only on a text-width cache miss, so it matters on the first frame of a screen. | Read |
| X4 | `host.js:626`, `host.js:631` | `str` makes a typed array and decodes for every string, and `color` builds a string for every color. A small cache for colors; for strings, only if a profile shows it. | Read |
| X5 | `command.go:147` | A framed control emits four rectangles for its border. On a terminal, filling rectangles is the largest part of an idle frame (`fillRectClipped`, 20 to 30%). A single "box" command would be fewer, but it needs a new method on renderers. **Needs a decision**, and a measurement first. | Read |

---

## Checked, and fine as it is

Do not spend time on these.

- **The terminal renderer.** It allocates nothing per frame, writes nothing when
  nothing changed, and its fills are already tuned.
- **Making IDs.** `PushID(i)` costs 4.3 ns against 3.8 ns for the hash alone. The
  generic `hashKey` adds almost nothing.
- **`LayoutNext`.** About 3 ns a call. It is high in profiles only because it is
  called for everything.
- **Idle native frames.** The differ's fast path (`sameShape`) emits nothing and
  the host is not called.
- **Text widths on native.** Cached in two generations, so a string is measured
  by the platform once.
- **`Rows`.** A million rows cost the same as ten.
