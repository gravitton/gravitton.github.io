---
title: "Closed boundaries in Go"
date: 2026-11-17
lastmod: 2026-12-16
slug: closed-boundaries
draft: false
description: "Build a float rectangle from two corners and ask whether it contains them. With exact comparison, 61% of the time it does not. A closed boundary within a tolerance is the rule that fixes it."
repository: geometry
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

Anyone coming from tile math, where neighboring tiles share no pixel, will read this as a bug. It is the point: a
crate standing on a floor touches it. A caller who wants a strict overlap asks for the common part and looks at its
area:

```go
shared, _ := left.ClipBox(right) // 0 wide, 6 high
shared.Area()                    // 0
```

A zero area is the half-open answer, stated where it is wanted. What a touch gives a body resting on a floor, and
what a half-open edge would cost it every frame, is in {{< post "collisions#touching" "the post on collisions" >}}.

![Two rooms side by side sharing a wall, with a door on the wall that both of them contain](rooms-light.svg "The two rooms: the door is on the wall they share, and both contain it.")
{.plain}

Then the map gets tiles, and the sprites on them get pixels. A room of tiles and the pixels it is drawn over have
the same corners:

```go
tiles := geom.RectangleFromMinMax(geom.Pt(2, 2), geom.Pt(8, 8))
pixels := tiles.Rectangle() // an image.Rectangle, (2,2)-(8,8)

tiles.Contains(geom.Pt(8, 8)) // true
image.Pt(8, 8).In(pixels)     // false
```

The same corners, and the two disagree about the last one. Whole numbers are exact, and the boundary is still
closed. A closed rectangle of width 6 contains seven columns of lattice points, both edges among them; the
half-open one covers six columns of pixels.

Neither is wrong: one counts the points a unit can stand on, the other the pixels a sprite fills. The conversion
between them is explicit, so the off-by-one is a choice at one call and not a surprise at every loop.

![A closed integer rectangle with a dot on each of its seven by seven lattice points, the corner at 8,8 among them, and the same rectangle as six by six pixels, with the pixel at 8,8 outside it](tiles-light.svg "The same corners twice. The closed rectangle holds seven points a side, the corner included; the half-open one covers six pixels, and the pixel at (8,8) is outside.")
{.plain}

## Corners

So far every number was exact, a whole tile or a wall put where it was typed, and the edge was where it was put.

Then the rooms get drawn in an editor, and a room can turn. A room that turns is a `Rectangle` too, in floats this
time. The editor gives its two corners, in pixels, and the game asks the simplest question there is: does the room
contain the corners it was built from?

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

A `Rectangle` is stored as a center, a size and an angle, and the corners are not kept. `RectangleFromMinMax`
stores the size and the point halfway between the corners, and `TopLeft` walks half the size back from the center.
For this room, which does not turn yet, that is:

```go
w, h := high.X-low.X, high.Y-low.Y
center := geom.Pt(low.X+w/2, low.Y+h/2)

geom.Pt(center.X-w/2, center.Y-h/2) // (851.4300000000001, 30.29000000000002)
```

The subtraction rounds, and so do the addition and the subtraction back; only the halving is exact. A turned
rectangle also rotates the half size, and rounds once more.

The corner comes back a little to the right and a little lower, by `1.1e-13` and `2.1e-14`. The first is one ulp,
the gap between a float and the next one. Nothing a player could ever see, and enough to fail `>=`.

That is not a rare unlucky pair. Out of a million rectangles built from random corners, on amd64 and arm64
alike:

| | Rectangles |
|---|---|
| `TopLeft()` or `BottomRight()` is not bit-identical to the corner given | 891 110 |
| A given corner is outside by exact `<=` | 613 076 |
| Both given corners inside by `Contains` | 1 000 000 |

The last row is what the library answers today.

