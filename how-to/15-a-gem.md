# 15. A gem

Whoever does something for seven days in a row finds this on the habit's page.

<img src="assets/15-gem.gif" width="360" alt="A golden gem, slowly turning above the boxes for today">

It's a real object in three dimensions, lit from one side, and it sits in a cell of the layout
between two controls. `renderer.View3D` is a control as well, and you use it like one:

```go
g.view.Models = []renderer.Model{{
	Mesh: g.mesh[h.color],
	At:   renderer.Transform{}.Turn(renderer.Vec3{0, 1, 0}, g.angle),
}}
g.view.Show(ctx)
```

A *mesh* is a shape. A *model* is a mesh in a certain position. The view has a camera, and shows
whatever models it's given. The graphics card needs the mesh only once, so meshes and views are made
once and kept, while the models may be new in every frame, like everything else we describe.

## Cutting it

All shapes in 3D are made of triangles. A gem is a good first one, being mostly flat: a ring of
corners around its widest part, a smaller ring above, one point in the middle of the top and one at
the bottom.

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

Eight corners on each ring and four triangles for every step around make 32. Neighboring triangles
meet at the same corners, so the obvious thing is to have each corner once and let the triangles
share it. It's less data, and it's how most meshes are made. This is what comes out:

![Shared corners give something soft. Separate corners give a gem](assets/15-corners.png)

The shape on the left is identical. What's different is the light. Each corner has a direction it
faces, its *normal*, which says how much light it gets, and between corners the brightness is
blended. A corner that belongs to several triangles can't face the way all of them do, so it faces
somewhere in the middle, and the light flows around the edge as if it weren't there. For a ball
that's the very thing you want.

A gem consists of its edges. So `face` gives each triangle three corners that it shares with nobody,
all facing the way that triangle does. There are 96 corners now in place of 18, and light stops where
the stone does.

## Turning it

```go
// By the clock, not by the frame: screens differ in how many they show.
now := time.Now()
g.angle += 70 * min(now.Sub(g.last).Seconds(), 0.1)
g.last = now
ctx.RequestFrame()
```

This is the first thing in Daybook that moves without a reason. Nothing has been pressed, so no frame
would come, and `RequestFrame` asks for one. In that frame we ask for the next. As soon as you go to
another page, `gem` isn't called, nobody asks, and the app is quiet again.

The angle is worked out from the time that has passed. Adding one degree in each frame would be
shorter, and on a screen that shows twice as many frames, the gem would spin twice as fast. That's
easily missed when you own only one of the two.

## Where there's no graphics card

After chapter 13, there's only one way to end this.

![The gem in a terminal, made of characters](assets/15-terminal.gif)

There's no code for it in Daybook. `View3D` notices that it's in a terminal and works out, for each
character, how bright the gem is at that spot, then puts down a character that covers about as much of
its square: a period for the shadows, `#` and `@` for the light. It's how pictures were printed on
machines that only had letters.

For now it's also what you'll see in a browser and on a phone, where microui can't yet reach the
graphics card. In a window it's a matter of taste, with `g.view.ASCII = true`, and there's a switch for it in
the settings.

A streak of thirty days should be worth more than one of seven. Give it a larger gem, or three of them
(`Models` is a list, after all), and make sure you see what they look like in the terminal.

Daybook now does everything it's going to do. It's eighteen files, and most of them depend on each other
in one way or another. If you change something in the layout tomorrow, how will you know that the form
still works?

---

[← 14. Saving and waiting](14-saving.md) · [Contents](README.md) · [16. Testing →](16-testing.md)
