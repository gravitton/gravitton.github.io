---
title: "2D collision detection in Go: contacts, sweeps and raycasts"
date: 2026-12-01
lastmod: 2026-12-08
slug: collisions
draft: false
description: "A bullet flying forty units a frame is clear of a two-unit wall at both ends of the frame. Intersects says it never touched the wall; Sweep says where it did."
repository: geometry
keywords: ["Go", "2D collision detection", "continuous collision", "swept collision", "tunneling", "raycast", "contact normal", "penetration depth", "Minkowski difference", "geometry"]
---

A bullet with a radius of half a unit flies forty units a frame. A wall is two units thick. Ask whether the bullet
intersects the wall at the start of the frame, and at the end:

```go
wall := geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
bullet := geom.Circ(geom.Pt(0.0, 5.0), 0.5)
flight := geom.Vec(40.0, 0.0)

bullet.IntersectsBox(wall)                   // false
bullet.Translate(flight).IntersectsBox(wall) // false
```

Both false, and the bullet is through the wall. Every game that tests collisions by position has met this, usually
as a bug report about a fast enemy walking through a thin floor. The fix is to ask a different question: not
"does it overlap now", but "where along its motion does it first touch":

```go
hit, ok := geom.Sweep[float64](bullet, flight, wall)
// true, at (20,5), normal ⟨-1,0⟩, 0.49 of the way
bullet.Translate(flight.Multiply(hit.Fraction)) // the bullet stops at (19.5,5)
```

![A bullet drawn at the start and at the end of its flight on either side of a two-unit wall, clear of it in both, and the bullet swept into the wall and stopped against it, with the normal of the hit](tunnelling-light.svg "The bullet, the wall and the flight above: `IntersectsBox` is false at both ends, and `Sweep` stops the bullet at fraction 0.49.")
{.plain}

