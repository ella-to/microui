# Upgrading from version 0.1

If you started with version 0.2 or later, there's nothing to do: just
`go get ella.to/microui@latest`.

Coming from 0.1, here is what changed:

| v0.1 | now |
|------|-----|
| `import miniui "ella.to/microui"` | `import "ella.to/microui"`. The package is named `microui`; drop the alias. |
| `ella.to/microui/pkg/renderer` | `ella.to/microui/renderer` |
| Go 1.23 | **Go 1.27** (generic methods) |
| controls return `int` | return `microui.Result`; `!= 0` checks still compile; prefer `.Submitted()` / `.Changed()` / `.Active()` |
| `PushID([]byte(strconv.Itoa(i)))` | `PushID(i)` (string, `[]byte` and integers are all accepted) |
| `Slider(*float32, ...)` only | `Slider(*T, ...)` for any numeric `T` (`int`, `float64`, `uint8`...) |
| `InputMouseDown(x, y, int)` | typed `microui.MouseButton`; keys are `microui.Key`; icons are `microui.Icon` |
| `GetContainer(name).Open = false` inside a popup | `ClosePopup(name)` (the old form addressed the wrong container) |
| `renderer.Run(d, ui)` | unchanged, plus options: `WithFPS`, `WithContext`, `WithSetup` |
| `NewTerminal()` | unchanged, plus options: `WithColorMode`, `WithMouse`, `WithSuspend` |

Code that stores results in an `int` variable (`var r int = ctx.Button(..)`)
or passes `int` variables as mouse buttons or keys needs a type change. Typed
constants work as before.