Why not store the corners? A rectangle that turns has no corners that stay its least and greatest, which is why
[everything is held by its center](../gravitton-libraries/#geometry). Where the corners are what you have, the
`Box` of the first rooms stores them and returns them untouched. A `Rectangle` gives that up for the turn, and the
rounding is the price.

So what should the edge be?

![The rectangle built from low and high, drawn whole, with a dashed square around low; then that corner magnified until a cell is 1e-14: the edge TopLeft returns starts a little right of and below low, so low lies outside the exact rectangle, but the whole picture is within the tolerance of the edge](corners-light.svg "The rectangle above, whole and then at its top-left corner magnified a hundred trillion times. The exact edge misses `low` by `1.1e-13`; the tolerance, `1e-6`, covers the whole picture and reaches a hundred million cells past it, so `Contains(low)` is true.")
{.plain}

## Choices

Once a coordinate can be one rounding off, "is this point inside?" has three possible answers at the edge.

- **Half-open, `[min, max)`.** This is `image.Rectangle` in the standard library, and it is right for pixels: a
  rectangle of width `w` covers exactly `w` columns, and two rectangles side by side share none. It is wrong for
  collision. Two bodies resting against each other are not touching, and a ball that lands exactly on the floor
  falls through it.
- **Closed and exact, `[min, max]`.** Correct on paper. In floats it is the table above: the edge is inside only
  when the arithmetic that produced it happened not to round.
- **Closed within a tolerance.** The edge is inside, and so is a point a rounding error away from it.

Before v1.13 the library did not pick one. `Rectangle.Contains` was closed and exact, and `Circle.Contains` was
open, so the edge of a rectangle was inside and the edge of a circle was not.

In v1.13 every boundary became the third kind. That changed answers callers relied on, and it shipped as a minor
release with the change marked **breaking** in the
[release notes](https://github.com/gravitton/geometry/blob/main/docs/releases/v1.13.0.md). Why it was not a v2 is
{{< post "breaking-changes-after-v1" "the last post of the series" >}}.

The third answer needs a number.

## Tolerance

Then a unit walks up to the edge of a hall and stops a rounding error past it. Is it inside?

The third answer says yes: a point within a tolerance of a boundary is on it. The tolerance depends only on the
coordinate type, the type parameter of the [previous post](../generic-numbers/#cast):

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

Two methods that disagree by one rounding at the boundary are worse than either being slightly wrong. The bug shows
up only where you combine them: a point that is inside but at a distance of `1e-13`, so the code that pushes a body
out by its distance moves it by nothing, forever.

The library gets the agreement by construction rather than by testing it into shape. `Rectangle.Contains` asks
whether the squared distance is zero, and that distance is the one place the tolerance is applied.

Every shape works the same way, so its `Contains` and its `DistanceTo` share one comparison and have nothing to
disagree about:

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

Nothing here allocates. Looking the tolerance up from the type costs almost nothing on top of the comparison, which
is why it is the default, in `Equal` and in every shape. A tolerance that scales with the values, `EqualRelative`,
costs about five times as much, a ratio of the two rows, and no shape reaches for it.

The hall costs ten times the rooms, by the last two rows. A `Box` compares four numbers; a `Rectangle` measures the
distance the agreement above rests on.

Cheap. But a fixed tolerance has a limit, and the game is about to meet it.

## Far away

Then the world grows. A level scrolls ten thousand units from where it starts, and the game keeps its positions in
`float32`, the type a GPU takes. `geom.EpsilonAt` returns the tolerance a comparison at a magnitude uses, and out
there it is not the one from the list:

```go
geom.EpsilonAt[float32](1)     // 1e-4
geom.EpsilonAt[float32](10000) // 2.4e-3
```

At that distance neighboring `float32` values are `9.8e-4` apart, ten times the `1e-4` of the tolerance. A corner
that rounds by one float is then far outside it, and the tolerance has no more to say than `<=` did. So the
boundary widens with the magnitude, to between two and four floats on either side, and the comparison stays as
cheap as before.

That is not the scaling of `EqualRelative`, which multiplies the tolerance by every coordinate and is a thousand
times wider at a thousand units. `EpsilonAt` keeps its fixed value until the floats themselves are coarser than it:
up to about four hundred units for `float32`, less than a screen is wide, and about two billion for `float64`.

Move the editor's room out there:

```go
away := geom.Vec[float32](10000, 10000)
farLow := geom.Pt[float32](851.43, 30.29).Add(away)
farHigh := geom.Pt[float32](1274.32, 989.16).Add(away)
far := geom.RectangleFromMinMax(farLow, farHigh)

far.TopLeft().Y - farLow.Y // -9.8e-4, one float below
far.Contains(farLow)       // true
```

The corner drifts by one float, ten times the fixed `1e-4`, and the widened tolerance still keeps it. Nor is this
room unlucky: of a million rectangles at that distance, a fixed `1e-4` loses the corner in 748 836, and the widened
one loses none.

The tolerance is chosen by the type and the magnitude, and nothing else.

![Two number lines of the float32 values ten thousand units from the origin, 9.8e-4 apart, with the band of the fixed tolerance around low a tenth of a float wide and the band of the widened tolerance five floats wide, and the corner TopLeft returns one float below low, outside the first band and inside the second](far-light.svg "Values of `float32` at 10 000 are `9.8e-4` apart. A fixed `1e-4` reaches none of them, so a corner one float away is outside; `EpsilonAt` reaches `2.4e-3` either way, two and a half floats, so its band covers five.")
{.plain}

## NaN

Every comparison so far has been about numbers that are a little off. One kind is not off at all.

A division by a zero-length vector is one frame away in any game, and its answer is a point with a NaN coordinate.
Is it inside the room?

```go
point := geom.Pt(math.NaN(), 5.0)

!(point.X < 0 || point.X > 10 || point.Y < 0 || point.Y > 10) // true
hall.Contains(point)                                         // false
```

The first line is "not outside", and it says yes. Every comparison with NaN is false, so "not outside" is true for
a point that is nowhere.

This was a real bug, fixed in v1.14: "inside" was written as "not outside", and a point with a NaN coordinate was
inside every rectangle and every polygon. It is the kind of bug that never shows in a test, because nobody writes a
test with NaN in it, and always shows in a game.

Since v1.14 a point with a NaN coordinate is inside no shape. The tests that keep it so, and the rest of how the
libraries are tested, are {{< post "testing" "a post of its own" >}}.

## Limits

A rule that claims to fix floating point is lying, so here is what this one does not do.

- **A tolerant comparison is not transitive.** `a ≈ b` and `b ≈ c` do not give `a ≈ c`, so a tolerance cannot
  order anything. `Point.Compare` is exact for that reason, which means two points `Equal` calls the same can still
  sort apart.
- **Two methods can still disagree** within the tolerance of a boundary, when they place the same point through
  different roundings, as a turned shape, a ray or a line does. Within the supported range no answer is wrong by
  more than the tolerance, but two answers can differ by it.
- **The supported range is narrower than the type.** `float32` is supported within `1e5` of the origin. With
  integer coordinates, which side of a line a point is on is exact only while two coordinates differ by no more
  than `2^26`, sixty-seven million.

All three are written down in the package documentation, which is where to look when an answer surprises you.

Point in rectangle is done, this time within a tolerance: the edge is inside, the type chooses how near counts, and
every method that asks the question asks it the same way. The other half of an answer that does not depend on how
you ask is one that does not depend on where you ask, which is {{< post "fused-multiply-add" "the next post" >}}.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/03-closed-boundaries/code),
pinned to `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs and was not
repeated on amd64. The counts are the same on both: CI runs the code on amd64.
