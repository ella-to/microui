# 15. A prize in 3D

**The situation:** seven days in a row is a big thing. Whoever does it should get a prize: a gold gem that turns around on the
screen of that habit.

<img src="assets/15-gem.gif" width="360" alt="A gold gem that turns, above the boxes for today">

This is real 3D. You don't have to know anything about 3D for this chapter.

## Step 1: three words

| Word | What it is |
|---|---|
| **Mesh** | a shape, made of triangles |
| **Model** | a mesh with a position and an angle |
| **View3D** | the place on the screen where you see it |

`View3D` is a control like all others. It goes into the next place of the layout:

```go
g.view.Models = []renderer.Model{{
	Mesh: g.mesh[h.color],
	At:   renderer.Transform{}.Turn(renderer.Vec3{0, 1, 0}, g.angle),
}}
g.view.Show(ctx)
```

Make the mesh and the view once, and keep them in your app. The list of models can be new each time.

## Step 2: make the shape

microui has some shapes ready, for example `renderer.CubeMesh()`. If you want something simple, start with that.

For a gem, we make our own. It has a big ring of 8 points, a smaller ring above it, one point in the middle of the top, and one at
the bottom. We connect them with triangles. Four triangles for each of the 8 sides makes 32:

```go
for i := range sides {
	shade := 0.12 * float64(i%2)
	wide, next := at(i, 0.75, 0.15), at(i+1, 0.75, 0.15)
	up, upNext := at(i, 0.42, 0.45), at(i+1, 0.42, 0.45)
	face(top, up, upNext, 0.45)
	face(up, wide, next, 0.25+shade)
	face(up, next, upNext, 0.15+shade)
	face(wide, tip, next, shade)
}
```

If two triangles share the same points, the light looks soft, as on a ball. If each triangle has its own points, you get hard edges.
A gem needs hard edges:

![Left: shared points, soft. Right: own points, hard edges](assets/15-corners.png)

That's what our function `face` does: it adds three new points for each triangle.

## Step 3: turn it

```go
// Use the time, so that it turns with the same speed on every computer.
now := time.Now()
g.angle += 70 * min(now.Sub(g.last).Seconds(), 0.1)
g.last = now
ctx.RequestFrame()
```

- We look how much time has passed, and turn it by 70 degrees per second. So the gem turns with the same speed on every computer.
- `ctx.RequestFrame()` means "run `ui` again soon". Without it, the gem would only move when somebody presses something.

When Maya goes to another screen, this code doesn't run anymore. So nothing asks for a new picture, and the app doesn't use the
battery for it.

## Step 4: 3D in a terminal

What happens in a terminal? See for yourself:

<img src="assets/15-terminal.gif" width="640" alt="The gem in a terminal, drawn with letters and symbols">

You don't have to write any code for this. microui draws the gem with characters: `.` for dark places, `#` and `@` for bright ones.

| Where | What you see |
|---|---|
| In a window | the gem with real light, using the graphics card |
| Terminal, browser, phone | the gem made of characters |

If you like the characters better, you can have them in a window too, with `g.view.ASCII = true`. There's a switch for it in the
settings of our app.

Here's the [finished code of this chapter](code/ch15).

## If something goes wrong

**It turns faster on another computer.** You add a little to the angle each time `ui` runs. Some screens run it 60 times a second,
others 120 times. Use the time.

## Try it

Give a bigger prize for 30 days: three gems next to each other. `Models` is a list, so you can put more than one in it.

**Next:** the app has 18 files now. You change something small, and suddenly Maya can't add habits anymore.

---

[← 14. Save the data](14-save.md) · [Contents](README.md) · [16. Tests →](16-tests.md)
