---
title: "Closed boundaries in Go"
date: 2026-11-17
lastmod: 2026-12-23
slug: closed-boundaries
draft: false
description: "Build a float rectangle from two corners and ask whether it contains them. With exact comparison, 61% of the time it does not. A closed boundary within a tolerance is the rule that fixes it."
repository: geometry
series: libraries
keywords: ["Go", "closed boundary", "tolerance", "epsilon", "floating point", "point in rectangle", "image.Rectangle", "collision", "NaN", "geometry"]
---

The player clicks on the map, and the game has to say which room was clicked. A unit walks on, and the game has to
say which zone it is in.

It starts simple. A room is a box, and a click is inside when it is between the sides:

```go
left := geom.Bx(geom.Pt(0.0, 2.0), geom.Pt(10.0, 8.0))
click := geom.Pt(4.0, 5.0)

click.X >= left.Min.X && click.X <= left.Max.X && click.Y >= left.Min.Y && click.Y <= left.Max.Y // true
```

Four comparisons, and a library has them under a name:

```go
left.Contains(click) // true
```

The room gets the click. Point in rectangle is done.

## Edges

Then the game gets a second room, built against the first, with a door in the wall between them:

```go
right := geom.Bx(geom.Pt(10.0, 2.0), geom.Pt(20.0, 8.0))
door := geom.Pt(10.0, 5.0)

left.Contains(door)  // true
right.Contains(door) // true
```

