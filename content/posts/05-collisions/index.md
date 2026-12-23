---
title: "2D collision detection in Go"
date: 2026-12-01
lastmod: 2026-12-15
slug: collisions
draft: false
description: "A bullet flying forty units a frame is clear of a two-unit wall at both ends of the frame. Intersects says it never touched the wall; Sweep says where it did."
repository: geometry
series: libraries
keywords: ["Go", "2D collision detection", "continuous collision", "swept collision", "tunneling", "raycast", "contact normal", "penetration depth", "Minkowski difference", "geometry"]
---

Sooner or later every game asks whether two things touch. The player and a coin, an enemy and a wall, a bullet
and anything at all.

It sounds simple, and it starts simple. Two circles touch when their centers are no farther apart than their radii
added together:

```go
player := geom.Circ(geom.Pt(4.0, 5.0), 2.0)
coin := geom.Circ(geom.Pt(7.0, 5.0), 1.5)

player.Center.DistanceTo(coin.Center) <= player.Radius+coin.Radius // true
```

The centers are 3 apart and the radii add up to 3.5, so the player has the coin. One line, and a library has it
under a name:

```go
player.IntersectsCircle(coin) // true
```

The coin disappears, the score goes up. Collisions are done.

![A player and a coin drawn as two overlapping circles, with the line between their centers](pickup-light.svg "The player and the coin: the line between the centers is shorter than the two radii together.")
{.plain}

Then the player shoots. The bullet flies toward a wall at an angle, about five units a frame, and the game wants
to leave a mark where it hits.

Four frames on:

```go
wall := geom.Bx(geom.Pt(20.0, 0.0), geom.Pt(22.0, 10.0))
bullet := geom.Circ(geom.Pt(0.0, 3.0), 0.5)
step := geom.Vec(5.2, 0.8)

landed := bullet.Translate(step.Multiply(4)) // at (20.8,6.2)
landed.IntersectsBox(wall)                   // true
```

A hit. But where? The bullet is not at the wall. It is inside it, all of it, and a mark belongs on the surface.

Knowing that they overlap is not enough any more. The game needs to know which way is out, and how far:

```go
contact, _ := landed.CollideBox(wall)
contact.Normal // ⟨-1,0⟩
contact.Depth  // 1.3
contact.Points // one, at (20,6.2)

landed.Translate(contact.Separation()) // back on the surface, at (19.5,6.2)
```

The contact brings the bullet back out and names the point on the surface: the mark goes at (20,6.2).

Why the bullet's own height? A contact knows where the two shapes are, not how they got there. The shortest way
out of the wall is straight left, so that is the way it takes.

Close enough. Collisions are done again.

![A bullet drawn at each frame of its slow, tilted flight toward a wall, landed wholly inside the wall on the fourth, and brought back to the surface along the contact normal, with the mark where it touches](pushed-light.svg "The slow bullet, frame by frame: it lands inside the wall, and the contact brings it back to the surface and gives the mark.")
{.plain}

Then a faster gun. The same bullet, eight times the speed, and the wall is two units thick. Check it before the
frame and after it:

```go
flight := step.Multiply(8) // ⟨41.6,6.4⟩

bullet.IntersectsBox(wall)                   // false
bullet.Translate(flight).IntersectsBox(wall) // false
```

No before the frame, no after it, and the bullet is on the other side of the wall. No hit, no mark.

This is tunnelling. If a fast enemy ever fell through a thin floor in your game, you have met it.

Neither answer is wrong. Both look at where the bullet is, and at both ends of the frame it is clear of the wall.
The question that catches it looks at the motion: where along its flight does it first touch?

```go
hit, ok := geom.Sweep(bullet, flight, wall)
// true, at (20,6), normal ⟨-1,0⟩, 0.47 of the way

bullet.Translate(flight.Multiply(hit.Fraction)) // the bullet stops at (19.5,6)
```

The mark goes at `hit.Point`, and nothing ever enters the wall.

Look at the height, though: (20,6), not (20,6.2). "Close enough" was a little off. By the time anyone asked,
the slow bullet had flown on inside the wall, and the contact took it straight out, not back the way it came.
Sweep the slow bullet and it gets (20,6) too.