[`gravitton/geometry`](https://github.com/gravitton/geometry) answers three kinds of question between any two
shapes, and this post is about what each one gives, what the [closed boundaries](../closed-boundaries/) of the
earlier post mean for a body at rest, and what the answers cost.

## Test, correct, predict

Every shape tests the others by name, with `Intersects<Kind>` and `Collide<Kind>`, and `Contains<Kind>` where it
has an inside, and a ray has a `Hit<Kind>` for each of them. Package functions take any two shapes:

| Question | Call | Answer |
|---|---|---|
| Do they overlap? | `a.IntersectsBox(b)`, `geom.Intersects(a, b)` | `bool` |
| How deep, and which way out? | `a.CollideBox(b)`, `geom.Collide(a, b)` | a `Contact`: the normal, the depth and the points they meet at |
| Where along a motion do they first touch? | `geom.Sweep(a, motion, b)`, `ray.HitRectangle(b)`, `geom.Raycast(ray, b)` | a `Hit`: the point, the normal there and the fraction of the motion |

The first is a test, the second a correction, the third a prediction. A physics step uses all three: predict with a
sweep, correct what still overlaps with a contact, and test the rest. `Sweep` is the one with no method per kind,
for the reason its own section gives.

## A body at rest

A ball sits on a floor, its bottom exactly on the floor's top:

```go
floor := geom.Bx(geom.Pt(1.0, 6.0), geom.Pt(9.0, 8.0))
ball := geom.Circ(geom.Pt(4.0, 4.5), 1.5)

ball.IntersectsBox(floor) // true
ball.CollideBox(floor)    // true, normal ⟨0,-1⟩, depth 0
```

A touch is a contact. The depth is zero, the contact normal points out of the floor, and the ball has somewhere to
push against. This is what the closed boundary of the earlier post buys: with a half-open edge the resting ball would
report nothing, gravity would sink it into the floor on the next frame, the contact would push it out, and it would
sit there vibrating one rounding error above the ground. A closed boundary within a tolerance makes "resting" a state
the library can name.

Sink the ball half a unit, and the contact says how to undo it:

```go
ball = geom.Circ(geom.Pt(4.0, 5.0), 1.5)
contact, _ := ball.CollideBox(floor)
contact.Normal, contact.Depth, contact.Points              // ⟨0,-1⟩, 0.5, at (4,6)
contact.Separation()                                       // ⟨0,-0.5⟩, the shortest move out
geom.Distance(ball.Translate(contact.Separation()), floor) // 0

crate := geom.RectangleFromCenter(geom.Pt(5.0, 5.0), geom.Sz(3.0, 2.5))
crate.CollideBox(floor) // two points, (3.5,6) and (6.5,6)
```

![A ball and a crate overlapping a floor, each with its contact normal and contact points and the position it is moved to, and the nearest points of two other shapes with the distance between them](collisions-light.svg "The sunk ball and the crate above, each with its contact points, its normal and the outline it is moved out to; the third panel is `Nearest`, the closest points of two shapes that do not touch.")
{.plain}

`Separation` is the normal times the depth, and after the move the distance to the floor is zero: the same closed
boundary that made the resting ball a contact makes the moved ball touch and no more. A crate lying flat gives two
points instead of one, `(3.5,6)` and `(6.5,6)`, the ends of the edge the sides share, which is what a solver needs
to keep a box from rotating through a floor.

## A ray and a bounce

The hero of the [first post](../gravitton-libraries/) casts rays from the scout and reflects one off a wall. Against
a turned rectangle:

```go
mirror := geom.Rect(geom.Pt(10.0, 5.0), geom.Sz(2.0, 6.0), 0.35)
ray := geom.Ry(geom.Pt(1.0, 7.0), geom.Vec(3.0, -1.0))

hit, ok := ray.HitRectangle(mirror) // at (9.2,4.27), normal ⟨-0.94,-0.34⟩, 2.73 lengths along the ray
ray.Vector.Reflect(hit.Normal)      // ⟨-1.65,-2.7⟩, the bounce
```

![A ray hitting a turned wall, with the normal and the bounce, and a ball swept into a block and stopped at a fraction of its motion](casts-light.svg "`HitRectangle` on the mirror and ray above, with the normal and the bounce, and beside it `Sweep` of a ball of radius 1 into a block, stopped at fraction 0.45.")
{.plain}

The fraction is in units of the ray's vector, so `ray.PointAt(hit.Fraction)` is the hit, and the normal is the
outward one of the edge, facing the ray. `geom.Raycast(ray, mirror)` gives the same hit for a shape held as a
`Shape` value. The side the normal faces comes from a cross product, which is why
[every product is rounded before it is added](../fused-multiply-add/): a hit that lands on a different edge on
arm64 than on amd64 is a bounce that goes a different way.

## How a sweep is found

A sweep of a circle against a box could be written by hand, and a sweep of a capsule against a turned rectangle
could be written by hand with more effort, and so on for every pair of nine kinds. The library writes it once. The
set of motions that bring one convex shape into another is itself a convex shape, their Minkowski difference, and
sweeping `a` by `motion` into `b` is a ray cast from the origin against that difference. The difference is never
built: a cast needs only its farthest point in a direction, the support, and the support of a difference is the
difference of the supports. So `Sweep` works for any two convex shapes that can name their support, and the
package documentation says what it does for the rest: a polygon that is not convex is swept edge by edge, a sector
past half a turn as its two halves. The pairs a game sweeps most, a circle against a circle, a capsule, a segment,
a rectangle or a box, and a box against a box, are solved in closed form instead, the bullet among them.

The fraction stops within the tolerance short of the touch, and a sweep of two shapes that already intersect
returns nothing, both stated in the documentation. Together they say how the three questions divide the work: a
body in free flight is swept, and once the sweep has brought it to a touch, it is a resting contact for `Collide`
to hold, not a motion for `Sweep` to find again.

## What it costs

A test between two shapes whose kinds are known is a method, and the method allocates nothing. The package
functions take their shapes as type parameters, so a shape passed to one stays where it is, and they allocate
nothing either:

| | ns | allocations |
|---|---|---|
| `ball.IntersectsBox(floor)` | 6.8 | 0 |
| `ball.CollideBox(floor)` | 24 | 0 |
| `geom.Collide(ball, floor)` | 45 | 0 |
| `geom.Sweep(bullet, flight, wall)` | 54 | 0 |
| `ray.HitRectangle(mirror)` | 345 | 0 |
| `geom.Raycast(ray, mirror)` | 352 | 0 |

Until v1.25 they took the `Shape` interface, and the same test, `geom.Intersects[float64](ball, floor)`,
allocated twice where the named method allocated nothing. Now a function costs only the finding of the method it
ends in, and shapes already held as `Shape` values, in a slice of mixed kinds, allocate nothing more either. A loop
that knows its types still calls the method, and the functions are for the pass over mixed shapes, where the
interface is the point.

Fifty nanoseconds per pair is cheap, and a thousand entities have half a million pairs. Which of them are worth
the sweep is a different question, with a different structure, in {{< post "spatial-hash" "the next post" >}}.

## What it leaves out

Nothing here moves on its own. There are no velocities, no masses, no restitution, no solver; `Contact` and `Hit`
are the facts a solver needs, and the library stops at the facts. A game can resolve a contact with one line, as
above, and a physics engine can build its islands and its iterations on the same two structs. That part belongs to
the engine built on these libraries, and to its own series.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/05-collisions/code), pinned to
`geometry v1.25.0`, run on an Apple M3 with Go 1.27.4; each timing is the median of five runs.