A unit standing in the doorway is in both rooms. **The edge belongs to the shape.** That is a closed boundary, and
every `Contains` and `Intersects` in [`gravitton/geometry`](https://github.com/gravitton/geometry#readme) works that
way.

Two rooms that share a wall touch, so they intersect:

```go
left.IntersectsBox(right) // true
```

If you come from tile maps, where neighboring tiles share no pixel, this looks like a bug. It is the point: a crate
standing on a floor touches it.

If you want to know whether two rooms really overlap, take the part they share and look at its area:

```go
shared, _ := left.ClipBox(right) // 0 wide, 6 high
shared.Area()                    // 0
```

They touch, and they share no area. Why a touch should count at all, and what happens to a ball resting on a floor
when it does not, is in {{< post "collisions#touching" "the post on collisions" >}}.

![Two rooms side by side sharing a wall, with a door on the wall that both of them contain](rooms-light.svg "The two rooms: the door is on the wall they share, and both contain it.")
{.plain}

Then the rooms are made of tiles, and the tiles are drawn as pixels. Now the same room exists twice, once as a
`Rectangle` of `geometry` and once as the `image.Rectangle` of the standard library:

```go
tiles := geom.RectangleFromMinMax(geom.Pt(2, 2), geom.Pt(8, 8))
pixels := tiles.Rectangle() // an image.Rectangle, (2,2)-(8,8)

tiles.Contains(geom.Pt(8, 8)) // true
image.Pt(8, 8).In(pixels)     // false
```

The same corners, and the two disagree about the last one.

The first counts points, and both edges belong to it. From 2 to 8, that is seven columns of points. The second
counts pixels, and its far edge does not belong to it. From 2 to 8, that is six columns of pixels. An edge like
that is called half-open.

Neither is wrong. A unit stands on points, and a sprite fills pixels. You convert between the two with a call, so
the off-by-one is one line you can see, and not a surprise in every loop.

![A closed integer rectangle with a dot on each of its seven by seven lattice points, the corner at 8,8 among them, and the same rectangle as six by six pixels, with the pixel at 8,8 outside it](tiles-light.svg "The same corners twice. The closed rectangle holds seven points a side, the corner included; the half-open one covers six pixels, and the pixel at (8,8) is outside.")
{.plain}

## Corners

So far every number was exact, and the edge was exactly where it was put.

Then the rooms get drawn in an editor, and a room can turn. A room that turns is a `Rectangle` too, in floats this
time.

The editor gives its two corners, in pixels. Ask the simplest question there is: does the room contain the corners
it was built from?

```go
low := geom.Pt(851.43, 30.29)
high := geom.Pt(1274.32, 989.16)
rectangle := geom.RectangleFromMinMax(low, high)

corner := rectangle.TopLeft() // (851.4300000000001, 30.29000000000002)
```

The corner it gives back is not the corner it was given. Compare them the way the first snippet did and the room
does not contain its own corner:

```go
low.X >= corner.X && low.Y >= corner.Y // false
rectangle.Contains(low)                // true
```

Why did the corner move? Because a `Rectangle` does not keep it. It keeps a center, a size and an angle.
`RectangleFromMinMax` works out the center from the corners, and `TopLeft` works the corner back out from the
center.

For this room, which is not turned yet, that is:

```go
w, h := high.X-low.X, high.Y-low.Y
center := geom.Pt(low.X+w/2, low.Y+h/2)

geom.Pt(center.X-w/2, center.Y-h/2) // (851.4300000000001, 30.29000000000002)
```

Only the halving is exact. The subtraction rounds, the addition rounds, and so does the subtraction back. A turned
rectangle rounds once more, when it rotates.

So the corner comes back a little to the right and a little lower, by `1.1e-13` and `2.1e-14`. The first is the gap
between one float and the next. No player could ever see it, and it is enough to fail `>=`.

This room is not a rare, unlucky one. Build a million rectangles from random corners, and the counts are these, on
amd64 and arm64 alike:

| | Rectangles |
|---|---|
| `TopLeft()` or `BottomRight()` is not bit-identical to the corner given | 891 110 |
| A given corner is outside by exact `<=` | 613 076 |
| Both given corners inside by `Contains` | 1 000 000 |

Compared exactly, six rectangles in ten lose a corner they were built from. With `Contains`, none does.

Why not store the corners? Because a rectangle that turns has no least and greatest corner to store. That is why
[everything is held by its center](../gravitton-libraries/#geometry).

If your rooms never turn, use a `Box`, as the first rooms did. It stores the two corners and returns them
untouched. A `Rectangle` gives that up so it can turn, and the rounding is the price.

So what should the edge be?

![The rectangle built from low and high, drawn whole, with a dashed square around low; then that corner magnified until a cell is 1e-14: the edge TopLeft returns starts a little right of and below low, so low lies outside the exact rectangle, but the whole picture is within the tolerance of the edge](corners-light.svg "The rectangle above, whole and then at its top-left corner magnified a hundred trillion times. The exact edge misses `low` by `1.1e-13`; the tolerance, `1e-6`, covers the whole picture and reaches a hundred million cells past it, so `Contains(low)` is true.")
{.plain}

## Choices

Once a coordinate can be one rounding off, "is this point inside?" has three possible answers at the edge.

- **Half-open, `[min, max)`.** The far edge is outside. This is `image.Rectangle`, and it is right for pixels: two
  rectangles side by side share none. It is wrong for collisions. Two bodies resting against each other would not
  touch, and a ball that lands exactly on the floor would fall through it.
- **Closed and exact, `[min, max]`.** Both edges are inside. On paper this is correct. In floats it is the table
  above: the edge is inside only when nothing happened to round.
- **Closed within a tolerance.** The edge is inside, and so is a point a rounding error away from it.

Before v1.13 the library had not picked one. `Rectangle.Contains` was closed and exact, and `Circle.Contains` was
open. So the edge of a rectangle was inside, and the edge of a circle was not.

In v1.13 every boundary became the third kind. That changed answers callers relied on, and it still shipped as a
minor release, marked **breaking** in the [release
notes](https://github.com/gravitton/geometry/blob/main/docs/releases/v1.13.0.md). Why it was not a v2 is
{{< post "breaking-changes-after-v1" "the last post of the series" >}}.

The third answer needs a number.

## Tolerance

Then a unit walks up to the edge of a hall and stops a rounding error past it. Is it inside?

The third answer says yes: a point within a tolerance of the edge is on the edge. How large the tolerance is
depends only on the type of the coordinates, the type parameter of the [previous post](../generic-numbers/#cast):

- **An integer `T`** has none: it compares exactly.
- **`float32`** has `1e-4`.
- **`float64`** has `1e-6`.

Put the unit a hair past the edge, then ten times farther:

```go
hall := geom.RectangleFromMinMax(geom.Pt(0.0, 0.0), geom.Pt(10.0, 10.0))

hall.Contains(geom.Pt(10+5e-7, 5.0))   // true
hall.DistanceTo(geom.Pt(10+5e-7, 5.0)) // 0
hall.Contains(geom.Pt(10+5e-6, 5.0))   // false
hall.DistanceTo(geom.Pt(10+5e-6, 5.0)) // 5e-6
```

The constant matters less than the second line. **`DistanceTo` is zero exactly where `Contains` is true.**

Suppose they could disagree. A body counts as inside a wall, but its distance is only `1e-13`. The code pushes it
out by its distance, which moves it by nothing. The next frame it does the same, forever.

A bug like that never shows in either method alone. It shows where you combine them.

Here they cannot disagree. `Rectangle.Contains` asks for the squared distance and checks that it is zero, and that
distance is the one place the tolerance is applied.

Every shape works the same way. Its two methods share one comparison:

```go
hall.Contains(point) == (hall.DistanceTo(point) == 0) // true, for a million points near the edge
```

## Cost

The game asks this every frame, for every unit and every room. What does a tolerant answer cost?

| | ns |
|---|---|
| `geom.EqualDelta`, tolerance passed in | 0.32 |
| `geom.Equal`, tolerance from the type | 0.35 |
| `geom.EqualRelative`, tolerance scaled with the magnitude | 1.88 |
| `left.IntersectsBox(right)` | 2.98 |
| `hall.Contains`, a hair past the edge | 35.2 |

Nothing here allocates. Finding the tolerance from the type costs almost nothing, so `Equal` and every shape do it
by default.

`EqualRelative` is another kind of tolerance, one that grows with the values. It costs about five times as much, by
the two rows, and no shape uses it.

The hall costs more than ten times what the rooms do, by the last two rows. A `Box` compares four numbers. A
`Rectangle` measures a distance, the one the agreement above rests on.

Cheap. But a fixed tolerance has a limit, and the game is about to meet it.

## Far away

Then the world grows. A level scrolls ten thousand units from where it starts, and the game keeps its positions in
`float32`, the type a GPU takes.

Out there the tolerance is not the one from the list. `geom.EpsilonAt` returns the tolerance for numbers of a given
size:

```go
geom.EpsilonAt[float32](1)     // 1e-4
geom.EpsilonAt[float32](10000) // 2.4e-3
```

Why does it change? Floats get coarser as they grow. At ten thousand, one `float32` and the next are `9.8e-4`
apart, ten times the `1e-4` of the tolerance. A corner that rounds by a single float would be far outside it, and
the tolerance would be no better than `<=`.

So the tolerance grows too. Out there it reaches two to four floats to either side, and the comparison stays as
cheap as before.

`EqualRelative` grows in another way. It multiplies the tolerance by every coordinate, so at a thousand units it is
a thousand times wider. `EpsilonAt` keeps its fixed value for as long as the floats are finer than it. For
`float32` that is up to about four hundred units, less than a screen is wide. For `float64` it is about two
billion.

Move the editor's room out there:

```go
away := geom.Vec[float32](10000, 10000)
farLow := geom.Pt[float32](851.43, 30.29).Add(away)
farHigh := geom.Pt[float32](1274.32, 989.16).Add(away)
far := geom.RectangleFromMinMax(farLow, farHigh)

far.TopLeft().Y - farLow.Y // -9.8e-4, one float below
far.Contains(farLow)       // true
```

The corner moves by one float, ten times the fixed `1e-4`, and the wider tolerance still keeps it.

This room is not an unlucky one either. Of a million rectangles at that distance, a fixed `1e-4` loses the corner
in 748 836. The wider tolerance loses none.

The type and the size of the numbers choose the tolerance, and nothing else does.

![Two number lines of the float32 values ten thousand units from the origin, 9.8e-4 apart, with the band of the fixed tolerance around low a tenth of a float wide and the band of the widened tolerance five floats wide, and the corner TopLeft returns one float below low, outside the first band and inside the second](far-light.svg "Values of `float32` at 10 000 are `9.8e-4` apart. A fixed `1e-4` reaches none of them, so a corner one float away is outside; `EpsilonAt` reaches `2.4e-3` either way, two and a half floats, so its band covers five.")
{.plain}

## NaN

So far the numbers were a little off. One value is not a number at all.

Divide by the length of a vector that happens to be zero, and you can get a point with a NaN coordinate. Is it
inside the room?

```go
point := geom.Pt(math.NaN(), 5.0)

!(point.X < 0 || point.X > 10 || point.Y < 0 || point.Y > 10) // true
hall.Contains(point)                                         // false
```

The first line asks whether the point is not outside, and it says yes. Every comparison with NaN is false, so the
point is not left of the room, not right of it, not above and not below. It is nowhere, and the test calls it
inside.

This was a real bug in the library, fixed in v1.14. "Inside" was written as "not outside", so a point with a NaN
coordinate was inside every rectangle and every polygon. Tests do not catch it, because nobody writes a test with
NaN in it. A game does.

Since v1.14 a point with a NaN coordinate is inside no shape. The tests that keep it so, and the rest of how the
libraries are tested, are {{< post "testing" "a post of its own" >}}.

## Limits

A tolerance does not fix floating point. This is what it leaves open:

- **Near is not transitive.** `a` can equal `b`, and `b` equal `c`, while `a` does not equal `c`. So a tolerance
  cannot sort anything. `Point.Compare` is exact for that reason, and two points that `Equal` calls the same can
  still sort apart.
- **Two methods can still disagree** very near a boundary, when each works out the same point in its own way, as a
  turned shape, a ray or a line does. Within the supported range no answer is wrong by more than the tolerance, but
  two answers can differ by it.
- **The supported range is narrower than the type.** `float32` is supported within `1e5` of the origin. With
  integers, which side of a line a point is on is exact only while two coordinates differ by no more than `2^26`,
  sixty-seven million.

All three are written down in the package documentation, which is where to look when an answer surprises you.

Point in rectangle is done, this time within a tolerance. The edge is inside, the type says how near is near
enough, and every method agrees.

So the answer does not depend on how you ask. It should not depend on which machine you ask either, and that is
{{< post "fused-multiply-add" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/03-closed-boundaries/code),
pinned to `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs and was not
repeated on amd64. The counts are the same on both: CI runs the code on amd64.