![A bullet drawn at the start and at the end of its fast, tilted flight on either side of a two-unit wall, clear of it in both, and the bullet swept into the wall and stopped against it, with the normal of the hit](tunnelling-light.svg "The fast bullet: `IntersectsBox` is false at both ends, and `Sweep` stops the bullet at fraction 0.47, where it first touches.")
{.plain}

One game, three questions. The rest of this post takes each of them further, then measures what they cost.

## The API

The game so far is two circles and a box. [`gravitton/geometry`](https://github.com/gravitton/geometry#readme) has nine
kinds of shape, and answers every question between any two of them.

![The nine kinds of shape: a circle, an ellipse, a capsule, a sector, a segment, a polygon, a rectangle, a regular polygon and a box](shapes-light.svg "The nine kinds of shape. Any of them can be tested, corrected and swept against any other.")
{.plain}

Nine kinds make forty-five pairs, and that is for one question. To keep them findable, every name is built the
same way:

- a method is `<Question><Kind>`, named for the other shape: `IntersectsBox`, `CollideCircle`, `HitRectangle`;
- a package function is `<Question>` alone, and takes any two shapes: `Intersects`, `Collide`, `Raycast`.

The method is for code that knows both kinds. The function is for code that does not: a loop over a level, where
walls, pickups and ramps sit in one slice of `Shape` values.

**Do they overlap?** `Intersects`, a test.

```go
landed.IntersectsBox(wall)             // IntersectsCircle, IntersectsPolygon, ...
geom.Intersects[float64](landed, wall) // any two shapes
```

**How deep, and which way out?** `Collide`, a correction.

```go
landed.CollideBox(wall)             // CollideCircle, CollideRectangle, ...
geom.Collide[float64](landed, wall) // any two shapes
```

Both give a `Contact`: the normal, the depth and the points the two shapes meet at.

**Where does a ray first hit?** `Hit` on the ray, `Raycast` as the function.

```go
ray := geom.Ry(bullet.Center, flight)

ray.HitBox(wall)        // HitCircle, HitRectangle, ...
geom.Raycast(ray, wall) // any shape
```

**Where along a motion do two shapes first touch?** `Sweep`, a prediction.

```go
geom.Sweep(bullet, flight, wall) // any two shapes
```

Both give a `Hit`: the point, the normal there and the fraction of the motion.

`Sweep` is the odd one: a function, and no `Sweep<Kind>`. The reason is in how it is solved, under
[Sweeps](#sweeps) below.

A method and its function always agree. That is the whole surface, and the game has more to ask of it.

## Touching

Then the game gets gravity. A ball falls, lands on a floor and stops. Its bottom is exactly on the floor's top:

```go
floor := geom.Bx(geom.Pt(1.0, 6.0), geom.Pt(9.0, 8.0))
ball := geom.Circ(geom.Pt(4.0, 4.5), 1.5)

ball.IntersectsBox(floor) // true
```

True? Nothing overlaps. The ball only touches.

Ask for the contact, and it is a real one:

```go
ball.CollideBox(floor) // true, normal ⟨0,-1⟩, depth 0
```

**A touch is a contact.** The depth is zero and the normal points out of the floor, so the ball has something to
push against.

![A ball resting on a floor, touching it at one point, with the contact normal pointing up out of the floor](resting-light.svg "The ball and the floor above: one shared point, a normal out of the floor and a depth of zero.")
{.plain}

It looks like a detail. Suppose the library said no, and the top edge of the floor was not part of the floor.
Follow the ball for a few frames:

1. The resting ball reports nothing.
2. Gravity sinks it into the floor.
3. Now there is a contact, and it pushes the ball out.
4. The ball reports nothing again.

The ball never rests. It trembles one rounding error above the ground, forever.

A closed boundary within a tolerance makes "resting" a state the library can name. An
[earlier post](../closed-boundaries/) is about that choice alone.

## Overlapping

A real ball does not land that neatly. It moves a step each frame, and one frame it ends up half a unit inside
the floor:

```go
ball = geom.Circ(geom.Pt(4.0, 5.0), 1.5)
contact, _ = ball.CollideBox(floor)

contact.Normal // ⟨0,-1⟩
contact.Depth  // 0.5
contact.Points // one, at (4,6)
```

It is the slow bullet again. The normal is the direction out and the depth is how far, and `Separation`
multiplies them into the shortest move that undoes the overlap:

```go
push := contact.Separation() // ⟨0,-0.5⟩
ball = ball.Translate(push)

geom.Distance[float64](ball, floor) // 0
```

Distance zero. The ball is back on the floor, touching and no more. It is the resting ball of a moment ago.

Then the game gets crates. A crate lies flat, so it shares a whole edge with the floor, not a point:

```go
crate := geom.RectangleFromCenter(geom.Pt(5.0, 5.0), geom.Sz(3.0, 2.5))
contact, _ = crate.CollideBox(floor)

contact.Points // two, at (3.5,6) and (6.5,6)
```

Two points, the ends of the edge the sides share. With one, the crate would tip. A solver needs both to keep a
box from rotating through a floor.

![A ball and a crate overlapping a floor, each with its contact points, its contact normal and the outline it is moved out to](contacts-light.svg "The sunk ball and the crate: one contact point and two, the normal out of the floor, and the outline each is moved out to.")
{.plain}

## Apart

Then the game gets a turret. It never touches its target, so there is no contact to ask for:

```go
turret := geom.RegularPolygonWithOrientation(geom.Pt(2.5, 5.0), geom.SzU(1.8), 5, geom.OrientationPointyTop)
target := geom.Cap(geom.Pt(7.0, 2.0), geom.Pt(8.0, 7.0), 1.0)

geom.Collide[float64](turret, target) // false
```

A turret still has questions. Is the target in range? Where should it aim?

```go
geom.Distance[float64](turret, target) // 2.21
geom.Nearest[float64](turret, target)  // (4.21,4.44) on the turret, (6.38,4.01) on the target
```

The gap between them, and the two points it runs between. A contact is for shapes that have met, and these two
are for the ones that have not.

![A turret and its target apart, with the nearest point of each joined by a line and the distance between them](apart-light.svg "The turret and its target: the nearest point of each, and the distance between them.")
{.plain}

## Raycasts

Then the gun gets a laser sight. A laser has no size. It is a point moving along a line, and that is a ray.

Aim it at a mirror, a rectangle turned a little:

```go
mirror := geom.Rect(geom.Pt(10.0, 5.0), geom.Sz(2.0, 6.0), 0.35)
ray = geom.Ry(geom.Pt(1.0, 7.0), geom.Vec(3.0, -1.0))

hit, ok = ray.HitRectangle(mirror)
// true, at (9.2,4.27), normal ⟨-0.94,-0.34⟩, 2.73 lengths along the ray
```

It is the same `Hit` the fast bullet got: a point, a normal and a fraction. The fraction counts lengths of the
ray's vector, so `ray.PointAt(hit.Fraction)` is the hit point.

The laser should not stop at a mirror. It should bounce, and a bounce needs the normal of the edge that was hit,
facing the ray. The hit has exactly that:

```go
ray.Vector.Reflect(hit.Normal) // ⟨-1.65,-2.7⟩
```

One detail hides in there. Which edge was hit comes from a cross product. Round it one way on arm64 and another
on amd64, and the hit lands on a different edge and the laser bounces a different way. That is why
[every product is rounded before it is added](../fused-multiply-add/#rounding).

![A laser drawn as a ray hitting a turned mirror, with the normal of the edge that was hit and the bounce off it](bounce-light.svg "The laser and the mirror: the hit, the normal of the edge that was hit, and the bounce.")
{.plain}

## Sweeps

Then the game grows. Enemies are capsules, ramps are polygons, crates turn as they fall. Anything can fly into
anything, and a sweep has to catch all of it.

Those are the forty-five pairs again. A circle against a box can be written by hand. A capsule against a turned
rectangle can too, with more effort. Forty-five of them is a lot of afternoons.

So the library writes the sweep once, with one idea: **a sweep is a ray cast against a single shape.**

- The motions that bring one convex shape into another form a convex shape themselves, their Minkowski difference.
- Sweeping `a` by `motion` into `b` is a ray cast from the origin against that difference.
- The difference is never built. The cast needs only its farthest point in a direction, the support, and the
  support of a difference is the difference of the supports.

Try it on a pair nobody would write by hand, a capsule of an enemy running into a turned crate:

```go
enemy := geom.Cap(geom.Pt(2.0, 3.0), geom.Pt(2.0, 6.0), 1.0)
crate = geom.Rect(geom.Pt(11.0, 4.5), geom.Sz(3.0, 3.0), 0.5)
motion := geom.Vec(10.0, 1.0)

hit, ok = geom.Sweep(enemy, motion, crate)
// true, at (8.96,5.1), normal ⟨-1,0⟩, 0.60 of the way
```

That was the short way. The long way is the idea above, done by hand: build the difference from the two
supports, and cast the motion at it as a ray from the origin. The crate and the enemy are gone, and one shape and
one ray are left. The ray stops at the same 0.60:

![A capsule swept into a turned rectangle and stopped where it first touches, and beside it the same sweep drawn the way it is solved, the motion as a ray from the origin against the Minkowski difference of the two shapes, stopped at the same fraction](difference-light.svg "One sweep, drawn twice. Left, what the game asks. Right, how it is answered: the crate with the enemy drawn at each of its corners, the green outline around them all, which is the difference of the two shapes, and the motion as a ray cast at it. Both stop at fraction 0.60.")
{.plain}

So `Sweep` works for any two convex shapes that can name their support. The rest are split first: a polygon that
is not convex is swept edge by edge, a sector past half a turn as its two halves.

The pairs a game sweeps most take a shortcut inside the same function. A circle swept against a circle, a
capsule, a segment, a rectangle or a box is its center cast as a ray at the other shape grown by its radius, and
a box against a box is solved directly. The bullet was one of them.

That is six pairs of forty-five, and it is why there is no `Sweep<Kind>`. Methods per kind come as a family: find
`Circle.SweepBox` and you will go looking for `Polygon.SweepSector`. So the six stay inside `Sweep`, the same
answer a few nanoseconds sooner, and get no names of their own until the family is worth naming.

Two rules from the documentation are worth knowing before you build on it:

- The fraction stops within the tolerance short of the touch.
- A sweep of two shapes that already intersect returns nothing.

Together they divide the work. **A body in free flight is swept.** Once the sweep has brought it to a touch, it is
a resting contact for `Collide` to hold, not a motion for `Sweep` to find again.

## Cost

Then the game gets big. All of this runs every frame, for every pair. What does one answer cost?

| | ns | allocations |
|---|---|---|
| `ball.IntersectsBox(floor)` | 7.0 | 0 |
| `ball.CollideBox(floor)` | 24 | 0 |
| `geom.Collide[float64](ball, floor)` | 46 | 0 |
| `geom.Sweep(bullet, flight, wall)` | 59 | 0 |
| `ray.HitRectangle(mirror)` | 338 | 0 |
| `geom.Raycast(ray, mirror)` | 353 | 0 |

Nanoseconds, and no allocations anywhere.

The ray is the dear one, nearly six times the sweep by their two rows. It first asks whether it starts inside the
mirror, then walks every edge within the tolerance, so a hit on a corner, or along an edge, still names one edge
and one normal.

The zeros are newer than the rest. Until v1.25 the functions took the `Shape` interface, and
`geom.Intersects(ball, floor)` allocated twice where the method allocated nothing.

Now they take their shapes as type parameters, so a shape passed to one stays where it is. A function costs only
the finding of the method it ends in, about twenty nanoseconds for `Collide`, the difference of its two rows.
Shapes already held as `Shape` values allocate nothing more.

**A loop that knows its types still calls the method.** The functions are for the pass over mixed shapes, where
the interface is the point.

Sixty nanoseconds a pair is cheap. But a thousand entities have half a million pairs. Which of them are worth the
sweep is a different question, with a different structure, in {{< post "spatial-hash" "the next post" >}}.

## Not included

Nothing here moves on its own. There are no velocities, no masses, no restitution and no solver.

`Contact` and `Hit` are the facts a solver needs, and the library stops at the facts. A game can resolve a contact
with one line, as above. A physics engine can build its islands and its iterations on the same two structs. That
part belongs to the engine built on these libraries, and to its own series.

Collisions are done. Physics is not.

Every number above comes from
[the code of this post](https://github.com/gravitton/gravitton.github.io/tree/main/content/posts/05-collisions/code),
pinned to `geometry v1.27.0`, run on an Apple M3 with Go 1.27.5; each timing is the median of five runs.
